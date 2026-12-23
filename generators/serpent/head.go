package serpent

import (
	"math/rand"

	"github.com/sector-f/hexgrid"
)

// headDesign is one kind of head. Its frame has its origin at the end of the neck.
type headDesign struct {
	// outline leads from the back of the neck around the head to its underside.
	outline []move
	// room is the space that the head needs with its horns and its mane.
	room box
	// pearl is the distance from the neck to the pearl.
	pearl float64
	draw  func(*head)
	// scale draws the pattern of the skin at a position.
	scale func(h *head, p pos, edge bool)
}

// pearlRadius is the distance from the middle of the pearl to its outer ring.
const pearlRadius = 8

var designs = map[string]headDesign{
	HeadDragon: {
		outline: []move{uf(6), fw(3), uf(4), fw(5), df(4), fw(2), df(3), fw(5), uf(4), fw(4), df(4), db(5), bk(3), db(2), bk(8), db(3), df(6), fw(7), uf(4), fw(3), db(7), bk(3), db(3), bk(3), ub(3), bk(6), ub(2), bk(4), ub(2), bk(5), ub(2)},
		room:    box{-19, 48, -24, 33}, pearl: 47, draw: (*head).drawDragon, scale: (*head).plate,
	},
	HeadViper: {
		outline: []move{uf(5), fw(10), df(2), fw(8), df(4), fw(2), df(4), db(3), bk(4), db(2), bk(7), db(4), bk(7), ub(2), bk(3), ub(2)},
		room:    box{0, 42, -13, 13}, pearl: 50, draw: (*head).drawViper, scale: (*head).bead,
	},
	HeadWyrm: {
		outline: []move{uf(7), fw(6), uf(1), fw(4), df(5), fw(8), df(3), fw(3), df(3), db(6), ub(3), ub(2), bk(10), db(3), df(5), fw(9), uf(2), fw(1), db(5), bk(9), db(3), ub(3), bk(4), db(3), ub(3), ub(3), bk(3), ub(2)},
		room:    box{-17, 40, -17, 28}, pearl: 46, draw: (*head).drawWyrm, scale: (*head).plate,
	},
	HeadMachine: {
		outline: []move{uf(5), fw(3), uf(3), fw(9), df(3), fw(9), df(6), db(3), bk(12), db(2), df(6), fw(11), db(5), bk(12), ub(3), bk(6), ub(2), bk(5), ub(2)},
		room:    box{-21, 40, -25, 29}, pearl: 46, draw: (*head).drawMachine, scale: (*head).rivet,
	},
	HeadSkull: {
		outline: []move{uf(7), fw(3), uf(2), fw(6), df(4), fw(4), df(2), fw(4), df(4), db(3), bk(10), db(1), df(4), fw(8), df(2), db(4), bk(9), ub(3), bk(12), ub(2)},
		room:    box{-11, 36, -13, 26}, pearl: 42, draw: (*head).drawSkull, scale: (*head).bone,
	},
}

// head draws a head.
type head struct {
	frame
	*body
	design  headDesign
	rng     *rand.Rand
	outline []pos
	// edge holds the positions of the outline, and inner holds the positions inside it,
	// in a fixed order.
	edge  map[pos]bool
	inner []pos
	in    map[pos]bool
	// plain holds the positions that the pattern of the skin leaves free.
	plain map[pos]bool
	// horns holds the positions of the horns and a gap around them, where no hair grows.
	horns map[pos]bool
	eye   pos
}

// newHead finds the positions of a head and hides the parts of the body behind it.
func newHead(kind string, b *body, rng *rand.Rand) *head {
	h := &head{frame: b.frame(), body: b, design: designs[kind], rng: rng, edge: map[pos]bool{}, in: map[pos]bool{}, plain: map[pos]bool{}, horns: map[pos]bool{}}
	h.outline = h.walk(-0.5, halfWidth, h.design.outline...)
	for _, p := range h.outline {
		h.edge[p] = true
		b.mask[p] = true
	}
	for row := -20; row <= 20; row++ {
		for x := -2; x <= 40; x++ {
			p := h.at(float64(x)+float64(mod(row, 2))/2, row)
			if !h.edge[p] && encloses(h.outline, p) {
				h.inner = append(h.inner, p)
				h.in[p] = true
				b.mask[p] = true
			}
		}
	}
	grow(b.mask, 2)
	return h
}

