package drainage

import (
	"cmp"
	"container/heap"
	"math"
	"math/rand"
	"slices"

	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/geometry"
	"github.com/sector-f/hexgrid/internal/gridgeom"
	"github.com/sector-f/hexgrid/internal/latticepath"
)

const sqrt3 = 1.7320508075688772935

const (
	// outletCandidates is the number of random edge cells that placeOutlets
	// compares when it chooses each outlet.
	outletCandidates = 12
	// hillCount is the number of hills in the smooth part of the terrain.
	hillCount = 12
	// minHillRadius and maxHillRadius bound the radius of a hill, as a
	// fraction of the square root of the canvas area.
	minHillRadius = 0.09
	maxHillRadius = 0.27
	// hillWeight is the weight of the hills in the smooth part of the
	// terrain. The rest of the smooth part slopes down to the outlets. A
	// larger weight makes the basins of the outlets more unequal.
	hillWeight = 0.3
)

// terrain holds the drainage cells and the tree along which they drain.
//
// The drainage cells are the lattice positions whose coordinates are both
// multiples of o.ChannelStep. Two drainage cells are neighbors if they are
// o.ChannelStep positions apart along a lattice line, so a channel between them
// is a straight run of o.ChannelStep steps. Channels can therefore turn or
// branch only at drainage cells.
type terrain struct {
	o Options
	// cells lists the drainage cells on the canvas in a fixed order, so that
	// every loop over them is deterministic.
	cells []hexgrid.GridPosition
	// inDomain reports whether a position is in cells.
	inDomain map[hexgrid.GridPosition]bool
	// outlets lists the cells on the canvas edge that the terrain drains to.
	outlets []hexgrid.GridPosition
	// height maps each cell to its height. The heights are from 0 to 1.
	height map[hexgrid.GridPosition]float64
	// order lists the cells in the order in which the flood reached them.
	// Every cell comes after the cell that it drains into.
	order []hexgrid.GridPosition
	// downstream maps each cell, except an outlet, to the neighbor that it
	// drains into.
	downstream map[hexgrid.GridPosition]hexgrid.GridPosition
	// upstream maps each cell to the neighbors that drain into it, in the
	// order in which the flood reached them.
	upstream map[hexgrid.GridPosition][]hexgrid.GridPosition
	// flow maps each cell to the number of cells that drain through it,
	// including the cell itself.
	flow map[hexgrid.GridPosition]int
}

// newTerrain chooses the outlets and the heights, and it computes how the
// cells drain.
func newTerrain(o Options, rng *rand.Rand) terrain {
	t := terrain{
		o:          o,
		inDomain:   make(map[hexgrid.GridPosition]bool),
		height:     make(map[hexgrid.GridPosition]float64),
		downstream: make(map[hexgrid.GridPosition]hexgrid.GridPosition),
		upstream:   make(map[hexgrid.GridPosition][]hexgrid.GridPosition),
		flow:       make(map[hexgrid.GridPosition]int),
	}
	// The margin of one pitch leaves room for the components at the outlets,
	// whose radius is at most one pitch.
	for _, cell := range gridgeom.Cells(o.Width, o.Height, o.Pitch, o.Orientation, o.Pitch, o.Outline()) {
		if cell.Q%o.ChannelStep != 0 || cell.R%o.ChannelStep != 0 {
			continue
		}
		position := hexgrid.GridPosition{Q: cell.Q, R: cell.R}
		t.cells = append(t.cells, position)
		t.inDomain[position] = true
	}
	slices.SortFunc(t.cells, comparePositions)
	if len(t.cells) < 2 {
		return t
	}
	t.placeOutlets(rng)
	t.assignHeights(rng)
	t.flood()
	t.accumulateFlow()
	return t
}

// comparePositions orders positions by R and then by Q.
func comparePositions(a, b hexgrid.GridPosition) int {
	return cmp.Or(cmp.Compare(a.R, b.R), cmp.Compare(a.Q, b.Q))
}

// neighbors returns the neighbors of cell that are on the canvas, in the order
// of latticepath.Directions.
func (t *terrain) neighbors(cell hexgrid.GridPosition) []hexgrid.GridPosition {
	var result []hexgrid.GridPosition
	for _, d := range latticepath.Directions {
		neighbor := cell.Add(hexgrid.GridPosition{Q: d.Q * t.o.ChannelStep, R: d.R * t.o.ChannelStep})
		if t.inDomain[neighbor] {
			result = append(result, neighbor)
		}
	}
	return result
}

