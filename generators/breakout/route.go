package breakout

import (
	"context"
	"math"
	"math/rand"

	"github.com/sector-f/hexgrid/internal/genutil"
	"github.com/sector-f/hexgrid/internal/latticepath"
)

// sidesPerChip is the number of sides of a chip, each of which can have a branch.
const sidesPerChip = 6

// tree holds the routes. They form one tree for each side of a chip that has a
// branch, and every entry is about the cell with the same index.
type tree struct {
	// parent is the next cell toward the chip. The parent of the first cell of a
	// branch is the center of the chip.
	parent []cell
	// branch is one more than the number of the branch, or 0 if there is no trace.
	// The branches of chip i have the numbers from i*sidesPerChip.
	branch []int32
	// heading is the direction from the parent to the cell.
	heading []int8
	// closed reports whether no other trace should join here.
	closed []bool
	// kids counts the cells whose parent is this one, and flow counts the pads that
	// connect through the cell.
	kids, flow []int32
	// length is the cost of the way to the chip.
	length []float32
}

func newTree(n int) tree {
	return tree{
		parent: make([]cell, n), branch: make([]int32, n), heading: make([]int8, n), closed: make([]bool, n),
		kids: make([]int32, n), flow: make([]int32, n), length: make([]float32, n),
	}
}

// plant starts branches at three or more sides of a chip. Short branches show the shape
// of the whole tree, so a chip with short branches has at least five.
func (b *board) plant(i int, rng *rand.Rand) {
	c := b.chips[i]
	sides := rng.Perm(sidesPerChip)
	if b.o.Reach > 0 {
		sides = sides[:5+rng.Intn(2)]
	} else {
		sides = sides[:3+rng.Intn(4)]
	}
	for _, side := range sides {
		at := b.index(c.center.Add(times(latticepath.Direction(side), c.size+1)))
		b.parent[at] = b.index(c.center)
		b.branch[at] = int32(i*sidesPerChip + side + 1)
		b.heading[at] = int8(side)
	}
}

// headings is the number of directions in which a trace can arrive at a cell,
// including none for the start.
const headings = 7

// state is a cell together with the direction in which a trace arrives there. A
// state is headings*cell + heading + 1.
type state int32

type entry struct {
	state
	// cost is the cost of the way to the state, and total adds a guess of what the
	// rest of the way to a chip costs. The queue is in the order of total.
	cost, total float32
}

// queue is a binary heap whose first entry has the lowest total. It does the same as
// container/heap, but without a call through an interface for each comparison,
// which takes most of the time of a search.
type queue []entry

func (q *queue) push(e entry) {
	h := append(*q, e)
	i := len(h) - 1
	for i > 0 {
		up := (i - 1) / 2
		if h[up].total <= e.total {
			break
		}
		h[i] = h[up]
		i = up
	}
	h[i] = e
	*q = h
}

func (q *queue) pop() entry {
	h := *q
	first, last := h[0], h[len(h)-1]
	h = h[:len(h)-1]
	*q = h
	if len(h) == 0 {
		return first
	}
	i := 0
	for {
		down := 2*i + 1
		if down >= len(h) {
			break
		}
		if down+1 < len(h) && h[down+1].total < h[down].total {
			down++
		}
		if last.total <= h[down].total {
			break
		}
		h[i] = h[down]
		i = down
	}
	h[i] = last
	return first
}

// router finds the way from each pad to the nearest trace or chip.
type router struct {
	*board
	queue queue
	// best is the cost of the best route that the current search has found.
	best float32
	// search is the number of the current search. An entry of seen with another
	// number marks a state that this search has not reached, so that the slices need
	// no clearing.
	search int32
	seen   []int32
	cost   []float32
	from   []state
	// turned is the direction of the last turn before each state: 1, -1, or 0.
	turned []int8
	// settled is like seen for the cells that a careful search has passed.
	settled []int32
	// rest is a guess of what the way from each cell to a chip costs.
	rest []float32
}

