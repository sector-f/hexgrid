package vault

import (
	"cmp"
	"container/heap"
	"math/rand"
	"slices"

	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/internal/latticepath"
)

// The router's costs make a path prefer straight runs. A 60-degree turn costs
// almost as much as another step, and a sharp 120-degree turn costs as much as
// three steps.
const (
	stepCost       = 10
	gentleTurnCost = 8
	sharpTurnCost  = 30
	// maxTrunkAttempts is the number of gate pairs that planTrunk tries for
	// each pair of vaults before it gives up on that pair.
	maxTrunkAttempts = 4
)

// outside holds the paths that run outside the vaults and the intrusion route.
type outside struct {
	// target is the index of the vault that the intrusion route enters, or -1
	// if the map has no intrusion route.
	target int
	// intrusion lists every lattice position of the intrusion route, from the
	// core of the target vault, through the open space of the maze and an
	// opening in the outer wall, to the access port on the canvas edge.
	intrusion []hexgrid.GridPosition
	// trunks run between sockets in the outer walls of two different vaults.
	// Each trunk is a list of neighboring corridor cells.
	trunks [][]hexgrid.GridPosition
	// sockets lists the cells of the outer walls where a trunk line ends.
	sockets map[hexgrid.GridPosition]bool
}

// planOutside plans the intrusion route and the trunk lines. The paths outside
// the vaults never share a corridor cell.
func planOutside(l *lattice, vaults []vault, m maze, rng *rand.Rand) outside {
	result := outside{target: -1, sockets: make(map[hexgrid.GridPosition]bool)}
	// isOutside reports whether a cell lies on the canvas and outside every
	// vault's outer wall.
	isOutside := func(cell hexgrid.GridPosition) bool {
		if !l.inDomain[cell] {
			return false
		}
		for _, v := range vaults {
			if l.distance(v.center, cell) <= v.radius() {
				return false
			}
		}
		return true
	}
	// The corner of the triangle outside each opening in an outer wall is
	// reserved, so that no trunk line blocks the opening.
	reserved := make(map[hexgrid.GridPosition]bool)
	for _, v := range vaults {
		for _, g := range v.gates[len(v.gates)-1] {
			reserved[g.outer] = true
		}
	}
	used := make(map[hexgrid.GridPosition]bool)
	claim := func(path []hexgrid.GridPosition) {
		for _, cell := range path {
			used[cell] = true
		}
	}

	if l.o.IntrusionRoute {
		blocked := wallPositions(l, vaults, m)
		result.target = rng.Intn(len(vaults))
		target := vaults[result.target]
		gates := target.gates[len(target.gates)-1]
		for _, i := range rng.Perm(len(gates)) {
			g := gates[i]
			inside := l.insideRoute(target, g, blocked)
			if inside == nil {
				continue
			}
			last := inside[len(inside)-1].Sub(inside[len(inside)-2])
			direction, _ := latticepath.DirectionIndex(last)
			entry := l.route(g.outer, direction, l.o.CorridorStep,
				func(_, next hexgrid.GridPosition) bool { return isOutside(next) && !used[next] && !reserved[next] },
				l.isEdge)
			if entry == nil {
				continue
			}
			result.intrusion = append(inside, expandCells(entry, l.o.CorridorStep)[1:]...)
			claim(entry)
			break
		}
	}

	if l.o.Trunks {
		// group maps each vault to the vault that represents the group of
		// vaults that trunk lines already connect it to.
		group := make([]int, len(vaults))
		for i := range group {
			group[i] = i
		}
		var find func(int) int
		find = func(i int) int {
			if group[i] != i {
				group[i] = find(group[i])
			}
			return group[i]
		}
		isFree := func(cell hexgrid.GridPosition) bool {
			return isOutside(cell) && !used[cell] && !reserved[cell]
		}
		for _, pair := range vaultPairs(l, vaults) {
			if find(pair[0]) == find(pair[1]) {
				continue
			}
			if path := planTrunk(l, vaults[pair[0]], vaults[pair[1]], result.sockets, isFree); path != nil {
				result.trunks = append(result.trunks, path)
				result.sockets[path[0]], result.sockets[path[len(path)-1]] = true, true
				claim(path)
				group[find(pair[0])] = find(pair[1])
			}
		}
	}
	return result
}

// insideRoute finds the path of lattice positions from the core of v, through
// the open space of the maze, to the corner outside the opening g in the
// outer wall. The path does not touch a wall. It returns nil if no path
// exists.
func (l *lattice) insideRoute(v vault, g gate, blocked map[hexgrid.GridPosition]bool) []hexgrid.GridPosition {
	step := l.o.CorridorStep
	// The path may leave the vault only into the triangle outside the
	// opening.
	opening := make(map[hexgrid.GridPosition]bool)
	u := g.b.Sub(g.a)
	w := g.outer.Sub(g.a)
	for i := 0; i <= step; i++ {
		for j := 0; i+j <= step; j++ {
			p := g.a.Add(hexgrid.GridPosition{Q: (u.Q*i + w.Q*j) / step, R: (u.R*i + w.R*j) / step})
			opening[p] = true
		}
	}
	canStep := func(_, next hexgrid.GridPosition) bool {
		if blocked[next] {
			return false
		}
		return next.DistanceTo(v.center) <= v.radius()*step || opening[next]
	}
	return l.route(v.center, -1, 1, canStep, func(cell hexgrid.GridPosition) bool { return cell == g.outer })
}

