package kowloon

import "github.com/sector-f/hexgrid"

const (
	// storey is the height of a floor, and shopHeight is the height of the ground
	// floor.
	storey     = 13
	shopHeight = 18
	// maxDepth is how far balconies reach from the wall. The signs hang farther out.
	maxDepth = 5
)

// side is a wall that faces the viewer. Its coordinates are a, which runs along the
// wall, b, which is the distance from it, and the height z.
type side struct {
	s *space
	// onY reports whether the wall faces y. Otherwise, it faces x.
	onY bool
	o   v3
	len int
	top int
	// base returns the height of the ground at a.
	base func(a int) int
	// corner is how much of the wall stays free of signs next to a = 0, where another
	// wall meets this one.
	corner int
	// section is the length of a flight of steps with its landing, if there are any.
	section int
}

func level(int) int { return 0 }

func (w side) p(a, b, z int) v3 {
	if w.onY {
		return v3{w.o.x + a, w.o.y + b, z}
	}
	return v3{w.o.x + b, w.o.y + a, z}
}

func (w side) add(a0, a1, b0, b1, z0, z1 int, m mark) { w.s.add(w.p(a0, b0, z0), w.p(a1, b1, z1), m) }

func (w side) addPlain(a0, a1, b0, b1, z0, z1 int) {
	w.add(a0, a1, b0, b1, z0, z1, mark{part: edges})
}

// shape returns the outline of a box in the picture.
func (w side) shape(a0, a1, b0, b1, z0, z1 int) shape {
	return shapeOf(w.p(a0, b0, z0), w.p(a1, b1, z1))
}

// front returns the face of the wall, or of a box on it, at the distance b.
func (w side) front(a0, a1, b, z0, z1 int) face {
	if w.onY {
		return face{w.p(a0, b, z0), v3{1, 0, 0}, a1 - a0, z1 - z0}
	}
	return face{w.p(a1, b, z0), v3{0, -1, 0}, a1 - a0, z1 - z0}
}

// flank returns the face at a of a box that sticks out from the wall.
func (w side) flank(a, b0, b1, z0, z1 int) face {
	if w.onY {
		return face{w.p(a, b1, z0), v3{0, -1, 0}, b1 - b0, z1 - z0}
	}
	return face{w.p(a, b0, z0), v3{1, 0, 0}, b1 - b0, z1 - z0}
}

// The styles of the houses.
const (
	// caged houses have balconies behind bars.
	caged = iota
	plain
	// glazed houses have regular rows of windows.
	glazed
	// dark houses have hardly any lit windows.
	dark
)

// build draws a wall as houses that touch each other.
func (t *town) build(w side) {
	for a := 0; a < w.len; {
		wide := 18 + t.rng.Intn(14)
		if w.section > 0 { // a house for each flight of steps
			wide = w.section
			if a == 0 {
				wide = landing
			}
		}
		if a+wide > w.len-12 {
			wide = w.len - a
		}
		if t.seesWall(w, a, wide) {
			t.house(w, a, wide)
		}
		a += wide
	}
}

// seesWall reports whether the canvas shows a part of a wall, or almost does.
func (t *town) seesWall(w side, a, wide int) bool {
	if w.base(a) < 0 { // the outside wall of a cutaway is higher and lower than the canvas
		x := t.project(w.p(a, 0, 0)).x
		return max(x, -x) < t.w+40
	}
	return t.seen(w.p(a, 0, w.base(a)), -40) || t.seen(w.p(a+wide, 0, w.top), -40) || t.seen(w.p(a, 0, w.top/2), -40)
}

// house is the part of a wall that one building fills.
type house struct {
	*town
	w        side
	a0, wide int
	// out is how far the house stands in front of the wall.
	out    int
	height int
	style  int
	wall   face
}

func (t *town) house(w side, a0, wide int) {
	rng := t.rng
	h := &house{town: t, w: w, a0: a0, wide: wide, out: rng.Intn(3), height: w.top}
	edge := a0 == 0 || a0+wide == w.len
	if edge {
		h.out = 0
	} else if h.height < t.visible(110) {
		h.height += (rng.Intn(3) - 1) * storey
	}
	h.style = []int{caged, caged, caged, caged, plain, glazed}[rng.Intn(6)]
	if rng.Float64() > t.o.Busyness+0.35 {
		h.style = dark
	}
	t.newObject()
	w.addPlain(a0, a0+wide, -4, h.out, min(0, w.base(a0)), h.height)
	h.wall = w.front(a0, a0+wide, h.out, 0, h.height)
	h.groundFloor()

	lowest := w.base(a0 + wide)
	t.later(func() { // ledges between the floors
		for z := lowest + shopHeight; z < h.height; z += storey {
			t.line3(mark{base, details, 0.22}, w.p(a0, h.out, z), w.p(a0+wide, h.out, z))
		}
	})
	// Nothing sticks out into the corner between two walls.
	first := a0 + 1
	if a0 == 0 && w.corner > 0 {
		first = 7
	}
	for z := lowest + shopHeight; z+storey <= h.height; z += storey {
		if h.style == glazed {
			h.glazedFloor(first, z)
		} else {
			h.floor(first, z)
		}
	}
	// Small windows where another floor does not fit below the roof.
	if z := h.height - (h.height-lowest-shopHeight)%storey; h.height-z >= 7 && h.height < t.visible(130) {
		for a := first + 1; a+5 < a0+wide; a += 7 {
			h.window(h.wall, h.u(a, 3), z+2, 3, 4)
		}
	}
	h.pipes(!edge)
	if h.height < t.visible(130) {
		for a := a0 + 4; a < a0+wide-2; a += 8 + rng.Intn(12) {
			t.aerial(w.p(a, -2, h.height), 8+rng.Intn(9))
		}
	}
}