// The costs that shape the routes. A step costs about 2.
const (
	// leastStep is the lowest cost of a step.
	leastStep = 0.9
	turnCost  = 0.9
	// hookCost is the cost of a second turn to the same side. Without it, traces
	// would turn around to join a trunk from the right side.
	hookCost = 5
	// backwardCost is the cost of joining a trunk against its direction.
	backwardCost = 4
	// trunkShare is how much of the remaining way to the chip counts.
	trunkShare = 0.8
)

// route connects every pad that it can reach, and it removes the others from the
// board. It returns the number of pads that it removed.
func (b *board) route(ctx context.Context) (int, error) {
	n := len(b.pads)
	r := &router{
		board: b, seen: make([]int32, n*headings), cost: make([]float32, n*headings),
		from: make([]state, n*headings), turned: make([]int8, n*headings), settled: make([]int32, n), rest: make([]float32, n),
	}
	// A route finds cells that cost less than the average, but not the least for
	// every step. With a guess that is a little too high now and then, a search looks
	// at far fewer cells, and it still finds a route that is about as good.
	usual := leastStep + 0.8*b.o.Wander
	for _, gc := range b.cells {
		p := pos{Q: gc.Q, R: gc.R}
		steps := math.MaxInt
		for _, c := range b.chips {
			steps = min(steps, p.DistanceTo(c.center)-c.size-1)
		}
		r.rest[b.index(p)] = float32(trunkShare * usual * float64(max(0, steps)))
	}
	for _, path := range b.anchors {
		// The states have the direction toward the chip.
		inward := (int(b.heading[b.index(path[0])]) + 3) % 6
		states := make([]state, len(path))
		for i, p := range path {
			states[i] = state(b.index(p))*headings + state(inward) + 1
		}
		r.extend(states)
	}
	var missed []cell
	for i, pad := range b.order {
		if i%64 == 0 {
			if err := genutil.CheckContext(ctx); err != nil {
				return 0, err
			}
		}
		// The anchors already have a trace.
		if b.branch[pad] == 0 && !r.connect(pad, false) {
			missed = append(missed, pad)
		}
	}
	removed := 0
	for _, pad := range missed {
		if err := genutil.CheckContext(ctx); err != nil {
			return 0, err
		}
		if !r.connect(pad, true) {
			b.pads[pad] = noPad
			removed++
		}
	}
	return removed, nil
}

// connect adds the cheapest route from a pad to the tree. A careful search never
// lets the route cross itself, and it may join the tree almost anywhere.
func (r *router) connect(pad cell, careful bool) bool {
	b := r.board
	r.search++
	r.queue = append(r.queue[:0], entry{state: state(pad) * headings})
	start := r.queue[0].state
	r.seen[start], r.cost[start], r.turned[start] = r.search, 0, 0
	end := state(-1)
	r.best = float32(math.Inf(1))
	for len(r.queue) > 0 {
		e := r.queue.pop()
		if e.total >= r.best {
			break
		}
		if e.cost > r.cost[e.state] {
			continue
		}
		at, heading := cell(e.state/headings), int(e.state%headings)-1
		if b.branch[at] != 0 {
			if extra, ok := r.join(at, cell(r.from[e.state]/headings), heading, careful); ok {
				if total := e.cost + extra; total < r.best {
					end, r.best = e.state, total
				}
			}
			continue
		}
		if careful {
			if r.settled[at] == r.search {
				continue
			}
			r.settled[at] = r.search
		}
		for turn := -1; turn <= 1; turn++ {
			if heading < 0 {
				break
			}
			r.advance(e, at, (heading+turn+6)%6, turn)
		}
		if heading < 0 {
			for d := range 6 {
				r.advance(e, at, d, 0)
			}
		}
	}
	if end < 0 {
		return false
	}

	// Collect the route from the tree to the pad.
	var path []state
	for s := end; ; s = r.from[s] {
		path = append(path, s)
		if s == start {
			break
		}
	}
	if !careful {
		seen := make(map[state]bool, len(path))
		for _, s := range path {
			if seen[s/headings] {
				return false
			}
			seen[s/headings] = true
		}
	}
	r.extend(path)
	return true
}

