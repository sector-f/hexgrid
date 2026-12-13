package sigil

import (
	"container/heap"
	"slices"

	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/internal/latticepath"
)

const (
	// cutGap is the number of steps between the two terminal pads of a
	// trace that corruption cuts.
	cutGap = 3
	// portCandidates is the number of random rim positions that addBreaches
	// compares when it chooses the port of each breach.
	portCandidates = 12
	// portAttempts is the number of ports that addBreaches tries for each
	// breach before it gives up on the remaining breaches.
	portAttempts = 4
	// minPortRadius is the smallest radius, in pitches, of the component that
	// marks the port where a breach enters the sigil. The port is at least as
	// large as the smallest component, so that the widest bundle fits it.
	minPortRadius = 0.5
)

// corrupt damages the sigil, which breaks its symmetry. Each component except
// the central one is removed with probability o.Corruption. A trace that ends
// at a removed component stops before that component's footprint and ends at a
// terminal pad. A trace whose components are both removed disappears, and so
// does a ray from a removed component. Each other trace between two components
// is cut with probability o.Corruption: a gap of cutGap steps opens in the
// middle of the trace, and each piece ends at a terminal pad. The damaged
// traces use BaseColor, because an accent trace must end at a component.
func (b *builder) corrupt() {
	// The method draws no random numbers when corruption is off, so that the
	// rest of the sigil stays the same as before corruption existed.
	if b.o.Corruption == 0 {
		return
	}
	at := make(map[hexgrid.GridPosition]int)
	for i, c := range b.components {
		if b.dropped[c.group] {
			continue
		}
		at[c.position] = i
		if c.position != (hexgrid.GridPosition{}) && b.rng.Float64() < b.o.Corruption {
			b.removed[i] = true
		}
	}

	// shared maps the start side of each trunk that has branches to the
	// largest index at which a branch splits from it. Damage to a trunk or a
	// branch must lie beyond that index, so that the branches stay attached.
	shared := make(map[side]int)
	for _, c := range b.connections {
		if c.split > 0 {
			shared[startSide(c.path)] = max(shared[startSide(c.path)], c.split)
		}
	}

	var result []connection
	for _, c := range b.connections {
		// The random number is drawn for every trace, so that the cuts do not
		// depend on which components were removed.
		roll := b.rng.Float64()
		startGone := b.removed[at[c.path[0]]]
		endGone := !c.open && b.removed[at[c.path[len(c.path)-1]]]
		// keep is the number of positions at the start of the trace that it
		// shares with its trunk or its branches.
		keep := max(c.split, shared[startSide(c.path)]) + 1
		switch {
		case startGone && (c.open || endGone || c.split > 0):
			continue
		case startGone:
			path := slices.Clone(c.path)
			slices.Reverse(path)
			if truncated := b.truncate(path, at); truncated != nil {
				result = append(result, connection{path: truncated, lines: c.lines, open: true})
			}
		case endGone:
			if truncated := b.truncate(slices.Clone(c.path), at); len(truncated) > keep {
				result = append(result, connection{path: truncated, lines: c.lines, open: true, split: c.split})
			}
		case !c.open && roll < b.o.Corruption:
			result = append(result, b.cut(c, at, keep)...)
		default:
			result = append(result, c)
		}
	}
	b.connections = result
}

// outsideFootprint reports whether p lies outside the footprint of the
// component at index i.
func (b *builder) outsideFootprint(p hexgrid.GridPosition, i int) bool {
	c := b.components[i]
	return p.DistanceTo(c.position) > c.footprint
}

// truncate returns the part of path, which runs from a live component to a
// removed component, that lies before the removed component's footprint. It
// returns nil if that part does not leave the live component's footprint,
// because its terminal pad would then sit inside the live component.
func (b *builder) truncate(path []hexgrid.GridPosition, at map[hexgrid.GridPosition]int) []hexgrid.GridPosition {
	start, removed := at[path[0]], at[path[len(path)-1]]
	end := 1
	for end < len(path) && b.outsideFootprint(path[end], removed) {
		end++
	}
	truncated := path[:end]
	if len(truncated) < 2 || !b.outsideFootprint(truncated[len(truncated)-1], start) {
		return nil
	}
	return truncated
}

