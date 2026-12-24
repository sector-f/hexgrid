package kowloon

import (
	"math"
	"math/rand"

	"github.com/sector-f/hexgrid"
)

// v3 is a point in space. x runs down to the right in the picture, y down to the
// left, and z up. One unit is one lattice step.
type v3 struct{ x, y, z int }

func (p v3) add(q v3) v3  { return v3{p.x + q.x, p.y + q.y, p.z + q.z} }
func (p v3) mul(k int) v3 { return v3{p.x * k, p.y * k, p.z * k} }

// up returns the point at the given height above p.
func (p v3) up(z int) v3 { return v3{p.x, p.y, p.z + z} }

func sign(n int) int { return max(-1, min(1, n)) }

// The faces of a box that the viewer sees.
const (
	top = iota
	faceX
	faceY
)

type box struct {
	lo, hi v3
	// mark is how the edges look. With a light of 0, the lamps nearby color them.
	mark mark
	// wet marks the ground, which shows markings and reflections.
	wet bool
	// cut marks a part of a cut through the houses. The faces of such boxes along the
	// cut are one surface.
	cut bool
	// object is the thing that the box belongs to, for the background tiles.
	object int
}

// tri is one of the triangles between the lattice lines. Its left side is in column
// c, and k is the row of its middle.
type tri struct{ c, k int }

// facet is a part of a face of a box. box is -1 if there is nothing.
type facet struct {
	box, face int
	// plane is the coordinate that all points of the face share.
	plane int
}

var nothing = facet{box: -1}

// depth returns how near a facet is at a point of the picture.
func (f facet) depth(c, v float64) float64 {
	switch f.face {
	case top:
		return v + 3*float64(f.plane)
	case faceX:
		return 3*float64(f.plane) - 1.5*c - v/2
	}
	return 1.5*c + 3*float64(f.plane) - v/2
}

// lamp lights the edges and the ground around it.
type lamp struct {
	x, y, z float64
	color   int
	power   float64
	// high reports that the lamp is too high above the ground for a reflection.
	high bool
}

// space holds the boxes that the picture shows, and it draws on their surfaces.
type space struct {
	*art
	rng *rand.Rand
	// c0 and v0 are where the origin is in the picture.
	c0, v0 int
	boxes  []box
	lights []lamp
	// object is the thing that new boxes belong to.
	object int
	// view holds the nearest facet in each triangle of the picture.
	view []facet
	// paint holds what lies on the surfaces, which needs view. first holds what comes
	// before the edges of the boxes, and last holds what fills the rest of a surface.
	paint, first, last []func()
	// aerials holds what follows paint, because it depends on the lit windows.
	aerials []func()
	posts   []post
	// rooms holds the space that things take up, including the air in them.
	rooms []claim
}

// none is no thing at all.
const none = -1

// post is a lamp that no line may cross.
type post struct {
	color, object int
	p             v3
}

// claim is the space of one thing. Nothing that belongs to another thing is drawn in it.
type claim struct {
	lo, hi v3
	object int
}

// claim keeps the lines and dots of all other things out of a box, but not out of its
// surface. The box belongs to the thing that new boxes belong to.
func (s *space) claim(p, q v3) {
	lo, hi := corners(p, q)
	s.rooms = append(s.rooms, claim{lo, hi, s.object})
}

// isEmpty reports whether no box reaches into the space between two corners.
func (s *space) isEmpty(p, q v3) bool {
	lo, hi := corners(p, q)
	for _, b := range s.boxes {
		if b.overlaps(lo, hi) {
			return false
		}
	}
	return true
}

func (b box) overlaps(lo, hi v3) bool {
	return b.lo.x < hi.x && lo.x < b.hi.x && b.lo.y < hi.y && lo.y < b.hi.y && b.lo.z < hi.z && lo.z < b.hi.z
}

func corners(p, q v3) (lo, hi v3) {
	return v3{min(p.x, q.x), min(p.y, q.y), min(p.z, q.z)}, v3{max(p.x, q.x), max(p.y, q.y), max(p.z, q.z)}
}

