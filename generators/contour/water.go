package contour

import (
	"cmp"
	"math"
	"slices"

	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/internal/gridgeom"
	"github.com/sector-f/hexgrid/internal/latticepath"
	"github.com/sector-f/hexgrid/internal/ringtrace"
	"github.com/sector-f/hexgrid/internal/terrain"
)

// landscape holds the terrain sampled at the lattice positions of the canvas,
// and the water on it.
type landscape struct {
	o       Options
	terrain *terrain.Heightmap
	// cells lists the lattice positions on the canvas, ordered by R and then
	// by Q, so that every loop over them is deterministic.
	cells    []hexgrid.GridPosition
	onCanvas map[hexgrid.GridPosition]bool
	// center maps each cell to the point at its center, in inches.
	center map[hexgrid.GridPosition][2]float64
	height map[hexgrid.GridPosition]float64
	// seaLevel is the height of the surface of the sea.
	seaLevel float64
	// surface maps each cell under water, in the sea or in a lake, to the
	// height of the water's surface.
	surface map[hexgrid.GridPosition]float64
	// flow maps each cell to the number of cells whose water drains through
	// it, including the cell itself.
	flow map[hexgrid.GridPosition]int
	// downstream maps each cell to the neighbor that its water drains into. A
	// cell that drains off the canvas, and the lowest cell of the sea, have no
	// entry.
	downstream map[hexgrid.GridPosition]hexgrid.GridPosition
}

// newLandscape samples the terrain at the center of each cell of the canvas,
// floods the lowest cells with the sea, and finds the lakes and the paths of
// the water.
func newLandscape(o Options, ground *terrain.Heightmap) *landscape {
	l := &landscape{
		o:          o,
		terrain:    ground,
		onCanvas:   make(map[hexgrid.GridPosition]bool),
		center:     make(map[hexgrid.GridPosition][2]float64),
		height:     make(map[hexgrid.GridPosition]float64),
		surface:    make(map[hexgrid.GridPosition]float64),
		flow:       make(map[hexgrid.GridPosition]int),
		downstream: make(map[hexgrid.GridPosition]hexgrid.GridPosition),
	}
	for _, c := range gridgeom.Cells(o.Width, o.Height, o.Pitch, o.Orientation, o.Pitch, o.Outline()) {
		p := hexgrid.GridPosition{Q: c.Q, R: c.R}
		l.cells = append(l.cells, p)
		l.onCanvas[p] = true
		l.center[p] = [2]float64{c.Center.X, c.Center.Y}
		l.height[p] = ground.HeightAt(c.Center.X, c.Center.Y)
	}
	slices.SortFunc(l.cells, func(a, b hexgrid.GridPosition) int {
		return cmp.Or(cmp.Compare(a.R, b.R), cmp.Compare(a.Q, b.Q))
	})
	if len(l.cells) == 0 {
		return l
	}
	l.fillSea()
	l.flood()
	return l
}

// cellArea returns the area of the canvas that one cell covers.
func (l *landscape) cellArea() float64 {
	return l.o.Pitch * l.o.Pitch * sqrt3 / 2
}

// isLake reports whether a body of water of the given number of cells is
// large enough to keep.
func (l *landscape) isLake(cells int) bool {
	return float64(cells)*l.cellArea() >= l.o.MinLakeArea
}

// fillSea sets the sea level so that WaterFraction of the cells lie at or
// below it, and it puts those cells under the sea. A hollow below sea level
// that is too small to hold a lake becomes land just above sea level, so that
// no river ends at a puddle. The largest body of sea water always stays, so
// that the map always shows water.
func (l *landscape) fillSea() {
	heights := make([]float64, 0, len(l.cells))
	for _, p := range l.cells {
		heights = append(heights, l.height[p])
	}
	slices.Sort(heights)
	l.seaLevel = heights[int(l.o.WaterFraction*float64(len(heights)-1))]

	below := make(map[hexgrid.GridPosition]bool)
	for _, p := range l.cells {
		if l.height[p] <= l.seaLevel {
			below[p] = true
		}
	}
	bodies := ringtrace.Components(l.cells, below)
	largest := 0
	for i, body := range bodies {
		if len(body) > len(bodies[largest]) {
			largest = i
		}
	}
	for i, body := range bodies {
		for _, p := range body {
			if i == largest || l.isLake(len(body)) {
				l.surface[p] = l.seaLevel
			} else {
				l.height[p] = math.Nextafter(l.seaLevel, math.Inf(1))
			}
		}
	}
}

