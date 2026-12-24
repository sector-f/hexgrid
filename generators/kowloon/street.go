package kowloon

import "github.com/sector-f/hexgrid"

// These distances from the wall divide the street. The pavement ends at kerb, and the
// one on the other side starts at across.
const (
	kerb   = 9
	middle = 27
	across = 45
	// The vans of the two lanes start here.
	nearLane = 15
	farLane  = 32

	vanLength, vanWidth, vanHeight = 15, 7, 10
	stallLength, stallWidth        = 10, 6
	crossingWidth                  = 11
)

// onY reports whether the wall beside a point of the ground faces y.
func (t *town) onY(p v3) bool {
	d, _ := t.dist(p.x, p.y)
	e, _ := t.dist(p.x+1, p.y)
	return d == e
}

// straight reports whether the road is straight beside p from one distance along it
// to another. at is how far p is from the walls.
func (t *town) straight(p v3, at, from, to int) bool {
	onY := t.onY(p)
	for _, d := range []int{kerb, middle, across} {
		for _, a := range []int{from, to} {
			q := v3{p.x + a, p.y + d - at, 0}
			if !onY {
				q = v3{p.x + d - at, p.y + a, 0}
			}
			if e, _ := t.dist(q.x, q.y); e != d || t.onY(q) != onY {
				return false
			}
		}
	}
	return true
}

// spotOn returns a side at a point of the ground whose a runs along the road.
func (t *town) spotOn(p v3) side { return side{s: t.space, o: p, onY: t.onY(p)} }

// area returns an area of the ground beside a point.
func (w side) area(a0, a1, b0, b1 int) rect {
	p, q := w.p(a0, b0, 0), w.p(a1, b1, 0)
	return rect{p.x, p.y, q.x, q.y}
}

// addTraffic puts a zebra crossing and two vans on the road. The vans are in
// different lanes and drive in opposite directions.
func (t *town) addTraffic() {
	var crossings, near, far []v3
	for v := -t.h; v <= t.h; v++ {
		for c := -t.w; c <= t.w; c++ {
			if (c+v)&1 != 0 {
				continue
			}
			x, y := (c-t.c0+v-t.v0)>>1, (v-t.v0-c+t.c0)>>1
			p := v3{x, y, 0}
			switch d, _ := t.dist(x, y); d {
			case middle:
				w := t.spotOn(p)
				if t.seen(p, 12) && t.straight(p, middle, -1, crossingWidth+1) && !t.isUsed(w.area(0, crossingWidth, kerb-middle, across-middle)) {
					crossings = append(crossings, p)
				}
			case nearLane, farLane:
				w := t.spotOn(p)
				// The whole van must be on the canvas, and nothing may hide it.
				if !t.seen(w.p(vanLength, vanWidth, 0), 2) || !t.seen(w.p(0, 0, vanHeight), 2) ||
					!t.seen(w.p(vanLength, 0, 0), 2) || !t.seen(w.p(0, vanWidth, 0), 2) ||
					!t.straight(p, d, -3, vanLength+3) || t.isUsed(w.area(-2, vanLength+2, -2, vanWidth+2)) ||
					nearAny(w.vanShape(), t.traffic, -3) {
					continue
				}
				if d == nearLane {
					near = append(near, p)
				} else {
					far = append(far, p)
				}
			}
		}
	}
	// Traffic keeps to the left, also in a mirrored picture.
	toward := func(w side, near bool) bool { return (w.onY == near) != t.mirrored }
	choose := func(ps []v3) (side, bool) {
		if len(ps) == 0 {
			return side{}, false
		}
		return t.spotOn(ps[t.rng.Intn(len(ps))]), true
	}
	type layout struct {
		vans     []side
		towards  []bool
		crossing *side
	}
	var best layout
	bestScore := -1
	for try := 0; try < 400 && bestScore < 3; try++ {
		var l layout
		if w, ok := choose(near); ok {
			l.vans, l.towards = append(l.vans, w), append(l.towards, toward(w, true))
		}
		if w, ok := choose(far); ok {
			front := toward(w, false)
			if len(l.vans) == 0 || front != l.towards[0] && !w.vanShape().near(l.vans[0].vanShape(), 0) {
				l.vans, l.towards = append(l.vans, w), append(l.towards, front)
			}
		}
		if w, ok := choose(crossings); ok {
			free := true
			area := w.area(-2, crossingWidth+2, kerb-middle, across-middle)
			zebra := w.shape(0, crossingWidth, kerb+3-middle, across-3-middle, 0, 0)
			for _, v := range l.vans {
				free = free && !area.overlaps(v.area(-1, vanLength+1, 0, vanWidth)) && !zebra.near(v.vanShape(), -4)
			}
			if free {
				l.crossing = &w
			}
		}
		score := len(l.vans)
		if l.crossing != nil {
			score++
		}
		if score > bestScore {
			best, bestScore = l, score
		}
	}
	for i, w := range best.vans {
		t.keep(w.area(-2, vanLength+2, -2, vanWidth+2))
		t.traffic = append(t.traffic, w.vanShape())
		t.vans = append(t.vans, van{w, best.towards[i]})
		t.drawVan(w, best.towards[i])
	}
	if best.crossing != nil {
		p := best.crossing.o
		t.crossing = &p
		t.keep(best.crossing.area(-2, crossingWidth+2, kerb+3-middle, across-3-middle))
	}
}

