package dendrite

import (
	"context"
	"math"
	"math/rand"

	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/internal/genutil"
	"github.com/sector-f/hexgrid/internal/latticepath"
)

// contextCheckInterval is the number of walker moves between two checks of the
// context.
const contextCheckInterval = 1 << 14

// aggregation grows trees by diffusion-limited aggregation. Each walker starts
// at a random free cell and wanders from cell to cell at random. When a walker
// reaches a cell next to a tree, it sticks there with probability
// o.Stickiness, and its cell joins the tree. The tips of the branches reach
// farther out than the rest of a tree, so the walkers touch them first, and
// the trees grow into branching, fractal shapes.
type aggregation struct {
	l   *lattice
	t   *tree
	rng *rand.Rand
	// distance maps each cell to the number of steps between neighboring
	// cells from the cell to the nearest tree cell. It is math.MaxInt for a
	// cell that no tree can reach.
	distance []int
	// free lists the cells where a walker can start: the cells that are not
	// in a tree and that a tree can reach. freeIndex maps each cell in free
	// to its index in free.
	free      []int
	freeIndex map[int]int
}

// aggregate adds cells to the trees until they hold the fraction o.Density of
// the growth cells. It returns an error if ctx ends first.
func aggregate(ctx context.Context, l *lattice, t *tree, rng *rand.Rand) error {
	a := aggregation{l: l, t: t, rng: rng, freeIndex: make(map[int]int)}
	a.distance = make([]int, len(l.cells))
	for cell := range a.distance {
		a.distance[cell] = math.MaxInt
	}
	for _, cell := range t.order {
		a.updateDistances(cell)
	}
	for cell, distance := range a.distance {
		if distance != 0 && distance != math.MaxInt {
			a.freeIndex[cell] = len(a.free)
			a.free = append(a.free, cell)
		}
	}

	target := int(math.Round(l.o.Density * float64(len(l.cells))))
	target = min(max(target, len(t.order)+1), len(t.order)+len(a.free))
	moves := 0
	for len(t.order) < target {
		walker := a.free[rng.Intn(len(a.free))]
		for {
			moves++
			if moves%contextCheckInterval == 0 {
				if err := genutil.CheckContext(ctx); err != nil {
					return err
				}
			}
			if parent, ok := a.stick(walker); ok {
				a.attach(walker, parent)
				break
			}
			walker = a.move(walker)
		}
	}
	return nil
}

// stick decides whether the walker at cell sticks to a tree. If it sticks, the
// method returns a random tree cell next to it, which becomes its parent.
func (a *aggregation) stick(cell int) (int, bool) {
	if a.distance[cell] != 1 || a.rng.Float64() >= a.l.o.Stickiness {
		return 0, false
	}
	var parents []int
	for _, neighbor := range a.l.neighbors[cell] {
		if a.t.inTree[neighbor] {
			parents = append(parents, neighbor)
		}
	}
	return parents[a.rng.Intn(len(parents))], true
}

// move returns the cell where the walker at cell goes next.
//
// A walker that is d steps from the nearest tree cell cannot touch a tree in
// fewer than d-1 steps, so a walker that is at least 3 steps away jumps
// directly to a random cell on the ring of cells d-1 steps around it. A random
// walk leaves that ring at a nearly uniform position, so the jump saves the
// many steps that the walker would take inside the ring without changing the
// shapes of the trees much. If the chosen cell is off the canvas or in a tree,
// which can happen only near the canvas edge, the walker takes one step
// instead. A walker takes one step to a random neighbor, and it stays where it
// is if that neighbor is in a tree.
func (a *aggregation) move(cell int) int {
	if d := a.distance[cell]; d >= 3 {
		radius := d - 1
		if target, ok := a.ringCell(cell, radius, a.rng.Intn(6*radius)); ok && !a.t.inTree[target] {
			return target
		}
	}
	neighbors := a.l.neighbors[cell]
	next := neighbors[a.rng.Intn(len(neighbors))]
	if a.t.inTree[next] {
		return cell
	}
	return next
}

// ringCell returns cell i of the ring of cells that are radius steps from
// center, where 0 <= i < 6*radius. The ring has six sides. Side s starts at the
// corner that is radius steps from center in latticepath.Direction(s) and runs
// in latticepath.Direction(s+2) toward the next corner. ringCell reports false
// if the cell is off the canvas.
func (a *aggregation) ringCell(center, radius, i int) (int, bool) {
	side, along := i/radius, i%radius
	corner := latticepath.Direction(side)
	edge := latticepath.Direction(side + 2)
	step := a.l.o.GrowthStep
	offset := hexgrid.GridPosition{
		Q: (corner.Q*radius + edge.Q*along) * step,
		R: (corner.R*radius + edge.R*along) * step,
	}
	target, ok := a.l.index[a.l.cells[center].Add(offset)]
	return target, ok
}

// attach adds the walker's cell to the trees as a child of parent.
func (a *aggregation) attach(cell, parent int) {
	a.t.add(cell, parent)
	last := a.free[len(a.free)-1]
	a.free[a.freeIndex[cell]] = last
	a.freeIndex[last] = a.freeIndex[cell]
	a.free = a.free[:len(a.free)-1]
	delete(a.freeIndex, cell)
	a.updateDistances(cell)
}

// updateDistances records that cell has joined a tree. It searches breadth
// first from cell and lowers the distance of every cell that is now closer to
// a tree than before.
func (a *aggregation) updateDistances(cell int) {
	a.distance[cell] = 0
	queue := []int{cell}
	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]
		for _, neighbor := range a.l.neighbors[current] {
			if a.distance[current]+1 < a.distance[neighbor] {
				a.distance[neighbor] = a.distance[current] + 1
				queue = append(queue, neighbor)
			}
		}
	}
}