// u returns the coordinate on the wall of something with the given width at a.
func (h *house) u(a, width int) int {
	if h.w.onY {
		return a - h.a0
	}
	return h.a0 + h.wide - a - width
}

// light returns the color and the brightness of the light behind a window, which is
// 0 if the window is dark.
func (h *house) light() mark {
	lit := h.o.Busyness * [...]float64{caged: 0.6, plain: 0.45, glazed: 0.75, dark: 0.08}[h.style]
	switch {
	case h.rng.Float64() > lit:
		return mark{base, details, 0}
	case h.rng.Intn(3) > 0:
		return mark{amber, windows, 0.45}
	}
	return mark{h.signColor(), windows, 0.4}
}

func (h *house) window(f face, u0, v0, wide, high int) {
	light := h.light()
	h.later(func() {
		frame := light
		if light.light == 0 {
			frame.light = 0.3
		} else {
			frame.light = 0.45
		}
		h.rect(frame, f, u0, v0, u0+wide, v0+high)
		if high > 5 {
			h.line3(frame, f.at(u0, v0+high-2), f.at(u0+wide, v0+high-2))
		}
		if light.light > 0 && h.fill(light, f, u0+1, v0+1, u0+wide-1, v0+high-3, 0.5) {
			h.litWindows++
		}
	})
}

// conditioner hangs an air conditioner on the wall.
func (h *house) conditioner(a, b, z int) {
	h.w.addPlain(a, a+4, b, b+2, z, z+4)
	f := h.w.front(a, a+4, b+2, z, z+4)
	h.later(func() { h.dot3(mark{base, details, 0.4}, f.at(2, 2), 1.35, hexgrid.ComponentStyleDouble) })
}

// groundFloor draws shops, shutters, and doors.
func (h *house) groundFloor() {
	t, w, rng, wall, out := h.town, h.w, h.rng, h.wall, h.out
	end := h.a0 + h.wide
	for a := h.a0 + 2; a+7 < end; {
		n := min(8+rng.Intn(9), end-1-a)
		floor := w.base(a)
		if w.base(a+n) != floor || w.base(a+n-1) != floor {
			// Beside a flight of steps, there are no doors, only windows high up.
			if (a-h.a0)%7 == 3 {
				h.window(wall, h.u(a, 4), floor+10, 4, 5)
			}
			a++
			continue
		}
		color, ua := t.anyColor(), h.u(a, n)
		kind := rng.Intn(4)
		if rng.Float64() > t.o.Busyness+0.25 {
			kind = 2
		}
		switch kind {
		case 0, 1: // an open shop with an awning and a sign
			t.later(func() {
				t.rect(mark{color, shops, 0.6}, wall, ua, floor, ua+n, floor+8)
				if t.fill(mark{color, shops, 0.42}, wall, ua+1, floor+1, ua+n-1, floor+7, 0.5) {
					t.shopCount++
				}
			})
			t.shine(w.p(a+n/2, out+2, floor+4), color, 14)
			w.addPlain(a-1, a+n+1, out, out+2, floor+9, floor+10)
			if word := t.words.pick((n - 1) / (letterColumns + 1)); word != "" {
				t.words.use(word)
				m := mark{t.pick(), signs, 0.9}
				w.add(a, a+n, out, out+1, floor+10, floor+17, m.at(0.6))
				f := w.front(a, a+n, out+1, floor+10, floor+17)
				t.later(func() { t.write(f, m, word, 1, tubes, false) })
			}
		case 2: // a shutter
			t.later(func() {
				t.rect(mark{base, details, 0.45}, wall, ua, floor, ua+n, floor+9)
				for v := 2; v < 9; v += 2 {
					t.line3(mark{base, details, 0.2}, wall.at(ua, floor+v), wall.at(ua+n, floor+v))
				}
			})
		default: // a door with a small window
			t.later(func() {
				t.rect(mark{base, details, 0.45}, wall, ua+1, floor, ua+6, floor+10)
				t.rect(mark{color, shops, 0.5}, wall, ua+2, floor+5, ua+5, floor+8)
				t.fill(mark{color, shops, 0.45}, wall, ua+3, floor+6, ua+4, floor+7, 0.5)
			})
		}
		a += n + 2
	}
}

