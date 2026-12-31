package void

import (
	"container/heap"
	"math"
	"math/rand"
	"slices"
)

// router finds the ways of the traces, one after the other. Every trace looks for the cheapest
// way to the edge of the canvas, and it can join a trace that is already there. The two then run
// side by side, so a bundle is wide where it starts and becomes thinner with each trace that
// leaves it. Its neighbors can come closer where it is thin.
type router struct {
	*board
	thing   *thing
	squares []square
	// limits is the largest number of traces of each bundle.
	limits []int
	// widest holds the largest number of traces that two parallel rows of cells can hold together.
	// With more of them, the two bundles would run into each other. besidePad holds the largest
	// number of traces in a row beside a pad. The index is the number of steps between the two.
	widest, besidePad []int
	// startCost is the cost of a new bundle, and stepCosts holds the extra cost of a step in each
	// direction.
	startCost float64
	stepCosts [6]float64
	// visits holds what the current search has reached.
	visits []visit
	queue  queue
	// passed is the number of the last search that passed a cell in a direction.
	passed [][6]int
	search int
}

// square is what the router knows about one cell.
type square struct {
	// open reports whether a trace can pass, and ground is the cost of that.
	open   bool
	ground float64
	// blocked reports that no trace can join another one here.
	blocked bool
	// started reports that a bundle starts here or beside the cell.
	started bool
	// bundle is the number of the bundle that passes, or -1. next is the next cell on its way
	// to the edge, and direction leads there.
	bundle, next, direction int
	// pad reports whether a trace ends here.
	pad bool
	// lines is the number of traces of the bundle here, and most is how many have room beside the
	// void.
	lines, most int
	// length is the cost of the way to the edge.
	length float64
}

// The costs that shape the ways. A step costs about 1 plus the ground.
const (
	turnCost = 0.9
	// startCost is the cost of a new bundle. It makes the traces run together.
	startCost = 14
	// directedStartCost is the same for traces that have a direction. It makes their bundles wide.
	directedStartCost = 20
	// voidStartCost is the same for traces from the void. Many bundles have to start side by side, so
	// that they show the shape of the void.
	voidStartCost = 5
	// shared is how much of the way along another trace counts.
	shared = 0.6
	// avoidCost is the cost of a cell that traces should stay away from.
	avoidCost = 2.5
)

// visit is a cell that a search has reached. from is the index of the visit before it, or -1.
type visit struct {
	cell, direction, from int
	// turned is 1 or -1 if the last turn was to the right or to the left, or 0.
	turned  int
	cost    float64
	arrived bool
}

// queue holds the indexes of the open visits. It implements heap.Interface.
type queue []queued

type queued struct {
	visit int
	cost  float64
}

func (q queue) Len() int           { return len(q) }
func (q queue) Less(i, j int) bool { return q[i].cost < q[j].cost }
func (q queue) Swap(i, j int)      { q[i], q[j] = q[j], q[i] }
func (q *queue) Push(v any)        { *q = append(*q, v.(queued)) }
func (q *queue) Pop() any {
	last := (*q)[len(*q)-1]
	*q = (*q)[:len(*q)-1]
	return last
}

func newRouter(b *board, t *thing, rng *rand.Rand) *router {
	r := &router{board: b, thing: t, squares: make([]square, len(b.cells)), passed: make([][6]int, len(b.cells)), startCost: startCost}
	if b.flow.directed() {
		r.startCost = directedStartCost
	}
	if t.emits {
		r.startCost = voidStartCost
	}
	perRow := math.Sqrt(3) * b.o.Pitch / b.o.TraceSpacing
	const farthest = 4
	for steps := range farthest + 1 {
		room := float64(steps) * perRow
		// The traces of a bundle can lie half a trace to one side of the cells.
		r.widest = append(r.widest, max(2, int(room)-2))
		r.besidePad = append(r.besidePad, max(1, int(1+room-2*b.o.padRoom()*b.o.Pitch/b.o.TraceSpacing)))
		if room > float64(2*b.o.MaxBundle) {
			break
		}
	}
	for d, step := range b.step {
		r.stepCosts[d] = b.flow.cost(step)
	}
	for i := range r.squares {
		s := &r.squares[i]
		s.bundle = -1
		s.ground = b.o.Wander * rng.ExpFloat64()
		s.most = math.MaxInt
		if !t.overlaid && t.kind != KindFull && !t.emits {
			// Half of a bundle lies on each side of the cell. The traces can come a bit closer to
			// the void than the moat.
			space := t.distance(b.at[i]) - max(0, t.gap()-0.5)
			s.most = max(1, int(1+2*space*b.o.Pitch/b.o.TraceSpacing))
		}
		if t.emits && t.kind == KindNothing && t.shape != ShapeCircle && b.steps[i] <= t.moat {
			// A bundle must not be wider than the side of the shape where it starts.
			s.most = b.mostAtSide(t, i)
		}
		// Traces with a direction can also run beside the canvas.
		s.open = b.steps[i] >= t.kept() && (b.flow.directed() || b.toEdge[i] >= -startsBeyond)
		if !t.overlaid && b.steps[i] <= t.moat+2 {
			// Traces lead away from the void instead of running along it.
			s.ground += avoidCost
		}
	}
	return r
}

