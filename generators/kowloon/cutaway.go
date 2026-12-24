package kowloon

import (
	"math"

	"github.com/sector-f/hexgrid"
)

const (
	// roomDeep is how far the rooms reach behind the cut, and slabThick is the
	// thickness of the floors and walls that the cut shows.
	roomDeep  = 7
	slabThick = 2
	// cutDeep is how far the walls beside the alleys reach behind the cut.
	cutDeep = 60
	// narrowRoom is the width that all furniture fits, and wideRoom is the width
	// from which a room has the furniture of a wide one.
	narrowRoom = 13
	wideRoom   = 18
	// hallHigh is the height of the halls, and wellHigh is that of the stairwells. Their
	// stairs lead up to stairsHigh.
	hallHigh   = 26
	wellHigh   = 28
	stairsHigh = 12
	// hallRoom and wellRoom are the widths from which a pile has halls and stairwells.
	hallRoom = 21
	wellRoom = 23
	// outsideShare is the share of the signs that hang on the outside wall, and
	// outsideGap is the smallest distance between them in the picture.
	outsideShare = 1.0 / 3
	outsideGap   = 12
)

// hotspot is the middle of a lively part of the picture, where more rooms are lit.
// Its position is relative to the center of the canvas.
type hotspot struct{ x, y float64 }

// cutaway is a block of houses that a cut opens on the side that faces y, like a
// dollhouse. The side that faces x is a closed wall.
type cutaway struct {
	*town
	cut side
	// lo and hi are heights below and above everything that the canvas shows.
	lo, hi   int
	hotspots []hotspot
	alleys   []*gap
	// small, wide, and halls hold the numbers of the furniture and pictures that the
	// next rooms get, so that each appears once before any repeats.
	small, wide, halls []int
}

func (t *town) cutaway() {
	c := &cutaway{
		town: t,
		cut:  side{s: t.space, onY: true, o: v3{-t.far, 0, 0}, len: t.far},
		lo:   (t.v0-t.h-t.w-max(t.c0, -t.c0))/2 - 20,
		hi:   t.sky,
	}
	outside := side{s: t.space, o: v3{0, -t.far - 1, 0}, len: t.far, top: c.hi, base: func(int) int { return c.lo - shopHeight }}
	t.walls = []side{outside}
	t.mainWalls = 1
	t.hangSigns(int(math.Ceil(outsideShare*float64(t.o.SignCount))), outsideGap)
	t.build(outside)

	// The hotspots alternate between the upper and the lower half of the cut.
	first, width := float64(-t.w), float64(t.w+t.c0)
	n := max(2, int(width*float64(t.h)/4000))
	half := float64(2*t.rng.Intn(2) - 1)
	for i := range n {
		c.hotspots = append(c.hotspots, hotspot{
			first + width*(float64(i)+0.2+0.6*t.rng.Float64())/float64(n),
			half * (0.2 + 0.5*t.rng.Float64()) * float64(t.h),
		})
		half = -half
	}
	c.open()
	c.furnishAlleys()
}

// open fills the cut with piles of rooms and with alleys, from the corner outward.
func (c *cutaway) open() {
	rng := c.rng
	piles, wall := 1, 5 // the wall at the corner is thick, because it hides the houses behind the outside wall
	for a := c.far; c.c0+a-c.far > -c.w-viewMargin; {
		if piles > 0 {
			wide := 21 + rng.Intn(14)
			c.pile(a-wide, a, wall, a == c.far)
			a, wall = a-wide, 0
			piles--
			continue
		}
		wide := 17 + rng.Intn(4)
		c.alley(a-wide, a)
		a, wall = a-wide, slabThick
		piles = 1 + rng.Intn(2)
	}
}

// slab adds a floor or a wall that the cut shows. The front of all slabs is one
// surface.
func (c *cutaway) slab(object, a0, a1, deep, z0, z1 int) {
	b := c.add(c.cut.p(a0, -deep, z0), c.cut.p(a1, 0, z1), mark{base, edges, 0.16})
	b.cut, b.object = true, object
}

