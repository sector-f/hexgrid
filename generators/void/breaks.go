package void

import (
	"math"
	"math/rand"
	"slices"
)

// pad is what stands at the end of a trace. There is none if the radius is 0.
type pad struct {
	radius float64
	ring   bool
	// junction reports that the pad only marks the place where a trace branches off from another one.
	junction bool
}

var (
	solidPad = pad{radius: dotRadius}
	ringPad  = pad{radius: ringRadius, ring: true}
	// junctionPad is the dot where a trace branches off from another one.
	junctionPad = pad{radius: 0.17, junction: true}
)

// part is a part of a trace that the thing in the void has left, or the whole trace.
type part struct {
	line []Point
	wire wire
	// color returns the color at a place. strength is 1 for the usual color.
	color func(at Point, strength float64) string
	// brokenFirst and brokenLast report whether the thing has broken the trace at the first or the
	// last point of the line, and first and last are the pads there.
	brokenFirst, brokenLast bool
	first, last             pad
}

// randomPad returns a solid pad or a ring.
func randomPad(rng *rand.Rand) pad {
	if rng.Float64() < 0.3 {
		return ringPad
	}
	return solidPad
}

const (
	// shortest is the length of the shortest part that the picture shows. A shorter one looks like
	// dirt.
	shortest = 1.2
	// shortestRest is the same for the parts behind the thing, which have lost their connection.
	shortestRest = 5
)

// breakUp returns the parts of all traces. If the board is laid out as if there were no thing, the
// thing breaks the traces in its way.
func (p *picture) breakUp(lines [][][]Point, rng *rand.Rand) []part {
	d := newDrain(p, stageRand(*p.o.Seed, stageDrain))
	newPad := func() pad { return randomPad(rng) }
	// failures holds where each line loses its power, for the ones that branch off from it.
	var failures []failure
	var parts []part
	for i, w := range p.wires {
		for _, line := range lines[i] {
			_, isCorner := p.cornerOf(w)
			if p.isBorder(w) && !isCorner {
				// The cells beside the edge do not lie in a straight line, but the edge does.
				line = extended(line)
			}
			color := func(at Point, strength float64) string { return p.wireColor(at, w, strength) }
			// The bundles of a breach keep their power, because it flows to the eclipse.
			if p.o.Drain > 0 && !p.breached[w.bundle] {
				f := d.fail(line, w)
				failures = append(failures, f)
				color = f.color
			}
			var own []part
			switch {
			case w.breach >= 0:
				// These lines cross the moat, and the eclipse continues them.
				own = p.thing.split(line, 0)
			case isCorner:
				// The line already starts or ends exactly at the corner.
				own = []part{{line: line, brokenFirst: w.fromCorner, brokenLast: !w.fromCorner}}
			case p.thing.overlaid:
				own = p.thing.split(line, p.thing.gap())
			default:
				own = p.thing.split(line, p.thing.edge())
			}
			if p.thing.emits && len(own) > 0 && !isCorner {
				if attached, ok := p.thing.attach(own[0].line, true); ok {
					own[0].line = attached
				}
			}
			for _, t := range own {
				t.wire, t.color = w, color
				if p.breached[w.bundle] && t.brokenFirst {
					// The thing has cut this part off from the breach.
					cutOff := w
					cutOff.bundle = -1
					t.color = func(at Point, strength float64) string { return p.wireColor(at, cutOff, strength) }
					if p.o.Drain > 0 {
						t.color = d.fail(line, w).color
					}
				}
				// Every end uses its random numbers, so that the ending does not change the other pads.
				first, last := newPad(), newPad()
				if w.breach < 0 {
					if t.brokenFirst && p.thing.padded {
						t.first = first
					}
					if !t.brokenLast || p.thing.padded {
						t.last = last
					}
				}
				parts = append(parts, t)
			}
		}
	}
	for _, b := range p.branches {
		w := wire{bundle: -1, breach: -1}
		t := part{line: b.line, wire: w, first: junctionPad, last: b.pad}
		t.color = func(at Point, strength float64) string { return p.wireColor(at, w, strength) }
		if p.o.Drain > 0 {
			// Every wire has one line here, because there are no breaches.
			f := d.failBranch(b.line, failures[b.parent])
			failures = append(failures, f)
			t.color = f.color
		}
		parts = append(parts, t)
	}
	return parts
}