// van is a van on the road.
type van struct {
	side
	// toward reports whether it drives toward the viewer.
	toward bool
}

func (w side) vanShape() shape { return w.shape(0, vanLength, 0, vanWidth, 0, vanHeight) }

// addProps puts stalls, crates, and lampposts on the pavements.
func (t *town) addProps() {
	const stall, crates, post = 0, 1, 2
	limits := [...]int{stall: 5, crates: 5, post: 2}
	// A large canvas has room for more.
	for i := range limits {
		limits[i] = limits[i] * max(2, 2*t.w*t.h/(64*155)) / 2
	}
	var counts [len(limits)]int
	for range 3000 * limits[post] {
		c, v := t.rng.Intn(2*t.w)-t.w, t.rng.Intn(2*t.h)-t.h
		v += (c + v) & 1
		x, y := (c-t.c0+v-t.v0)>>1, (v-t.v0-c+t.c0)>>1
		if t.keepOff != nil && t.keepOff(x, y) {
			continue
		}
		d, _ := t.dist(x, y)
		w := t.spotOn(v3{x, y, 0})
		var long, wide, tall, kind int
		switch {
		case counts[stall] < limits[stall] && (d == kerb-5 || t.road && d == across+3):
			long, wide, tall, kind = stallLength, stallWidth, 10, stall
		case counts[crates] < limits[crates] && (d == 2 || t.road && d == across+4):
			long, wide, tall, kind = 5, 5, 8, crates
		case counts[post] < limits[post] && d == kerb-1:
			long, wide, tall, kind = 2, 2, 27, post
		default:
			continue
		}
		q := w.p(long, 0, 0)
		if end, _ := t.dist(q.x, q.y); end != d || !t.seen(w.p(long/2, wide/2, 0), 3) || t.isUsed(w.area(-2, long+2, -2, wide+2)) {
			continue
		}
		if kind != post && !t.isEmpty(w.p(0, 0, 0), w.p(long, wide, tall)) {
			continue
		}
		// Nothing on the pavement in front of the road covers a van.
		if d > across && nearAny(w.shape(0, long, 0, wide, 0, tall), t.traffic, 1) {
			continue
		}
		t.keep(w.area(-2, long+2, -2, wide+2))
		counts[kind]++
		switch kind {
		case stall:
			t.stall(w)
		case crates:
			t.crates(w)
		case post:
			color := t.pick()
			t.shine(w.p(0, 5, 24), color, 16)
			t.bulb(color, w.p(0, 5, 24))
			t.later(func() {
				t.line3(mark{color, lamps, 0.6}, w.p(0, 0, 0), w.p(0, 0, 27), w.p(0, 5, 27), w.p(0, 5, 25))
			})
		}
	}
}

func (t *town) crates(w side) {
	t.newObject()
	for i, n := range []int{4, 3} {
		w.addPlain(0, n, 0, 4, i*4, i*4+4)
		f, g := w.front(0, n, 4, i*4, i*4+4), w.flank(n, 0, 4, i*4, i*4+4)
		t.later(func() {
			t.line3(mark{base, scenery, 0.3}, f.at(0, 2), f.at(n, 2))
			t.line3(mark{base, scenery, 0.3}, g.at(0, 2), g.at(4, 2))
		})
		if t.rng.Intn(2) == 0 {
			break
		}
	}
}

// stall draws a market stall with a striped roof.
func (t *town) stall(w side) {
	const long, wide = stallLength, stallWidth
	color, goods := t.pick(), t.anyColor()
	t.newObject()
	w.add(0, long, 0, wide, 9, 10, mark{color, scenery, 0.7})
	w.addPlain(1, long-1, 1, wide-1, 0, 3)
	t.claim(w.p(0, 0, 0), w.p(long, wide, 10))
	t.shine(w.p(long/2, wide/2+2, 5), color, 16)
	t.later(func() {
		for _, p := range []v3{w.p(0, wide, 0), w.p(long, wide, 0), w.p(long, 0, 0)} {
			t.line3(mark{color, scenery, 0.5}, p, p.up(9))
		}
		for a := 1; a < long; a++ {
			for b := 1; b < wide; b++ {
				if a%4 < 2 {
					t.dot3(mark{color, scenery, 0.55}, w.p(a, b, 10), 0.5, filled)
				}
				t.dot3(mark{goods, scenery, 0.7}, w.p(a, b, 3), 0.42, filled)
			}
		}
	})
}