func (h *house) glazedFloor(first, z int) {
	for a := first + 1; a+5 < h.a0+h.wide; a += 6 {
		if z >= h.w.base(a)+shopHeight-4 {
			h.window(h.wall, h.u(a, 4), z+3, 4, 7)
		}
	}
	if h.rng.Intn(3) == 0 {
		h.conditioner(h.a0+2+6*h.rng.Intn(h.wide/6), h.out, z+storey-2)
	}
}

// floor draws balconies, rooms that somebody added, windows, and laundry.
func (h *house) floor(first, z int) {
	rng, end := h.rng, h.a0+h.wide
	for a := first; a+8 <= end; {
		n := min(8+rng.Intn(5), end-1-a)
		if z < h.w.base(a)+shopHeight-1 {
			a += n + 1
			continue
		}
		kind := rng.Intn(10)
		switch h.style {
		case plain:
			kind = 4 + rng.Intn(5)
		case dark:
			kind = 5 + rng.Intn(5)
		}
		switch {
		case kind < 5:
			h.balcony(a, n, z)
		case kind < 6:
			deep := min(maxDepth-h.out, 3+rng.Intn(3))
			h.w.addPlain(a, a+n, h.out, h.out+deep, z, z+11)
			h.window(h.w.front(a, a+n, h.out+deep, z, z+11), 2, 3, n-4, 6)
		case kind < 8:
			h.window(h.wall, h.u(a, n)+1, z+3, min(n-2, 6), 7)
			if n >= 11 && h.style != dark {
				h.conditioner(a+n-4, h.out, z+3)
			}
			if rng.Intn(4) == 0 && h.style != dark {
				h.laundry(a+2, z+2)
			}
		case kind < 9:
			h.conditioner(a+2, h.out, z+4)
		default:
			h.window(h.wall, h.u(a, n)+1, z+3, 4, 7)
		}
		a += n + 1
	}
}

// balcony draws a balcony behind bars.
func (h *house) balcony(a, n, z int) {
	deep := min(maxDepth-h.out, 2+h.rng.Intn(4))
	h.w.addPlain(a, a+n, h.out, h.out+deep, z+1, z+10)
	f := h.w.front(a, a+n, h.out+deep, z+1, z+10)
	flank := h.w.flank(a+n, h.out, h.out+deep, z+1, z+10)
	light := h.light()
	if h.rng.Intn(3) == 0 {
		h.conditioner(a+1, h.out, z+10)
	}
	h.later(func() {
		m := f.at(n/2, 5)
		color, l := h.lit(float64(m.x), float64(m.y), float64(m.z))
		bars := mark{color, details, l * 0.75}
		for u := 2; u < f.w; u += 2 {
			h.line3(bars, f.at(u, 0), f.at(u, f.h))
		}
		h.line3(bars, f.at(0, 4), f.at(f.w, 4))
		for u := 2; u < flank.w; u += 2 {
			h.line3(bars.at(l*0.6), flank.at(u, 0), flank.at(u, flank.h))
		}
		if light.light == 0 {
			return
		}
		drawn := false
		for u := 1; u < f.w; u += 2 {
			for v := 5; v < f.h; v++ {
				if h.dot3(light, f.at(u, v), 0.4, filled) {
					drawn = true
				}
			}
		}
		if drawn {
			h.litWindows++
		}
	})
}

// laundry hangs clothes on a pole that sticks out from the wall.
func (h *house) laundry(a, z int) {
	color := h.anyColor()
	h.later(func() {
		p := func(b, z int) v3 { return h.w.p(a, h.out+b, z) }
		h.line3(mark{base, details, 0.5}, p(0, z), p(8, z))
		for b := 2; b+2 <= 8; b += 3 {
			h.line3(mark{color, details, 0.3}, p(b, z), p(b, z-4), p(b+2, z-4), p(b+2, z))
		}
	})
}

// pipes draws water pipes that climb the house, and with along, sometimes pipes that
// run along the wall between two floors.
func (h *house) pipes(along bool) {
	w, rng, out := h.w, h.rng, h.out
	floor := w.base(h.a0)
	for i := range 1 + rng.Intn(3) {
		a := h.a0 + i
		turn := floor + shopHeight + storey*(1+rng.Intn(4)) - 2
		shift := 2 + rng.Intn(3)
		h.later(func() {
			h.line3(mark{base, details, 0.5}, w.p(a, out, floor), w.p(a, out, turn), w.p(a+shift, out, turn), w.p(a+shift, out, max(h.height, turn)))
		})
	}
	if !along || rng.Intn(2) != 0 {
		return
	}
	z := floor + shopHeight + storey*(1+rng.Intn(5)) - 2
	n := 2 + rng.Intn(2)
	if z+n > h.height {
		return
	}
	h.later(func() {
		for i := range n {
			h.line3(mark{base, details, 0.45}, w.p(h.a0, out+1, z+i), w.p(h.a0+h.wide, out+1, z+i))
		}
	})
}