// outline draws where the cut opens a room or an alley.
func (c *cutaway) outline(a0, a1, z0, z1 int) {
	f := c.cut.front(a0, a1, 0, z0, z1)
	c.first = append(c.first, c.own(func() { c.rect(mark{base, edges, 0.5}, f, 0, 0, f.w, f.h) }))
}

// pile stacks rooms between a0 and a1. It has a wall on the left, and with a wall
// thickness above 0, one on the right.
func (c *cutaway) pile(a0, a1, wall int, corner bool) {
	rng := c.rng
	c.newObject()
	house := c.object
	c.slab(house, a0, a0+slabThick, cutDeep, c.lo-20, c.hi)
	if wall > 0 {
		deep := cutDeep
		if corner { // the wall must not reach into the houses behind the outside wall
			deep = roomDeep + 1
		}
		c.slab(house, a1-wall, a1, deep, c.lo-20, c.hi)
	}
	a0, a1 = a0+slabThick, a1-wall
	n := a1 - a0
	for z, floor := c.lo-rng.Intn(14), rng.Intn(6); z < c.hi; floor++ {
		high := 14 + rng.Intn(4)
		var furnish func(*room)
		switch {
		case floor%7 == 6 && n >= hallRoom:
			high, furnish = hallHigh, (*room).hall
		case floor%7 == 3 && n >= wellRoom:
			high, furnish = wellHigh, (*room).stairwell
		}
		c.slab(house, a0, a1, roomDeep, z-slabThick, z)
		if spare := n - 2*narrowRoom - 1; furnish == nil && spare >= 0 && rng.Intn(4) > 0 {
			m := a0 + narrowRoom + rng.Intn(spare+1)
			c.slab(house, m, m+1, roomDeep, z, z+high)
			c.room(a0, m, z, high, nil)
			c.room(m+1, a1, z, high, nil)
		} else {
			c.room(a0, a1, z, high, furnish)
		}
		z += high + slabThick
	}
}

// lively returns how near a point is to a hotspot, from 0 to 1.
func (c *cutaway) lively(p v3) float64 {
	q, best := c.project(p), 0.0
	for _, h := range c.hotspots {
		dx, dy := float64(q.x)-h.x, (float64(q.y)-h.y)/1.4
		best = max(best, math.Exp(-(dx*dx+dy*dy)/(2*30*30)))
	}
	return best
}

// room is a room that the cut opens. Its coordinates are x, which runs along the back
// wall, b, which is the distance from it, and the height z above the floor.
type room struct {
	*cutaway
	a0, n, z, high int
	lit            bool
	// color and light are how the furniture looks.
	color int
	light float64
}

// room opens a room. If furnish is nil, the room gets the next furniture for its width.
func (c *cutaway) room(a0, a1, z, high int, furnish func(*room)) {
	rng, tall := c.rng, furnish != nil
	r := &room{cutaway: c, a0: a0, n: a1 - a0, z: z, high: high, color: base, light: 0.25}
	c.newObject()
	c.cut.add(a0, a1, -roomDeep-1, -roomDeep, z, z+high, mark{base, edges, 0.16})
	c.outline(a0, a1, z, z+high)
	middle := r.p(r.n/2, roomDeep, high/2)
	if !c.seen(middle, -30) {
		return
	}
	lively := c.lively(middle)
	r.lit = rng.Float64() < c.o.Busyness*(0.17+1.35*lively) || tall && c.o.Busyness*lively > 0.15
	if r.lit {
		r.color, r.light = amber, 0.42
		if rng.Intn(5) < 3 {
			r.color = c.pick()
		}
		strength, size := 0.24+0.2*rng.Float64(), 0.5
		if tall {
			strength, size = 0.12, 0.4
		}
		c.last = append(c.last, c.own(func() {
			back, left := r.front(0, r.n, 0, 0, high), c.cut.flank(a0, -roomDeep, 0, z, z+high)
			drawn := c.fill(mark{r.color, windows, strength}, back, 1, 1, r.n-1, high-1, size)
			if c.fill(mark{r.color, windows, strength / 2}, left, 1, 1, roomDeep-1, high-1, size*0.7) || drawn {
				c.litWindows++
			}
		}))
	}
	if tall {
		furnish(r)
		return
	}
	if !r.lit && rng.Intn(7) == 0 {
		return // an empty room
	}
	next, kinds := &c.small, smallRooms
	if r.n >= wideRoom {
		next, kinds = &c.wide, wideRooms
	}
	if len(*next) == 0 {
		*next = rng.Perm(len(kinds))
	}
	kind := (*next)[0]
	*next = (*next)[1:]
	kinds[kind](r)
}