// taken reports whether a line from p to q, or a dot if both are the same point, lies in
// the space of another thing.
func (s *space) taken(p, q v3) bool {
	in := func(a, b, lo, hi int) bool { return a+b > 2*lo && a+b < 2*hi }
	for _, c := range s.rooms {
		if c.object != s.painting && in(p.x, q.x, c.lo.x, c.hi.x) && in(p.y, q.y, c.lo.y, c.hi.y) && in(p.z, q.z, c.lo.z, c.hi.z) {
			return true
		}
	}
	return false
}

func (s *space) project(p v3) pt { return pt{s.c0 + p.x - p.y, s.v0 + p.x + p.y - 2*p.z} }

// seen reports whether p lies on the canvas, at least margin steps from its edges.
func (s *space) seen(p v3, margin int) bool {
	q := s.project(p)
	return max(q.x, -q.x) < s.w-margin && max(q.y, -q.y) < s.h-2*margin
}

// add puts a box into the space.
func (s *space) add(lo, hi v3, m mark) *box {
	s.boxes = append(s.boxes, box{lo: lo, hi: hi, mark: m, object: s.object})
	return &s.boxes[len(s.boxes)-1]
}

// addPlain puts a box into the space whose edges have the light of the lamps nearby.
func (s *space) addPlain(lo, hi v3) *box { return s.add(lo, hi, mark{part: edges}) }

// newObject makes the boxes that follow belong to a thing of their own.
func (s *space) newObject() { s.object++ }

// later draws something once it is known what is visible.
func (s *space) later(draw func()) { s.paint = append(s.paint, s.own(draw)) }

// own returns a function that draws something for the thing that new boxes belong to.
func (s *space) own(draw func()) func() {
	object := s.object
	return func() {
		s.painting = object
		draw()
	}
}

// shine puts a lamp at p that lights its surroundings.
func (s *space) shine(p v3, color int, power float64) {
	s.lights = append(s.lights, lamp{x: float64(p.x), y: float64(p.y), z: float64(p.z), color: color, power: power})
}

// bulb draws a lamp that no line crosses.
func (s *space) bulb(color int, p v3) { s.posts = append(s.posts, post{color, s.object, p}) }

func (s *space) drawBulbs() {
	for _, l := range s.posts {
		s.painting = l.object
		s.put(mark{l.color, lamps, 1}, l.p, 1.1, filled, true)
	}
}

// The view covers a few triangles more than the canvas.
const viewMargin = 6

func (s *space) viewIndex(t tri) (int, bool) {
	w, h := s.w+viewMargin, s.h+viewMargin
	if t.c < -w || t.c > w || t.k < -h || t.k > h {
		return 0, false
	}
	return (t.c+w)*(2*h+1) + t.k + h, true
}

// facetAt returns the nearest facet in a triangle.
func (s *space) facetAt(t tri) facet {
	if i, ok := s.viewIndex(t); ok {
		return s.view[i]
	}
	return nothing
}

// look finds what is visible in each triangle of the picture.
func (s *space) look() {
	w, h := s.w+viewMargin, s.h+viewMargin
	s.view = make([]facet, (2*w+1)*(2*h+1))
	for i := range s.view {
		s.view[i] = nothing
	}
	put := func(c, k int, f facet) {
		i, ok := s.viewIndex(tri{c, k})
		if !ok {
			return
		}
		x, y := float64(c-s.c0)+0.5, float64(k-s.v0)
		if old := s.view[i]; old == nothing || f.depth(x, y) > old.depth(x, y) {
			s.view[i] = f
		}
	}
	for i, b := range s.boxes {
		// The loops leave out what lies beyond the canvas, because the ground and
		// the walls are long.
		f := facet{i, top, b.hi.z}
		middle := 2*b.hi.z - s.v0
		for y := max(b.lo.y, (middle+s.c0-h-w)/2-2); y < min(b.hi.y, (middle+s.c0+h+w)/2+2); y++ {
			for x := max(b.lo.x, y-s.c0-w, middle-y-h-1); x < min(b.hi.x, y-s.c0+w+2, middle-y+h+1); x++ {
				p := s.project(v3{x, y, b.hi.z})
				put(p.x, p.y+1, f)
				put(p.x-1, p.y+1, f)
			}
		}
		for z := b.lo.z; z < b.hi.z; z++ {
			f := facet{i, faceY, b.hi.y}
			for x := max(b.lo.x, b.hi.y-s.c0-w); x < min(b.hi.x, b.hi.y-s.c0+w+1); x++ {
				p := s.project(v3{x, b.hi.y, z})
				put(p.x, p.y-1, f)
				put(p.x, p.y, f)
			}
			f = facet{i, faceX, b.hi.x}
			for y := max(b.lo.y, b.hi.x+s.c0-w-1); y < min(b.hi.y, b.hi.x+s.c0+w+1); y++ {
				p := s.project(v3{b.hi.x, y, z})
				put(p.x-1, p.y-1, f)
				put(p.x-1, p.y, f)
			}
		}
	}
}

