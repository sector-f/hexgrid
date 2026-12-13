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
	// maxTrunkAttempts is the number of socket pairs that planTrunk tries for
	// each pair of vaults before it gives up on that pair.
	maxTrunkAttempts = 4
	// maxTrunkDetour is the largest ratio between the length of an extra
	// trunk line and the distance between its sockets.
	maxTrunkDetour = 1.5
	// A pad trace runs straight for 1 to padMaxRun corridor steps. It can then
	// turn 60 degrees and run 1 to padMaxTail more steps.
	padMaxRun  = 3
	padMaxTail = 2
)

// outside holds the paths that run outside the vaults and the intrusion
// routes.
type outside struct {
	// intrusions lists the intrusion routes.
	intrusions []intrusion
	// trunks run between sockets in the outer walls of two different vaults.
	// Each trunk is a list of neighboring corridor cells.
	trunks [][]hexgrid.GridPosition
	// pads run from a socket in an outer wall to a terminal pad. Each pad
	// trace is a list of neighboring corridor cells.
	pads [][]hexgrid.GridPosition
	// sockets records the cells of the outer walls where a trunk line or a
	// pad trace starts or ends.
	sockets map[hexgrid.GridPosition]bool
}

// intrusion is one intrusion route.
type intrusion struct {
	// target is the index of the vault that the route enters.
	target int
	// path lists every lattice position of the route, from the core of the
	// target vault, through the open space of the maze and an opening in the
	// outer wall, to the access port on the canvas edge.
	path []hexgrid.GridPosition
}

// planner holds the state that planOutside shares among the kinds of paths.
type planner struct {
	l      *lattice
	vaults []vault
	rng    *rand.Rand
	// reserved holds the cells that new paths outside the vaults must avoid:
	// the corner of the triangle outside each opening in an outer wall, so
	// that no path blocks an opening, and the cells next to each pad, so that
	// every pad stays clear of other paths.
	reserved map[hexgrid.GridPosition]bool
	// used holds the corridor cells that the planned paths outside the
	// vaults occupy.
	used   map[hexgrid.GridPosition]bool
	result outside
}

// planOutside plans the intrusion routes, the trunk lines, and the pad traces,
// in that order. The paths outside the vaults never share a corridor cell.
func planOutside(l *lattice, vaults []vault, m maze, rng *rand.Rand) outside {
	p := planner{
		l:        l,
		vaults:   vaults,
		rng:      rng,
		reserved: make(map[hexgrid.GridPosition]bool),
		used:     make(map[hexgrid.GridPosition]bool),
		result:   outside{sockets: make(map[hexgrid.GridPosition]bool)},
	}
	for _, v := range vaults {
		for _, g := range v.gates[len(v.gates)-1] {
			p.reserved[g.outer] = true
		}
	}
	p.planIntrusions(m)
	p.planTrunks()
	p.planPadTraces()
	return p.result
}

// isOutside reports whether cell lies on the canvas and outside every vault's
// outer wall.
func (p *planner) isOutside(cell hexgrid.GridPosition) bool {
	if !p.l.inDomain[cell] {
		return false
	}
	for _, v := range p.vaults {
		if p.l.distance(v.center, cell) <= v.radius() {
			return false
		}
	}
	return true
}

// isFree reports whether a new path outside the vaults may pass through cell.
func (p *planner) isFree(cell hexgrid.GridPosition) bool {
	return p.isOutside(cell) && !p.used[cell] && !p.reserved[cell]
}

// claim marks the cells of path as used.
func (p *planner) claim(path []hexgrid.GridPosition) {
	for _, cell := range path {
		p.used[cell] = true
	}
}

// planIntrusions picks up to o.IntrusionRoutes vaults at random and plans an
// intrusion route into each of them. For each vault, it tries the openings in
// the outer wall in a random order, and it skips the vault if no route from
// any opening reaches the canvas edge.
func (p *planner) planIntrusions(m maze) {
	count := min(p.l.o.IntrusionRoutes, len(p.vaults))
	if count == 0 {
		return
	}
	blocked := wallPositions(p.l, p.vaults, m)
	for _, target := range p.rng.Perm(len(p.vaults))[:count] {
		v := p.vaults[target]
		gates := v.gates[len(v.gates)-1]
		for _, i := range p.rng.Perm(len(gates)) {
			g := gates[i]
			inside := p.l.insideRoute(v, g, blocked)
			if inside == nil {
				continue
			}
			last := inside[len(inside)-1].Sub(inside[len(inside)-2])
			direction, _ := latticepath.DirectionIndex(last)
			entry := p.l.route(g.outer, direction, p.l.o.CorridorStep,
				func(_, next hexgrid.GridPosition) bool { return p.isFree(next) }, p.l.isEdge)
			if entry == nil {
				continue
			}
			path := append(inside, expandCells(entry, p.l.o.CorridorStep)[1:]...)
			p.result.intrusions = append(p.result.intrusions, intrusion{target: target, path: path})
			p.claim(entry)
			break
		}
	}
}