var (
	smallRooms = []func(*room){(*room).bunks, (*room).den, (*room).shrine, (*room).storage, (*room).racks, (*room).table, (*room).bedroom}
	wideRooms  = []func(*room){
		(*room).arcade, (*room).bar, (*room).kitchen, (*room).lounge, (*room).barber, (*room).garden,
		(*room).aquarium, (*room).racks, (*room).workshop, (*room).bunks,
	}
)

func (r *room) p(x, b, z int) v3 { return r.cut.p(r.a0+x, b-roomDeep, r.z+z) }

func (r *room) front(x0, x1, b, z0, z1 int) face {
	return r.cut.front(r.a0+x0, r.a0+x1, b-roomDeep, r.z+z0, r.z+z1)
}

func (r *room) box(x0, x1, b0, b1, z0, z1 int) {
	r.cut.add(r.a0+x0, r.a0+x1, b0-roomDeep, b1-roomDeep, r.z+z0, r.z+z1, mark{r.color, scenery, r.light})
}

// free returns how much of the width of the room is visible at the distance b from
// the back wall. The wall on the right hides the rest.
func (r *room) free(b int) int { return r.n - roomDeep + b }

// row calls put with the places of things that stand side by side with the given gap,
// as many as are fully visible, but at least one.
func (r *room) row(b, wide, gap int, put func(x int)) {
	free := r.free(b)
	count := max(1, (free+gap)/(wide+gap))
	x := max(0, min(2, (free-count*(wide+gap)+gap)/2))
	for i := range count {
		put(x + i*(wide+gap))
	}
}

// screen draws a lit panel on the front of a box.
func (r *room) screen(x0, x1, b, z0, z1, color int, light float64) {
	if !r.lit {
		return
	}
	f := r.front(x0, x1, b, z0, z1)
	r.later(func() {
		r.rect(mark{color, scenery, light}, f, 0, 0, f.w, f.h)
		r.fill(mark{color, shops, light * 0.6}, f, 1, 1, f.w-1, f.h-1, 0.5)
	})
}

func (r *room) dots(color int, light, size float64, ps ...v3) {
	if !r.lit {
		return
	}
	r.later(func() {
		for _, p := range ps {
			r.dot3(mark{color, scenery, light}, p, size, filled)
		}
	})
}

func (r *room) line(ps ...v3) {
	r.later(func() { r.line3(mark{r.color, scenery, r.light}, ps...) })
}

// hangLamp hangs a lamp from the ceiling.
func (r *room) hangLamp(x, b, z int) {
	if r.lit {
		r.bulb(r.color, r.p(x, b, z))
		r.line(r.p(x, b, z+1), r.p(x, b, r.high))
	}
}

// hall has tables below a neon picture on the back wall.
func (r *room) hall() {
	m, detail := mark{base, signs, 0.35}, mark{base, signs, 0.35}
	if r.lit {
		m, detail = mark{r.pick(), signs, 1}, mark{amber, signs, 1}
	}
	f := r.front(0, r.free(0), 0, 5, r.high-roomDeep+3)
	var picture []string
	for picture == nil || len(picture[0])+2 > f.w { // the narrow pictures fit every hall
		if len(r.halls) == 0 {
			r.halls = r.rng.Perm(len(pictures))
		}
		picture, r.halls = pictures[r.halls[0]], r.halls[1:]
	}
	r.later(func() { r.drawPicture(f, picture, m, detail, r.lit) })
	r.row(3, 5, 3, func(x int) {
		r.box(x, x+5, 3, 6, 2, 3)
		r.box(x+2, x+3, 4, 5, 0, 2)
	})
}

