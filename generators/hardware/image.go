package hardware

import (
	"math"
	"math/rand"
)

// image is a drawing that several panels show together.
type image struct {
	p      *picture
	middle point
	// reach is the distance from the middle to the farthest corner of the canvas.
	reach float64
	lines []imageLine
	dots  []imageDot
}

type imageLine struct {
	look   look
	points []point
}

type imageDot struct {
	look look
	at   point
	size float64
}

func (m *image) line(k look, points ...point) { m.lines = append(m.lines, imageLine{k, points}) }

func (m *image) dot(k look, at point, size float64) {
	m.dots = append(m.dots, imageDot{k, at, size})
}

func (m *image) ring(k look, middle point, apothem float64) {
	m.line(k, m.p.wall.corners(middle, apothem)...)
}

func (m *image) band(k look, from, to float64) {
	for _, a := range m.p.lanes(from, to) {
		m.ring(k, m.middle, a)
	}
}

// look returns a look whose light gets weaker with the distance from the middle.
func (m *image) look(color string, far float64) look {
	return look{color: color, light: 0.97 * math.Exp(-far/(22*m.p.wall.unit))}
}

// side calls draw for each side of the hexagon at the given distance from the middle. draw gets the
// middle of the side, the direction away from the middle of the hexagon, and the one along the side.
func (m *image) side(apothem float64, draw func(at, out, along point)) {
	for i := range 6 {
		out := direction(m.p.wall.turn + float64(i)*sixth)
		draw(add(m.middle, mul(out, apothem)), out, across(out))
	}
}

// characters draws a ring of characters. size is the distance between two of their dots.
func (m *image) characters(k look, apothem, size float64, rng *rand.Rand) {
	const width = 4.1 // of a character with the space beside it
	m.side(apothem, func(at, out, along point) {
		count := math.Floor((apothem*toRadius - 4*size) / (width * size))
		for i := 0.0; i <= count; i++ {
			for _, d := range glyph(rng) {
				aside := (i-count/2)*width + d.X
				m.dot(k, add(at, add(mul(out, (d.Y+1.5)*size), mul(along, aside*size))), 0.44*size)
			}
		}
	})
}

// newSignal returns rings around a core. The seed composes a few rings, and they repeat up to the
// edge of the canvas in other colors.
func (p *picture) newSignal(m *image, rng *rand.Rand) {
	u, line := p.wall.unit, 0.045*p.wall.unit
	white := look{color: p.hot(p.colors[2], 0.8), light: 1}
	switch rng.Intn(3) {
	case 0:
		m.band(white, 0, 0.4*u)
		m.band(white, 0.62*u, 0.62*u+line)
	case 1:
		m.band(white, 0, 0.22*u)
		m.band(white, 0.36*u, 0.46*u)
		m.band(white, 0.62*u, 0.62*u+line)
	case 2:
		m.band(white, 0, 0.3*u)
		m.band(white, 0.5*u, 0.66*u)
	}

	const (
		band = iota
		characters
		thin
		double
		beads
		ticks
		blocks
	)
	// Every signal has a wide band and a ring of characters.
	elements := []int{characters, thin}
	others := []int{band, characters, thin, double, beads, ticks, blocks}
	for range 1 + rng.Intn(3) {
		elements = append(elements, others[rng.Intn(len(others))])
	}
	rng.Shuffle(len(elements), func(i, j int) { elements[i], elements[j] = elements[j], elements[i] })
	elements = append([]int{band}, elements...)
	type ring struct {
		kind, tone int
		width      float64
	}
	var rings []ring
	for i, kind := range elements {
		r := ring{kind: kind, tone: rng.Intn(2)}
		switch kind {
		case band:
			r.tone, r.width = 0, (0.2+0.3*rng.Float64())*u
			if i == 0 {
				r.width += 0.08 * u
			}
		case characters:
			r.width = (0.19 + 0.06*rng.Float64()) * u
			// The characters differ from the band inside them.
			r.tone = 1 + rng.Intn(2)
		case thin:
			r.width = line
		case double:
			r.width = 3 * line
		case beads:
			r.width = 0.07 * u
		case ticks:
			r.width = (0.14 + 0.12*rng.Float64()) * u
		case blocks:
			r.width = (0.1 + 0.08*rng.Float64()) * u
		}
		rings = append(rings, r)
	}

	order := rng.Perm(len(p.colors))
	gap, growth := (0.11+0.05*rng.Float64())*u, 1+0.08*rng.Float64()
	size := 1.0
	for a, turn := 0.92*u, 0; a < m.reach; turn++ {
		for _, r := range rings {
			k := m.look(p.colors[order[(turn+r.tone)%len(order)]], a)
			width := r.width * size
			switch r.kind {
			case band, thin:
				m.band(k, a, a+width)
			case double:
				m.band(k, a, a+line)
				m.band(k, a+width-line, a+width)
			case characters:
				m.characters(k, a+0.44*width/3.88, width/3.88, rng)
			case beads:
				m.side(a+width/2, func(at, _, along point) {
					count := math.Floor((a*toRadius - 2*width) / (1.6 * width))
					for i := 0.0; i <= count; i++ {
						m.dot(k, add(at, mul(along, (i-count/2)*1.6*width)), width/2)
					}
				})
			case ticks:
				m.side(a, func(at, out, along point) {
					count := math.Floor((a*toRadius - 0.1*u) / (0.07 * u))
					for i := 0.0; i <= count; i++ {
						from, length := add(at, mul(along, (i-count/2)*0.07*u)), width
						if math.Mod(i, 5) != math.Mod(math.Floor(count/2), 5) {
							length *= 0.55
						}
						m.line(k.wide(0.014*u), from, add(from, mul(out, length)))
					}
				})
			case blocks:
				m.blocks(k, a, width, rng)
			}
			a += width + gap*size
		}
		size *= growth
	}
}