// encloses reports whether a position lies inside a closed outline.
func encloses(outline []pos, p pos) bool {
	inside := false
	for i, a := range outline {
		b := outline[(i+1)%len(outline)]
		if (a.R > p.R) == (b.R > p.R) {
			continue
		}
		if q := float64(b.Q-a.Q)*float64(p.R-a.R)/float64(b.R-a.R) + float64(a.Q); float64(p.Q) < q {
			inside = !inside
		}
	}
	return inside
}

// drawHead draws the outline, the details, and the skin.
func (h *head) drawHead() {
	h.line(baseLayer, h.outline)
	h.design.draw(h)
	for _, p := range h.inner {
		if h.plain[p] {
			continue
		}
		edge := false
		for _, d := range dirs {
			edge = edge || h.edge[p.Add(d)]
		}
		h.design.scale(h, p, edge)
	}
}

// drawPearl draws the pearl unless something is in its way.
func (h *head) drawPearl() bool {
	middle := h.at(h.design.pearl, -4)
	for _, p := range disc(middle, pearlRadius+2) {
		if h.used[p] || len(h.cellsAt[p]) > 0 || !h.visible(p) {
			return false
		}
	}
	h.component(brightLayer, middle, filled, 1.38)
	for _, p := range disc(middle, 4) {
		if p != middle {
			h.component(accentLayer, p, filled, 1.38-0.2*float64(p.DistanceTo(middle)))
		}
	}
	h.line(accentLayer, hexagon(middle, 6))
	h.line(accentLayer, hexagon(middle, pearlRadius))
	return true
}

// clear keeps the skin away from the positions at most n steps from p.
func (h *head) clear(p pos, n int) {
	for _, q := range disc(p, n) {
		h.plain[q] = true
	}
}

// spot draws a component with free space around it.
func (h *head) spot(layer int, x float64, row int, style hexgrid.ComponentStyle, size float64) pos {
	p := h.at(x, row)
	h.component(layer, p, style, size)
	h.clear(p, int(size*unit+1.6))
	return p
}

// drawEye draws the eye, from which the pattern of the skin spreads.
func (h *head) drawEye(x float64, row int, size float64) {
	h.eye = h.spot(accentLayer, x, row, filled, size)
}

// seam draws a line on the head with free space beside it.
func (h *head) seam(layer int, x float64, row int, moves ...move) {
	path := h.walk(x, row, moves...)
	for _, p := range path {
		h.clear(p, 1)
	}
	h.line(layer, path)
}

// teeth draws a row of teeth. A negative height makes them point down.
func (h *head) teeth(x float64, row, count, size int, up bool) {
	there, back := uf(size), df(size)
	if !up {
		there, back = back, there
	}
	for range count {
		h.line(brightLayer, h.walk(x, row, there, back))
		x += float64(size)
	}
}

// rooted returns the part of a path that starts at the outline of the head. A path
// that starts a few steps away from the outline becomes longer.
func (h *head) rooted(path []pos) []pos {
	if h.edge[path[0]] {
		return path
	}
	if h.in[path[0]] {
		for i, p := range path {
			if h.edge[p] {
				return path[i:]
			}
		}
		return path
	}
	direction := directionOf(path[1].Sub(path[0]))
	// The path must not turn back on itself.
	for _, turn := range []int{3, 2, 4} {
		for n := 1; n <= 5; n++ {
			if p := toward(path[0], direction+turn, n); h.edge[p] {
				return append(line(p, path[0]), path[1:]...)
			}
		}
	}
	return path
}

// hair draws a strand of hair that grows from the outline.
func (h *head) hair(layer int, x float64, row int, moves ...move) {
	h.tuft(layer, h.rooted(h.walk(x, row, moves...)), h.horns)
}

// mane draws two groups of strands behind the head. The strands start at the given
// points, and the length is their length in the middle of the mane.
func (h *head) mane(top, bottom []point, length float64) {
	layers := []int{accentLayer, accentLayer, brightLayer}
	for i, p := range top {
		out := int(length*(0.4+0.2*float64(i))+0.5) + h.rng.Intn(2)
		up := 2*(len(top)-1-i) + 1 + h.rng.Intn(2)
		h.hair(layers[i%3], p.x, p.row, bk(out), ub(up), bk(3+h.rng.Intn(6)))
	}
	for i, p := range bottom {
		out := int(length*(1.2-0.2*float64(i))+0.5) + h.rng.Intn(2)
		h.hair(layers[i%3], p.x, p.row, bk(out), db(1+3*i), bk(3+h.rng.Intn(6)))
	}
}