// around returns the six triangles that meet at p, clockwise from the upper right.
func around(p pt) [6]tri {
	return [6]tri{
		{p.x, p.y - 1}, {p.x, p.y}, {p.x, p.y + 1},
		{p.x - 1, p.y + 1}, {p.x - 1, p.y}, {p.x - 1, p.y - 1},
	}
}

// beside returns the two triangles beside the line between two neighbors.
func beside(a, b pt) (tri, tri) {
	e := edgeBetween(a, b)
	a, b = e.a, e.b
	switch {
	case a.x == b.x:
		return tri{a.x - 1, a.y + 1}, tri{a.x, a.y + 1}
	case b.y > a.y:
		return tri{a.x, a.y}, tri{a.x, a.y + 1}
	}
	return tri{a.x, a.y - 1}, tri{a.x, a.y}
}

// clear reports whether nothing in a triangle is in front of a point with the given
// place in the picture and depth.
func (s *space) clear(t tri, c, v, depth float64) bool {
	f := s.facetAt(t)
	return f == nothing || f.depth(c-float64(s.c0), v-float64(s.v0)) <= depth+0.01
}

// line3 draws the visible parts of a line through points in space. Neighboring
// points must differ in one coordinate only. It reports whether it drew anything.
func (s *space) line3(m mark, ps ...v3) bool {
	drawn := false
	for i := range ps[1:] {
		p, q := ps[i], ps[i+1]
		for p != q {
			n := v3{p.x + sign(q.x-p.x), p.y + sign(q.y-p.y), p.z + sign(q.z-p.z)}
			a, b := s.project(p), s.project(n)
			c, v := float64(a.x+b.x)/2, float64(a.y+b.y)/2
			depth := float64(p.x+p.y+p.z+n.x+n.y+n.z) / 2
			t, u := beside(a, b)
			if s.clear(t, c, v, depth) && s.clear(u, c, v, depth) && !s.taken(p, n) && s.line(m, a, b, depth) {
				drawn = true
			}
			p = n
		}
	}
	return drawn
}

// crossesDots reports whether there are dots behind a line from p to q.
func (s *space) crossesDots(p, q v3) bool {
	step := v3{sign(q.x - p.x), sign(q.y - p.y), sign(q.z - p.z)}
	for ; ; p = p.add(step) {
		if depth, ok := s.depths[s.project(p)]; ok && depth < float64(p.x+p.y+p.z) {
			return true
		}
		if p == q {
			return false
		}
	}
}

// dot3 draws a component at a point in space if nothing hides any of it. It reports
// whether it did.
func (s *space) dot3(m mark, p v3, size float64, style hexgrid.ComponentStyle) bool {
	return s.put(m, p, size, style, false)
}

func (s *space) put(m mark, p v3, size float64, style hexgrid.ComponentStyle, lamp bool) bool {
	if s.taken(p, p) {
		return false
	}
	q := s.project(p)
	for _, t := range around(q) {
		if !s.clear(t, float64(q.x), float64(q.y), float64(p.x+p.y+p.z)) {
			return false
		}
	}
	return s.dot(m, q, size, style, float64(p.x+p.y+p.z), lamp)
}

// drawEdges draws the visible edges of all boxes.
func (s *space) drawEdges() {
	for x := -s.w - 3; x <= s.w+3; x++ {
		for y := -s.h - 4; y <= s.h+4; y++ {
			if (x+y)&1 != 0 {
				continue
			}
			a := pt{x, y}
			for _, b := range []pt{{x, y + 2}, {x + 1, y + 1}, {x + 1, y - 1}} {
				s.drawEdge(a, b)
			}
		}
	}
}

