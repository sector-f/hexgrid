package dendrite

import (
	"context"
	"math"
	"math/rand"
	"slices"

	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/geometry"
	"github.com/sector-f/hexgrid/internal/genutil"
)

// colonization grows trees by space colonization, which Runions, Lane, and
// Prusinkiewicz described for leaf veins and tree crowns in 2005 and 2007.
// Attractors are scattered over the canvas. Each attractor pulls on the tree
// cell that is nearest to it, if that cell is within o.Reach growth cells. In
// each round, every tree cell that attractors pull on grows one cell toward the
// average direction of its attractors, as closely as the lattice allows. A new tree cell consumes the attractors
// on it and next to it. The growth stops when no tree cell can grow.
type colonization struct {
	l   *lattice
	t   *tree
	rng *rand.Rand
	// attractors lists the cells that held an attractor at the start of the
	// round. alive reports whether each cell holds an attractor now.
	attractors []int
	alive      []bool
	// claim maps each attractor to the tree cell that it pulls on, or to -1
	// if no tree cell is within reach. claimDistance holds the squared
	// physical distance between the attractor and that tree cell.
	claim         []int
	claimDistance []float64
	// disc lists the offsets from a cell to every position within o.Reach
	// growth cells of it.
	disc []hexgrid.GridPosition
}

// growth is one new tree cell and its parent.
type growth struct {
	cell, parent int
}

// colonize scatters the attractors and grows the trees toward them. It returns
// an error if ctx ends first.
func colonize(ctx context.Context, l *lattice, t *tree, rng *rand.Rand) error {
	c := colonization{
		l:             l,
		t:             t,
		rng:           rng,
		alive:         make([]bool, len(l.cells)),
		claim:         make([]int, len(l.cells)),
		claimDistance: make([]float64, len(l.cells)),
	}
	for cell := range l.cells {
		c.claim[cell] = -1
		if !t.inTree[cell] && rng.Float64() < l.o.Density {
			c.alive[cell] = true
			c.attractors = append(c.attractors, cell)
		}
	}
	reach := l.o.Reach
	for dq := -reach; dq <= reach; dq++ {
		for dr := max(-reach, -dq-reach); dr <= min(reach, -dq+reach); dr++ {
			c.disc = append(c.disc, hexgrid.GridPosition{Q: dq * l.o.GrowthStep, R: dr * l.o.GrowthStep})
		}
	}

	for _, cell := range t.order {
		c.join(cell)
	}
	for {
		if err := genutil.CheckContext(ctx); err != nil {
			return err
		}
		grew := false
		for _, g := range c.round() {
			// Two tree cells can choose the same free cell in one round. The
			// first one takes it, and the second one tries again in the next
			// round.
			if t.inTree[g.cell] {
				continue
			}
			t.add(g.cell, g.parent)
			c.join(g.cell)
			grew = true
		}
		if !grew {
			return nil
		}
	}
}

// join records that cell has joined a tree. It consumes the attractors on cell
// and on its neighbors, and it makes cell the claim of every other attractor
// within reach that is closer to cell than to its current claim.
func (c *colonization) join(cell int) {
	c.alive[cell] = false
	for _, neighbor := range c.l.neighbors[cell] {
		c.alive[neighbor] = false
	}
	p := c.l.points[cell]
	for _, offset := range c.disc {
		attractor, ok := c.l.index[c.l.cells[cell].Add(offset)]
		if !ok || !c.alive[attractor] {
			continue
		}
		q := c.l.points[attractor]
		distance := (q.X-p.X)*(q.X-p.X) + (q.Y-p.Y)*(q.Y-p.Y)
		if c.claim[attractor] < 0 || distance < c.claimDistance[attractor] {
			c.claim[attractor] = cell
			c.claimDistance[attractor] = distance
		}
	}
}

// round returns the growth of one round. Each tree cell that attractors pull on
// grows to a free neighbor that chooseNeighbor picks. The pull on a tree cell
// is the sum of the unit vectors toward its attractors.
func (c *colonization) round() []growth {
	c.attractors = slices.DeleteFunc(c.attractors, func(cell int) bool { return !c.alive[cell] })

	// pulled lists the tree cells that attractors pull on, in the order of
	// their first attractor.
	var pulled []int
	pull := make(map[int]geometry.Point)
	for _, attractor := range c.attractors {
		cell := c.claim[attractor]
		if cell < 0 {
			continue
		}
		if _, seen := pull[cell]; !seen {
			pulled = append(pulled, cell)
		}
		p, q := c.l.points[cell], c.l.points[attractor]
		length := math.Sqrt(c.claimDistance[attractor])
		pull[cell] = geometry.Point{
			X: pull[cell].X + (q.X-p.X)/length,
			Y: pull[cell].Y + (q.Y-p.Y)/length,
		}
	}

	var result []growth
	for _, cell := range pulled {
		if neighbor, ok := c.chooseNeighbor(cell, pull[cell]); ok {
			result = append(result, growth{cell: neighbor, parent: cell})
		}
	}
	return result
}

// chooseNeighbor picks the free neighbor of cell that the branch grows to. The
// pull usually points between two lattice directions, and the method picks one
// of the two neighbors in those directions at random. The probability of a
// neighbor falls linearly from 1 if the neighbor lies in the direction of the
// pull to 0 if it lies 60 degrees away from the pull. The branch therefore
// follows the pull on average and mixes its steps irregularly, instead of
// zigzagging in a regular staircase. If neither of those neighbors is free,
// the method picks the free neighbor that is closest to the pull, if it is
// less than 90 degrees away. It reports false if no free neighbor qualifies.
func (c *colonization) chooseNeighbor(cell int, pull geometry.Point) (int, bool) {
	p := c.l.points[cell]
	pullAngle := math.Atan2(pull.Y, pull.X)
	var candidates []int
	var weights []float64
	total := 0.0
	closest, closestAngle := -1, math.Pi/2
	for _, neighbor := range c.l.neighbors[cell] {
		if c.t.inTree[neighbor] {
			continue
		}
		q := c.l.points[neighbor]
		angle := math.Abs(math.Remainder(math.Atan2(q.Y-p.Y, q.X-p.X)-pullAngle, 2*math.Pi))
		if angle < closestAngle {
			closest, closestAngle = neighbor, angle
		}
		if weight := 1 - angle/(math.Pi/3); weight > 0 {
			candidates = append(candidates, neighbor)
			weights = append(weights, weight)
			total += weight
		}
	}
	if total == 0 {
		return closest, closest >= 0
	}
	r := c.rng.Float64() * total
	for i, weight := range weights {
		if r < weight {
			return candidates[i], true
		}
		r -= weight
	}
	return candidates[len(candidates)-1], true
}
