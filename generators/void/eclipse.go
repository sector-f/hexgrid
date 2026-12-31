package void

import (
	"cmp"
	"math"
	"math/rand"
	"slices"
)

// eclipse is a dark disc. Two bright circles surround it, and partial circles farther out form a
// crescent on the side from which the light comes.
type eclipse struct {
	center Point
	radius float64
	// light is the direction in which the crescent is widest, as an angle.
	light float64
	rings []ring
	// breaches are the bundles that reach the rings. turn is 1 if they run clockwise around the
	// disc, and -1 if they run the other way.
	breaches []breach
	turn     float64
}

// ring is one of the circles.
type ring struct {
	radius float64
	color  ink
	// whole reports whether the ring has no gaps. arcs are its parts if it has some.
	whole bool
	arcs  []span
	// contacts are the angles at which traces start at the ring.
	contacts []float64
}

// span is a range of angles.
type span struct{ from, to float64 }

func (s span) contains(angle float64) bool {
	const turn = 2 * math.Pi
	return math.Mod(math.Mod(angle-s.from, turn)+turn, turn) <= s.to-s.from
}

// breach is a bundle that crosses the empty area.
type breach struct {
	// from is a place in the disc, and direction leads from there to the edge of the canvas.
	from      Point
	direction int
	lines     int
}

// plug is the place at which a line of a breach reaches the outermost ring, and the direction in
// which it goes on.
type plug struct {
	at, heading Point
	breach      int
}

// ringSpace is the distance between two neighboring rings.
const ringSpace = 0.55

// besideArc is the room that a trace needs beside the pad at the end of an arc.
const besideArc = 0.4

func (p *picture) newEclipse(center Point, radius float64, rng *rand.Rand) *eclipse {
	e := &eclipse{center: center, radius: radius, light: 2 * math.Pi * rng.Float64(), turn: 1}
	if rng.Intn(2) == 0 {
		e.turn = -1
	}
	// A small disc has no room for all of the rings.
	const smallest = 1 // the radius that the innermost ring has at least
	count := min(max(8, int(0.44*radius)), int((radius-0.15-smallest)/ringSpace)+1)
	for k := range count {
		r := ring{radius: radius - 0.15 - float64(count-1-k)*ringSpace, color: p.inks.hot(0.6), whole: k <= 1}
		if !r.whole {
			// The outer rings are shorter, so that together they form a crescent.
			out := float64(k) / float64(count)
			r.color = p.inks.background.mix(p.inks.accent, 1.15-0.55*out)
			half := min(0.97, (1-0.72*out)*(0.85+0.25*rng.Float64())) * math.Pi
			r.arcs = e.divide(e.light-half, e.light+half, r.radius, rng)
		}
		e.rings = append(e.rings, r)
	}
	return e
}

// divide splits a range of angles into random parts with small gaps between them.
func (e *eclipse) divide(from, to, radius float64, rng *rand.Rand) []span {
	const gap, shortest = 1.2, 4.0
	var arcs []span
	for from < to {
		end := min(to, from+0.5+2.2*rng.Float64())
		if (to-end)*radius < shortest {
			end = to
		}
		arcs = append(arcs, span{from, end})
		from = end + gap/radius
	}
	return arcs
}

// facing returns how much a place faces the light, from 0 to 1.
func (e *eclipse) facing(p Point) float64 {
	return 0.5 + 0.5*math.Cos(angleOf(sub(p, e.center))-e.light)
}

// brightness is that of the light that falls on the traces.
func (e *eclipse) brightness(p Point) float64 { return 0.45 + 0.55*smooth(e.facing(p), 0.15, 0.9) }

// open chooses where the bundles of count breaches come from. The first ones are far apart and
// prefer the bright side, so that the other side stays thin.
func (e *eclipse) open(b *board, count int, rng *rand.Rand) {
	first := rng.Intn(2)
	directions := []int{0, 1, 2, 3, 4, 5}
	facing := func(d int) float64 { return e.facing(add(e.center, b.step[d])) }
	slices.SortStableFunc(directions, func(x, y int) int {
		return cmp.Or(cmp.Compare((x+first)%2, (y+first)%2), cmp.Compare(facing(y), facing(x)))
	})
	for _, d := range directions {
		// The bundle passes beside the center, so that it meets the rings at a flat angle.
		aside := toward(angleOf(b.step[d])-e.turn*math.Pi/2, e.radius*(0.56+0.07*rng.Float64()))
		lines := min(3+rng.Intn(3), len(e.rings)-4)
		// The bundle has to come from where the other traces come from.
		if len(e.breaches) < count && dot(b.step[d], b.flow.heading) < 0.1 {
			e.breaches = append(e.breaches, breach{from: add(e.center, aside), direction: d, lines: lines})
		}
	}
}

// arrive returns the place at which a line reaches a ring.
func (e *eclipse) arrive(p plug, radius float64) (Point, bool) {
	from := sub(p.at, e.center)
	along := dot(from, p.heading)
	inside := along*along - (dot(from, from) - radius*radius)
	if inside < 0 {
		return Point{}, false
	}
	return add(p.at, times(p.heading, -along-math.Sqrt(inside))), true
}

