package void

import (
	"cmp"
	"math"
	"math/rand"
	"os"
	"slices"
	"strconv"

	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/internal/gridgeom"
	"github.com/sector-f/hexgrid/internal/latticepath"
	"github.com/sector-f/hexgrid/internal/terrain"
)

const (
	// The bundles start outside of the canvas, so that nothing shows where they come from.
	// startsBeyond is how far from the edge they start, and boardBeyond is how far the board
	// continues, in pitches. If the traces have a direction, they also need room to run beside
	// the canvas.
	startsBeyond        = 4.8
	boardBeyond         = 7.5
	directedBoardBeyond = 11
	// sidesFrom is the share of the way across the canvas after which traces also come from the
	// sides. The other ones become few there.
	sidesFrom = 0.42
	// drawnBeyond is how far beyond the edge the picture still contains the traces.
	drawnBeyond = 1
)

// board holds the cells of the lattice. Every slice is about the cell with the same index.
type board struct {
	o     Options
	flow  flow
	index map[hexgrid.GridPosition]int
	cells []hexgrid.GridPosition
	at    []Point
	// next holds the neighbor in each direction, or -1.
	next [][6]int
	// starts reports whether a bundle that the router follows back in a direction can start here.
	starts [][6]bool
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
	for d, p := range latticepath.Directions {
		b.step[d] = o.position(p)
	}
	b.flow = newFlow(o, b.step)
	beyond := boardBeyond
	if b.flow.directed() {
		beyond = directedBoardBeyond
	}
	for _, c := range gridgeom.Cells(o.Width, o.Height, o.Pitch, o.Orientation, -beyond*o.Pitch, o.Outline()) {
		at := hexgrid.GridPosition{Q: c.Q, R: c.R}
		b.index[at] = len(b.cells)
		b.cells = append(b.cells, at)
		b.at = append(b.at, o.fromCanvas(c.Center))
		b.toEdge = append(b.toEdge, o.edgeDistance(o.fromCanvas(c.Center)))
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
	b.findStarts()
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
	d := o.edgeDistances(p)
	return min(d[0], d[1], d[2], d[3])
}

// edgeDistances returns the distances to the top, right, bottom, and left edge.
func (o Options) edgeDistances(p Point) [4]float64 {
	top, right, bottom, left := o.Outline().EdgeDistances(Point{X: o.Width/2 + p.X*o.Pitch, Y: o.Height/2 + p.Y*o.Pitch}, o.Width, o.Height)
	return [4]float64{top / o.Pitch, right / o.Pitch, bottom / o.Pitch, left / o.Pitch}
}

// findStarts finds the cells where bundles can start.
func (b *board) findStarts() {
	b.starts = make([][6]bool, len(b.cells))
	for i, p := range b.at {
		outsideSource, outsideBeside := b.flow.toSource(p) < -startsBeyond, b.flow.toBeside(p) < -startsBeyond
		if !outsideSource && !outsideBeside {
			continue
		}
		far := b.flow.depth(p) > sidesFrom*b.flow.length
		for d, next := range b.next[i] {
			if next < 0 {
				continue
			}
			fromSource := outsideSource && b.flow.leadsBack(b.step[d]) && b.flow.toSource(b.at[next]) < -startsBeyond
			fromBeside := outsideBeside && far && b.flow.toBeside(b.at[next]) < -startsBeyond
			b.starts[i][d] = fromSource || fromBeside
		}
	}
}

// findStartsAtVoid lets the bundles start at the void instead of outside of the canvas. They leave
// it as directly as the lattice allows.
func (b *board) findStartsAtVoid(t *thing) {
	b.starts = make([][6]bool, len(b.cells))
	for i := range b.cells {
		if b.steps[i] != t.moat {
			continue
		}
		for _, d := range b.exits(t, i) {
			// The router follows the bundles back to the void.
			b.starts[i][(d+3)%6] = true
		}
	}
}

func env(name string, usual float64) float64 {
	if v, err := strconv.ParseFloat(os.Getenv(name), 64); err == nil {
		return v
	}
	return usual
}

// clearOfVoid is the distance from the void to the closest pads of the traces that start there, in
// steps. The bundles need this room to leave the void.
const clearOfVoid = 7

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
// with a long way to go mostly come first, so that the others can join their traces.
func (b *board) placePads(t *thing, rng *rand.Rand) []int {
	noise := terrain.NewPerlin(rng)
	order := rng.Perm(len(b.cells))
	if t.bordered {
		// A row of pads shows the edge of the empty area. They come first, in the order around the
		// area, so that the distances between them are even. The corners come before the others.
		middle := middleOf(t.walls[0])
		place := func(i int) float64 {
			if t.isCorner(i) {
				return math.Inf(-1)
			}
			if b.steps[i] == t.moat {
				return angleOf(sub(b.at[i], middle))
			}
			return math.Inf(1)
		}
		slices.SortStableFunc(order, func(x, y int) int { return cmp.Compare(place(x), place(y)) })
	}
	// sparse is the largest number of extra empty cells around a pad.
	sparse := 4.0
	switch {
	case b.flow.directed():
		sparse = 2.5
	case t.overlaid:
		sparse = 0
	case t.emits:
		sparse = env("SPARSE", 2.5)
	}
	taken := make([]bool, len(b.cells))
	var pads []int
	priority := map[int]float64{}
	for _, i := range order {
		if b.steps[i] < t.kept() || b.toEdge[i] < -startsBeyond || b.o.From == FromVoid && b.steps[i] < clearOfVoid {
			continue
		}
		if t.bordered {
			// Pads right behind the row would blur it.
			const clear = 2
			if b.steps[i] == t.moat && !t.isCorner(i) && len(b.exits(t, i)) == 0 || b.steps[i] > t.moat && b.steps[i] <= t.moat+clear {
				continue
			}
		}
		room := b.o.PadSpacing - 1
		if !(t.bordered && b.steps[i] == t.moat) {
			// The board has fewer pads in some areas.
			const scale = 0.045
			room += int(sparse * smooth(noise.Fbm(b.at[i].X*scale, b.at[i].Y*scale, 3), -0.15, 0.35))
		}
		free := true
		if t.isCorner(i) {
			// Every corner has a pad, even if the area is small.
		} else if room < 10 {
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
			depth := b.flow.depth(b.at[i])
			if b.o.From == FromVoid {
				depth = math.Pow(float64(b.steps[i]), env("POWER", 1))
			}
			priority[i] = depth * (0.5 + rng.Float64())
		}
	}
	if t.bordered {
		// The other traces would close the ways to the row of pads, and above all to its corners.
		for _, pad := range pads {
			switch {
			case t.isCorner(pad):
				priority[pad] = math.Inf(1)
			case b.steps[pad] == t.moat:
				priority[pad] += (b.o.Width + b.o.Height) / b.o.Pitch
			}
		}
	}
	slices.SortStableFunc(pads, func(x, y int) int { return cmp.Compare(priority[y], priority[x]) })
	return pads
}

// exits returns the directions in which a trace can leave a cell beside the empty area. They lead
// away from the edge of the area as directly as possible, so that the trace can go on in a straight
// line until it meets the edge. There are none if such a line would miss the area.
func (b *board) exits(t *thing, cell int) []int {
	var exits []int
	farthest := 0.0
	away := func(d int) float64 { return t.distance(add(b.at[cell], times(b.step[d], 2))) }
	for d := range b.step {
		if !t.covers(add(b.at[cell], times(b.step[d], 2))) {
			farthest = max(farthest, away(d))
		}
	}
	for d, step := range b.step {
		// If the edge lies between two directions, both are equally good.
		const equal = 0.1
		end := add(b.at[cell], times(step, -extension))
		meets := t.distance(end) < t.edge() || t.covers(end)
		if meets && away(d) > farthest-equal && !t.covers(add(b.at[cell], times(step, 2))) {
			exits = append(exits, d)
		}
	}
	return exits
}

// findCorners finds the corners of the row of pads around the empty area, and the cells beside them.
func (b *board) findCorners(t *thing) {
	if !t.bordered || t.shape == ShapeCircle {
		return
	}
	t.corners = map[int]Point{}
	middle := middleOf(t.walls[0])
	for _, corner := range t.walls[0] {
		out := sub(corner, middle)
		out = times(out, 1/apart(corner, middle))
		at := add(corner, times(out, t.edge()))
		if b.o.edgeDistance(at) < 0 {
			continue
		}
		// The cell lies a bit farther out than the corner, so that the trace arrives from outside.
		beside, closest := add(at, out), -1
		for i, p := range b.at {
			if b.steps[i] == t.moat && (closest < 0 || apart(p, beside) < apart(b.at[closest], beside)) {
				closest = i
			}
		}
		if closest >= 0 {
			t.corners[closest] = at
		}
	}
}

// cornerExits returns the directions in which a trace can leave the cell beside a corner. They lead
// away from the empty area.
func (b *board) cornerExits(t *thing, cell int) []int {
	out := sub(t.corners[cell], middleOf(t.walls[0]))
	var exits []int
	for d, step := range b.step {
		if dot(step, out) > 0.45*apart(step, Point{})*apart(out, Point{}) {
			exits = append(exits, d)
		}
	}
	return exits
}

// middleOf returns the middle of the corners of a polygon.
func middleOf(polygon []Point) Point {
	var middle Point
	for _, corner := range polygon {
		middle = add(middle, times(corner, 1/float64(len(polygon))))
	}
	return middle
}