// extension is how far a trace goes on at most until it meets the edge of the empty area.
const extension = 2.5

// extended returns a line that goes on in a straight line after its end.
func extended(line []Point) []Point {
	end := line[len(line)-1]
	heading := sub(end, line[len(line)-2])
	return append(slices.Clone(line), add(end, times(heading, extension/apart(heading, Point{}))))
}

// isBorder reports whether a wire ends at the row of pads around the empty area.
func (p *picture) isBorder(w wire) bool {
	return p.thing.bordered && w.breach < 0 && p.board.steps[p.board.index[w.end()]] == p.thing.moat
}

// cornerOf returns the corner of the empty area where a wire starts or where its pad stands, if there is one.
func (p *picture) cornerOf(w wire) (corner Point, ok bool) {
	if w.breach >= 0 || p.thing.emits && !w.fromCorner {
		return Point{}, false
	}
	if w.fromCorner {
		return p.thing.corners[w.start], true
	}
	corner, ok = p.thing.corners[p.board.index[w.end()]]
	return corner, ok
}

// arrivals returns the headings with which a trace can reach a corner.
func (p *picture) arrivals(w wire) []Point {
	var headings []Point
	for _, d := range p.board.cornerExits(p.thing, p.board.index[w.end()]) {
		step := p.board.step[d]
		headings = append(headings, times(step, -1/apart(step, Point{})))
	}
	return headings
}

// aimed returns a line that ends exactly at a target instead of near it. The line leaves its old way
// as late as possible, with a bend by 60 degrees, and arrives with one of the given headings. If there
// is no such way, the whole line moves.
func aimed(line []Point, target Point, headings []Point) []Point {
	// least is the length of the shortest straight part, and beyond is how far a part can go on
	// before it bends.
	const least, beyond = 0.3, 4
	for i := len(line) - 1; i > 0; i-- {
		from, length := line[i-1], apart(line[i-1], line[i])
		if length == 0 {
			continue
		}
		along := times(sub(line[i], from), 1/length)
		ahead := sub(target, from)
		if math.Abs(cross(along, ahead)) < 1e-9 && dot(along, ahead) > least {
			return append(slices.Clone(line[:i]), target)
		}
		var best []Point
		shortest := math.Inf(1)
		for _, heading := range headings {
			turn := cross(along, heading)
			if math.Abs(turn) < 0.1 || dot(along, heading) < 0.4 {
				continue
			}
			before := cross(ahead, heading) / turn
			bend := add(from, times(along, before))
			after := dot(sub(target, bend), heading)
			if before > least && before < length+beyond && after > least && after < shortest {
				best, shortest = append(slices.Clone(line[:i]), bend, target), after
			}
		}
		if best != nil {
			return best
		}
	}
	off := sub(target, line[len(line)-1])
	moved := make([]Point, len(line))
	for i, p := range line {
		moved[i] = add(p, off)
	}
	return moved
}

// reaches reports whether the line of a wire ends or starts at its corner and touches the empty area nowhere
// else.
func (p *picture) reaches(line []Point, w wire) bool {
	corner, _ := p.cornerOf(w)
	if w.fromCorner {
		line = slices.Clone(line)
		slices.Reverse(line)
	}
	if apart(line[len(line)-1], corner) > 1e-6 {
		return false
	}
	const tolerance = 0.01
	parts := p.thing.split(line, p.thing.edge()-tolerance)
	return len(parts) > 0 && lengthOf(parts[0].line) > lengthOf(line)-tolerance
}