// advance looks at the step from a cell in the given direction.
func (r *router) advance(e entry, at cell, direction, turn int) {
	b := r.board
	next := at + b.step[direction]
	if b.cost[next] == 0 || b.pads[next] != noPad && b.branch[next] == 0 {
		return
	}
	cost, turned := e.cost+b.cost[next], r.turned[e.state]
	if turn != 0 {
		cost += turnCost
		if int8(turn) == turned {
			cost += hookCost
		}
		turned = int8(turn)
	}
	s := state(next)*headings + state(direction) + 1
	total := cost + r.rest[next]
	if total >= r.best || r.seen[s] == r.search && r.cost[s] <= cost {
		return
	}
	r.seen[s], r.cost[s], r.from[s], r.turned[s] = r.search, cost, e.state, turned
	r.queue.push(entry{s, cost, total})
}

// join reports whether a trace that arrives from a neighboring cell in the given
// direction can end at a cell of the tree, and what that costs.
func (r *router) join(at, last cell, heading int, careful bool) (float32, bool) {
	b := r.board
	if direct := b.pads[last] != noPad; !careful {
		if b.closed[at] || direct {
			return 0, false
		}
	} else {
		if direct && !r.apart(at, last) {
			return 0, false
		}
		if parent := b.parent[at]; b.branch[parent] != 0 && b.stops(parent) && !r.apart(at, parent) {
			return 0, false
		}
		for _, s := range b.step {
			if kid := at + s; b.branch[kid] != 0 && b.parent[kid] == at && b.stops(kid) && !r.apart(at, kid) {
				return 0, false
			}
		}
	}
	// The angle between the trunk and the new trace, both seen from the chip.
	angle := (heading + 3 - int(b.heading[at]) + 6) % 6
	extra := trunkShare * b.length[at]
	switch angle {
	case 0:
		// A trace continues in the direction of the trunk only where the trunk ends
		// or turns away.
		if b.flow[at] > 0 && !careful {
			return 0, false
		}
	case 1, 5:
	case 2, 4:
		extra += backwardCost
	default:
		return 0, false
	}
	return extra, true
}

// apart reports whether the components at two neighboring cells would leave some
// of the trace between them visible, even if more pads connect through them later.
func (r *router) apart(x, y cell) bool {
	const largest = 0.85
	scale := func(c cell) float64 { return r.scale(c, min(r.o.MaxTraceLines, r.lines(c)+1)) }
	return scale(x)+scale(y) <= largest
}

// extend adds a route to the tree. The route starts at the tree.
func (r *router) extend(path []state) {
	b := r.board
	at := func(i int) cell { return cell(path[i] / headings) }
	join, pad := at(0), at(len(path)-1)
	fork := b.flow[join] > 0
	if fork {
		// Keep the next junction at a distance, so that every piece of trace between
		// two junctions is long enough to see.
		b.closed[join] = true
		if b.branch[b.parent[join]] != 0 {
			b.closed[b.parent[join]] = true
		}
		for _, s := range b.step {
			if kid := join + s; b.branch[kid] != 0 && b.parent[kid] == join {
				b.closed[kid] = true
			}
		}
	}
	for i := 1; i < len(path); i++ {
		c, parent := at(i), at(i-1)
		b.parent[c] = parent
		b.branch[c] = b.branch[join]
		b.heading[c] = int8((int(path[i-1]%headings) - 1 + 3) % 6)
		b.length[c] = b.length[parent] + b.cost[c]
		b.closed[c] = i == 1 && fork || i >= len(path)-2
		b.kids[parent]++
	}
	for c := pad; b.branch[c] != 0; c = b.parent[c] {
		b.flow[c]++
	}
}
