package district

import (
	"container/heap"
	"math/rand"
	"slices"

	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/internal/latticepath"
)

// The radius scales below are fractions of the pitch, because the generator
// renders with hexgrid.Options.ComponentRadius set to the pitch.
const (
	// junctionRadiusScale is the radius scale of the components on the borders.
	junctionRadiusScale = 0.36
	// nodeRadiusScale is the radius scale of the components where streets meet.
	nodeRadiusScale = 0.28
	// minBuildingScale and maxBuildingScale bound the radius scale of an
	// ordinary building.
	minBuildingScale = 0.22
	maxBuildingScale = 0.42
	// largeScale is the largest radius scale that a component can have without
	// a footprint. A component with a larger scale reserves its six neighbors,
	// so that nothing else overlaps it.
	largeScale = 0.5
)

// builder accumulates the buildings and streets of all districts.
type builder struct {
	o      Options
	rng    *rand.Rand
	lights *lights
	// occupied holds every position that has a component or that a trace
	// passes through. The lattice lines cross only at positions, so traces
	// that never share a position never cross.
	occupied map[hexgrid.GridPosition]bool
	// footprint maps each neighbor of a large component to the position of
	// that component.
	footprint  map[hexgrid.GridPosition]hexgrid.GridPosition
	components []hexgrid.GridComponent
	traces     []hexgrid.GridTrace
}

func newBuilder(o Options, rng *rand.Rand, lights *lights) *builder {
	return &builder{
		o:         o,
		rng:       rng,
		lights:    lights,
		occupied:  make(map[hexgrid.GridPosition]bool),
		footprint: make(map[hexgrid.GridPosition]hexgrid.GridPosition),
	}
}

// area is the part of one district that its buildings and streets may use.
type area struct {
	seed hexgrid.GridPosition
	// cells lists the interior positions of the district in a fixed order.
	cells []hexgrid.GridPosition
	// contains reports whether a position is in cells.
	contains map[hexgrid.GridPosition]bool
}

func newArea(seed hexgrid.GridPosition, cells []hexgrid.GridPosition) area {
	a := area{seed: seed, cells: cells, contains: make(map[hexgrid.GridPosition]bool, len(cells))}
	for _, cell := range cells {
		a.contains[cell] = true
	}
	return a
}

// isFree reports whether p is in the area and nothing uses or reserves it.
func (b *builder) isFree(a area, p hexgrid.GridPosition) bool {
	_, reserved := b.footprint[p]
	return a.contains[p] && !b.occupied[p] && !reserved
}

// canPlace reports whether a component with the given radius scale fits at p.
// A large component also needs its six neighbors to be free.
func (b *builder) canPlace(a area, p hexgrid.GridPosition, scale float64) bool {
	if !b.isFree(a, p) {
		return false
	}
	if scale > largeScale {
		for _, d := range latticepath.Directions {
			if !b.isFree(a, p.Add(d)) {
				return false
			}
		}
	}
	return true
}

// addComponent places a component with the given brightness at p. The caller must check
// canPlace first.
func (b *builder) addComponent(p hexgrid.GridPosition, style hexgrid.ComponentStyle, scale, light float64) {
	b.occupied[p] = true
	if scale > largeScale {
		for _, d := range latticepath.Directions {
			b.footprint[p.Add(d)] = p
		}
	}
	b.components = append(b.components, hexgrid.GridComponent{Position: p, Style: style, RadiusScale: scale, Dimming: 1 - light})
}

// addTrace adds a trace that follows path, which is a sequence of neighboring
// positions. If the first position holds no component, the trace starts at a
// terminal pad. If hideTerminal is true, the last position must hold a
// component. Otherwise, the trace ends at a terminal pad.
func (b *builder) addTrace(path []hexgrid.GridPosition, lines int, hideTerminal bool) {
	for _, p := range path {
		b.occupied[p] = true
	}
	b.traces = append(b.traces, hexgrid.GridTrace{
		Start:        path[0],
		Path:         latticepath.CompressPath(path),
		Lines:        lines,
		HideTerminal: hideTerminal,
		Dimming:      1 - b.lights.street(lines),
	})
}