// planTrunks plans the trunk lines. It first connects the vaults with
// Kruskal's algorithm for a minimum spanning tree: it considers the pairs of
// vaults from the closest pair to the farthest pair, and it connects a pair
// unless trunk lines already connect the two vaults. This first pass accepts
// only direct trunk lines, and a second pass of the same kind accepts any
// trunk line, so that a long detour connects only vaults that no direct trunk
// line can reach. planTrunks then makes more passes over the pairs, closest
// pair first, and it adds a trunk line to each pair whose vaults both have
// fewer than o.TrunksPerVault trunk lines. It stops when a pass adds no trunk
// line. The trunk lines of these later passes must be direct, so that an extra
// trunk line never wraps around a vault.
func (p *planner) planTrunks() {
	if p.l.o.TrunksPerVault == 0 || len(p.vaults) < 2 {
		return
	}
	// group maps each vault to the vault that represents the group of vaults
	// that trunk lines already connect it to.
	group := make([]int, len(p.vaults))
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
	degree := make([]int, len(p.vaults))
	// failed records the pairs that have no room for another trunk line,
	// separately for direct trunk lines and for any trunk lines. A pair that
	// fails once fails again later, because every new path only uses more
	// cells.
	type attempt struct {
		pair   [2]int
		direct bool
	}
	failed := make(map[attempt]bool)
	connect := func(pair [2]int, direct bool) bool {
		if failed[attempt{pair, direct}] {
			return false
		}
		path := planTrunk(p.l, p.vaults[pair[0]], p.vaults[pair[1]], p.result.sockets, p.isFree, direct)
		if path == nil {
			failed[attempt{pair, direct}] = true
			return false
		}
		p.result.trunks = append(p.result.trunks, path)
		p.result.sockets[path[0]], p.result.sockets[path[len(path)-1]] = true, true
		p.claim(path)
		degree[pair[0]]++
		degree[pair[1]]++
		return true
	}

	pairs := vaultPairs(p.l, p.vaults)
	for _, direct := range []bool{true, false} {
		for _, pair := range pairs {
			if find(pair[0]) != find(pair[1]) && connect(pair, direct) {
				group[find(pair[0])] = find(pair[1])
			}
		}
	}
	for added := true; added; {
		added = false
		for _, pair := range pairs {
			if degree[pair[0]] < p.l.o.TrunksPerVault && degree[pair[1]] < p.l.o.TrunksPerVault && connect(pair, true) {
				added = true
			}
		}
	}
}

// planPadTraces plans up to o.PadTracesPerVault pad traces for each vault. Each
// pad trace starts at a random free socket in the vault's outer wall.
func (p *planner) planPadTraces() {
	for _, v := range p.vaults {
		candidates := sockets(p.l, v, p.result.sockets)
		p.rng.Shuffle(len(candidates), func(i, j int) { candidates[i], candidates[j] = candidates[j], candidates[i] })
		count := 0
		for _, socket := range candidates {
			if count == p.l.o.PadTracesPerVault {
				break
			}
			// An earlier pad trace of this vault may have taken a socket
			// near this one.
			if !socketIsFree(p.l, socket, p.result.sockets) {
				continue
			}
			if path := p.padPath(v, socket); path != nil {
				p.result.pads = append(p.result.pads, path)
				p.result.sockets[socket] = true
				p.claim(path)
				for d := range 6 {
					p.reserved[p.l.neighbor(path[len(path)-1], d)] = true
				}
				count++
			}
		}
	}
}