// drawEdge draws the line from a to b if two different facets meet there.
func (s *space) drawEdge(a, b pt) {
	t, u := beside(a, b)
	f, g := s.facetAt(t), s.facetAt(u)
	if f == g || s.isCut(f) && s.isCut(g) {
		return
	}
	c, v := float64(a.x+b.x)/2-float64(s.c0), float64(a.y+b.y)/2-float64(s.v0)
	// The edge belongs to the nearer facet, or to the brighter one if they touch.
	if f == nothing {
		f = g
	} else if g != nothing {
		near := g.depth(c, v) - f.depth(c, v)
		if near > 0.01 || near >= -0.01 && s.boxes[g.box].mark.light > s.boxes[f.box].mark.light {
			f = g
		}
	}
	m := s.boxes[f.box].mark
	if m.light == 0 {
		m.color, m.light = s.lit(f.point(c, v))
	}
	s.painting = s.boxes[f.box].object
	s.line(m, a, b, f.depth(c, v))
}

// isCut reports whether a facet is a part of the surface of a cut, which faces y.
func (s *space) isCut(f facet) bool {
	return f != nothing && f.face == faceY && f.plane == 0 && s.boxes[f.box].cut
}

// point returns the point in space where a facet shows at a point of the picture.
func (f facet) point(c, v float64) (x, y, z float64) {
	plane := float64(f.plane)
	switch f.face {
	case top:
		return (c + v + 2*plane) / 2, (v + 2*plane - c) / 2, plane
	case faceX:
		return plane, plane - c, (2*plane - c - v) / 2
	}
	return plane + c, plane, (2*plane + c - v) / 2
}

// lit returns the color and the brightness that the lamps give an edge at a point.
func (s *space) lit(x, y, z float64) (int, float64) {
	var sum [colorCount]float64
	for _, l := range s.lights {
		dx, dy, dz := x-l.x, y-l.y, z-l.z
		sum[l.color] += l.power / (dx*dx + dy*dy + dz*dz + 12)
	}
	color := brightest(sum)
	if sum[color] < 0.16 {
		return base, 0.3
	}
	// The brightness has steps, so that the traces stay long.
	return color, 0.1 * math.Round(10*min(0.5, 0.18+0.5*sum[color]))
}

func brightest(sum [colorCount]float64) int {
	best := 0
	for i, v := range sum {
		if v > sum[best] {
			best = i
		}
	}
	return best
}

// face is a flat, upright area. u runs to the right and v runs up.
type face struct {
	o, du v3
	w, h  int
}

func (f face) at(u, v int) v3 { return f.o.add(f.du.mul(u)).up(v) }

func (s *space) rect(m mark, f face, u0, v0, u1, v1 int) {
	s.line3(m, f.at(u0, v0), f.at(u1, v0), f.at(u1, v1), f.at(u0, v1), f.at(u0, v0))
}

// fill draws a dot at each point of an area. It reports whether any is visible.
func (s *space) fill(m mark, f face, u0, v0, u1, v1 int, size float64) bool {
	drawn := false
	for u := u0; u <= u1; u++ {
		for v := v0; v <= v1; v++ {
			if s.dot3(m.at(m.light*(0.8+0.2*s.rng.Float64())), f.at(u, v), size, filled) {
				drawn = true
			}
		}
	}
	return drawn
}

// shape is the outline of a box in the picture. A box shows as a hexagon whose sides
// lie on three pairs of parallel lines, and shape holds where these lines are: at the
// values of x-y, x-z, and y-z.
type shape struct{ lo, hi [3]int }

func shapeOf(lo, hi v3) shape {
	return shape{
		[3]int{lo.x - hi.y, lo.x - hi.z, lo.y - hi.z},
		[3]int{hi.x - lo.y, hi.x - lo.z, hi.y - lo.z},
	}
}

// near reports whether two shapes come closer to each other than gap. With a gap of
// 0, it reports whether they overlap, and with a negative one, whether they overlap
// by more than that.
func (a shape) near(b shape, gap int) bool {
	for i := range a.lo {
		if a.lo[i] >= b.hi[i]+gap || b.lo[i] >= a.hi[i]+gap {
			return false
		}
	}
	return true
}

func nearAny(a shape, others []shape, gap int) bool {
	for _, b := range others {
		if a.near(b, gap) {
			return true
		}
	}
	return false
}