// cut returns the two pieces of a trace with a gap of cutGap steps at a random
// place between the footprints of its components and beyond the first keep
// positions. Each piece starts at one of the components and ends at a terminal
// pad. If the trace is too short for such a gap, cut returns the trace
// unchanged.
func (b *builder) cut(c connection, at map[hexgrid.GridPosition]int, keep int) []connection {
	start, end := at[c.path[0]], at[c.path[len(c.path)-1]]
	// The positions from low to high lie outside both footprints.
	low, high := keep, len(c.path)-2
	for low < len(c.path) && !b.outsideFootprint(c.path[low], start) {
		low++
	}
	for high > 0 && !b.outsideFootprint(c.path[high], end) {
		high--
	}
	if high-low < cutGap {
		return []connection{c}
	}
	first := low + b.rng.Intn(high-low-cutGap+1)
	second := first + cutGap
	tail := slices.Clone(c.path[second:])
	slices.Reverse(tail)
	return []connection{
		{path: slices.Clone(c.path[:first+1]), lines: c.lines, open: true, split: c.split},
		{path: tail, lines: c.lines, open: true},
	}
}

// addBreaches adds up to o.Breaches breach routes, which have no symmetry.
// Each breach starts at a port on the rim of the sigil's circle. A router finds
// a path from the port to a component that undamaged traces connect to the
// central component, and the breach then follows those traces to the center.
// No two breaches use the same trace, and the breach paths outside the traces
// never share a position, so every breach takes its own path through the
// sigil. The breaches use BreachColor. The method adds no breaches if the
// sigil has no central component.
func (b *builder) addBreaches() {
	center := -1
	for i, c := range b.components {
		if c.position == (hexgrid.GridPosition{}) && !b.removed[i] && !b.dropped[c.group] {
			center = i
		}
	}
	if b.o.Breaches == 0 || center < 0 {
		return
	}

	at := make(map[hexgrid.GridPosition]int)
	for i, c := range b.components {
		if !b.dropped[c.group] && !b.removed[i] {
			at[c.position] = i
		}
	}
	var rim []hexgrid.GridPosition
	for _, cell := range b.cells {
		if slices.ContainsFunc(latticepath.Directions[:], func(d hexgrid.GridPosition) bool { return !b.inDomain[cell.Add(d)] }) {
			rim = append(rim, cell)
		}
	}

	used := make(map[int]bool)
	var ports []hexgrid.GridPosition
	for range b.o.Breaches {
		parent := b.breachTree(center, at, used)
		var entry []hexgrid.GridPosition
		for range portAttempts {
			port, ok := b.choosePort(rim, ports, at)
			if !ok {
				break
			}
			if entry = b.routeBreach(port, parent, at); entry != nil {
				ports = append(ports, port)
				break
			}
		}
		if entry == nil {
			return
		}

		// The breach follows the traces from the entry component back to the
		// center, and those traces turn into breach traces.
		breach := []int{len(b.connections)}
		for i := at[entry[0]]; i != center; i = b.connectionEnd(b.connections[parent[i]], i, at) {
			used[parent[i]] = true
			b.connections[parent[i]].breach = true
			breach = append(breach, parent[i])
		}
		b.breaches = append(b.breaches, breach)
		for _, p := range entry[1:] {
			b.claimed[p] = true
		}
		port := entry[len(entry)-1]
		at[port] = len(b.components)
		b.components = append(b.components, component{position: port, radius: max(minPortRadius, b.o.MinComponentRadius), group: -1})
		b.connections = append(b.connections, connection{path: entry, lines: b.o.MaxLines, breach: true})
		// A later breach must not follow this breach's path to its port.
		used[len(b.connections)-1] = true
	}
}

// connectionEnd returns the index of the component at the other end of c from
// the component at index i.
func (b *builder) connectionEnd(c connection, i int, at map[hexgrid.GridPosition]int) int {
	if at[c.path[0]] == i {
		return at[c.path[len(c.path)-1]]
	}
	return at[c.path[0]]
}