func (r *room) arcade() {
	r.row(1, 4, 1, func(x int) {
		r.box(x, x+4, 1, 4, 0, 9)
		r.box(x, x+4, 4, 6, 0, 4)
		r.screen(x, x+4, 4, 4, 9, r.anyColor(), 0.75)
	})
}

// bar has shelves with bottles behind the counter.
func (r *room) bar() {
	for _, z := range []int{2, 5} {
		r.box(1, r.free(0), 0, 1, z, z+1)
		for x := 2; x < r.free(0); x++ {
			if color := r.rng.Intn(colorCount + 1); color > base && color < colorCount {
				r.dots(color, 0.8, 0.5, r.p(x, 1, z+2))
			}
		}
	}
	end := r.free(4) - 1
	r.box(2, end, 4, 6, 0, 4)
	for x := 5; x < end-1; x += 6 {
		r.hangLamp(x, 5, 9)
	}
}

// kitchen has pots on the fire and a hood above them.
func (r *room) kitchen() {
	end := r.free(1) - 1
	r.box(1, end, 1, 5, 0, 4)
	for x := 2; x+3 < end; x += 5 {
		r.box(x, x+3, 2, 4, 5, 7)
		r.dots(r.red, 1, 0.5, r.p(x+1, 4, 4), r.p(x+2, 4, 4))
	}
	r.box(2, end-1, 1, 4, 9, 11)
}

// lounge has a sofa, a low table, and if there is room, a television.
func (r *room) lounge() {
	r.box(1, 9, 0, 3, 0, 2)
	r.box(1, 9, 0, 1, 2, 5)
	r.box(1, 2, 1, 3, 2, 3)
	r.box(8, 9, 1, 3, 2, 3)
	r.box(4, 8, 5, 7, 1, 2)
	r.hangLamp(6, 5, 9)
	if r.free(1) >= 16 {
		r.box(11, 16, 1, 3, 0, 2)
		r.box(11, 16, 1, 2, 2, 7)
		r.screen(11, 16, 2, 2, 7, r.anyColor(), 0.8)
	}
}

// barber has chairs in front of mirrors.
func (r *room) barber() {
	r.row(0, 5, 2, func(x int) {
		r.screen(x, x+5, 0, 2, 8, second, 0.6)
		r.box(x+1, x+4, 3, 6, 2, 3)
		r.box(x+1, x+2, 3, 6, 3, 6)
		r.box(x+2, x+3, 4, 5, 0, 2)
	})
}

// garden grows plants on two shelves.
func (r *room) garden() {
	end := r.free(1) - 1
	for _, z := range []int{1, 5} {
		r.box(1, end, 1, 5, z, z+1)
		for x := 2; x < end; x++ {
			r.dots(third, 0.8, 0.5, r.p(x, 4, z+1+x%2), r.p(x, 2, z+2))
		}
	}
	for _, x := range []int{1, end} {
		r.line(r.p(x, 5, 0), r.p(x, 5, 9))
	}
}

func (r *room) aquarium() {
	end := r.free(1) - 1
	r.box(1, end, 1, 5, 0, 2)
	r.box(1, end, 1, 5, 2, 9)
	f := r.front(1, end, 5, 2, 9)
	var fish []v3
	for x := 2 + r.rng.Intn(3); x+2 < f.w; x += 4 + r.rng.Intn(3) {
		v := 2 + r.rng.Intn(4)
		fish = append(fish, f.at(x, v), f.at(x+1, v))
	}
	r.dots(amber, 1, 0.6, fish...)
	if r.lit {
		r.later(func() { r.fill(mark{second, shops, 0.4}, f, 1, 1, f.w-1, 6, 0.5) })
	}
}

