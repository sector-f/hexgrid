package void

import (
	"cmp"
	"math"
	"math/rand"
	"slices"

	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/internal/gridgeom"
	"github.com/sector-f/hexgrid/internal/latticepath"
	"github.com/sector-f/hexgrid/internal/terrain"
)

const (
	// The bundles start outside of the canvas, so that nothing shows where they come from.
	// startsBeyond is how far from the edge they start, and boardBeyond is how far the board
	// continues, in pitches.
	startsBeyond = 4.8
	boardBeyond  = 7.5
	// drawnBeyond is how far beyond the edge the picture still contains the traces.
	drawnBeyond = 1
)

// board holds the cells of the lattice. Every slice is about the cell with the same index.
type board struct {
	o     Options
	index map[hexgrid.GridPosition]int
	cells []hexgrid.GridPosition
	at    []Point
	// next holds the neighbor in each direction, or -1.
	next [][6]int
	// toEdge is the distance to the nearest edge of the canvas, in pitches. It is negative
	// outside.
	toEdge []float64
	// steps is the number of steps to the thing in the void. It is 0 where the thing is.
	steps []int
	// step is the way from a cell to its neighbor in each direction.
	step [6]Point
}

func newBoard(o Options) *board {
	b := &board{o: o, index: map[hexgrid.GridPosition]int{}}
	outline := o.Outline()
	for _, c := range gridgeom.Cells(o.Width, o.Height, o.Pitch, o.Orientation, -boardBeyond*o.Pitch, outline) {
		at := hexgrid.GridPosition{Q: c.Q, R: c.R}
		b.index[at] = len(b.cells)
		b.cells = append(b.cells, at)
		b.at = append(b.at, o.fromCanvas(c.Center))
		top, right, bottom, left := outline.EdgeDistances(c.Center, o.Width, o.Height)
		b.toEdge = append(b.toEdge, min(top, right, bottom, left)/o.Pitch)
	}
	b.next = make([][6]int, len(b.cells))
	for i, c := range b.cells {
		for d := range latticepath.Directions {
			neighbor, ok := b.index[c.Add(latticepath.Direction(d))]
			if !ok {
				neighbor = -1
			}
			b.next[i][d] = neighbor
		}
	}
	for d, p := range latticepath.Directions {
		b.step[d] = o.position(p)
	}
	return b
}

// fromCanvas converts a place on the canvas, in inches.
func (o Options) fromCanvas(p Point) Point {
	return Point{X: (p.X - o.Width/2) / o.Pitch, Y: (p.Y - o.Height/2) / o.Pitch}
}

// position returns the place of a cell.
func (o Options) position(p hexgrid.GridPosition) Point {
	return o.fromCanvas(gridgeom.PositionToPoint(p.Q, p.R, o.Width, o.Height, o.Pitch, o.Orientation))
}

// edgeDistance returns the distance from a place to the nearest edge of the canvas. It is
// negative outside.
func (o Options) edgeDistance(p Point) float64 {
	top, right, bottom, left := o.Outline().EdgeDistances(Point{X: o.Width/2 + p.X*o.Pitch, Y: o.Height/2 + p.Y*o.Pitch}, o.Width, o.Height)
	return min(top, right, bottom, left) / o.Pitch
}

// isStart reports whether a bundle that arrives in a direction can come from a cell.
func (b *board) isStart(cell, direction int) bool {
	next := b.next[cell][direction]
	return b.toEdge[cell] < -startsBeyond && next >= 0 && b.toEdge[next] < -startsBeyond
}

// around calls visit for all cells within a number of steps, including the cell itself, until
// visit returns false.
func (b *board) around(cell, reach int, visit func(cell int) bool) {
	center := b.cells[cell]
	for q := -reach; q <= reach; q++ {
		for r := max(-reach, -q-reach); r <= min(reach, -q+reach); r++ {
			if i, ok := b.index[center.Add(hexgrid.GridPosition{Q: q, R: r})]; ok && !visit(i) {
				return
			}
		}
	}
}

// measure finds the distance of every cell from the thing in the void.
func (b *board) measure(t *thing) {
	b.steps = make([]int, len(b.cells))
	var queue []int
	for i, p := range b.at {
		b.steps[i] = math.MaxInt
		if t.covers(p) {
			b.steps[i] = 0
			queue = append(queue, i)
		}
	}
	for len(queue) > 0 {
		cell := queue[0]
		queue = queue[1:]
		for _, next := range b.next[cell] {
			if next >= 0 && b.steps[next] == math.MaxInt {
				b.steps[next] = b.steps[cell] + 1
				queue = append(queue, next)
			}
		}
	}
}

// placePads returns the cells of the pads in the order in which the router connects them. Pads
// far from the edge mostly come first, so that the others can join their traces.
func (b *board) placePads(t *thing, rng *rand.Rand) []int {
	noise := terrain.NewPerlin(rng)
	order := rng.Perm(len(b.cells))
	if t.bordered {
		// A row of pads shows the edge of the empty area.
		slices.SortStableFunc(order, func(x, y int) int {
			first := func(i int) int {
				if b.steps[i] == t.moat {
					return 0
				}
				return 1
			}
			return cmp.Compare(first(x), first(y))
		})
	}
	taken := make([]bool, len(b.cells))
	var pads []int
	priority := map[int]float64{}
	for _, i := range order {
		if b.steps[i] < t.moat || b.toEdge[i] < -startsBeyond {
			continue
		}
		room := b.o.PadSpacing - 1
		if !t.cut && !(t.bordered && b.steps[i] == t.moat) {
			// The board has fewer pads in some areas.
			const scale, sparse = 0.045, 4
			room += int(sparse * smooth(noise.Fbm(b.at[i].X*scale, b.at[i].Y*scale, 3), -0.15, 0.35))
		}
		free := true
		if room < 10 {
			b.around(i, room, func(cell int) bool {
				free = !taken[cell]
				return free
			})
		} else {
			// The area is large, but there are only a few pads.
			free = !slices.ContainsFunc(pads, func(pad int) bool { return b.cells[i].DistanceTo(b.cells[pad]) <= room })
		}
		if free {
			taken[i] = true
			pads = append(pads, i)
			priority[i] = b.toEdge[i] * (0.5 + rng.Float64())
		}
	}
	if t.bordered {
		// The other traces would close the ways to the row of pads.
		for _, pad := range pads {
			if b.steps[pad] == t.moat {
				priority[pad] += (b.o.Width + b.o.Height) / b.o.Pitch
			}
		}
	}
	slices.SortStableFunc(pads, func(x, y int) int { return cmp.Compare(priority[y], priority[x]) })
	return pads
}