// table draws a table with stools below a parasol.
func (t *town) table(x, y int) {
	color := t.pick()
	t.newObject()
	t.add(v3{x + 2, y + 1, 0}, v3{x + 7, y + 5, 3}, mark{base, scenery, 0.45})
	t.claim(v3{x, y - 1, 0}, v3{x + 9, y + 8, 13})
	// The parasol has steps, like the roof of the temple.
	for i := range 3 {
		t.add(v3{x + i, y - 1 + i, 10 + i}, v3{x + 9 - i, y + 8 - i, 11 + i}, mark{color, scenery, 0.9})
	}
	t.shine(v3{x + 4, y + 7, 5}, color, 12)
	t.later(func() {
		t.line3(mark{color, scenery, 0.6}, v3{x + 4, y + 3, 3}, v3{x + 4, y + 3, 10})
		for _, p := range []v3{{x + 1, y + 7, 1}, {x + 5, y + 7, 1}, {x + 9, y + 2, 1}} {
			t.dot3(mark{color, scenery, 0.6}, p, 0.8, filled)
		}
	})
	t.keep(rect{x, y, x + 10, y + 8})
}

// furnishSquare puts some stalls and tables on an open square.
func (t *town) furnishSquare(x0, y0, count int) {
	for try, made := 0, 0; try < 2000 && made < count; try++ {
		x, y := x0+t.rng.Intn(80), y0+t.rng.Intn(80)
		if !t.seen(v3{x + 5, y + 4, 0}, 5) || t.isUsed(rect{x - 9, y - 9, x + 19, y + 16}) {
			continue
		}
		if made++; t.rng.Intn(2) == 0 {
			t.table(x, y)
			continue
		}
		t.stall(side{s: t.space, onY: true, o: v3{x, y, 0}})
		t.keep(rect{x, y, x + stallLength, y + stallWidth})
	}
}

// drawVan draws a van that drives toward the viewer or away.
func (t *town) drawVan(w side, toward bool) {
	text := t.pick()
	metal := mark{base, scenery, 0.5}
	t.newObject()
	// The end that faces the viewer is the front or the back.
	cab, body, end := 0, 4, vanHeight
	if toward {
		cab, body, end = 10, 0, 8
	}
	w.add(body, body+10, 0, vanWidth, 1, vanHeight, metal)
	w.add(cab, cab+4, 0, vanWidth, 1, 8, metal)
	flank, back := w.front(0, 14, vanWidth, 0, vanHeight), w.flank(14, 0, vanWidth, 0, end)
	if toward {
		t.shine(w.p(19, 3, 1), amber, 14)
	} else {
		t.shine(w.p(17, 3, 1), t.red, 7)
	}
	t.later(func() {
		at := func(a, v int) v3 {
			if w.onY {
				return flank.at(a, v)
			}
			return flank.at(14-a, v)
		}
		for _, a := range []int{3, 11} {
			t.dot3(metal.at(0.6), at(a, 1), 1.5, hexgrid.ComponentStyleDouble)
		}
		t.line3(metal, at(cab+1, 4), at(cab+3, 4), at(cab+3, 7), at(cab+1, 7), at(cab+1, 4))
		for a := body + 1; a < body+10; a++ {
			t.dot3(mark{text, scenery, 0.6}, at(a, 6), 0.5, filled)
			t.dot3(mark{text, scenery, 0.6}, at(a, 7), 0.5, filled)
		}
		glass := metal.at(0.35)
		if toward {
			t.rect(metal.at(0.6), back, 1, 4, 6, 7)
			t.fill(glass, back, 2, 5, 5, 6, 0.5)
			t.dot3(mark{amber, lamps, 1}, back.at(1, 2), 0.6, filled)
			t.dot3(mark{amber, lamps, 1}, back.at(6, 2), 0.6, filled)
			return
		}
		// The doors at the back have a small window each.
		t.dot3(mark{t.red, lamps, 1}, back.at(1, 2), 0.7, filled)
		t.dot3(mark{t.red, lamps, 1}, back.at(6, 2), 0.7, filled)
		t.rect(metal.at(0.6), back, 1, 3, 6, 9)
		t.line3(metal.at(0.6), back.at(3, 3), back.at(3, 9))
		t.fill(glass, back, 2, 7, 2, 7, 0.5)
		t.fill(glass, back, 4, 7, 5, 7, 0.5)
	})
}