// racks are full of machines with small lights.
func (r *room) racks() {
	r.row(2, 4, 1, func(x int) {
		r.box(x, x+4, 2, 6, 0, 11)
		f := r.front(x, x+4, 6, 0, 11)
		var on []v3
		for v := 1; v < f.h; v++ {
			for u := 1; u < f.w; u++ {
				if r.rng.Intn(5) < 3 {
					on = append(on, f.at(u, v))
				}
			}
		}
		r.dots(r.anyColor(), 0.7, 0.35, on...)
	})
}

// workshop has benches with machines on them.
func (r *room) workshop() {
	r.row(2, 8, 2, func(x int) {
		r.box(x, x+8, 2, 5, 3, 4)
		r.box(x, x+1, 4, 5, 0, 3)
		r.box(x+7, x+8, 4, 5, 0, 3)
		r.box(x+1, x+4, 2, 4, 4, 7)
		r.box(x+5, x+7, 3, 4, 4, 5)
		r.hangLamp(x+4, 5, 9)
	})
}

func (r *room) bunks() {
	r.row(2, 8, 2, func(x int) {
		for _, z := range []int{1, 7} {
			r.box(x, x+8, 2, 6, z, z+1)
			r.box(x, x+2, 2, 6, z+1, z+2)
		}
		for _, end := range []int{x, x + 8} {
			r.line(r.p(end, 6, 0), r.p(end, 6, 10))
		}
	})
}

// den has a desk with two monitors.
func (r *room) den() {
	r.box(0, 8, 2, 5, 3, 4)
	r.box(0, 1, 4, 5, 0, 3)
	r.box(7, 8, 4, 5, 0, 3)
	for _, x := range []int{0, 4} {
		r.box(x, x+4, 2, 3, 4, 8)
		r.screen(x, x+4, 3, 4, 8, r.anyColor(), 0.9)
	}
	r.box(3, 6, 6, 7, 1, 5)
}

func (r *room) shrine() {
	for k := range 3 {
		r.box(k, 8-k, 2, 7-k, k, k+1)
	}
	r.box(2, 6, 2, 3, 3, 8)
	r.screen(2, 6, 3, 3, 8, r.red, 0.9)
	r.dots(amber, 1, 0.7, r.p(1, 6, 2), r.p(7, 6, 2), r.p(3, 5, 3), r.p(5, 5, 3))
}

// stairwell has steps that lead up to a landing. Its door is in the back wall, because it
// leads deeper into the building, while an alley may lie behind the wall on the left.
func (r *room) stairwell() {
	const wide, deep = 6, 5 // of the landing, and the steps are as deep
	r.box(0, wide, 0, deep, 0, stairsHigh)
	for k := 1; 2*k < stairsHigh; k++ {
		r.box(wide+2*k-2, wide+2*k, 0, deep, 0, stairsHigh-2*k)
	}
	m := mark{r.color, scenery, r.light}
	if r.lit {
		m = mark{r.pick(), scenery, 0.9}
	}
	door := r.front(1, wide-1, 0, stairsHigh, stairsHigh+7)
	r.later(func() {
		r.rect(m, door, 0, 0, door.w, door.h)
		if r.lit {
			r.fill(mark{m.color, shops, 0.55}, door, 1, 1, door.w-1, door.h-1, 0.5)
		}
	})
}

func (r *room) storage() {
	r.row(2, 4, 1, func(x int) {
		for k := range 1 + r.rng.Intn(3) {
			r.box(x, x+4, 2, 6, 4*k, 4*k+4)
		}
	})
}

func (r *room) table() {
	r.box(0, 2, 3, 5, 0, 2)
	r.box(3, 8, 2, 6, 3, 4)
	r.box(5, 6, 4, 5, 0, 3)
	if r.free(3) >= 11 {
		r.box(9, 11, 3, 5, 0, 2)
	}
	r.hangLamp(5, 4, 9)
}

