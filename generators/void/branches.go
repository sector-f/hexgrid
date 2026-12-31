package void

import (
	"container/heap"
	"context"
	"math"
	"math/rand"
	"slices"

	"github.com/sector-f/hexgrid/internal/genutil"
)

// branch is a trace that starts at a junction on another trace. The void has no room for a trace to
// every pad, so these traces connect the others.
type branch struct {
	line []Point
	pad  pad
	// parent is the index of the trace from which this one branches off. The wires come first, and the
	// branches follow in their order.
	parent int
}

// The distances that a branch keeps from other things, in pitches.
const (
	// besideLine is the distance from a cell of a branch to the closest line. Between two cells, a
	// branch can come a bit closer.
	besideLine, besideLineBetween = 0.6, 0.45
	// besidePoint is the distance to the closest pad or junction.
	besidePoint = 0.8
	// newPadToLine and newPadToPoint are the same for a new pad, and newJunctionToPoint is the distance
	// from a new junction to the closest pad or junction.
	newPadToLine, newPadToPoint, newJunctionToPoint = 0.75, 1.8, 1.6
)

// brancher finds the ways of the branches between the traces that are already there.
type brancher struct {
	*board
	lines segments
	// points holds the pads and the junctions by the square of the canvas where they are.
	points map[area][]Point
	ground []float64
	// passed is the number of the last search that passed a cell in a direction.
	passed [][6]int
	search int
	visits []visit
	queue  queue
}

// branchOff connects pads that have no trace with the traces beside them. Fill sets how many of the
// possible branches it returns. They are always the first ones, so a higher value only adds branches.
func (p *picture) branchOff(ctx context.Context, lines [][][]Point, rng *rand.Rand) ([]branch, error) {
	b := &brancher{
		board: p.board, lines: segmentsOf(lines), points: map[area][]Point{},
		ground: make([]float64, len(p.board.cells)), passed: make([][6]int, len(p.board.cells)),
	}
	for i := range b.ground {
		b.ground[i] = p.o.Wander * rng.ExpFloat64()
	}
	connected := map[int]bool{}
	for i, w := range p.wires {
		connected[p.board.index[w.end()]] = true
		for _, line := range lines[i] {
			b.mark(line[len(line)-1])
		}
	}
	waiting := slices.DeleteFunc(slices.Clone(p.places), func(cell int) bool { return connected[cell] })
	// The order is random, so that a part of the branches spreads over the whole canvas.
	rng.Shuffle(len(waiting), func(i, j int) { waiting[i], waiting[j] = waiting[j], waiting[i] })

	var branches []branch
	// If a pad finds no trace, it can still find a later branch of another pad.
	const attempts = 2
	for range attempts {
		var failed []int
		for _, cell := range waiting {
			if err := genutil.CheckContext(ctx); err != nil {
				return nil, err
			}
			line, parent, ok := b.connect(cell)
			if !ok {
				failed = append(failed, cell)
				continue
			}
			b.lines.insert(line, len(p.wires)+len(branches))
			b.mark(line[0])
			b.mark(line[len(line)-1])
			branches = append(branches, branch{line: line, pad: randomPad(rng), parent: parent})
		}
		waiting = failed
	}
	return branches[:int(math.Round(p.o.Fill*float64(len(branches))))], nil
}

// mark adds a pad or a junction.
func (b *brancher) mark(p Point) { b.points[squareOf(p)] = append(b.points[squareOf(p)], p) }

// nearPoint reports whether a pad or a junction is closer to a place than a distance of at most 2.
func (b *brancher) nearPoint(at Point, distance float64) bool {
	square := squareOf(at)
	for x := square.x - 2; x <= square.x+2; x++ {
		for y := square.y - 2; y <= square.y+2; y++ {
			if slices.ContainsFunc(b.points[area{x, y}], func(p Point) bool { return apart(at, p) < distance }) {
				return true
			}
		}
	}
	return false
}

func (b *brancher) nearLine(at Point, distance float64) bool {
	return b.lines.anyNear(at, func(s segment) bool { return toSegment(at, s.a, s.b) < distance })
}

// free reports whether a branch can take the step between two neighboring cells.
func (b *brancher) free(from, to Point) bool {
	middle := between(from, to, 0.5)
	return !b.nearLine(to, besideLine) && !b.nearPoint(to, besidePoint) &&
		!b.nearLine(middle, besideLineBetween) && !b.nearPoint(middle, besidePoint)
}