// point returns the physical center of a position, in inches.
func (t *terrain) point(p hexgrid.GridPosition) geometry.Point {
	return gridgeom.PositionToPoint(p.Q, p.R, t.o.Width, t.o.Height, t.o.Pitch, t.o.Orientation)
}

// nearestEdge returns the edge of the outline that is closest to cell, as one
// of the OutletEdge constants. The left and right edges are the sides of the
// outline, which slant if the top and bottom widths differ.
func (t *terrain) nearestEdge(cell hexgrid.GridPosition) string {
	top, right, bottom, left := t.o.Outline().EdgeDistances(t.point(cell), t.o.Width, t.o.Height)
	edge, distance := OutletEdgeLeft, left
	for _, candidate := range []struct {
		edge     string
		distance float64
	}{
		{OutletEdgeRight, right},
		{OutletEdgeTop, top},
		{OutletEdgeBottom, bottom},
	} {
		if candidate.distance < distance {
			edge, distance = candidate.edge, candidate.distance
		}
	}
	return edge
}

// placeOutlets chooses up to o.OutletCount well-separated cells on the canvas
// edge that o.OutletEdge selects. A cell is on the edge if one of its six
// neighbors is off the canvas. The method uses Mitchell's best-candidate
// algorithm: for each outlet, it draws outletCandidates random edge cells and
// keeps the one that is farthest from the outlets chosen so far.
func (t *terrain) placeOutlets(rng *rand.Rand) {
	var edgeCells []hexgrid.GridPosition
	for _, cell := range t.cells {
		if len(t.neighbors(cell)) == 6 {
			continue
		}
		if t.o.OutletEdge == OutletEdgeAny || t.nearestEdge(cell) == t.o.OutletEdge {
			edgeCells = append(edgeCells, cell)
		}
	}
	count := min(t.o.OutletCount, len(edgeCells))
	chosen := make(map[hexgrid.GridPosition]bool, count)
	for len(t.outlets) < count {
		var best hexgrid.GridPosition
		bestDistance := -1
		for range outletCandidates {
			candidate := edgeCells[rng.Intn(len(edgeCells))]
			if chosen[candidate] {
				continue
			}
			distance := math.MaxInt
			for _, outlet := range t.outlets {
				distance = min(distance, candidate.DistanceTo(outlet))
			}
			if distance > bestDistance {
				best, bestDistance = candidate, distance
			}
		}
		// Every candidate was already an outlet, which can happen only on a
		// short edge. The next round draws new candidates.
		if bestDistance < 0 {
			continue
		}
		t.outlets = append(t.outlets, best)
		chosen[best] = true
	}
}

// assignHeights gives every cell a height from 0 to 1. The height mixes a
// smooth part with random noise, and o.Roughness is the weight of the noise.
// The smooth part mixes a slope down to the nearest outlet with random hills.
func (t *terrain) assignHeights(rng *rand.Rand) {
	distance := t.distancesToOutlets()
	farthest := 1
	for _, d := range distance {
		farthest = max(farthest, d)
	}
	hills := t.hills(rng)
	for _, cell := range t.cells {
		slope := float64(distance[cell]) / float64(farthest)
		smooth := (1-hillWeight)*slope + hillWeight*hills[cell]
		t.height[cell] = (1-t.o.Roughness)*smooth + t.o.Roughness*rng.Float64()
	}
	// The outlets are the lowest cells, so that each outlet drains the area
	// around it.
	for _, outlet := range t.outlets {
		t.height[outlet] = 0
	}
}

