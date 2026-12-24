package kowloon

import "github.com/sector-f/hexgrid"

// lantern hangs a lamp from a point.
func (t *town) lantern(color int, p v3, power float64) {
	t.bulb(color, p.up(-2))
	t.shine(p.up(-3), color, power)
	t.later(func() { t.line3(mark{color, lamps, 0.5}, p, p.up(-1)) })
}

// market puts stalls and tables on the square, with strings of lanterns above them.
func (t *town) market() {
	rng := t.rng
	for x0 := 18; x0 < t.far; x0 += 25 {
		for y0 := 18; y0 < t.far; y0 += 21 {
			x, y := x0+rng.Intn(5), y0+rng.Intn(4)
			if !t.seen(v3{x + 5, y + 3, 0}, -4) {
				continue
			}
			switch n := rng.Intn(10); {
			case n < 4:
				t.stall(side{s: t.space, onY: true, o: v3{x, y, 0}})
			case n < 7:
				t.table(x, y)
			}
		}
	}
	for i := range 2 {
		y, z := 15+i*42, 22
		color := t.pick()
		t.later(func() { t.line3(mark{color, lamps, 0.7}, v3{0, y, z}, v3{t.far, y, z}) })
		for x := 6; x < t.far; x += 12 {
			if t.seen(v3{x, y, z}, 2) {
				t.lantern(accent+(color+x/12)%(colorCount-1), v3{x, y, z}, 5)
			}
		}
	}
	t.keep(rect{14, 14, t.far, t.far})
}

// shack draws a small house with a tin roof.
func (t *town) shack(x, y, long, deep int) {
	color, h := t.pick(), 9+t.rng.Intn(3)
	t.newObject()
	t.addPlain(v3{x, y, 0}, v3{x + long, y + deep, h})
	t.addPlain(v3{x - 1, y - 1, h}, v3{x + long + 2, y + deep + 2, h + 1})
	f, g := face{v3{x, y + deep, 0}, v3{1, 0, 0}, long, h}, face{v3{x + long, y + deep, 0}, v3{0, -1, 0}, deep, h}
	t.later(func() {
		t.rect(mark{color, scenery, 0.7}, f, 1, 0, 6, 8)
		t.fill(mark{color, scenery, 0.5}, f, 2, 1, 5, 7, 0.5)
		t.rect(mark{amber, windows, 0.45}, f, 8, 3, 12, 7)
		t.fill(mark{amber, windows, 0.45}, f, 9, 4, 11, 6, 0.5)
		t.rect(mark{base, details, 0.45}, g, 2, 3, 6, 7)
		for a := x + 1; a < x+long+2; a += 2 { // the ridges of the roof
			t.line3(mark{base, details, 0.2}, v3{a, y - 1, h + 1}, v3{a, y + deep + 2, h + 1})
		}
	})
	t.shine(v3{x + 4, y + deep + 4, 4}, color, 16)
	if t.rng.Intn(2) == 0 {
		t.addPlain(v3{x + 2, y + 2, h + 1}, v3{x + 6, y + 6, h + 5})
		t.later(func() {
			t.dot3(mark{base, details, 0.4}, v3{x + 4, y + 6, h + 3}, 1.3, hexgrid.ComponentStyleDouble)
		})
	} else {
		t.aerial(v3{x + long - 3, y + 3, h + 1}, 11)
	}
	t.keep(rect{x, y, x + long, y + deep})
}