// wallPositions returns every lattice position that a wall covers, including
// the walls of the maze.
func wallPositions(l *lattice, vaults []vault, m maze) map[hexgrid.GridPosition]bool {
	step := l.o.CorridorStep
	result := make(map[hexgrid.GridPosition]bool)
	add := func(a, b hexgrid.GridPosition) {
		for _, p := range expandCells([]hexgrid.GridPosition{a, b}, step) {
			result[p] = true
		}
	}
	for _, v := range vaults {
		for _, radius := range v.walls {
			cells := l.ringCells(v.center, radius)
			for i, a := range cells {
				b := cells[(i+1)%len(cells)]
				if !m.open[makeEdge(a, b)] {
					add(a, b)
				}
			}
		}
	}
	for _, e := range m.walls() {
		add(e[0], e[1])
	}
	return result
}

// vaultPairs returns every pair of vault indexes, closest pair first.
// planOutside connects the pairs in this order unless trunk lines already
// connect the two vaults, which is Kruskal's algorithm for a minimum spanning
// tree. If no trunk line fits between the closest vaults, a longer trunk line
// can still connect them through other vaults.
func vaultPairs(l *lattice, vaults []vault) [][2]int {
	var pairs [][2]int
	for i := range vaults {
		for j := i + 1; j < len(vaults); j++ {
			pairs = append(pairs, [2]int{i, j})
		}
	}
	slices.SortStableFunc(pairs, func(p, q [2]int) int {
		return cmp.Compare(l.distance(vaults[p[0]].center, vaults[p[1]].center), l.distance(vaults[q[0]].center, vaults[q[1]].center))
	})
	return pairs
}

// planTrunk finds a trunk line between two sockets in the outer walls of a
// and b. A socket is a cell of an outer wall that is not a corner and not the
// end of an opening. planTrunk tries up to maxTrunkAttempts pairs of sockets,
// closest pair first, and returns nil if none of them has a free path.
func planTrunk(l *lattice, a, b vault, used map[hexgrid.GridPosition]bool, isFree func(hexgrid.GridPosition) bool) []hexgrid.GridPosition {
	for i, ends := range socketPairs(l, a, b, used) {
		if i == maxTrunkAttempts {
			break
		}
		from, to := ends[0], ends[1]
		canStep := func(_, next hexgrid.GridPosition) bool { return next == to || isFree(next) }
		if path := l.route(from, -1, l.o.CorridorStep, canStep, func(cell hexgrid.GridPosition) bool { return cell == to }); path != nil {
			return path
		}
	}
	return nil
}

// socketPairs returns the pairs of unused sockets in the outer walls of a and
// b, closest pair first.
func socketPairs(l *lattice, a, b vault, used map[hexgrid.GridPosition]bool) [][2]hexgrid.GridPosition {
	var pairs [][2]hexgrid.GridPosition
	for _, from := range sockets(l, a, used) {
		for _, to := range sockets(l, b, used) {
			pairs = append(pairs, [2]hexgrid.GridPosition{from, to})
		}
	}
	slices.SortStableFunc(pairs, func(p, q [2]hexgrid.GridPosition) int {
		return cmp.Compare(l.distance(p[0], p[1]), l.distance(q[0], q[1]))
	})
	return pairs
}

// sockets returns the cells of v's outer wall where a trunk line could end.
func sockets(l *lattice, v vault, used map[hexgrid.GridPosition]bool) []hexgrid.GridPosition {
	radius := v.radius()
	ends := make(map[hexgrid.GridPosition]bool)
	for _, g := range v.gates[len(v.gates)-1] {
		ends[g.a], ends[g.b] = true, true
	}
	var result []hexgrid.GridPosition
	for i, cell := range l.ringCells(v.center, radius) {
		if i%radius != 0 && !ends[cell] && !used[cell] {
			result = append(result, cell)
		}
	}
	return result
}

// route finds the cheapest path that starts at start and ends at a position
// that isGoal accepts. Each step of the path moves step positions along a
// lattice line, and the path may step from one position to another only if
// canStep accepts the step. direction is the direction in which the path
// arrives at start, or -1 if it has none. The costs make the path prefer
// straight runs, and the path never reverses. The method returns nil if no
// path exists.
func (l *lattice) route(start hexgrid.GridPosition, direction, step int, canStep func(current, next hexgrid.GridPosition) bool, isGoal func(hexgrid.GridPosition) bool) []hexgrid.GridPosition {
	first := routeState{cell: start, direction: direction}
	cost := map[routeState]int{first: 0}
	previous := make(map[routeState]routeState)
	queue := &routeQueue{{state: first, cost: 0}}
	for queue.Len() > 0 {
		item := heap.Pop(queue).(routeItem)
		current := item.state
		if item.cost > cost[current] {
			continue
		}
		if current != first && isGoal(current.cell) {
			path := []hexgrid.GridPosition{current.cell}
			for s := current; s != first; s = previous[s] {
				path = append(path, previous[s].cell)
			}
			slices.Reverse(path)
			return path
		}
		for d := range 6 {
			next := current.cell.Add(scaled(d, step))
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

// routeState is a cell that a route reaches, together with the direction of
// the step that reached it.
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