// mostAtSide returns how many traces can start in a cell beside the empty area without passing a corner
// of the area.
func (b *board) mostAtSide(t *thing, cell int) int {
	room := math.Inf(1)
	for _, d := range b.exits(t, cell) {
		for _, corner := range t.walls[0] {
			room = min(room, math.Abs(cross(sub(corner, b.at[cell]), b.step[d]))/apart(b.step[d], Point{}))
		}
	}
	if math.IsInf(room, 1) {
		return math.MaxInt
	}
	return max(1, int(2*room*b.o.Pitch/b.o.TraceSpacing)-1)
}

// close keeps all other traces away from a pad.
func (r *router) close(pad int) {
	r.squares[pad].open = false
	for _, next := range r.next[pad] {
		if next >= 0 {
			// A wide bundle beside a pad can touch it.
			r.squares[next].ground += avoidCost
		}
	}
}

// connect adds a number of parallel traces from a cell to the edge. They leave the cell in one of
// the given directions. If they start a new bundle, limit is the largest number of its traces.
// connect returns the way from the edge to the cell and the number of the bundle, and it reports
// whether there is a way.
func (r *router) connect(from int, directions []int, lines, limit int) (way []int, bundle int, ok bool) {
	// A breach has more than one trace, and it has no pad.
	if lines == 1 && r.boxedIn(from) {
		return nil, 0, false
	}
	r.search++
	r.visits, r.queue = r.visits[:0], r.queue[:0]
	for _, d := range directions {
		r.push(visit{cell: from, direction: d, from: -1})
	}
	for len(r.queue) > 0 {
		i := heap.Pop(&r.queue).(queued).visit
		v := r.visits[i]
		if v.arrived || v.from >= 0 && r.squares[v.cell].bundle >= 0 {
			if r.fits(v, lines) {
				return r.finish(v, lines, limit)
			}
			continue
		}
		if r.passed[v.cell][v.direction] == r.search {
			continue
		}
		r.passed[v.cell][v.direction] = r.search
		r.advance(i, 0, lines)
		if v.from >= 0 {
			r.advance(i, 1, lines)
			r.advance(i, -1, lines)
		}
	}
	return nil, 0, false
}

func (r *router) push(v visit) {
	r.visits = append(r.visits, v)
	heap.Push(&r.queue, queued{visit: len(r.visits) - 1, cost: v.cost})
}

// advance goes one step on from a visit, after a turn by 60 degrees if turn is 1 or -1.
func (r *router) advance(from, turn, lines int) {
	v := r.visits[from]
	if turn != 0 && turn == v.turned {
		// The turns alternate between right and left, so a trace never leads back.
		return
	}
	direction := (v.direction + turn + 6) % 6
	cell := r.next[v.cell][direction]
	if cell < 0 {
		return
	}
	next := visit{cell: cell, direction: direction, from: from, turned: v.turned, cost: v.cost + 1 + r.stepCosts[direction]}
	if turn != 0 {
		next.turned = turn
		next.cost += turnCost
	}
	s := &r.squares[cell]
	if r.starts[cell][direction] {
		if !s.started {
			next.arrived = true
			next.cost += r.startCost
			r.push(next)
		}
		return
	}
	if !s.open {
		return
	}
	next.cost += s.ground
	if s.bundle >= 0 {
		// A trace joins another one at an angle of 60 degrees, like a road that merges.
		bend := (s.direction - direction + 6) % 6
		if s.blocked || bend != 1 && bend != 5 || v.from < 0 {
			return
		}
		next.cost += shared * s.length
	}
	r.push(next)
}