// meetsEdge returns the place where a trace of the border meets the edge of the empty area. A trace runs
// beside its cells if it belongs to a bundle, so it can pass a corner of the area and miss the edge.
func (p *picture) meetsEdge(line []Point) (at Point, ok bool) {
	parts := p.thing.split(extended(line), p.thing.edge())
	if len(parts) == 0 || !parts[0].brokenLast {
		return Point{}, false
	}
	return parts[0].line[len(parts[0].line)-1], true
}

// split returns the parts of a line that keep a distance from the thing.
func (t *thing) split(line []Point, gap float64) []part {
	const step = 0.1
	broken := func(at float64) bool {
		p := placeAt(line, at)
		return t.distance(p) < gap || t.covers(p)
	}
	total := lengthOf(line)
	var parts []part
	from, isBroken, brokenFirst := 0.0, broken(0), false
	finish := func(to float64, brokenLast bool) {
		least := shortest
		if brokenFirst {
			least = shortestRest
		}
		if to-from >= least {
			parts = append(parts, part{line: section(line, from, to), brokenFirst: brokenFirst, brokenLast: brokenLast})
		}
	}
	for at := 0.0; at < total; {
		// Nothing can change before the line has come this close to the thing.
		next := min(total, at+max(step, t.distance(placeAt(line, at))-max(gap, lineRoom)))
		if broken(next) != isBroken {
			low, high := at, next
			for high-low > 1e-6 {
				if middle := (low + high) / 2; broken(middle) == isBroken {
					low = middle
				} else {
					high = middle
				}
			}
			if isBroken {
				from, brokenFirst = high, true
			} else {
				finish(low, true)
			}
			isBroken = !isBroken
		}
		at = next
	}
	if !isBroken {
		finish(total, false)
	}
	return parts
}

// brokenEnd is an end of a part at the thing.
type brokenEnd struct {
	part, bundle int
	at           Point
	pad          *pad
}

// sizePads chooses the size of the pads at the broken ends. The traces of a bundle are closer together
// than a normal pad is wide, so their pads are smaller.
func (p *picture) sizePads(parts []part) {
	var ends []brokenEnd
	for i := range parts {
		t := &parts[i]
		if t.brokenFirst {
			ends = append(ends, brokenEnd{i, t.wire.bundle, t.line[0], &t.first})
		}
		if t.brokenLast {
			ends = append(ends, brokenEnd{i, t.wire.bundle, t.line[len(t.line)-1], &t.last})
		}
	}
	fitting := make([]pad, len(ends))
	for i, e := range ends {
		fitting[i] = p.padWithRoom(*e.pad, e.at, parts, e.part)
	}
	for i, e := range ends {
		*e.pad = fitting[i]
		for j, other := range ends {
			// The outer traces of a bundle have more room, but their pads look like the other ones.
			const close = 1
			if other.bundle == e.bundle && fitting[j].radius < e.pad.radius && apart(e.at, other.at) < close {
				*e.pad = pad{radius: fitting[j].radius}
			}
		}
	}
}

// padWithRoom returns a pad for the end of a part that touches no other part. The pad is the given one
// if there is room for it.
func (p *picture) padWithRoom(usual pad, at Point, parts []part, own int) pad {
	room := math.Inf(1)
	for i, other := range parts {
		if i == own {
			continue
		}
		// Another pad can need the other half of the distance.
		const share = 0.45
		clear := toLine(at, other.line)
		room = min(room, max(share*clear, clear-0.05-0.5*p.o.TraceStrokeWidth/p.o.Pitch))
		if other.brokenFirst {
			room = min(room, share*apart(at, other.line[0]))
		}
		if other.brokenLast {
			room = min(room, share*apart(at, other.line[len(other.line)-1]))
		}
		if !other.brokenLast && other.last.radius > 0 {
			room = min(room, apart(at, other.line[len(other.line)-1])-other.last.radius-0.05)
		}
	}
	if room >= usual.radius {
		return usual
	}
	return pad{radius: min(dotRadius, max(0, room))}
}