// aerial puts an aerial on a roof, unless it would cross a lit window behind it. A few
// thin lines would leave hardly anything of the window.
func (t *town) aerial(p v3, tall int) {
	d := v3{1, 0, 0}
	if t.rng.Intn(2) == 0 {
		d = v3{0, 1, 0}
	}
	t.aerials = append(t.aerials, t.own(func() {
		rods := [][2]v3{{p, p.up(tall)}}
		for i := range 3 {
			c := p.up(tall - 1 - 2*i)
			rods = append(rods, [2]v3{c.add(d.mul(i/2 - 3)), c.add(d.mul(3 - i/2))})
		}
		for _, rod := range rods {
			if t.crossesDots(rod[0], rod[1]) {
				return
			}
		}
		for i, rod := range rods {
			light := 0.45
			if i == 0 {
				light = 0.5
			}
			t.line3(mark{base, details, light}, rod[0], rod[1])
		}
	}))
}

// roof is a flat roof that the viewer can see.
type roof struct {
	rect
	z int
}

// furnish puts water tanks and aerials on a roof.
func (t *town) furnish(r roof) {
	for x := r.x0 + 4; x+8 < r.x1; x += 12 + t.rng.Intn(10) {
		y := r.y0 + 1 + t.rng.Intn(max(1, r.y1-r.y0-8))
		if t.rng.Intn(3) == 0 {
			t.aerial(v3{x, y, r.z}, 12)
			continue
		}
		tall := 6 + t.rng.Intn(4)
		t.newObject()
		t.addPlain(v3{x, y, r.z + 2}, v3{x + 6, y + 6, r.z + 2 + tall})
		t.later(func() {
			for _, p := range []v3{{x, y + 6, r.z}, {x + 6, y + 6, r.z}, {x + 6, y, r.z}} {
				t.line3(mark{base, details, 0.4}, p, p.up(2))
			}
			for z := r.z + 4; z < r.z+2+tall; z += 2 {
				t.line3(mark{base, details, 0.22}, v3{x, y + 6, z}, v3{x + 6, y + 6, z}, v3{x + 6, y, z})
			}
		})
	}
}

// skyline draws the city behind a low building that faces x.
func (t *town) skyline(low int) {
	t.cityBehind = true
	rng := t.rng
	highest := t.visible(110) + 20
	for row, x := 0, -16; row < 3 || low+24*(row-1) < highest && row < 8; row, x = row+1, x-28 {
		far := 0.05 * float64(min(row, 3))
		for y := -10 + rng.Intn(10); y < t.far; {
			wide, deep := 14+rng.Intn(12), 12+rng.Intn(6)
			h := low + 10 + 24*row + rng.Intn(50)
			if !t.seen(v3{x, y + wide, h}, -60) && !t.seen(v3{x, y, low}, -60) {
				y += wide + 3 + rng.Intn(10)
				continue
			}
			t.newObject()
			t.add(v3{x - deep, y, 0}, v3{x, y + wide, h}, mark{base, edges, 0.28 - far})
			for _, f := range []face{
				{v3{x, y + wide, 0}, v3{0, -1, 0}, wide, h},
				{v3{x - deep, y + wide, 0}, v3{1, 0, 0}, deep, h},
			} {
				for v := h - 8; v > low-40 && v > 0; v -= 8 {
					for u := 2; u+3 < f.w; u += 5 {
						t.pane(f, u, v, 0.36-1.2*far)
					}
				}
			}
			if rng.Intn(2) == 0 {
				p := v3{x - deep/2, y + wide/2, h}
				t.bulb(t.red, p.up(11))
				t.later(func() { t.line3(mark{base, details, 0.4}, p, p.up(10)) })
			}
			y += wide + 3 + rng.Intn(10)
		}
	}
}

// pane draws a window of a distant building.
func (t *town) pane(f face, u, v int, light float64) {
	m := mark{base, details, 0.16}
	if t.rng.Float64() < 0.4*t.o.Busyness {
		m = mark{amber, windows, light}
		if t.rng.Intn(5) == 0 {
			m.color = t.anyColor()
		}
	}
	t.later(func() {
		if m.part == details {
			t.rect(m, f, u, v, u+2, v+4)
		} else {
			t.fill(m, f, u, v, u+2, v+3, 0.5)
		}
	})
}