func (b *brancher) push(v visit) {
	b.visits = append(b.visits, v)
	heap.Push(&b.queue, queued{visit: len(b.visits) - 1, cost: v.cost})
}

// connect returns the cheapest way from a junction to a pad, and the index of the trace at the junction.
func (b *brancher) connect(pad int) (line []Point, parent int, ok bool) {
	const (
		// highest is the highest cost of a branch.
		highest = 60
		// toVoid is how much of the way from the junction to the void counts.
		toVoid = 0.35
	)
	if b.nearLine(b.at[pad], newPadToLine) || b.nearPoint(b.at[pad], newPadToPoint) {
		return nil, 0, false
	}
	b.search++
	b.visits, b.queue = b.visits[:0], b.queue[:0]
	for d := range 6 {
		b.push(visit{cell: pad, direction: d, from: -1})
	}
	for len(b.queue) > 0 {
		i := heap.Pop(&b.queue).(queued).visit
		v := b.visits[i]
		if v.cost > highest {
			break
		}
		if v.arrived {
			last := b.visits[v.from].cell
			at, parent, _ := b.junction(b.at[last], b.step[v.direction])
			line = []Point{at}
			for j := v.from; j >= 0; j = b.visits[j].from {
				line = append(line, b.at[b.visits[j].cell])
			}
			return withoutFlatCorners(line), parent, true
		}
		if b.passed[v.cell][v.direction] == b.search {
			continue
		}
		b.passed[v.cell][v.direction] = b.search
		for turn := -1; turn <= 1; turn++ {
			// The turns alternate between right and left, as those of the router do.
			if turn == 0 || turn != v.turned && v.from >= 0 {
				b.advance(i, turn, toVoid)
			}
		}
	}
	return nil, 0, false
}

// advance goes one step on from a visit, after a turn by 60 degrees if turn is 1 or -1.
func (b *brancher) advance(from, turn int, toVoid float64) {
	v := b.visits[from]
	direction := (v.direction + turn + 6) % 6
	cell := b.next[v.cell][direction]
	const clear = 2 // the number of steps between the void and a branch
	if cell < 0 || b.steps[cell] <= clear {
		return
	}
	next := visit{cell: cell, direction: direction, from: from, turned: v.turned, cost: v.cost + 1}
	if turn != 0 {
		next.turned = turn
		next.cost += turnCost
	}
	if _, parent, ok := b.junction(b.at[v.cell], b.step[direction]); ok {
		next.arrived = true
		next.cost += toVoid * float64(b.steps[v.cell])
		b.push(next)
		return
	} else if parent >= 0 {
		return
	}
	if b.free(b.at[v.cell], b.at[cell]) {
		next.cost += b.ground[cell]
		b.push(next)
	}
}

// junction finds the first trace in the way of a step from a cell and returns its index, or -1 if there
// is none. It reports whether a branch can meet the trace there. From there to the void, the two have to
// run in a similar direction.
func (b *brancher) junction(from, step Point) (at Point, parent int, ok bool) {
	const (
		reach = 1.6
		// toCorner is the distance from a junction to the next corner of the trace.
		toCorner = 0.3
	)
	closest := reach
	parent = -1
	try := func(s segment) bool {
		distance, crosses := meets(from, step, s.a, s.b)
		if !crosses || distance >= closest {
			return false
		}
		closest, parent = distance, s.wire
		at = add(from, times(step, distance))
		// Every line starts at the void, so a branch that goes back to the void goes against its direction.
		// The two meet at an angle of 60 degrees.
		along := sub(s.b, s.a)
		similar := -dot(step, along) / (apart(s.a, s.b) * apart(step, Point{}))
		ok = math.Abs(similar-0.5) < 0.1 && apart(at, s.a) > toCorner && apart(at, s.b) > toCorner
		return false
	}
	b.lines.anyNear(from, try)
	b.lines.anyNear(add(from, step), try)
	return at, parent, ok && !b.nearPoint(at, newJunctionToPoint)
}

// withoutFlatCorners returns a line without the points between two parts with the same direction.
func withoutFlatCorners(line []Point) []Point {
	corners := line[:1:1]
	for i := 1; i < len(line)-1; i++ {
		if math.Abs(cross(sub(line[i], line[i-1]), sub(line[i+1], line[i]))) > 1e-6 {
			corners = append(corners, line[i])
		}
	}
	return append(corners, line[len(line)-1])
}
