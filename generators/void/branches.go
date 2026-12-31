package void

import (
	"container/heap"
	"context"
	"math"
	"math/rand"
	"slices"

	"github.com/sector-f/hexgrid/internal/genutil"
)

// brancher connects the pads for which the void has no trace left. Their traces branch off from
// another trace at a junction, as in the breakout generator.
type brancher struct {
	*board
	lines segments
	// points are the pads and the junctions.
	points []Point
	ground []float64
}

const (
	// junctionRadius is the radius of the dot at a junction, in pitches.
	junctionRadius = 0.17
	// branchRoom is the distance between a branch and the other lines.
	branchRoom = 0.6
)

func (all segments) insert(line []Point) {
	for i := 1; i < len(line); i++ {
		s := segment{line[i-1], line[i], 0}
		last := area{math.MinInt, 0}
		for _, p := range s.places() {
			if at := squareOf(p); at != last {
				all[at] = append(all[at], s)
				last = at
			}
		}
	}
}

// branch returns the traces that branch off from the given ones.
func (p *picture) branch(ctx context.Context, lines [][][]Point, rng *rand.Rand) ([]part, error) {
	b := &brancher{board: p.board, lines: segmentsOf(lines), ground: make([]float64, len(p.board.cells))}
	for i := range b.ground {
		b.ground[i] = p.o.Wander * rng.ExpFloat64()
	}
	connected := map[int]bool{}
	for i, w := range p.wires {
		connected[p.board.index[w.end()]] = true
		for _, line := range lines[i] {
			b.points = append(b.points, line[len(line)-1])
		}
	}
	var waiting []int
	for _, pad := range p.allPads {
		if !connected[pad] {
			waiting = append(waiting, pad)
		}
	}
	color := func(at Point, strength float64) string {
		return p.wireColor(at, wire{bundle: -1, breach: -1}, strength)
	}
	var parts []part
	// A pad can fail at first and find a branch of another pad later.
	for range 3 {
		var failed []int
		for _, cell := range waiting {
			if err := genutil.CheckContext(ctx); err != nil {
				return nil, err
			}
			line := b.connect(cell)
			if line == nil {
				failed = append(failed, cell)
				continue
			}
			b.lines.insert(line)
			b.points = append(b.points, line[0], line[len(line)-1])
			end := solidPad
			if rng.Float64() < 0.3 {
				end = ringPad
			}
			parts = append(parts, part{line: line, wire: wire{bundle: -1, breach: -1}, color: color, first: pad{radius: junctionRadius}, last: end})
		}
		waiting = failed
	}
	return parts, nil
}

// free reports whether a branch can pass a place.
func (b *brancher) free(at Point, room float64) bool {
	if b.lines.anyNear(at, func(s segment) bool { return toSegment(at, s.a, s.b) < room }) {
		return false
	}
	return !slices.ContainsFunc(b.points, func(q Point) bool { return apart(at, q) < 0.8 })
}

// connect returns the line from a junction to a pad, or nil if there is none.
func (b *brancher) connect(pad int) []Point {
	const farthest = 60 // the highest cost of a branch
	if !b.free(b.at[pad], 0.75) || slices.ContainsFunc(b.points, func(q Point) bool { return apart(b.at[pad], q) < 1.8 }) {
		return nil
	}
	var visits []visit
	var open queue
	push := func(v visit) {
		visits = append(visits, v)
		heap.Push(&open, queued{visit: len(visits) - 1, cost: v.cost})
	}
	for d := range 6 {
		push(visit{cell: pad, direction: d, from: -1})
	}
	joints := map[int]Point{}
	passed := map[[2]int]bool{}
	for len(open) > 0 {
		i := heap.Pop(&open).(queued).visit
		v := visits[i]
		if v.cost > farthest {
			return nil
		}
		if v.arrived {
			line := []Point{joints[i]}
			for j := v.from; j >= 0; j = visits[j].from {
				line = append(line, b.at[visits[j].cell])
			}
			return straightened(line)
		}
		key := [2]int{v.cell, v.direction}
		if passed[key] {
			continue
		}
		passed[key] = true
		for turn := -1; turn <= 1; turn++ {
			if turn != 0 && (turn == v.turned || v.from < 0) {
				continue
			}
			next := visit{direction: (v.direction + turn + 6) % 6, from: i, turned: v.turned, cost: v.cost + 1}
			if turn != 0 {
				next.turned = turn
				next.cost += turnCost
			}
			next.cell = b.next[v.cell][next.direction]
			if next.cell < 0 || b.steps[next.cell] <= 2 {
				continue
			}
			if at, ok := b.junction(b.at[v.cell], b.step[next.direction]); ok {
				if v.from >= 0 {
					next.arrived = true
					next.cost += 0.35 * float64(b.steps[v.cell])
					push(next)
					joints[len(visits)-1] = at
				}
				continue
			}
			here := b.at[next.cell]
			if b.free(here, branchRoom) && b.free(between(b.at[v.cell], here, 0.5), 0.45) {
				next.cost += b.ground[next.cell]
				push(next)
			}
		}
	}
	return nil
}

// junction returns the place where a step from a cell meets another trace. The two run in a similar
// direction from there to the void.
func (b *brancher) junction(from, step Point) (Point, bool) {
	const reach = 1.6
	closest, ok := reach, false
	try := func(s segment) bool {
		along := sub(s.b, s.a)
		length := apart(s.a, s.b)
		turn := cross(step, along)
		if length < 1e-9 || math.Abs(turn) < 1e-9 {
			return false
		}
		off := sub(s.a, from)
		at, on := cross(off, along)/turn, cross(off, step)/turn
		if at <= 0 || at >= closest || on < 0 || on > 1 {
			return false
		}
		// The lines lead away from the void, so a step toward the void goes against them.
		angle := -dot(step, along) / (length * apart(step, Point{}))
		closest, ok = at, angle > 0.4 && angle < 0.6 && on*length > 0.3 && (1-on)*length > 0.3
		return false
	}
	b.lines.anyNear(from, try)
	b.lines.anyNear(add(from, step), try)
	if !ok {
		return Point{}, false
	}
	at := add(from, times(step, closest))
	return at, !slices.ContainsFunc(b.points, func(q Point) bool { return apart(at, q) < 1.6 })
}

// straightened returns a line without the points that lie between two others in a straight line.
func straightened(line []Point) []Point {
	result := line[:1:1]
	for i := 1; i < len(line)-1; i++ {
		if math.Abs(cross(sub(line[i], result[len(result)-1]), sub(line[i+1], line[i]))) > 1e-6 {
			result = append(result, line[i])
		}
	}
	return append(result, line[len(line)-1])
}