// addBuildings places ordinary buildings on the free positions of the area.
// Each free position gets a building with the given probability.
func (b *builder) addBuildings(a area, probability float64) {
	for _, p := range a.cells {
		if b.rng.Float64() >= probability {
			continue
		}
		scale := minBuildingScale + b.rng.Float64()*(maxBuildingScale-minBuildingScale)
		if !b.canPlace(a, p, scale) {
			continue
		}
		style := hexgrid.ComponentStyleSingle
		if b.rng.Intn(10) < 3 {
			style = hexgrid.ComponentStyleDouble
		}
		b.addComponent(p, style, scale, b.lights.building())
	}
}

// freeRun returns the positions from start+d up to maxSteps steps along
// latticepath.Direction(d), stopping before the first position that is not
// free. It also reports whether a used position, rather than the edge of the
// area, stopped the run.
func (b *builder) freeRun(a area, start hexgrid.GridPosition, d, maxSteps int) (run []hexgrid.GridPosition, blocked bool) {
	p := start
	for range maxSteps {
		p = p.Add(latticepath.Direction(d))
		if !b.isFree(a, p) {
			return run, a.contains[p]
		}
		run = append(run, p)
	}
	return run, false
}

// randomBetween returns a random integer from low to high, inclusive.
func (b *builder) randomBetween(low, high int) int {
	return low + b.rng.Intn(high-low+1)
}

// randomScale returns a random float64 from low up to high.
func (b *builder) randomScale(low, high float64) float64 {
	return low + b.rng.Float64()*(high-low)
}

// Route costs. A turn costs extra, so that the router prefers long straight
// runs, and a sharp 120-degree turn costs more than a 60-degree turn.
const (
	stepCost       = 10
	gentleTurnCost = 8
	sharpTurnCost  = 30
)

// route finds a path from one component to another through free positions of
// the area, and it returns nil if there is none. The path may pass through one
// footprint position of each endpoint, but it cannot pass through any other
// reserved position.
func (b *builder) route(a area, from, to hexgrid.GridPosition) []hexgrid.GridPosition {
	// canStep reports whether a path may move from p to next. If to is large,
	// every neighbor of to is in its footprint, so a path can enter to only
	// from its footprint.
	canStep := func(p, next hexgrid.GridPosition) bool {
		if next == to {
			return true
		}
		if owner, reserved := b.footprint[p]; reserved && owner == to {
			return false
		}
		owner, reserved := b.footprint[next]
		if !reserved {
			return b.isFree(a, next)
		}
		if b.occupied[next] {
			return false
		}
		return owner == to || (owner == from && p == from)
	}

	start := routeState{p: from, d: -1}
	cost := map[routeState]int{start: 0}
	previous := make(map[routeState]routeState)
	queue := &routeQueue{{state: start}}
	for queue.Len() > 0 {
		item := heap.Pop(queue).(routeItem)
		current := item.state
		if item.cost > cost[current] {
			continue
		}
		if current.p == to {
			var path []hexgrid.GridPosition
			for s := current; s != start; s = previous[s] {
				path = append(path, s.p)
			}
			path = append(path, from)
			slices.Reverse(path)
			return path
		}
		for d := range 6 {
			next := current.p.Add(latticepath.Direction(d))
			if !canStep(current.p, next) {
				continue
			}
			nextCost := item.cost + stepCost
			if current.d >= 0 {
				switch (d - current.d + 6) % 6 {
				case 0:
				case 1, 5:
					nextCost += gentleTurnCost
				case 2, 4:
					nextCost += sharpTurnCost
				default:
					continue // The path cannot reverse.
				}
			}
			nextState := routeState{p: next, d: d}
			if known, seen := cost[nextState]; seen && known <= nextCost {
				continue
			}
			cost[nextState] = nextCost
			previous[nextState] = current
			heap.Push(queue, routeItem{state: nextState, cost: nextCost})
		}
	}
	return nil
}

// routeState is a position that a route reaches, together with the direction
// of the step that reached it, or -1 at the start of the route.
type routeState struct {
	p hexgrid.GridPosition
	d int
}

type routeItem struct {
	state routeState
	cost  int
}

// routeQueue is a priority queue of route states ordered by cost. It
// implements heap.Interface.
type routeQueue []routeItem

func (q routeQueue) Len() int           { return len(q) }
func (q routeQueue) Less(i, j int) bool { return q[i].cost < q[j].cost }
func (q routeQueue) Swap(i, j int)      { q[i], q[j] = q[j], q[i] }
func (q *routeQueue) Push(x any)        { *q = append(*q, x.(routeItem)) }
func (q *routeQueue) Pop() any {
	old := *q
	item := old[len(old)-1]
	*q = old[:len(old)-1]
	return item
}