// flood finds the basins on land that have no outlet, and the path that water
// takes from every cell to the sea or off the canvas. It uses the
// priority-flood algorithm of Barnes, Lehman, and Mulla (2014). The flood
// starts at the sea and at the cells along the edge of the canvas, and it
// always spreads next from the lowest cell that it has reached. A cell that
// the flood reaches from a higher cell lies in a basin, and the water in the
// basin rises to the height of the cell that the flood came from, which is
// where the basin spills over.
//
// flood keeps each basin that is large enough as a lake. It fills each smaller
// basin up to its rim instead, so that the map shows no puddles and no contour
// lines around them.
func (l *landscape) flood() {
	level := make(map[hexgrid.GridPosition]float64)
	downstream := l.downstream
	var queue terrain.FloodQueue[hexgrid.GridPosition]
	for _, p := range l.cells {
		if l.wet(p) || l.onEdge(p) {
			level[p] = l.height[p]
			queue.Push(p, l.height[p])
		}
	}
	var order []hexgrid.GridPosition
	for queue.Len() > 0 {
		p, height := queue.Pop()
		order = append(order, p)
		for _, d := range latticepath.Directions {
			next := p.Add(d)
			if _, seen := level[next]; seen || !l.onCanvas[next] {
				continue
			}
			level[next] = max(l.height[next], height)
			downstream[next] = p
			queue.Push(next, level[next])
		}
	}

	// Each connected group of flooded cells above the sea is one basin.
	flooded := make(map[hexgrid.GridPosition]bool)
	for _, p := range l.cells {
		if !l.wet(p) && level[p] > l.height[p] {
			flooded[p] = true
		}
	}
	for _, basin := range ringtrace.Components(l.cells, flooded) {
		lake := l.isLake(len(basin))
		for _, p := range basin {
			if lake {
				l.surface[p] = level[p]
			} else {
				l.height[p] = level[p]
			}
		}
	}

	// Water runs to the neighbor with the lowest water level, if that
	// neighbor is lower. On a flat, such as a filled basin or a lake, it
	// follows the flood back to the outlet instead. The flood visits the cells
	// in order of their water level, so either way every cell drains into a
	// cell that the flood visited before it, and the reverse of the flood's
	// order visits every cell before the cell that it drains into.
	for _, p := range order {
		l.flow[p] = 1
		lowest := level[p]
		for _, d := range latticepath.Directions {
			next := p.Add(d)
			if l.onCanvas[next] && level[next] < lowest {
				lowest = level[next]
				downstream[p] = next
			}
		}
	}
	for _, p := range slices.Backward(order) {
		if next, ok := downstream[p]; ok {
			l.flow[next] += l.flow[p]
		}
	}
}

// onEdge reports whether p has a neighbor off the canvas.
func (l *landscape) onEdge(p hexgrid.GridPosition) bool {
	for _, d := range latticepath.Directions {
		if !l.onCanvas[p.Add(d)] {
			return true
		}
	}
	return false
}

// wet reports whether p lies under water.
func (l *landscape) wet(p hexgrid.GridPosition) bool {
	_, ok := l.surface[p]
	return ok
}

// river reports whether a river runs through p, which it does if p lies on
// land and enough land drains through it.
func (l *landscape) river(p hexgrid.GridPosition) bool {
	return l.o.RiverArea > 0 && !l.wet(p) && float64(l.flow[p])*l.cellArea() >= l.o.RiverArea
}

// surfaceHeight returns the height of the ground at p, or of the water over
// it.
func (l *landscape) surfaceHeight(p hexgrid.GridPosition) float64 {
	if s, wet := l.surface[p]; wet {
		return s
	}
	return l.height[p]
}

// depth returns the depth of the water at p, or 0 on land.
func (l *landscape) depth(p hexgrid.GridPosition) float64 {
	if s, wet := l.surface[p]; wet {
		return s - l.height[p]
	}
	return 0
}