// breachTree searches breadth first from the central component along the
// traces that join two live components and that no breach uses yet. It
// returns, for each component that the search reaches except the center, the
// index in b.connections of the trace that leads one step closer to the
// center.
func (b *builder) breachTree(center int, at map[hexgrid.GridPosition]int, used map[int]bool) map[int]int {
	edges := make(map[int][]int)
	for i, c := range b.connections {
		if c.open || used[i] {
			continue
		}
		from, to := at[c.path[0]], at[c.path[len(c.path)-1]]
		edges[from] = append(edges[from], i)
		edges[to] = append(edges[to], i)
	}
	parent := map[int]int{center: -1}
	queue := []int{center}
	for len(queue) > 0 {
		i := queue[0]
		queue = queue[1:]
		for _, e := range edges[i] {
			next := b.connectionEnd(b.connections[e], i, at)
			if _, seen := parent[next]; !seen {
				parent[next] = e
				queue = append(queue, next)
			}
		}
	}
	delete(parent, center)
	return parent
}

// choosePort picks a free position on the rim that is far from the ports
// chosen so far, with Mitchell's best-candidate algorithm. It reports false if
// none of the candidates is free.
func (b *builder) choosePort(rim, ports []hexgrid.GridPosition, at map[hexgrid.GridPosition]int) (hexgrid.GridPosition, bool) {
	var best hexgrid.GridPosition
	bestDistance := -1
	for range portCandidates {
		candidate := rim[b.rng.Intn(len(rim))]
		if b.claimed[candidate] || b.ownedByLive(candidate, at) {
			continue
		}
		distance := 1 << 30
		for _, port := range ports {
			distance = min(distance, candidate.DistanceTo(port))
		}
		if distance > bestDistance {
			best, bestDistance = candidate, distance
		}
	}
	return best, bestDistance >= 0
}

// ownedByLive reports whether p lies in the footprint of a component that the
// drawing shows. The map at holds exactly those components.
func (b *builder) ownedByLive(p hexgrid.GridPosition, at map[hexgrid.GridPosition]int) bool {
	owner, owned := b.owner[p]
	if !owned {
		return false
	}
	_, live := at[b.components[owner].position]
	return live
}

// routeBreach finds the cheapest path from a port to the center of a component
// that parent reaches, and it returns the path from that component to the
// port. A breach may cross a symmetry axis, because it has no images. Once the
// path enters the footprint of a live component, it must continue to that
// component's center, so that it never passes under a component. The method
// returns nil if no path exists.
func (b *builder) routeBreach(port hexgrid.GridPosition, parent map[int]int, at map[hexgrid.GridPosition]int) []hexgrid.GridPosition {
	// target returns the index of the live component whose footprint holds
	// p, and whether that component is one that the breach may enter.
	target := func(p hexgrid.GridPosition) (int, bool) {
		if !b.ownedByLive(p, at) {
			return -1, true
		}
		owner := b.owner[p]
		_, reachable := parent[owner]
		return owner, reachable
	}
	canStep := func(current, next hexgrid.GridPosition) bool {
		if !b.inDomain[next] || b.claimed[next] {
			return false
		}
		owner, ok := target(next)
		if !ok {
			return false
		}
		currentOwner, _ := target(current)
		return currentOwner < 0 || current == port || currentOwner == owner
	}
	isGoal := func(p hexgrid.GridPosition) bool {
		i, live := at[p]
		_, reachable := parent[i]
		return live && reachable
	}

	first := routeState{cell: port, direction: -1}
	cost := map[routeState]int{first: 0}
	previous := make(map[routeState]routeState)
	queue := &routeQueue{{state: first}}
	for queue.Len() > 0 {
		item := heap.Pop(queue).(routeItem)
		current := item.state
		if item.cost > cost[current] {
			continue
		}
		if current.cell != port && isGoal(current.cell) {
			path := []hexgrid.GridPosition{current.cell}
			for s := current; s != first; s = previous[s] {
				path = append(path, previous[s].cell)
			}
			return path
		}
		for d := range 6 {
			next := current.cell.Add(latticepath.Direction(d))
			if !canStep(current.cell, next) {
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
