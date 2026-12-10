package vault

import (
	"cmp"
	"container/heap"
	"math/rand"
	"slices"

	"github.com/sector-f/hexgrid"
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

// outside holds the paths that run outside the vaults. Every path is a list of
// neighboring corridor cells that starts at a gate in an outer wall.
type outside struct {
	// target is the index of the vault that the intrusion route enters, or -1
	// if the map has no intrusion route.
	target int
	// entry runs from the gate where the intrusion route enters its vault to
	// the access port on the canvas edge.
	entry []hexgrid.GridPosition
	// route runs through the corridors from the entry's gate to the core of
	// the target vault.
	route []hexgrid.GridPosition
	// trunks run between gates of two different vaults.
	trunks [][]hexgrid.GridPosition
	// stubs run from each gate that no other path uses to the cell just
	// outside the gate.
	stubs [][]hexgrid.GridPosition
}

// planOutside plans the intrusion route, the trunk lines, and the stubs. The
// paths never share a cell, except that the intrusion route and the corridors
// share the cells of the route inside the target vault.
func planOutside(l *lattice, vaults []vault, m maze, rng *rand.Rand) outside {
	result := outside{target: -1}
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
	// exit returns the cell just outside a gate. The cell is reserved for
	// the gate, so that every gate keeps a way out.
	exit := func(g gate) hexgrid.GridPosition { return l.neighbor(g.cell, g.outward) }
	reserved := make(map[hexgrid.GridPosition]bool)
	for _, v := range vaults {
		for _, g := range v.gates[len(v.gates)-1] {
			reserved[exit(g)] = true
		}
	}
	used := make(map[hexgrid.GridPosition]bool)
	gateUsed := make(map[hexgrid.GridPosition]bool)
	claim := func(path []hexgrid.GridPosition) {
		for _, cell := range path {
			used[cell] = true
		}
	}
	// isFree reports whether a path that leaves through the gate from and
	// possibly enters through the gate to may pass through cell.
	isFree := func(cell hexgrid.GridPosition, from, to *gate) bool {
		if !isOutside(cell) || used[cell] {
			return false
		}
		if !reserved[cell] {
			return true
		}
		return cell == exit(*from) || (to != nil && cell == exit(*to))
	}

	if l.o.IntrusionRoute {
		result.target = rng.Intn(len(vaults))
		target := vaults[result.target]
		gates := target.gates[len(target.gates)-1]
		for _, i := range rng.Perm(len(gates)) {
			g := gates[i]
			path := l.route(g, func(_, next hexgrid.GridPosition) bool { return isFree(next, &g, nil) }, l.isEdge)
			if path == nil {
				continue
			}
			result.entry = path
			result.route = m.path(g.cell, target.center)
			gateUsed[g.cell] = true
			claim(path)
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
		for _, pair := range vaultPairs(l, vaults) {
			if find(pair[0]) == find(pair[1]) {
				continue
			}
			if path := planTrunk(l, vaults[pair[0]], vaults[pair[1]], gateUsed, isFree, exit); path != nil {
				result.trunks = append(result.trunks, path)
				gateUsed[path[0]], gateUsed[path[len(path)-1]] = true, true
				claim(path)
				group[find(pair[0])] = find(pair[1])
			}
		}
	}

	for _, v := range vaults {
		for _, g := range v.gates[len(v.gates)-1] {
			if !gateUsed[g.cell] {
				result.stubs = append(result.stubs, []hexgrid.GridPosition{g.cell, exit(g)})
			}
		}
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

// planTrunk finds a trunk line between unused gates in the outer walls of a
// and b. It tries up to maxTrunkAttempts pairs of gates, closest pair first,
// and returns nil if none of them has a free path.
func planTrunk(l *lattice, a, b vault, gateUsed map[hexgrid.GridPosition]bool,
	isFree func(cell hexgrid.GridPosition, from, to *gate) bool, exit func(gate) hexgrid.GridPosition,
) []hexgrid.GridPosition {
	for i, ends := range gatePairs(l, a, b, gateUsed) {
		if i == maxTrunkAttempts {
			break
		}
		from, to := ends.from, ends.to
		canStep := func(current, next hexgrid.GridPosition) bool {
			if next == to.cell {
				return current == exit(to)
			}
			return isFree(next, &from, &to)
		}
		if path := l.route(from, canStep, func(cell hexgrid.GridPosition) bool { return cell == to.cell }); path != nil {
			return path
		}
	}
	return nil
}

// gatePair is a pair of gates in the outer walls of two vaults that a trunk
// line could connect.
type gatePair struct {
	from, to gate
}

// gatePairs returns the pairs of unused gates in the outer walls of a and b,
// closest pair first.
func gatePairs(l *lattice, a, b vault, used map[hexgrid.GridPosition]bool) []gatePair {
	var pairs []gatePair
	for _, from := range a.gates[len(a.gates)-1] {
		for _, to := range b.gates[len(b.gates)-1] {
			if !used[from.cell] && !used[to.cell] {
				pairs = append(pairs, gatePair{from: from, to: to})
			}
		}
	}
	slices.SortStableFunc(pairs, func(p, q gatePair) int {
		return cmp.Compare(l.distance(p.from.cell, p.to.cell), l.distance(q.from.cell, q.to.cell))
	})
	return pairs
}

// route finds the cheapest path of corridor cells that leaves the gate start
// through its outward neighbor and ends at a cell that isGoal accepts. A path
// may step from one cell to a neighbor only if canStep accepts the step. The
// costs make the path prefer straight runs, and the path never reverses. The
// method returns nil if no path exists.
func (l *lattice) route(start gate, canStep func(current, next hexgrid.GridPosition) bool, isGoal func(hexgrid.GridPosition) bool) []hexgrid.GridPosition {
	// The path leaves the gate in the outward direction, so its first state
	// is the cell outside the gate.
	first := routeState{cell: l.neighbor(start.cell, start.outward), direction: start.outward}
	if !canStep(start.cell, first.cell) {
		return nil
	}
	cost := map[routeState]int{first: stepCost}
	previous := make(map[routeState]routeState)
	queue := &routeQueue{{state: first, cost: stepCost}}
	for queue.Len() > 0 {
		item := heap.Pop(queue).(routeItem)
		current := item.state
		if item.cost > cost[current] {
			continue
		}
		if isGoal(current.cell) {
			path := []hexgrid.GridPosition{current.cell}
			for s := current; s != first; s = previous[s] {
				path = append(path, previous[s].cell)
			}
			path = append(path, start.cell)
			slices.Reverse(path)
			return path
		}
		for d := range 6 {
			next := l.neighbor(current.cell, d)
			if !canStep(current.cell, next) {
				continue
			}
			nextCost := item.cost + stepCost
			switch (d - current.direction + 6) % 6 {
			case 0:
			case 1, 5:
				nextCost += gentleTurnCost
			case 2, 4:
				nextCost += sharpTurnCost
			default:
				continue // The path cannot reverse.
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