// fits reports whether there is enough room for a number of new traces beside the way that a search
// has found, and beside the rest of the bundle that the way joins.
func (r *router) fits(end visit, lines int) bool {
	bundle, before := r.squares[end.cell].bundle, -1
	for cell := end.cell; r.squares[cell].bundle >= 0; cell = r.squares[cell].next {
		s := r.squares[cell]
		// The next cells of the bundle and the traces that join it here are not in the way.
		same := func(neighbor int) bool {
			n := r.squares[neighbor].next
			return neighbor == s.next || neighbor == before || n == cell || n == s.next
		}
		if s.lines+lines > r.limits[s.bundle] || r.crowded(cell, bundle, s.lines+lines, same) {
			return false
		}
		before = cell
	}
	for v, steps := end, 0; v.from >= 0; v, steps = r.visits[v.from], steps+1 {
		// The first steps after the place where the two meet are always close to the bundle.
		same := func(neighbor int) bool { return steps <= 1 && r.squares[neighbor].bundle == bundle }
		if v.cell != end.cell && r.crowded(v.cell, bundle, lines, same) {
			return false
		}
	}
	return true
}

// crowded reports whether a number of traces in a cell would touch the void, a pad, or the traces of
// another cell. bundle is the bundle of the new traces, or -1 if they start one. crowded ignores the
// neighbors for which same returns true.
func (r *router) crowded(cell, bundle, lines int, same func(neighbor int) bool) bool {
	return lines > r.squares[cell].most || r.anyNear(cell, func(other, steps int) bool {
		o := r.squares[other]
		if o.pad && lines > r.besidePad[steps] {
			return true
		}
		if o.bundle < 0 || lines+o.lines <= r.widest[steps] {
			return false
		}
		// The parts of a bundle share its traces, so only the closest ones need a check.
		if steps > 1 {
			return o.bundle != bundle
		}
		return !same(other)
	})
}

// boxedIn reports whether the traces of a bundle would touch a pad.
func (r *router) boxedIn(pad int) bool {
	return r.anyNear(pad, func(other, steps int) bool {
		return r.squares[other].bundle >= 0 && r.squares[other].lines > r.besidePad[steps]
	})
}

// anyNear reports whether a condition is true for a cell around another one. It tries the cells
// whose traces can come close to those of the cell.
func (r *router) anyNear(cell int, condition func(other, steps int) bool) bool {
	for steps := 1; steps < len(r.widest); steps++ {
		for d := range 6 {
			// The cells that are this many steps away form a hexagon, and each d is one side of it.
			other := cell
			for i := 0; i < steps && other >= 0; i++ {
				other = r.next[other][d]
			}
			for i := 0; i < steps && other >= 0; i++ {
				if condition(other, steps) {
					return true
				}
				other = r.next[other][(d+2)%6]
			}
		}
	}
	return false
}

// finish puts the way that a search has found on the board.
func (r *router) finish(end visit, lines, limit int) (way []int, bundle int, ok bool) {
	var directions []int
	for v := end; ; v = r.visits[v.from] {
		if slices.Contains(way, v.cell) {
			return nil, 0, false
		}
		way = append(way, v.cell)
		directions = append(directions, v.direction)
		if v.from < 0 {
			break
		}
	}
	var trunk []int
	length := 0.0
	if end.arrived {
		bundle = len(r.limits)
		r.limits = append(r.limits, limit)
		// Keep the starts of the bundles apart from each other.
		r.squares[end.cell].started = true
		for _, next := range r.next[end.cell] {
			if next >= 0 {
				r.squares[next].started = true
			}
		}
	} else {
		join := &r.squares[end.cell]
		bundle, length = join.bundle, join.length
		for cell := end.cell; r.squares[cell].bundle >= 0; {
			r.squares[cell].lines += lines
			cell = r.squares[cell].next
			trunk = append(trunk, cell)
		}
		// The next trace that joins must keep its distance.
		join.blocked = true
		for _, next := range r.next[end.cell] {
			if next >= 0 {
				r.squares[next].blocked = true
			}
		}
	}
	r.squares[way[len(way)-1]].pad = lines == 1
	for i := 1; i < len(way); i++ {
		s := &r.squares[way[i]]
		s.bundle, s.next, s.direction, s.lines = bundle, way[i-1], directions[i-1], lines
		length += 1 + s.ground
		s.length = length
		s.blocked = s.blocked || i >= len(way)-2
	}
	slices.Reverse(trunk)
	return append(trunk, way...), bundle, true
}