// spot is a visible point of the ground, with its distance from the walls and along
// them. d is -1 on stairs and bridges.
type spot struct {
	p    v3
	d, a int
}

// groundSpots returns the visible points of the ground.
func (t *town) groundSpots() []spot {
	var spots []spot
	for c := -t.w - 1; c <= t.w+1; c++ {
		for v := -t.h - 2; v <= t.h+2; v++ {
			f := t.facetAt(tri{c, v})
			if (c+v)&1 != 0 || f == nothing || f.face != top || !t.boxes[f.box].wet {
				continue
			}
			z := f.plane
			s := spot{p: v3{(c - t.c0 + v - t.v0 + 2*z) / 2, (v - t.v0 + 2*z - c + t.c0) / 2, z}, d: -1}
			if t.cityBehind && s.p.x < 0 {
				continue
			}
			if z == 0 {
				s.d, s.a = t.dist(s.p.x, s.p.y)
			}
			spots = append(spots, s)
		}
	}
	return spots
}

// drawGround draws the paving, the road markings, and the reflections.
func (t *town) drawGround() {
	spots := t.groundSpots()
	// paint draws the lines to the next points along x and y for which want returns
	// a brightness.
	paint := func(want func(from, to spot, alongX bool) float64) {
		for _, s := range spots {
			if s.p.z != 0 {
				continue
			}
			for i, step := range []v3{{1, 0, 0}, {0, 1, 0}} {
				q := spot{p: s.p.add(step)}
				q.d, q.a = t.dist(q.p.x, q.p.y)
				if light := want(s, q, i == 0); light > 0 {
					m := mark{base, ground, light}
					if light > 0.3 { // markings take the color of the lamps nearby
						color, l := t.lit(float64(q.p.x), float64(q.p.y), 0)
						m.color, m.light = color, max(light, 2*l*light)
					}
					t.line3(m, s.p, q.p)
				}
			}
		}
	}
	slabs := func(from spot, alongX bool) bool {
		return alongX && from.p.y%7 == 0 || !alongX && from.p.x%7 == 0
	}
	if !t.road {
		paved := func(s spot) bool { return t.keepOff == nil || !t.keepOff(s.p.x, s.p.y) }
		paint(func(from, to spot, alongX bool) float64 {
			if paved(from) && paved(to) && slabs(from, alongX) {
				return 0.15
			}
			return 0
		})
		t.reflect(spots)
		return
	}
	paint(func(from, to spot, alongX bool) float64 {
		along := from.d == to.d && from.a != to.a
		switch {
		case from.d < 0:
			return 0
		case along && (to.d == kerb || to.d == kerb+1 || to.d == across || to.d == across-1):
			return 0.4
		case along && to.d == middle && to.a%10 < 6:
			return 0.5
		// The other pavement has square slabs, which do not turn with the road.
		case from.d >= across && to.d >= across && slabs(from, alongX):
			return 0.15
		case to.a == from.a && from.a%6 == 0 && to.d == from.d+1 && to.d <= kerb:
			return 0.16
		}
		return 0
	})
	if t.crossing != nil {
		_, first := t.dist(t.crossing.x, t.crossing.y)
		for _, s := range spots {
			if s.a >= first && s.a < first+crossingWidth && s.d > kerb+2 && s.d < across-2 && (s.d-kerb)%5 < 3 && t.onY(s.p) == t.onY(*t.crossing) {
				_, light := t.lit(float64(s.p.x), float64(s.p.y), 0)
				t.dot3(mark{base, ground, max(0.42, light)}, s.p, 0.5, filled)
			}
		}
	}
	t.reflect(spots)
}

// reflect draws the light of the lamps on the ground. It is faint, because a bright
// reflection hides what is ground and what is not.
func (t *town) reflect(spots []spot) {
	if t.o.Reflections == ReflectionsNone {
		return
	}
	for _, s := range spots {
		var sum [colorCount]float64
		for _, l := range t.lights {
			if l.high {
				continue
			}
			dx, dy, dz := float64(s.p.x)-l.x, float64(s.p.y)-l.y, l.z-float64(s.p.z)
			sum[l.color] += l.power / (dx*dx + dy*dy + 0.12*dz*dz + 10)
		}
		color := brightest(sum)
		if glow := sum[color]; glow > 0.3 {
			t.dot3(mark{color, reflections, min(0.25, 0.05+0.15*glow)}, s.p, min(0.3, 0.05+0.17*glow), filled)
		}
	}
}