// hills returns a smooth random surface whose values are from 0 to 1. The
// surface is the sum of hillCount bell-shaped hills, whose sizes scale with the
// canvas. The channels flow around the hills, so the hills bend the large
// channels and collect the flow between them. The surface has no hollows,
// because a hollow far from an outlet lets the first flood that reaches it
// capture the area around it, which leaves the other outlets with tiny basins.
func (t *terrain) hills(rng *rand.Rand) map[hexgrid.GridPosition]float64 {
	type hill struct {
		center    geometry.Point
		radius    float64
		amplitude float64
	}
	size := math.Sqrt(t.o.Width * t.o.Height)
	outline := t.o.Outline()
	hills := make([]hill, hillCount)
	for i := range hills {
		// The center is drawn again until it lies inside the outline. Every
		// center lies inside a rectangle, so a rectangle needs one draw.
		var center geometry.Point
		for {
			center = geometry.Point{X: rng.Float64() * t.o.Width, Y: rng.Float64() * t.o.Height}
			if outline.Contains(center, t.o.Width, t.o.Height, 0) {
				break
			}
		}
		hills[i] = hill{
			center:    center,
			radius:    size * (minHillRadius + rng.Float64()*(maxHillRadius-minHillRadius)),
			amplitude: rng.Float64(),
		}
	}

	surface := make(map[hexgrid.GridPosition]float64, len(t.cells))
	low, high := math.Inf(1), math.Inf(-1)
	for _, cell := range t.cells {
		p := t.point(cell)
		value := 0.0
		for _, h := range hills {
			dx, dy := p.X-h.center.X, p.Y-h.center.Y
			value += h.amplitude * math.Exp(-(dx*dx+dy*dy)/(h.radius*h.radius))
		}
		surface[cell] = value
		low, high = min(low, value), max(high, value)
	}
	for cell, value := range surface {
		if high > low {
			surface[cell] = (value - low) / (high - low)
		} else {
			surface[cell] = 0
		}
	}
	return surface
}

// distancesToOutlets returns the number of steps between drainage cells from
// each cell to the nearest outlet. It searches breadth first from all outlets
// at once.
func (t *terrain) distancesToOutlets() map[hexgrid.GridPosition]int {
	distance := make(map[hexgrid.GridPosition]int, len(t.cells))
	queue := slices.Clone(t.outlets)
	for _, outlet := range t.outlets {
		distance[outlet] = 0
	}
	for len(queue) > 0 {
		cell := queue[0]
		queue = queue[1:]
		for _, neighbor := range t.neighbors(cell) {
			if _, seen := distance[neighbor]; !seen {
				distance[neighbor] = distance[cell] + 1
				queue = append(queue, neighbor)
			}
		}
	}
	return distance
}

// flood decides where each cell drains. It starts at the outlets and
// repeatedly takes the lowest cell that the flood has reached. Each neighbor of
// that cell that the flood has not reached yet drains into it. This method is
// the priority-flood algorithm: a cell in a hollow of the terrain drains over
// the lowest point of the hollow's rim, as if the hollow had filled with water.
func (t *terrain) flood() {
	queue := &floodQueue{}
	reached := make(map[hexgrid.GridPosition]bool, len(t.cells))
	push := func(cell hexgrid.GridPosition) {
		reached[cell] = true
		heap.Push(queue, floodItem{cell: cell, height: t.height[cell], sequence: len(reached)})
	}
	for _, outlet := range t.outlets {
		push(outlet)
	}
	for queue.Len() > 0 {
		cell := heap.Pop(queue).(floodItem).cell
		t.order = append(t.order, cell)
		for _, neighbor := range t.neighbors(cell) {
			if reached[neighbor] {
				continue
			}
			t.downstream[neighbor] = cell
			t.upstream[cell] = append(t.upstream[cell], neighbor)
			push(neighbor)
		}
	}
}

// accumulateFlow counts the cells that drain through each cell. It visits the
// cells in the reverse of the flood order, so that it visits every cell after
// all of the cells that drain into it.
func (t *terrain) accumulateFlow() {
	for _, cell := range slices.Backward(t.order) {
		t.flow[cell]++
		if next, ok := t.downstream[cell]; ok {
			t.flow[next] += t.flow[cell]
		}
	}
}

// floodItem is a cell in the flood's priority queue.
type floodItem struct {
	cell   hexgrid.GridPosition
	height float64
	// sequence is the order in which the cell entered the queue. It breaks
	// ties between equal heights, so that the flood is deterministic.
	sequence int
}

// floodQueue is a priority queue of cells that container/heap maintains. The
// lowest cell comes first.
type floodQueue []floodItem

func (q floodQueue) Len() int { return len(q) }
func (q floodQueue) Less(i, j int) bool {
	return cmp.Or(cmp.Compare(q[i].height, q[j].height), cmp.Compare(q[i].sequence, q[j].sequence)) < 0
}
func (q floodQueue) Swap(i, j int) { q[i], q[j] = q[j], q[i] }
func (q *floodQueue) Push(x any)   { *q = append(*q, x.(floodItem)) }
func (q *floodQueue) Pop() any {
	old := *q
	item := old[len(old)-1]
	*q = old[:len(old)-1]
	return item
}