// blocks draws a band that is broken into pieces of random lengths.
func (m *image) blocks(k look, apothem, width float64, rng *rand.Rand) {
	u := m.p.wall.unit
	lanes := m.p.lanes(0, width)
	m.side(apothem, func(at, out, along point) {
		end := apothem*toRadius/2 - 0.03*u
		for from := -end; from < end; {
			to := min(end, from+(0.12+0.6*rng.Float64())*u)
			if rng.Float64() < 0.75 {
				for _, lane := range lanes {
					start := add(at, mul(out, lane))
					m.line(k, add(start, mul(along, from)), add(start, mul(along, to)))
				}
			}
			from = to + 0.06*u
		}
	})
}

// newProcessor returns a processor whose buses fill the wall. All of its traces start at the
// processor or at one of its main buses.
func (p *picture) newProcessor(m *image, rng *rand.Rand) {
	u := p.wall.unit
	core, gap := (1.2+0.3*rng.Float64())*u, max(0.058*u, 2*p.o.TraceStrokeWidth)
	half := core * toRadius / 2 // of a side of the processor
	order := rng.Perm(len(p.colors))
	color := func(i int) string { return p.colors[order[i%len(order)]] }

	type chip struct {
		at      point
		apothem float64
		color   string
	}
	var chips []chip
	var holes []convex
	place := func(at point, apothem float64, color string) {
		area := p.wall.panel(at, apothem+0.03*u)
		for _, c := range chips {
			if dist(c.at, at) < (c.apothem+apothem)*toRadius {
				return
			}
		}
		chips, holes = append(chips, chip{at, apothem, color}), append(holes, area)
	}
	type trace struct {
		from, to point
		color    string
	}
	var traces []trace

	// A main bus leaves each side of the processor. It is as wide as that side.
	first, distance := (2.4+0.5*rng.Float64())*u, (2.2+0.9*rng.Float64())*u
	inner, outer := 0.3+0.15*rng.Float64(), 0.1
	for i := range 6 {
		out := direction(p.wall.turn + float64(i)*sixth)
		along := across(out)
		for aside := -half + 0.08*u; aside <= half-0.08*u; aside += gap {
			share := math.Abs(aside) / half
			if share > inner && share < inner+outer {
				continue
			}
			tone := color(0)
			if share > inner {
				tone = color(1)
			}
			from := add(m.middle, add(mul(out, core), mul(along, aside)))
			traces = append(traces, trace{from, add(from, mul(out, m.reach)), tone})
		}
		for far := first + 0.5*u*float64(i%2); far < m.reach; far += distance {
			place(add(m.middle, mul(out, far)), 0.46*u, color(0))
		}
	}
	// Between two main buses, smaller ones leave one of them and run beside the other.
	for i := range 6 {
		out, along := direction(p.wall.turn+float64(i)*sixth), direction(p.wall.turn+float64(i+1)*sixth)
		aside := across(out)
		if i%2 == 1 {
			out, along = along, out
			aside = mul(across(out), -1)
		}
		for far, bus := core+0.55*u, 0; far < m.reach; bus++ {
			lines, tone := 3+rng.Intn(6), color(2)
			switch rng.Intn(4) {
			case 0:
				tone = color(3)
			case 1:
				tone = color(1)
			}
			var middle point
			for k := range lines {
				from := add(m.middle, add(mul(out, far), mul(aside, half+0.02*u)))
				if k == lines/2 {
					middle = from
				}
				traces = append(traces, trace{from, add(from, mul(along, m.reach)), tone})
				far += gap * toRadius
			}
			for q := (1.1 + 1.3*rng.Float64()) * u; q < m.reach; q += (1.7 + 1.6*rng.Float64()) * u {
				place(add(middle, mul(along, q)), (0.17+0.02*float64(lines))*u, tone)
			}
			far += 0.24 * u
		}
	}

	for _, t := range traces {
		parts := []span{{0, 1}}
		for _, h := range holes {
			parts = h.cut(parts, t.from, t.to)
		}
		for _, s := range parts {
			a, b := between(t.from, t.to, s.from), between(t.from, t.to, s.to)
			m.line(m.look(t.color, dist(between(a, b, 0.5), m.middle)), a, b)
		}
	}
	for _, c := range chips {
		k := m.look(c.color, dist(c.at, m.middle))
		m.ring(k, c.at, c.apothem)
		m.ring(k, c.at, 0.86*c.apothem)
		k.color = p.hot(c.color, 0.6)
		m.dot(k, c.at, 0.46*c.apothem)
	}
	white := look{color: p.hot(p.colors[2], 0.8), light: 1}
	m.band(white, core-0.07*u, core)
	m.characters(look{color: color(2), light: 1}, 0.6*core+0.03*u, 0.075*u, rng)
	m.band(white, 0.5*core, 0.5*core+0.045*u)
	m.band(white, 0, 0.32*core)
}

// newImage returns the image of a kind, or nil if there is none.
func (p *picture) newImage(kind string, rng *rand.Rand) *image {
	draw := map[string]func(*image, *rand.Rand){ImageSignal: p.newSignal, ImageProcessor: p.newProcessor}[kind]
	if draw == nil {
		return nil
	}
	m := &image{p: p, middle: p.wall.focus}
	for _, x := range []float64{-p.o.Width / 2, p.o.Width / 2} {
		for _, y := range []float64{-p.o.Height / 2, p.o.Height / 2} {
			m.reach = max(m.reach, dist(m.middle, point{X: x, Y: y}))
		}
	}
	draw(m, rng)
	return m
}