// attach returns a line that starts at the outermost ring in its way instead of at the edge of the
// disc. Where the crescent is thin, the line starts closer to the middle. If touch is
// true, the ring closes its gap there.
func (e *eclipse) attach(line []Point, touch bool) []Point {
	back := times(sub(line[0], line[1]), 1/apart(line[0], line[1]))
	for k := len(e.rings) - 1; k >= 0; k-- {
		r := &e.rings[k]
		at, ok := e.arrive(plug{at: line[0], heading: back}, r.radius)
		if !ok {
			break
		}
		angle := e.light + math.Remainder(angleOf(sub(at, e.center))-e.light, 2*math.Pi)
		if r.whole || angle > r.arcs[0].from-besideArc/r.radius && angle < r.arcs[len(r.arcs)-1].to+besideArc/r.radius {
			if touch {
				r.contacts = append(r.contacts, angle)
			}
			return append([]Point{at}, line[1:]...)
		}
	}
	return line
}

// joined returns the arcs of the ring without the gaps in which a trace starts.
func (r ring) joined() []span {
	arcs := slices.Clone(r.arcs)
	for _, c := range r.contacts {
		arcs[0].from = min(arcs[0].from, c)
		arcs[len(arcs)-1].to = max(arcs[len(arcs)-1].to, c)
	}
	joined := arcs[:1]
	for _, next := range arcs[1:] {
		last := &joined[len(joined)-1]
		if slices.ContainsFunc(r.contacts, func(c float64) bool {
			return c > last.to-besideArc/r.radius && c < next.from+besideArc/r.radius
		}) {
			last.to = next.to
		} else {
			joined = append(joined, next)
		}
	}
	return joined
}

// draw returns the lines of the eclipse. The lines of the breaches turn into the inner rings and
// run around the disc, and the arcs make room for them.
func (e *eclipse) draw(c inks, plugs []plug, rng *rand.Rand) []strand {
	const margin = 1.2
	blocked := make([][]span, len(e.rings))
	block := func(k int, from, to float64) {
		room := margin / e.rings[k].radius
		blocked[k] = append(blocked[k], span{min(from, to) - room, max(from, to) + room})
	}
	groups := make([][]plug, len(e.breaches))
	for _, p := range plugs {
		groups[p.breach] = append(groups[p.breach], p)
	}
	// entries are the angles at which the bundles arrive.
	var entries []float64
	for _, group := range groups {
		if len(group) > 0 {
			entries = append(entries, angleOf(sub(group[0].at, e.center)))
		}
	}
	var strands []strand
	for _, group := range groups {
		if len(group) == 0 {
			continue
		}
		start := angleOf(sub(group[0].at, e.center))
		// A bundle ends before the place at which the next one arrives.
		longest := 1.85
		for _, entry := range entries {
			if ahead := math.Mod(e.turn*(entry-start)+4*math.Pi, 2*math.Pi); ahead > 1e-6 {
				longest = min(longest, ahead-0.3)
			}
		}
		// The line that is farthest ahead takes the outermost ring, so that none of them cross.
		ahead := func(p plug) float64 {
			return math.Remainder(e.turn*(angleOf(sub(p.at, e.center))-start), 2*math.Pi)
		}
		slices.SortFunc(group, func(x, y plug) int { return cmp.Compare(ahead(x), ahead(y)) })
		for i, p := range group {
			k := 2 + i
			at, ok := e.arrive(p, e.rings[k].radius)
			if !ok {
				continue
			}
			from := angleOf(sub(at, e.center))
			to := from + e.turn*longest*(0.4+0.6*rng.Float64())
			strands = append(strands, strand{
				points: append([]Point{p.at}, arc(e.center, e.rings[k].radius, from, to)...),
				color:  c.background.mix(c.hot(0.5), 1.1), padEnd: true, pad: 0.27,
			})
			block(k, from, to)
			// The line crosses the rings farther out on its way.
			for outer := k + 1; outer < len(e.rings); outer++ {
				if q, ok := e.arrive(p, e.rings[outer].radius); ok {
					angle := angleOf(sub(q, e.center))
					block(outer, angle, angle)
				}
			}
		}
	}
	for k, r := range e.rings {
		if r.whole {
			strands = append(strands, strand{points: arc(e.center, r.radius, 0, 2*math.Pi), color: r.color})
			continue
		}
		for _, s := range r.joined() {
			for _, free := range s.without(blocked[k], 1/r.radius) {
				strands = append(strands, strand{points: arc(e.center, r.radius, free.from, free.to), color: r.color, padStart: true, padEnd: true, pad: 0.22})
			}
		}
	}
	return strands
}

// without returns the parts of s outside of the blocked ranges. It leaves out parts that are
// shorter than shortest.
func (s span) without(blocked []span, shortest float64) []span {
	const step = 0.005
	var free []span
	from, open := 0.0, false
	finish := func(to float64) {
		if open && to-from > shortest {
			free = append(free, span{from, to})
		}
		open = false
	}
	for angle := s.from; angle < s.to; angle += step {
		if slices.ContainsFunc(blocked, func(b span) bool { return b.contains(angle) }) {
			finish(angle - step)
		} else if !open {
			from, open = angle, true
		}
	}
	finish(s.to)
	return free
}

func (e *eclipse) disc() []Point {
	outline := arc(e.center, e.radius, 0, 2*math.Pi)
	return outline[:len(outline)-1]
}