// padPath chooses a random short path of corridor cells that leaves socket
// away from the center of v and ends at a terminal pad. The path runs straight
// for 1 to padMaxRun steps, and it can then turn 60 degrees and run 1 to
// padMaxTail more steps. A path without a turn runs at least two steps. Every
// cell after the socket must be free. The pad must not lie next to a vault or
// to another path outside the vaults. padPath returns nil if no such path
// exists.
func (p *planner) padPath(v vault, socket hexgrid.GridPosition) []hexgrid.GridPosition {
	type shape struct {
		direction, run, tail int
		turn                 int // The tail turns this many sixths of a full turn, -1 or 1.
	}
	var shapes []shape
	for d := range 6 {
		if p.l.distance(v.center, p.l.neighbor(socket, d)) != v.radius()+1 {
			continue
		}
		for run := 1; run <= padMaxRun; run++ {
			if run >= 2 {
				shapes = append(shapes, shape{direction: d, run: run})
			}
			for tail := 1; tail <= padMaxTail; tail++ {
				shapes = append(shapes, shape{direction: d, run: run, tail: tail, turn: -1}, shape{direction: d, run: run, tail: tail, turn: 1})
			}
		}
	}
	p.rng.Shuffle(len(shapes), func(i, j int) { shapes[i], shapes[j] = shapes[j], shapes[i] })

	for _, s := range shapes {
		path := []hexgrid.GridPosition{socket}
		for range s.run {
			path = append(path, p.l.neighbor(path[len(path)-1], s.direction))
		}
		for range s.tail {
			path = append(path, p.l.neighbor(path[len(path)-1], s.direction+s.turn))
		}
		if p.padPathIsClear(path) {
			return path
		}
	}
	return nil
}

// padPathIsClear reports whether a pad trace may use path, which starts at its
// socket. See padPath.
func (p *planner) padPathIsClear(path []hexgrid.GridPosition) bool {
	for _, cell := range path[1:] {
		if !p.isFree(cell) {
			return false
		}
	}
	end := path[len(path)-1]
	for d := range 6 {
		neighbor := p.l.neighbor(end, d)
		if neighbor == path[len(path)-2] {
			continue
		}
		if p.used[neighbor] || p.reserved[neighbor] || p.l.inDomain[neighbor] && !p.isOutside(neighbor) {
			return false
		}
	}
	return true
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
// planTrunks considers the pairs in this order. If no trunk line fits between
// the closest vaults, a longer trunk line can still connect them through other
// vaults.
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
// and b, which sockets chooses. planTrunk tries up to maxTrunkAttempts pairs of
// sockets, closest pair first, and returns nil if none of them has a free
// path. If direct is true, planTrunk rejects a path that is more than
// maxTrunkDetour times as long as the distance between its sockets.
func planTrunk(l *lattice, a, b vault, used map[hexgrid.GridPosition]bool, isFree func(hexgrid.GridPosition) bool, direct bool) []hexgrid.GridPosition {
	for i, ends := range socketPairs(l, a, b, used) {
		if i == maxTrunkAttempts {
			break
		}
		from, to := ends[0], ends[1]
		canStep := func(_, next hexgrid.GridPosition) bool { return next == to || isFree(next) }
		path := l.route(from, -1, l.o.CorridorStep, canStep, func(cell hexgrid.GridPosition) bool { return cell == to })
		if path == nil {
			continue
		}
		if direct && float64(len(path)-1) > maxTrunkDetour*float64(l.distance(from, to)) {
			continue
		}
		return path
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

// sockets returns the cells of v's outer wall where a trunk line or a pad
// trace could end. A socket is not a corner, and it is at least minGateGap
// steps from the posts of every opening and from every socket in used.
func sockets(l *lattice, v vault, used map[hexgrid.GridPosition]bool) []hexgrid.GridPosition {
	radius := v.radius()
	posts := make(map[hexgrid.GridPosition]bool)
	for _, g := range v.gates[len(v.gates)-1] {
		posts[g.a], posts[g.b] = true, true
	}
	var result []hexgrid.GridPosition
	for i, cell := range l.ringCells(v.center, radius) {
		if i%radius != 0 && socketIsFree(l, cell, posts) && socketIsFree(l, cell, used) {
			result = append(result, cell)
		}
	}
	return result
}

// socketIsFree reports whether cell is at least minGateGap steps from every
// cell in taken.
func socketIsFree(l *lattice, cell hexgrid.GridPosition, taken map[hexgrid.GridPosition]bool) bool {
	for other := range taken {
		if l.distance(other, cell) < minGateGap {
			return false
		}
	}
	return true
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