// temple puts a small temple in the yard, which faces y.
func (t *town) temple(o v3) {
	const long, deep = 30, 18
	red := func(light float64) mark { return mark{t.red, scenery, light} }
	gold := func(light float64) mark { return mark{amber, scenery, light} }
	stone := mark{base, scenery, 0.5}
	at := func(x, y, z int) v3 { return o.add(v3{x, y, z}) }
	t.reserve(at(-4, -4, 0), at(long+4, deep+8, 24))
	t.newObject()
	t.add(at(-5, -5, 0), at(long+5, deep+5, 1), stone)
	t.add(at(-3, -3, 1), at(long+3, deep+3, 2), stone)
	for i := range 2 {
		t.add(at(10, deep+3, 0), at(20, deep+7-2*i, 1+i), stone)
	}
	t.newObject()
	t.add(at(0, 0, 2), at(long, deep-4, 13), red(0.4))
	t.claim(at(0, deep-4, 2), at(long, deep, 13)) // the porch
	f := face{at(0, deep-4, 2), v3{1, 0, 0}, long, 11}
	t.later(func() {
		for _, x := range []int{0, 5, 10, 20, 25, long} { // columns
			t.line3(red(0.9), at(x, deep, 2), at(x, deep, 13))
		}
		t.rect(gold(0.7), f, 11, 0, 19, 8)
		t.fill(gold(0.6), f, 12, 1, 18, 7, 0.5)
		for _, u := range []int{2, 22} {
			t.rect(gold(0.45), f, u, 2, u+6, 7)
			t.fill(gold(0.35), f, u+1, 3, u+5, 6, 0.5)
		}
	})
	// The roof has two storeys of tiles.
	z := 13
	for _, part := range []struct{ in, tiers int }{{-4, 6}, {4, 7}} {
		tiers := 0
		for i := range part.tiers {
			d := part.in + i
			if 2*d >= deep-2 {
				break
			}
			light := 0.45
			if i == 0 {
				light = 1
			}
			t.add(at(d, d, z), at(long-d, deep-d, z+1), red(light))
			z++
			tiers++
		}
		d, eaves := part.in, z-tiers+1
		t.later(func() { // corners that turn up
			for _, p := range []v3{at(d, deep-d, eaves), at(long-d, deep-d, eaves), at(long-d, d, eaves)} {
				t.line3(red(1), p, p.up(3))
				t.dot3(gold(1), p.up(4), 0.6, filled)
			}
		})
		if part.in < 0 {
			t.add(at(4, 4, z), at(long-4, deep-4, z+4), red(0.6))
			z += 4
		}
	}
	for _, x := range []int{-2, 7, 23, long + 2} {
		t.lantern(t.red, at(x, deep+3, 12), 9)
	}
	// An incense burner with smoke, and stone lamps.
	p := at(15, deep+15, 0)
	t.newObject()
	t.add(p.add(v3{-2, -2, 0}), p.add(v3{3, 3, 4}), gold(0.7))
	t.shine(p.add(v3{0, 4, 4}), amber, 14)
	t.later(func() {
		for i := range 3 {
			fade := 0.2 * float64(i)
			t.dot3(gold(0.7-fade), p.add(v3{i - 1, 1 - i, 7 + 3*i}), 0.9-fade, filled)
		}
	})
	for _, x := range []int{2, 28} {
		q := at(x, deep+12, 0)
		t.bulb(amber, q.up(8))
		t.shine(q.add(v3{0, 1, 6}), amber, 10)
		t.newObject()
		t.add(q.add(v3{-1, -1, 0}), q.add(v3{1, 1, 5}), stone)
	}
	t.keep(rect{o.x - 7, o.y - 7, o.x + long + 7, o.y + deep + 22})
}

// gate draws an open gate with a sign, which faces y.
func (t *town) gate(o v3) {
	sign := t.pick()
	red := func(light float64) mark { return mark{t.red, scenery, light} }
	at := func(x, y, z int) v3 { return o.add(v3{x, y, z}) }
	t.newObject()
	for _, x := range []int{0, 8, 24, 32} {
		h := 20
		if x == 8 || x == 24 {
			h = 27
		}
		t.add(at(x, 0, 0), at(x+2, 2, h), red(0.8))
		t.add(at(x-1, -1, 0), at(x+3, 3, 2), red(0.8))
	}
	t.claim(at(0, 0, 0), at(34, 2, 17)) // the passage
	t.add(at(-2, 0, 16), at(8, 2, 18), red(0.8))
	t.add(at(26, 0, 16), at(36, 2, 18), red(0.8))
	t.add(at(-4, -2, 20), at(9, 4, 22), red(1))
	t.add(at(25, -2, 20), at(38, 4, 22), red(1))
	t.add(at(5, -2, 27), at(29, 4, 29), red(1))
	t.add(at(8, -1, 29), at(26, 3, 30), red(1))
	t.newObject()
	t.add(at(10, 0, 17), at(24, 2, 26), mark{sign, signs, 0.9})
	if word := t.words.pick(3); word != "" {
		t.words.use(word)
		t.later(func() {
			t.write(face{at(10, 2, 17), v3{1, 0, 0}, 14, 9}, mark{sign, signs, 1}, word, 1, tubes, false)
		})
	}
	t.shine(at(17, 6, 12), sign, 24)
	t.lantern(t.red, at(3, 2, 16), 10)
	t.lantern(t.red, at(31, 2, 16), 10)
	t.keep(rect{o.x - 4, o.y - 4, o.x + 38, o.y + 6})
}

// canalBank is where the canal ends and the quay in front of it begins.
const canalBank = 55

var ripple = mark{base, ground, 0.4}

