package virus

import "slices"

// turnCost is the extra cost of a turn of 0, 60, or 120 degrees for the links
// inside the subnets. The router never reverses direction.
var turnCost = [3]float64{0, 0.6, 3}

// backboneTurnCost is the turn cost of the backbone. It makes the router
// prefer one long bend to a zigzag, which the long backbone links would
// otherwise show where they run across the lattice axes.
var backboneTurnCost = [3]float64{0, 4, 12}

const (
	// interiorCost is the extra cost of each interior cell on a route through
	// anyRegion, which keeps the route in the gaps between the subnets where
	// it can.
	interiorCost = 5
	// crowdingCost is the extra cost of a cell next to another link, which
	// spreads the links apart.
	crowdingCost = 0.35
)

type routeStep struct {
	position  cell
	direction int // the index in directions, or -1 at the start
}

// route finds the cheapest path of cells from device from to device to.
// Every cell between them must lie in region, which is a subnet, outside, or
// anyRegion. It returns nil if there is no such path.
func (n *network) route(from, to, region int) []cell {
	return n.routeWith(from, to, region, turnCost)
}

// routeWith works like route, but it charges costs[t] for a turn of t times
// 60 degrees.
func (n *network) routeWith(from, to, region int, costs [3]float64) []cell {
	start, goal := n.devices[from].position, n.devices[to].position
	// The search gives up on paths that cost far more than a straight line.
	limit := 2.5*float64(start.DistanceTo(goal)) + 10
	if region == anyRegion {
		// Interior cells and expensive turns raise the cost of every such
		// route, so the search needs a larger budget.
		limit = limit*(interiorCost+1) + 2*costs[1]
	}
	best := map[routeStep]float64{{start, -1}: 0}
	previous := map[routeStep]routeStep{}
	var q queue[routeStep]
	q.push(0, routeStep{start, -1})
	for q.Len() > 0 {
		cost, s := q.pop()
		if cost > best[s] {
			continue
		}
		if s.position == goal {
			return trail(previous, s, start)
		}
		if cost > limit {
			break
		}
		for d := range directions {
			turn := 0
			if s.direction >= 0 {
				turn = min((d-s.direction+6)%6, (s.direction-d+6)%6)
			}
			if turn == 3 {
				continue
			}
			next := routeStep{s.position.Add(directions[d]), d}
			if !n.passable(next.position, from, to, region) {
				continue
			}
			c := cost + 1 + costs[turn] + n.crowding(next.position)
			if _, inside := n.interior[next.position]; inside && region == anyRegion {
				c += interiorCost
			}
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

// passable reports whether a route from device from to device to in region
// may pass through p.
func (n *network) passable(p cell, from, to, region int) bool {
	if p == n.devices[to].position {
		return true
	}
	if !n.onCanvas[p] || n.wire[p] || n.void[p] {
		return false
	}
	if _, taken := n.deviceAt[p]; taken {
		return false
	}
	for _, owner := range n.reserved[p] {
		if owner != from && owner != to {
			return false
		}
	}
	if region == anyRegion {
		return true
	}
	inside, ok := n.interior[p]
	if !ok {
		inside = outside
	}
	return inside == region
}

func (n *network) crowding(p cell) float64 {
	for _, d := range directions {
		if n.wire[p.Add(d)] {
			return crowdingCost
		}
	}
	return 0
}

// trail returns the cells of the path that ends at end. It returns nil if the
// path visits a cell twice, because a link that crosses itself cannot be
// drawn.
func trail(previous map[routeStep]routeStep, end routeStep, start cell) []cell {
	var cells []cell
	seen := map[cell]bool{}
	for s := end; ; s = previous[s] {
		if seen[s.position] {
			return nil
		}
		seen[s.position] = true
		cells = append(cells, s.position)
		if s.position == start {
			break
		}
	}
	slices.Reverse(cells)
	return cells
}