func (r *room) bedroom() {
	r.box(0, 8, 2, 6, 0, 2)
	r.box(0, 2, 2, 6, 2, 3)
	r.box(0, 1, 2, 6, 3, 5)
	r.hangLamp(5, 4, 10)
}

// gap is an alley between two piles of rooms.
type gap struct {
	a0, a1, floor int
	// next is the height from which there is still room for signs and laundry.
	next int
}

// alley opens an alley with a lit door at its end and cellars below it.
func (c *cutaway) alley(a0, a1 int) {
	rng, w := c.rng, c.cut
	// Its ground lies in the lower part of the picture.
	at := c.project(w.p((a0+a1)/2, 0, 0)).y
	floor := (at - int(float64(c.h)*(0.62+0.14*rng.Float64()))) / 2
	c.newObject()
	ground := c.object
	c.slab(ground, a0, a1, cutDeep, floor-slabThick, floor)
	for z := floor - slabThick; z > c.lo; {
		const high = 14
		z -= high
		c.room(a0, a1, z, high, nil)
		z -= slabThick
		c.slab(ground, a0, a1, roomDeep, z, z+slabThick)
	}
	c.outline(a0, a1, floor, c.hi)
	c.alleyWall(a0, a1-a0, floor)

	color, door := c.pick(), w.flank(a0, -10, -4, floor, floor+10)
	c.shine(w.p(a0+4, -6, floor+4), color, 26)
	c.later(func() {
		c.rect(mark{color, shops, 0.6}, door, 0, 0, 6, 10)
		if c.fill(mark{color, shops, 0.5}, door, 1, 1, 5, 9, 0.5) {
			c.shopCount++
		}
		for a := a0 + 1; a < a1 && c.o.Reflections == ReflectionsFaint; a++ {
			for b := -20; b < 0; b++ {
				if d := math.Hypot(float64(a-a0), float64(b+7)*1.3); d < 14 {
					c.dot3(mark{color, reflections, 0.25}, w.p(a, b, floor), 0.42-0.024*d, filled)
				}
			}
		}
	})
	c.alleys = append(c.alleys, &gap{a0, a1, floor, floor + shopHeight + rng.Intn(8)})
}

// alleyWall puts windows, balconies, and air conditioners on the wall at a0, which is
// visible as far behind the cut as the alley is wide.
func (c *cutaway) alleyWall(a0, wide, floor int) {
	rng, w := c.rng, c.cut
	for z := floor + shopHeight; z < c.hi; z += storey {
		for b := -5; b > -wide; b -= 6 {
			switch rng.Intn(6) {
			case 0, 1, 2:
				f, light := w.flank(a0, b, b+4, z+2, z+9), mark{amber, windows, 0.45}
				if rng.Intn(3) == 0 {
					light.color = c.anyColor()
				}
				lit := rng.Float64() < c.o.Busyness
				c.later(func() {
					if !lit {
						c.rect(mark{base, details, 0.35}, f, 0, 0, 4, 7)
						return
					}
					c.rect(light, f, 0, 0, 4, 7)
					if c.fill(light, f, 1, 1, 3, 6, 0.5) {
						c.litWindows++
					}
				})
			case 3:
				w.addPlain(a0, a0+3, b, b+5, z+1, z+9)
				f := w.flank(a0+3, b, b+5, z+1, z+9)
				c.later(func() {
					for u := 1; u < 5; u++ {
						c.line3(mark{base, details, 0.35}, f.at(u, 0), f.at(u, 8))
					}
				})
			case 4:
				w.addPlain(a0, a0+2, b, b+4, z+3, z+7)
				f := w.flank(a0+2, b, b+4, z+3, z+7)
				c.later(func() { c.dot3(mark{base, details, 0.4}, f.at(2, 2), 1.35, hexgrid.ComponentStyleDouble) })
			}
		}
	}
	c.later(func() { // pipes
		for _, b := range []int{-1, -2} {
			c.line3(mark{base, details, 0.45}, w.p(a0, b, floor), w.p(a0, b, c.hi))
		}
	})
}