// canal digs a canal that turns in front of the walls.
func (t *town) canal() {
	const quay, bank, water = 13, canalBank, -7
	far, rng := t.far, t.rng
	stone := mark{base, ground, 0.45}
	t.boxes[0].lo.z, t.boxes[0].hi.z = water-1, water
	for _, b := range [][2]v3{
		{{-far, -far, water}, {far, quay, 0}},
		{{-far, quay, water}, {quay, far, 0}},
		{{bank, bank, water}, {far, far, 0}},
	} {
		t.add(b[0], b[1], stone).wet = true
	}
	t.keepOff = func(x, y int) bool { d := min(x, y); return d >= quay-1 && d < bank }
	t.later(func() {
		for a := quay; a < far; a += 5 { // railings
			for _, p := range []v3{{a, quay, 0}, {quay, a, 0}, {bank + a - quay, bank, 0}, {bank, bank + a - quay, 0}} {
				t.line3(stone, p, p.up(3))
			}
		}
		for _, d := range []int{quay, bank} {
			t.line3(stone, v3{far, d, 3}, v3{d, d, 3}, v3{d, far, 3})
		}
	})
	// What the ripples must not touch, in addition to the boxes.
	obstacles := []shape{
		shapeOf(v3{bank, bank, 0}, v3{far, bank, 3}), shapeOf(v3{bank, bank, 0}, v3{bank, far, 3}),
	}
	// A footbridge over the left arm.
	w := side{s: t.space, o: v3{0, bank + 5, 0}}
	const wide, start, end = 9, quay + 3, bank - 4
	wood := mark{amber, scenery, 0.7}
	t.newObject()
	for i := range 3 {
		w.add(0, wide, quay-3+3*i, bank+3-3*i, i, i+1, wood.at(0.6))
	}
	// The railings of the canal stop at the bridge.
	t.claim(w.p(0, quay-3, 0), w.p(wide, bank+3, 8))
	obstacles = append(obstacles, w.shape(0, wide, quay-3, bank+3, 0, 8))
	t.later(func() {
		for _, a := range []int{0, wide} {
			for b := start; b <= end; b += 5 {
				t.line3(wood, w.p(a, b, 3), w.p(a, b, 7))
			}
			t.line3(wood, w.p(a, start, 7), w.p(a, end, 7))
			for _, b := range []int{quay, bank} {
				t.line3(stone, w.p(a, b, 1), w.p(a, b, 3))
			}
		}
	})
	for _, b := range []int{start, end} {
		color := t.pick()
		t.bulb(color, w.p(wide, b, 11))
		t.shine(w.p(wide, b, 8), color, 12)
		t.later(func() { t.line3(mark{color, lamps, 0.7}, w.p(wide, b, 3), w.p(wide, b, 10)) })
	}
	// The boats keep to the left like the vans, and away from the bend. They are far enough
	// from the bank that its railing does not cross them, and from each other.
	const near, off = quay + 4, bank - 20
	obstacles = append(obstacles,
		t.boat(side{s: t.space, onY: true, o: v3{bank + 4, near, water}}, !t.mirrored),
		t.boat(side{s: t.space, onY: true, o: v3{bank + 8, off, water}}, t.mirrored),
		t.boat(side{s: t.space, o: v3{off, bank + 20, water}}, !t.mirrored),
	)
	t.later(func() {
		for _, b := range t.boxes {
			if !b.wet {
				obstacles = append(obstacles, shapeOf(b.lo, b.hi))
			}
		}
		for range 900 * (far / 150) * (far / 150) {
			x, y, n := rng.Intn(far), rng.Intn(far), 3+rng.Intn(5)
			if d := min(x, y); d < quay+2 || d > bank-3 {
				continue
			}
			// A ripple that ends at a boat or at a railing would look like a rope.
			p, q := v3{x, y, water}, v3{x + n, y, water}
			if !nearAny(shapeOf(p, q), obstacles, 2) {
				t.line3(ripple, p, q)
			}
		}
	})
}

// boat draws a boat with a cabin that comes toward the viewer or leaves. It returns the
// shape of its mast.
func (t *town) boat(w side, toward bool) shape {
	color, z := t.pick(), w.o.z
	hull := func(light float64) mark { return mark{color, scenery, light} }
	at := func(a int) int { // a counts from the stern
		if toward {
			return a
		}
		return 23 - a
	}
	add := func(a0, a1, b0, b1, z0, z1 int, m mark) {
		w.add(min(at(a0), at(a1)), max(at(a0), at(a1)), b0, b1, z0, z1, m)
	}
	t.newObject()
	add(0, 19, 0, 7, z, z+3, hull(0.6))
	add(0, 3, 1, 6, z+3, z+5, hull(0.5))
	add(19, 22, 1, 6, z+1, z+4, hull(0.6))
	add(22, 24, 2, 5, z+2, z+5, hull(0.6))
	add(4, 13, 0, 7, z+3, z+8, hull(0.8))
	add(5, 12, 1, 6, z+8, z+10, hull(0.8))
	f := w.front(min(at(4), at(13)), max(at(4), at(13)), 7, z+3, z+8)
	t.later(func() {
		t.fill(mark{amber, windows, 0.45}, f, 2, 1, 7, 3, 0.5)
		for a := 6; a < 12; a += 2 {
			for b := 2; b < 6; b++ {
				t.dot3(hull(0.6), w.p(at(a), b, z+10), 0.5, filled)
			}
		}
		t.line3(hull(0.7), w.p(at(17), 3, z+3), w.p(at(17), 3, z+11))
	})
	t.bulb(color, w.p(at(17), 3, z+12))
	t.shine(w.p(at(17), 9, z+4), color, 14)
	return w.shape(at(17), at(17), 3, 3, z+3, z+12)
}

