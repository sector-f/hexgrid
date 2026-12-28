package void

import (
	"cmp"
	"math"
	"math/rand"
	"slices"
)

// padKind is what stands at the end of a trace.
type padKind int

const (
	noPad padKind = iota
	solidPad
	ringPad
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
	first, last             padKind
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
	kind := func() padKind {
		if rng.Float64() < 0.3 {
			return ringPad
		}
		return solidPad
	}
	var parts []part
	for i, w := range p.wires {
		for _, line := range lines[i] {
			color := func(at Point, strength float64) string { return p.wireColor(at, w, strength) }
			// The bundles of a breach keep their power, because it flows to the eclipse.
			if p.o.Drain > 0 && !p.breached[w.bundle] {
				color = d.fail(line, w).color
			}
			var own []part
			switch {
			case w.breach >= 0:
				// These lines cross the moat, and the eclipse continues them.
				own = p.thing.split(line, 0)
			case p.thing.overlaid:
				own = p.thing.split(line, p.thing.gap())
			default:
				// A trace can still cut a corner of the void.
				own = p.thing.split(line, 0)
			}
			for _, t := range own {
				t.wire, t.color = w, color
				if p.o.Drain > 0 && p.breached[w.bundle] && t.brokenFirst {
					// The thing has cut this part off from the power of its bundle.
					t.color = d.fail(line, w).color
				}
				if w.breach < 0 {
					if t.brokenFirst && p.thing.padded {
						t.first = kind()
					}
					if !t.brokenLast || p.thing.padded {
						t.last = kind()
					}
				}
				parts = append(parts, t)
			}
		}
	}
	return parts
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

// brokenEnd is an end of a part at the thing. The traces of a bundle end side by side.
type brokenEnd struct {
	part int
	// first reports whether it is the first point of the line.
	first bool
	at    Point
	// offset is the place of the trace in its bundle, measured across the bundle.
	offset float64
}

// inward returns the line of a part from the broken end to the other one.
func (e brokenEnd) inward(parts []part) []Point {
	line := slices.Clone(parts[e.part].line)
	if !e.first {
		slices.Reverse(line)
	}
	return line
}

// addPads makes room for the pads at the broken ends. The traces of a bundle are too close together
// for pads, so they leave it one after the other, like the teeth of a comb. addPads removes the
// parts that have no room for a pad.
func (p *picture) addPads(parts []part) []part {
	c := comb{parts: parts, room: p.o.padRoom(), removed: map[int]bool{}, thing: p.thing}
	c.aside = max(0.05, c.room+0.05-p.o.TraceSpacing/p.o.Pitch) / (math.Sqrt(3) / 2)
	for _, group := range brokenBundles(parts) {
		c.finish(group)
	}
	var kept []part
	for i, t := range parts {
		if !c.removed[i] {
			kept = append(kept, t)
		}
	}
	return kept
}

// brokenBundles returns the broken ends. Each group holds the ends of one bundle at one place, in
// order across the bundle.
func brokenBundles(parts []part) [][]brokenEnd {
	var ends []brokenEnd
	for i, t := range parts {
		if t.brokenFirst && t.first != noPad {
			ends = append(ends, brokenEnd{part: i, first: true, at: t.line[0]})
		}
		if t.brokenLast && t.last != noPad {
			ends = append(ends, brokenEnd{part: i, at: t.line[len(t.line)-1]})
		}
	}
	var groups [][]brokenEnd
	for len(ends) > 0 {
		group := ends[:1:1]
		ends = ends[1:]
		for k := 0; k < len(group); k++ {
			const close = 1.8
			var others []brokenEnd
			for _, e := range ends {
				if e.first == group[k].first && parts[e.part].wire.bundle == parts[group[k].part].wire.bundle && apart(e.at, group[k].at) < close {
					group = append(group, e)
				} else {
					others = append(others, e)
				}
			}
			ends = others
		}
		// The lines are parallel, so a line across the bundle shows their order.
		first := group[0].inward(parts)
		from, to := placeAt(first, 1), placeAt(first, 0.9)
		out := times(sub(to, from), 1/apart(to, from))
		for k, e := range group {
			line := parts[e.part].line
			closest := placeAt(line, distanceAlong(line, from))
			group[k].offset = dot(sub(closest, from), Point{X: -out.Y, Y: out.X})
		}
		slices.SortStableFunc(group, func(a, b brokenEnd) int { return cmp.Compare(a.offset, b.offset) })
		groups = append(groups, group)
	}
	return groups
}

// comb finds the places of the pads at the broken ends.
type comb struct {
	parts []part
	thing *thing
	// room is the distance that a line must keep from a pad, and aside is how far a trace goes to
	// the side before its pad.
	room, aside float64
	removed     map[int]bool
}

// finish ends the traces of a bundle at pads. The ones in the middle go the farthest.
func (c *comb) finish(group []brokenEnd) {
	middle := float64(len(group)-1) / 2
	order := make([]int, len(group))
	for i := range order {
		order[i] = i
	}
	fromMiddle := func(i int) float64 { return math.Abs(float64(i) - middle) }
	slices.SortStableFunc(order, func(a, b int) int { return cmp.Compare(fromMiddle(a), fromMiddle(b)) })
	// waiting holds the traces of the bundle that have no pad yet. They will end earlier.
	waiting := map[int]bool{}
	for _, e := range group {
		waiting[e.part] = true
	}
	near := c.near(group)
	for _, i := range order {
		e := group[i]
		side := cmp.Compare(float64(i), middle)
		line := c.place(e, side, near, waiting)
		if line == nil {
			c.removed[e.part] = true
		} else {
			if !e.first {
				slices.Reverse(line)
			}
			c.parts[e.part].line = line
		}
		delete(waiting, e.part)
	}
}

// reach is how far back from the thing a trace can end, in pitches.
const reach = 12

// near returns the indexes of the parts that can be in the way of a bundle.
func (c *comb) near(group []brokenEnd) []int {
	var near []int
	for i, t := range c.parts {
		if slices.ContainsFunc(group, func(e brokenEnd) bool { return toLine(e.at, t.line) < reach+2 }) {
			near = append(near, i)
		}
	}
	return near
}

// place returns the line of a trace from its new pad to its other end, or nil if there is no room.
// The trace leaves its bundle to the right if side is 1, or to the left if it is -1.
func (c *comb) place(e brokenEnd, side int, near []int, waiting map[int]bool) []Point {
	const step = 0.15
	line := e.inward(c.parts)
	total := lengthOf(line)
	for back := 0.0; back < min(reach, total-shortest); back += step {
		rest := section(line, back, total)
		if side != 0 {
			out := sub(rest[0], rest[1])
			pad := add(rest[0], toward(angleOf(out)+float64(side)*math.Pi/3, c.aside))
			if toLine(pad, rest) < 0.9*c.aside {
				// The trace has a corner here and would run into its own pad.
				continue
			}
			rest = append([]Point{pad}, rest...)
		}
		if c.free(rest, e, near, waiting) {
			return rest
		}
	}
	return nil
}

// free reports whether a line that starts at a pad touches nothing.
func (c *comb) free(line []Point, e brokenEnd, near []int, waiting map[int]bool) bool {
	pad := line[0]
	if c.thing.distance(pad) < c.thing.gap() || c.thing.covers(pad) {
		return false
	}
	// Only the first part of the line is new.
	start := line[:min(len(line), 4)]
	for _, i := range near {
		other := c.parts[i]
		if i == e.part || c.removed[i] {
			continue
		}
		if !waiting[i] && toLine(pad, other.line) < c.room {
			return false
		}
		for _, end := range []struct {
			kind padKind
			at   Point
		}{{other.first, other.line[0]}, {other.last, other.line[len(other.line)-1]}} {
			if end.kind == noPad || waiting[i] {
				continue
			}
			if apart(pad, end.at) < 2*ringRadius+0.05 || toLine(end.at, start) < c.room {
				return false
			}
		}
	}
	return true
}