// horn draws the outline of a horn that starts and ends at the head. It leaves the horn
// out if the body is in the way.
func (h *head) horn(x float64, row int, moves ...move) bool {
	path := h.rooted(h.walk(x, row, moves...))
	for i, j := 0, len(path)-1; i < j; i, j = i+1, j-1 {
		path[i], path[j] = path[j], path[i]
	}
	path = h.rooted(path)
	for _, p := range path {
		if h.blocks(p) || !h.visible(p) {
			return false
		}
	}
	h.line(brightLayer, path)
	for _, p := range path {
		for _, q := range disc(p, 1) {
			h.horns[q] = true
		}
	}
	return true
}

// chain draws a row of components that become smaller. It stops in front of the body.
func (h *head) chain(size float64, solid bool, x float64, row int, moves ...move) {
	path := h.walk(x, row, moves...)
	for i := 0; i < len(path) && !h.blocks(path[i]); i += 2 {
		rest := 1 - float64(i)/float64(len(path))
		style := filled
		if rest > 0.45 && !solid {
			style = double
		}
		h.component(brightLayer, path[i], style, size*(0.3+0.7*rest))
	}
}

// antlers draws a branching horn above a row at the top of a head.
func (h *head) antlers(row int) {
	if !h.horn(6.5, row, ub(8), bk(10), ub(7), fw(2), df(5), fw(10), df(10)) {
		return
	}
	h.chain(2, false, 7, row+1, ub(9), bk(11))
	h.tuft(brightLayer, h.walk(-0.5, row+8, uf(7), ub(3)), nil)
	h.tuft(brightLayer, h.walk(6, row+5, uf(5), ub(4)), nil)
}

// swept draws two horns that point back. The first starts above the head, and the
// second starts behind it.
func (h *head) swept() {
	if h.horn(4.5, 13, bk(16), ub(8), fw(2), df(6), fw(17)) {
		h.chain(1.8, true, 3, 14, bk(16), ub(7))
	}
	if h.horn(9, 14, ub(7), bk(12), ub(6), fw(2), df(4), fw(13), df(9)) {
		h.chain(1.8, true, 9.5, 15, ub(7), bk(12))
	}
}

// curl draws the horn of a ram above a row at the top of a head.
func (h *head) curl(row int) {
	h.chain(5, false, 7+float64(mod(row, 2))/2, row, ub(5), bk(8), db(6), df(2), fw(5), uf(3))
}

func (h *head) drawDragon() {
	h.drawEye(12, 12, 4)
	h.seam(brightLayer, 6, 12, uf(2), fw(8), df(4))
	h.seam(dimLayer, 8.5, 5, fw(6), df(2))
	h.seam(baseLayer, 4, -4, uf(4), fw(5), df(3))
	h.spot(brightLayer, 27, 10, double, 3)
	h.teeth(16.5, 1, 4, 2, false)
	h.teeth(25.5, 3, 1, 3, false)
	h.teeth(18, -8, 2, 2, true)
	h.teeth(22, -8, 1, 3, true)
	h.line(accentLayer, h.walk(17, -4, fw(4), uf(2), fw(4), df(2), fw(3)))
	if h.rng.Intn(3) > 0 {
		h.antlers(15)
	} else {
		h.swept()
	}
	h.mane([]point{{4, 12}, {1.5, 11}, {1, 10}, {0.5, 9}, {0, 8}}, []point{{5, -8}, {6.5, -9}, {10, -10}, {11.5, -11}}, 9+2*h.rng.Float64())
	h.hair(accentLayer, 29.5, 13, uf(5), fw(5+h.rng.Intn(4)), df(4), fw(4))
	h.hair(accentLayer, 25.5, 13, ub(5), bk(5+h.rng.Intn(4)), ub(3))
	for i := range 3 {
		h.hair(accentLayer, 19.5+1.5*float64(i), -15, db(2+2*i), bk(4))
	}
}

