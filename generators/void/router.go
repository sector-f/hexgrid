package void

import (
	"container/heap"
	"maps"
	"math"
	"math/rand"
	"slices"
)

// router finds the ways of the traces, one after the other. Every trace looks for the cheapest
// way to the edge of the canvas, and it can join a trace that is already there. The two then run
// side by side, so a bundle becomes thinner with each trace that leaves it.
type router struct {
	*board
	squares []square
	// lines is the number of traces of each bundle, and limits is the largest number of them.
	lines, limits []int
	// beside holds the bundles that run beside each bundle in a neighboring row of cells. A
	// bundle can run beside another part of itself.
	beside []map[int]bool
	// widest is the largest number of traces that two neighboring rows can hold together. With
	// more of them, the two bundles would run into each other.
	widest int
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
	// length is the cost of the way to the edge.
	length float64
}

// The costs that shape the ways. A step costs about 1 plus the ground.
const (
	turnCost = 0.9
	// startCost is the cost of a new bundle. It makes the traces run together.
	startCost = 14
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
	r := &router{board: b, squares: make([]square, len(b.cells)), passed: make([][6]int, len(b.cells))}
	r.widest = max(2, int(math.Sqrt(3)*b.o.Pitch/b.o.TraceSpacing))
	for i := range r.squares {
		s := &r.squares[i]
		s.bundle = -1
		s.ground = b.o.Wander * rng.ExpFloat64()
		s.open = b.steps[i] >= t.moat && b.toEdge[i] >= -startsBeyond
		if !t.cut && b.steps[i] <= t.moat+2 {
			// Traces lead away from the void instead of running along it.
			s.ground += avoidCost
		}
	}
	return r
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
	r.search++
	r.visits, r.queue = r.visits[:0], r.queue[:0]
	for _, d := range directions {
		r.push(visit{cell: from, direction: d, from: -1})
	}
	for len(r.queue) > 0 {
		i := heap.Pop(&r.queue).(queued).visit
		v := r.visits[i]
		if v.arrived || v.from >= 0 && r.squares[v.cell].bundle >= 0 {
			if beside, ok := r.neighbors(v, lines); ok {
				return r.finish(v, lines, limit, beside)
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
	next := visit{cell: cell, direction: direction, from: from, turned: v.turned, cost: v.cost + 1}
	if turn != 0 {
		next.turned = turn
		next.cost += turnCost
	}
	s := &r.squares[cell]
	if r.isStart(cell, direction) {
		if !s.started {
			next.arrived = true
			next.cost += startCost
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
		if s.blocked || bend != 1 && bend != 5 || v.from < 0 || r.lines[s.bundle]+lines > r.limits[s.bundle] {
			return
		}
		next.cost += shared * s.length
	}
	r.push(next)
}

// neighbors returns the bundles beside the way that a search has found. It reports whether there is
// enough room between them and the bundle that the way starts or joins.
func (r *router) neighbors(end visit, lines int) (beside map[int]bool, ok bool) {
	bundle, total := len(r.lines), lines
	if !end.arrived {
		bundle = r.squares[end.cell].bundle
		total += r.lines[bundle]
	}
	beside = map[int]bool{}
	for v, steps := end, 0; ; v, steps = r.visits[v.from], steps+1 {
		if steps > 0 || end.arrived {
			for _, next := range r.next[v.cell] {
				if next < 0 || r.squares[next].bundle < 0 {
					continue
				}
				// Two parts of a bundle that meet are close together there.
				if other := r.squares[next].bundle; other != bundle || steps > 1 {
					beside[other] = true
				}
			}
		}
		if v.from < 0 {
			break
		}
	}
	if !end.arrived {
		// The whole bundle gets wider.
		maps.Copy(beside, r.beside[bundle])
	}
	for other := range beside {
		width := total
		if other != bundle {
			width = r.lines[other]
		}
		if total+width > r.widest {
			return nil, false
		}
	}
	return beside, true
}

// finish puts the way that a search has found on the board. beside holds the bundles beside it.
func (r *router) finish(end visit, lines, limit int, beside map[int]bool) (way []int, bundle int, ok bool) {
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
		bundle = len(r.lines)
		r.lines, r.limits = append(r.lines, 0), append(r.limits, limit)
		r.beside = append(r.beside, nil)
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
	r.lines[bundle] += lines
	r.beside[bundle] = beside
	for other := range beside {
		r.beside[other][bundle] = true
	}
	for i := 1; i < len(way); i++ {
		s := &r.squares[way[i]]
		s.bundle, s.next, s.direction = bundle, way[i-1], directions[i-1]
		length += 1 + s.ground
		s.length = length
		s.blocked = s.blocked || i >= len(way)-2
	}
	slices.Reverse(trunk)
	return append(trunk, way...), bundle, true
}