// furnishAlleys hangs signs in the alleys, one in each in turn, with cables or laundry
// between them.
func (c *cutaway) furnishAlleys() {
	for i, open := c.rng.Intn(3), true; open; i++ {
		open = false
		for _, g := range c.alleys {
			if g.next < c.hi {
				open = true
				if c.signCount < c.o.SignCount {
					c.hangAcross(g, i%3)
				}
				c.stringAcross(g)
			}
		}
	}
}

// hangAcross hangs a sign between the walls of an alley. kind 0 is a large sign, and
// kind 2 is one with a picture.
func (c *cutaway) hangAcross(g *gap, kind int) {
	const back, front = -5, -2
	rng, w := c.rng, c.cut
	room := g.a1 - g.a0 + back - 2 // the wall on the right hides the rest
	h := hanging{form: blade, flat: true, size: 1 + rng.Intn(2), writing: rng.Intn(writingCount), b0: back, b1: front}
	switch kind {
	case 0:
		h.size, h.writing = 2+rng.Intn(2), lightbox
	case 2:
		var narrow [][]string
		for _, p := range pictures {
			if len(p[0])+2 <= room {
				narrow = append(narrow, p)
			}
		}
		if len(narrow) > 0 {
			h.form, h.picture, h.writing = image, narrow[rng.Intn(len(narrow))], bulbs
		}
	}
	var wide, tall int
	if h.form == image {
		wide, tall = len(h.picture[0])+2, len(h.picture)+4
	} else {
		if h.size == 1 {
			h.writing = tubes
		}
		length := 3 + rng.Intn(4)
		if h.size == 3 {
			length = 4
		}
		for h.text = c.words.pick(length); h.text == ""; length++ {
			h.text = c.words.pick(length)
		}
		c.words.use(h.text)
		for h.size > 1 && columnHeight(len(h.text), h.size) > maxColumn {
			h.size--
		}
		wide, tall = 2*h.size+4, columnHeight(len(h.text), h.size)
	}
	light := 0.8 + 0.2*rng.Float64()
	if rng.Float64() < brokenSigns {
		light = 0.22
	}
	h.mark = mark{c.pick(), signs, light}
	h.a0 = g.a0 + 2 + rng.Intn(max(1, room-wide+1))
	h.a1, h.z0, h.z1 = h.a0+wide, g.next, g.next+tall
	g.next += tall
	c.hang(w, h)
	c.later(func() { // the bars that hold it
		for _, z := range []int{h.z0 + 3, h.z1 - 3} {
			c.line3(mark{base, details, 0.5}, w.p(g.a0, back+2, z), w.p(h.a0, back+2, z))
			c.line3(mark{base, details, 0.5}, w.p(h.a1, back+2, z), w.p(g.a1, back+2, z))
		}
	})
	for _, z := range []int{h.z0, (h.z0 + h.z1) / 2, h.z1} {
		if c.seen(w.p(h.a0+wide/2, front, z), 0) {
			c.signCount++
			c.signShapes = append(c.signShapes, w.shape(h.a0, h.a1, back, front, h.z0, h.z1))
			return
		}
	}
}

// stringAcross hangs laundry or two cables between the walls of an alley.
func (c *cutaway) stringAcross(g *gap) {
	free := 12 + c.rng.Intn(16)
	at, w := g.next+free/2+2, c.cut
	g.next += free
	laundry, color := c.rng.Intn(2) == 0, c.anyColor()
	c.later(func() {
		cable := mark{base, details, 0.5}
		c.line3(cable, w.p(g.a0, -4, at), w.p(g.a1, -4, at))
		if !laundry {
			c.line3(cable, w.p(g.a0, -4, at+1), w.p(g.a1, -4, at+1))
			return
		}
		for a := g.a0 + 3; a+3 < g.a1; a += 5 {
			c.line3(mark{color, details, 0.45}, w.p(a, -4, at), w.p(a, -4, at-4), w.p(a+3, -4, at-4), w.p(a+3, -4, at))
		}
	})
}
