package sigil

import (
	"cmp"
	"container/heap"
	"slices"

	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/internal/latticepath"
)

// The router's costs make a trace prefer straight runs. A 60-degree turn costs
// almost as much as another step, and a sharp 120-degree turn costs as much as
// three steps.
const (
	stepCost       = 10
	gentleTurnCost = 8
	sharpTurnCost  = 30
	// routeSlack bounds the router's search. The router ignores positions
	// that are more than routeSlack steps farther from the start than the
	// goal is.
	routeSlack = 8
	// maxTargets is the number of nearby components that connectGroups and
	// addExtraConnections try for each connection.
	maxTargets = 4
	// minRayLength and maxRayLength bound the number of steps of a ray
	// beyond its component's footprint.
	minRayLength = 2
	maxRayLength = 5
)

// canPass reports whether a trace between the components at indexes from and
// to may pass through p. A trace may pass through the footprints of its own
// components and of dropped groups, but through no other footprint and no
// position that another trace uses. If allowAxis is false, the trace must also
// avoid the symmetry axes. A trace that touches a mirror axis without running
// along it would overlap its own mirror image there.
func (b *builder) canPass(p hexgrid.GridPosition, from, to int, allowAxis bool) bool {
	if !b.inDomain[p] || b.claimed[p] || (b.onAxis[p] && !allowAxis) {
		return false
	}
	owner, owned := b.owner[p]
	if !owned || owner == from || owner == to {
		return true
	}
	return b.dropped[b.components[owner].group]
}

// straightPath returns the straight path from the component at index from to
// the component at index to, if both lie on one lattice line and the trace may
// pass through every position between them. Otherwise, it returns nil. A
// straight path may run along a symmetry axis, which connects the components
// on that axis, such as the central component, with spokes.
func (b *builder) straightPath(from, to int) []hexgrid.GridPosition {
	start, goal := b.components[from].position, b.components[to].position
	distance := start.DistanceTo(goal)
	delta := goal.Sub(start)
	step := hexgrid.GridPosition{Q: delta.Q / distance, R: delta.R / distance}
	if _, ok := latticepath.DirectionIndex(step); !ok || step.Q*distance != delta.Q || step.R*distance != delta.R {
		return nil
	}
	path := []hexgrid.GridPosition{start}
	for range distance - 1 {
		next := path[len(path)-1].Add(step)
		if !b.canPass(next, from, to, true) {
			return nil
		}
		path = append(path, next)
	}
	return append(path, goal)
}

// route finds a path from the component at index from to the component at
// index to. It returns the straight path if one exists, and otherwise the
// cheapest path that avoids the symmetry axes. It returns nil if no path
// exists within the search bound.
func (b *builder) route(from, to int) []hexgrid.GridPosition {
	if path := b.straightPath(from, to); path != nil {
		return path
	}
	start, goal := b.components[from].position, b.components[to].position
	bound := start.DistanceTo(goal) + routeSlack
	canEnter := func(next hexgrid.GridPosition) bool {
		if next.DistanceTo(start) > bound || next == start {
			return false
		}
		return next == goal || b.canPass(next, from, to, false)
	}
	return search(routeState{cell: start, direction: -1}, goal, canEnter)
}