func (h *head) drawViper() {
	h.drawEye(14, 6, 3)
	h.seam(brightLayer, 9, 8, fw(5), df(4))
	h.seam(brightLayer, 25, -2, bk(11), db(4), bk(5))
	h.spot(brightLayer, 23, 2, filled, 1.4)
	h.spot(brightLayer, 19, 4, double, 1.8)
	h.spot(brightLayer, 21, 4, double, 1.4)
	for _, x := range []float64{20.5, 16.5} {
		h.line(brightLayer, h.walk(x, -5, df(5), uf(1), ub(4)))
	}
	// The tongue starts at the front of the head.
	tip := h.outline[0]
	for _, p := range h.outline {
		if h.at(0, 0).DistanceTo(p) > h.at(0, 0).DistanceTo(tip) {
			tip = p
		}
	}
	tongue := frame{tip, h.frame.direction, h.frame.side}
	long := 6 + h.rng.Intn(3)
	h.line(accentLayer, tongue.walk(0, 0, fw(long), uf(3), fw(3)))
	h.line(accentLayer, tongue.walk(float64(long), 0, df(3), fw(3)))
}

func (h *head) drawWyrm() {
	h.drawEye(12, 10, 2.8)
	h.seam(brightLayer, 6, 10, uf(1), fw(3))
	h.seam(brightLayer, 14, 10, df(2), fw(8))
	h.seam(brightLayer, 8, 8, fw(5))
	h.spot(brightLayer, 25, 4, filled, 1.6)
	h.teeth(15.5, 1, 4, 2, false)
	h.teeth(16.5, -7, 3, 2, true)
	h.swept()
	for _, p := range []point{{1, 9}, {5, -11}, {8.5, -13}} {
		h.line(accentLayer, h.rooted(h.walk(p.x, p.row, bk(7+h.rng.Intn(3)), uf(2))))
	}
}

func (h *head) drawMachine() {
	h.eye = h.at(12, 10)
	for i, layer := range []int{brightLayer, accentLayer, accentLayer} {
		h.seam(layer, 7+0.5*float64(i), 12-i, fw(8), df(1), fw(3))
	}
	for i := range 6 {
		h.component(brightLayer, h.at(float64(17+2*i), 0), single, 1.9)
		h.component(brightLayer, h.at(float64(18+2*i), -6), single, 1.9)
	}
	h.spot(baseLayer, 8, -2, triple, 9)
	h.spot(baseLayer, 24, 6, double, 5)
	h.line(accentLayer, h.walk(16, -4, fw(12)))
	for i := range 3 {
		h.hair(brightLayer, float64(6+2*i), 14, ub(4+3*i), bk(9-2*i), ub(4))
	}
	h.mane([]point{{4, 12}, {2, 10}, {0.5, 9}, {0, 8}}, []point{{5, -8}, {6, -10}, {11.5, -11}, {13, -14}}, 12+3*h.rng.Float64())
}

func (h *head) drawSkull() {
	h.eye = h.at(11, 8)
	h.line(brightLayer, hexagon(h.eye, 4))
	h.clear(h.eye, 5)
	h.component(accentLayer, h.eye, filled, 2.2+1.2*h.rng.Float64())
	h.seam(brightLayer, 20, 4, uf(2), df(2), bk(2))
	h.seam(baseLayer, 3, -2, uf(4), fw(3))
	h.seam(baseLayer, 5, -5+1, fw(5), uf(3))
	h.teeth(14.5, 1, 5, 2, false)
	h.teeth(16, -4, 5, 2, true)
	if h.rng.Intn(3) > 0 {
		h.curl(16)
	} else {
		h.antlers(15)
	}
}

// plate draws outlined scales on every third position, which touch each other.
func (h *head) plate(p pos, edge bool) {
	if mod(p.Q-p.R, 3) != 0 {
		return
	}
	switch {
	case edge:
		h.component(dimLayer, p, filled, 0.9)
	case p.DistanceTo(h.eye) < 9:
		h.component(baseLayer, p, double, 2.3)
	default:
		h.component(baseLayer, p, single, 2.3)
	}
}

// bead draws filled scales that become smaller away from the eye.
func (h *head) bead(p pos, edge bool) {
	if mod(p.Q-p.R, 3) == 0 && !edge {
		h.component(baseLayer, p, filled, max(0.5, 1.9-0.07*float64(p.DistanceTo(h.eye))))
	}
}

func (h *head) rivet(p pos, edge bool) {
	if mod(p.Q-p.R, 3) == 0 && !edge {
		h.component(dimLayer, p, filled, 0.8)
	}
}

func (h *head) bone(p pos, edge bool) {
	if !edge {
		h.component(dimLayer, p, filled, max(0.35, 1.1-0.07*float64(p.DistanceTo(h.eye))))
	}
}