// railway draws an elevated train that comes out of a building. The track runs in
// front of the road, so that its supports hide no traffic.
func (t *town) railway() {
	const y0, y1, deck = 66, 80, 16
	far, color := t.far, t.pick()
	concrete := mark{base, scenery, 0.5}
	t.newObject()
	t.add(v3{0, y0, deck}, v3{far, y1, deck + 3}, concrete.at(0.55))
	for x := 60; x < far; x += 28 {
		// Without its foot, a support would seem to float.
		lo, hi := v3{x - 2, y0 + 2, 0}, v3{x + 7, y1 - 2, 2}
		if !t.seen(v3{lo.x, hi.y, 0}, 1) || !t.seen(v3{hi.x, hi.y, 0}, 1) || !t.seen(v3{hi.x, lo.y, 0}, 1) {
			continue
		}
		t.add(lo, hi, concrete)
		t.add(v3{x, y0 + 4, 0}, v3{x + 5, y1 - 4, deck - 2}, concrete)
		t.add(v3{x - 2, y0 + 1, deck - 2}, v3{x + 7, y1 - 1, deck}, concrete)
	}
	train := func(light float64) mark { return mark{color, scenery, light} }
	// The opening in the building.
	t.add(v3{0, y0 - 3, deck - 2}, v3{3, y1 + 3, deck + 20}, train(0.9))
	t.reserve(v3{0, y0 - 3, deck}, v3{90, y1 + 3, deck + 20})
	const z, cars, long = deck + 3, 2, 32
	const end = 3 + cars*(long+2) - 2
	t.traffic = append(t.traffic, shapeOf(v3{0, y0, deck}, v3{end, y1, z + 12}))
	for i := range cars {
		x := 3 + i*(long+2)
		t.newObject()
		t.add(v3{x, y0 + 2, z}, v3{x + long, y1 - 2, z + 12}, train(0.75))
		f := face{v3{x, y1 - 2, z}, v3{1, 0, 0}, long, 12}
		t.later(func() {
			for u := 2; u+5 < long; u += 7 {
				t.rect(mark{amber, windows, 0.45}, f, u, 5, u+5, 10)
				t.fill(mark{amber, windows, 0.45}, f, u+1, 6, u+4, 9, 0.5)
			}
			for u := 1; u < long; u++ {
				t.dot3(train(0.9), f.at(u, 2), 0.5, filled)
			}
			for a := x + 4; a+8 < x+long; a += 12 { // hatches in the roof
				t.line3(train(0.4), v3{a, y0 + 5, z + 12}, v3{a + 8, y0 + 5, z + 12}, v3{a + 8, y1 - 5, z + 12}, v3{a, y1 - 5, z + 12}, v3{a, y0 + 5, z + 12})
			}
		})
		for a := x + 6; a < x+long; a += 10 {
			t.shine(v3{a, y1 + 2, z + 4}, amber, 8)
		}
	}
	g := face{v3{end, y1 - 2, z}, v3{0, -1, 0}, y1 - y0 - 4, 12}
	t.later(func() {
		t.rect(concrete.at(0.7), g, 1, 5, 9, 10)
		t.fill(concrete.at(0.45), g, 2, 6, 8, 9, 0.5)
		t.dot3(mark{amber, lamps, 1}, g.at(1, 2), 0.8, filled)
		t.dot3(mark{amber, lamps, 1}, g.at(9, 2), 0.8, filled)
		for _, y := range []int{y0 + 5, y1 - 5} { // rails
			t.line3(concrete, v3{end, y, z}, v3{far, y, z})
		}
	})
	// The headlights shine on the track. Their light on the ground below it would be
	// hard to explain.
	t.shine(v3{end + 5, (y0 + y1) / 2, z}, amber, 16)
	t.lights[len(t.lights)-1].high = true
	t.keep(rect{0, y0 - 2, far, far})
}