// search finds the cheapest path from first.cell to goal that enters only the
// positions that canEnter accepts. If first.direction is not -1, the path
// counts as arriving at first.cell in that direction, so that turning away from
// it costs as much as any other turn. The path starts at first.cell, and search
// returns nil if no path exists.
func search(first routeState, goal hexgrid.GridPosition, canEnter func(hexgrid.GridPosition) bool) []hexgrid.GridPosition {
	cost := map[routeState]int{first: 0}
	previous := make(map[routeState]routeState)
	queue := &routeQueue{{state: first}}
	for queue.Len() > 0 {
		item := heap.Pop(queue).(routeItem)
		current := item.state
		if item.cost > cost[current] {
			continue
		}
		if current.cell == goal {
			path := []hexgrid.GridPosition{goal}
			for s := current; s != first; s = previous[s] {
				path = append(path, previous[s].cell)
			}
			slices.Reverse(path)
			return path
		}
		for d := range 6 {
			next := current.cell.Add(latticepath.Direction(d))
			if !canEnter(next) {
				continue
			}
			nextCost := item.cost + stepCost
			if current.direction >= 0 {
				switch (d - current.direction + 6) % 6 {
				case 0:
				case 1, 5:
					nextCost += gentleTurnCost
				case 2, 4:
					nextCost += sharpTurnCost
				default:
					continue // The path cannot reverse.
				}
			}
			nextState := routeState{cell: next, direction: d}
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

// images returns the distinct images of path under the symmetry group. It
// returns nil if two images share a position other than a component's center,
// because the traces would then overlap.
func (b *builder) images(path []hexgrid.GridPosition, endsAtComponent bool) [][]hexgrid.GridPosition {
	var result [][]hexgrid.GridPosition
	seen := make(map[hexgrid.GridPosition]bool)
	for _, t := range b.group {
		image := make([]hexgrid.GridPosition, len(path))
		for i, p := range path {
			image[i] = t.apply(p)
		}
		// A path that the transform leaves in place, such as a path along a
		// mirror axis, is the same trace, possibly in reverse.
		reversed := slices.Clone(image)
		slices.Reverse(reversed)
		if slices.ContainsFunc(result, func(other []hexgrid.GridPosition) bool {
			return slices.Equal(other, image) || slices.Equal(other, reversed)
		}) {
			continue
		}
		for i, p := range image {
			isCenter := i == 0 || (endsAtComponent && i == len(image)-1)
			if isCenter {
				continue
			}
			if seen[p] {
				return nil
			}
			seen[p] = true
		}
		result = append(result, image)
	}
	return result
}

// addConnection adds the traces of every image of path and claims their
// positions. It reports false, and adds nothing, if the images overlap.
func (b *builder) addConnection(path []hexgrid.GridPosition, ray bool) bool {
	paths := b.images(path, !ray)
	if paths == nil {
		return false
	}
	lines := b.o.MinLines + b.rng.Intn(b.o.MaxLines-b.o.MinLines+1)
	// An accent trace must end at a component, so a ray, which ends at a
	// terminal pad, always uses the base color.
	accent := b.rng.Float64() < b.o.AccentProbability && !ray
	for _, p := range paths {
		for i, q := range p {
			isCenter := i == 0 || (!ray && i == len(p)-1)
			if !isCenter {
				b.claimed[q] = true
			}
		}
		b.connections = append(b.connections, connection{path: p, lines: lines, accent: accent, open: ray, orbit: b.orbits})
	}
	b.orbits++
	return true
}

// nearestComponents returns the indexes of the components in candidates,
// sorted by their distance from p, nearest first.
func (b *builder) nearestComponents(p hexgrid.GridPosition, candidates []int) []int {
	sorted := slices.Clone(candidates)
	slices.SortStableFunc(sorted, func(x, y int) int {
		return cmp.Compare(p.DistanceTo(b.components[x].position), p.DistanceTo(b.components[y].position))
	})
	return sorted
}

// connectGroups connects every group to the groups connected before it. The
// central group, or the first group if there is no center, starts connected.
// Each round takes the unconnected groups in order of their distance from the
// connected components, nearest first, and routes a trace from a group's
// representative to one of the maxTargets nearest connected components. The
// symmetry then connects every component of the group. A round ends after the
// first group that connects, so that the groups that failed can try again with
// more targets. The groups that remain when a round connects none are dropped.
func (b *builder) connectGroups() {
	if len(b.groups) == 0 {
		return
	}
	connected := slices.Clone(b.groups[0])
	var pending []int
	for g := 1; g < len(b.groups); g++ {
		pending = append(pending, g)
	}
	distance := func(g int) int {
		p := b.components[b.groups[g][0]].position
		return p.DistanceTo(b.components[b.nearestComponents(p, connected)[0]].position)
	}
	for len(pending) > 0 {
		slices.SortStableFunc(pending, func(x, y int) int { return cmp.Compare(distance(x), distance(y)) })
		next := -1
		for _, g := range pending {
			if b.connectGroup(g, connected) {
				next = g
				break
			}
		}
		if next < 0 {
			break
		}
		connected = append(connected, b.groups[next]...)
		pending = slices.DeleteFunc(pending, func(g int) bool { return g == next })
	}
	for _, g := range pending {
		b.dropped[g] = true
	}
}

// connectGroup routes a trace from the representative of group g to one of the
// maxTargets components in targets that are nearest to it. It reports whether
// a trace connected the group.
func (b *builder) connectGroup(g int, targets []int) bool {
	rep := b.groups[g][0]
	for i, target := range b.nearestComponents(b.components[rep].position, targets) {
		if i == maxTargets {
			break
		}
		if path := b.route(rep, target); path != nil && b.addConnection(path, false) {
			return true
		}
	}
	return false
}

// addExtraConnections adds up to o.ExtraConnections groups of traces between
// random groups and nearby components, which form loops.
func (b *builder) addExtraConnections() {
	var live []int
	for g := range b.groups {
		if !b.dropped[g] {
			live = append(live, g)
		}
	}
	var all []int
	for _, g := range live {
		all = append(all, b.groups[g]...)
	}
	for range b.o.ExtraConnections {
		if len(live) < 2 {
			return
		}
		rep := b.groups[live[b.rng.Intn(len(live))]][0]
		for i, target := range b.nearestComponents(b.components[rep].position, all) {
			if target == rep {
				continue
			}
			if i > maxTargets {
				break
			}
			if path := b.route(rep, target); path != nil && b.addConnection(path, false) {
				break
			}
		}
	}
}

// addRays sends, with probability o.RayProbability, a group of rays from each
// group of components. A ray leaves the representative in a random direction
// that points away from the center, runs straight for a random length beyond
// the footprint, and ends at a terminal pad.
func (b *builder) addRays() {
	for g, members := range b.groups {
		roll := b.rng.Float64()
		if b.dropped[g] || roll >= b.o.RayProbability {
			continue
		}
		rep := members[0]
		c := b.components[rep]
		length := c.footprint + minRayLength + b.rng.Intn(maxRayLength-minRayLength+1)
		for _, d := range b.rng.Perm(6) {
			step := latticepath.Direction(d)
			// A ray from the central component may point anywhere. Any other
			// ray must move away from the center.
			outward := c.position.Add(step).DistanceTo(hexgrid.GridPosition{}) > c.position.DistanceTo(hexgrid.GridPosition{})
			if c.position != (hexgrid.GridPosition{}) && !outward {
				continue
			}
			path := []hexgrid.GridPosition{c.position}
			for len(path) <= length {
				next := path[len(path)-1].Add(step)
				if !b.canPass(next, rep, rep, true) {
					break
				}
				path = append(path, next)
			}
			if len(path) <= length || b.isNearOtherTrace(path[len(path)-1]) {
				continue
			}
			if b.addConnection(path, true) {
				break
			}
		}
	}
}

// isNearOtherTrace reports whether a neighbor of p is claimed by a trace. A
// ray's terminal pad would crowd that trace.
func (b *builder) isNearOtherTrace(p hexgrid.GridPosition) bool {
	return slices.ContainsFunc(latticepath.Directions[:], func(d hexgrid.GridPosition) bool { return b.claimed[p.Add(d)] })
}

// routeState is a position that a route reaches, together with the direction
// of the step that reached it, or -1 at the start of the route.
type routeState struct {
	cell      hexgrid.GridPosition
	direction int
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
