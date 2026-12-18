package motherboard

import (
	"math"
	"slices"

	"github.com/sector-f/hexgrid/geometry"
	"github.com/sector-f/hexgrid/internal/latticepath"
)

var directions = latticepath.Directions

// turnCost is the extra cost of a turn of 0, 60, or 120 degrees. The router
// never reverses direction.
var turnCost = [3]float64{0, 1.5, 6}

// crowdingCost is the extra cost of a cell next to another trace, which
// spreads the traces apart a little.
const crowdingCost = 0.2

type routeStep struct {
	p         position
	direction int // the index in directions, or -1 at the start
}

// route finds the cheapest path of cells from the component or contact at
// from to a position for which goal returns true. Every cell between the two
// ends must be a free cell of a region for which inRegion returns true, and
// no step may touch a component or contact other than the two ends. route
// gives up on paths that cost more than limit, and it returns nil if it
// finds no path.
func (b *board) route(from position, goal func(position) bool, inRegion func(cluster int) bool, limit float64) []position {
	best := map[routeStep]float64{{from, -1}: 0}
	previous := map[routeStep]routeStep{}
	var q queue[routeStep]
	q.push(0, routeStep{from, -1})
	for q.Len() > 0 {
		cost, s := q.pop()
		if cost > best[s] {
			continue
		}
		if s.p != from && goal(s.p) {
			return trail(previous, s, from)
		}
		if cost > limit {
			return nil
		}
		for d := range directions {
			turn := 0
			if s.direction >= 0 {
				turn = min((d-s.direction+6)%6, (s.direction-d+6)%6)
			}
			if turn == 3 {
				continue
			}
			next := routeStep{s.p.Add(directions[d]), d}
			arrives := goal(next.p)
			if !arrives && !b.free(next.p, inRegion) {
				continue
			}
			if !b.clearStep(edge{s.p, d}, from, next.p, arrives) {
				continue
			}
			c := cost + 1 + turnCost[turn] + b.crowding(next.p)
			if old, seen := best[next]; seen && old <= c {
				continue
			}
			best[next] = c
			previous[next] = s
			q.push(c, next)
		}
	}
	return nil
}

// free reports whether a trace may pass through p.
func (b *board) free(p position, inRegion func(cluster int) bool) bool {
	if !b.isCell[p] || b.wire[p] || !inRegion(b.owner[p]) {
		return false
	}
	_, taken := b.radius[p]
	return !taken
}

// clearStep reports whether a trace that starts at from may take the step e,
// which leads to next. The step may touch only from, and next if the trace
// ends there.
func (b *board) clearStep(e edge, from, next position, arrives bool) bool {
	for _, q := range b.stepConflicts(e) {
		if q != from && !(arrives && q == next) {
			return false
		}
	}
	return true
}

// stepConflicts returns the components and contacts that the widest possible
// bundle would touch if it took the step e.
func (b *board) stepConflicts(e edge) []position {
	if conflicts, ok := b.conflicts[e]; ok {
		return conflicts
	}
	o := b.o
	// The widest bundle fits inside the largest component or contact.
	widest := b.fittingLines(max(o.componentMaxRadius(), o.powerSourceRadius())*sqrt3/2, o.TraceStrokeWidth/2)
	reach := float64(widest-1)*o.TraceSpacing/2 + o.TraceStrokeWidth/2 + o.ComponentStrokeWidth/2
	a, c := b.point(e.from), b.point(e.from.Add(directions[e.direction]))
	var conflicts []position
	for q, r := range b.radius {
		if segmentDistance(b.point(q), a, c) < r+reach {
			conflicts = append(conflicts, q)
		}
	}
	b.conflicts[e] = conflicts
	return conflicts
}

// segmentDistance returns the distance from p to the segment from a to c.
func segmentDistance(p, a, c geometry.Point) float64 {
	dx, dy := c.X-a.X, c.Y-a.Y
	t := ((p.X-a.X)*dx + (p.Y-a.Y)*dy) / (dx*dx + dy*dy)
	t = max(0, min(1, t))
	return math.Hypot(p.X-(a.X+t*dx), p.Y-(a.Y+t*dy))
}

func (b *board) crowding(p position) float64 {
	for _, d := range directions {
		if b.wire[p.Add(d)] {
			return crowdingCost
		}
	}
	return 0
}

// claim marks the cells between the ends of path as used.
func (b *board) claim(path []position) {
	for _, p := range path[1 : len(path)-1] {
		b.wire[p] = true
	}
}

// trail returns the cells of the path that ends at end. It returns nil if the
// path visits a cell twice, because a trace that crosses itself cannot be
// drawn.
func trail(previous map[routeStep]routeStep, end routeStep, start position) []position {
	var cells []position
	seen := map[position]bool{}
	for s := end; ; s = previous[s] {
		if seen[s.p] {
			return nil
		}
		seen[s.p] = true
		cells = append(cells, s.p)
		if s.p == start {
			break
		}
	}
	slices.Reverse(cells)
	return cells
}

// routeLimit returns the largest cost that a route between two positions may
// have, so that routes do not wander far around obstacles.
func routeLimit(a, c position, factor float64) float64 {
	return factor*float64(a.DistanceTo(c)) + 6
}

// only returns a region test that accepts the given clusters.
func only(clusters ...int) func(int) bool {
	return func(c int) bool { return slices.Contains(clusters, c) }
}
