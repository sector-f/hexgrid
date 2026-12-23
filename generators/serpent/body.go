package serpent

import (
	"math"
	"math/rand"

	"github.com/sector-f/hexgrid"
)

// cell is a position on the body.
type cell struct {
	pos
	// row is the distance from the middle of the body. It is positive on the back.
	row int
	// along is the distance from the tail, in lattice steps.
	along float64
}

// visit is one of the two times that the body goes through a crossing.
type visit struct {
	along float64
	over  bool
}

// body is a dragon without its head.
type body struct {
	*path
	*drawing
	side   int
	length float64
	// rows holds the cells of each row, from the tail to the head.
	rows map[int][]cell
	// cellsAt holds the cells of the body and its fins at each position. A position has
	// several cells where the body crosses itself.
	cellsAt   map[pos][]cell
	crossings [][2]visit
	// mask holds the positions of the head and a gap around it.
	mask map[pos]bool
	legs int
}

func newBody(d *drawing, p *path, l plane) *body {
	n := len(p.dirs)
	b := &body{
		path: p, drawing: d,
		side:    l.back(p.head()),
		length:  float64(n * stride),
		rows:    map[int][]cell{},
		cellsAt: map[pos][]cell{},
		mask:    map[pos]bool{},
	}
	for row := -halfWidth - 2; row <= halfWidth+finHeight+2; row++ {
		b.rows[row] = b.cells(row)
		for _, c := range b.rows[row] {
			if w := b.width(c.along); row >= -w-2 && row <= w+finHeight+1 {
				b.cellsAt[c.pos] = append(b.cellsAt[c.pos], c)
			}
		}
	}
	b.findCrossings()
	return b
}

// frame returns the coordinate system of the head.
func (b *body) frame() frame {
	return frame{b.corner(len(b.dirs)), b.head(), b.side}
}

// width returns the distance from the middle of the body to its outline. The tail
// becomes thinner toward its end.
func (b *body) width(along float64) int {
	return min(halfWidth, int(1.6+halfWidth*math.Pow(max(0, along)/(b.length*0.6), 0.8)))
}

// cells returns the cells of a row. The row runs beside the path and turns with it.
func (b *body) cells(row int) []cell {
	n := len(b.dirs)
	offset := func(i int) pos {
		k := row * b.side
		if i == 0 || i == n {
			// The body starts and ends with a straight edge.
			t := 1
			if k < 0 {
				t, k = -1, -k
			}
			d := b.dirs[min(i, n-1)]
			return toward(toward(pos{}, d+t, (k+1)/2), d+2*t, k/2)
		}
		if mod(b.dirs[i]-b.dirs[i-1], 6) == 1 {
			return toward(pos{}, b.dirs[i-1]+2, k)
		}
		return toward(pos{}, b.dirs[i-1]+1, k)
	}
	var out []cell
	from, start := b.corner(0).Add(offset(0)), 0
	for i := 1; i <= n; i++ {
		if i < n && b.dirs[i] == b.dirs[i-1] {
			continue
		}
		positions := line(from, b.corner(i).Add(offset(i)))
		for j, p := range positions {
			if j == 0 && len(out) > 0 {
				continue
			}
			share := float64(j) / float64(max(1, len(positions)-1))
			out = append(out, cell{p, row, float64(start*stride) + float64((i-start)*stride)*share})
		}
		from, start = positions[len(positions)-1], i
	}
	return out
}

// findCrossings makes the body go over and under itself in turn.
func (b *body) findCrossings() {
	first := map[pos]int{}
	index := map[pos]int{}
	count := 0
	for i, p := range b.points {
		j, ok := first[p]
		if !ok {
			first[p] = i
			continue
		}
		index[p] = len(b.crossings)
		b.crossings = append(b.crossings, [2]visit{{along: float64(j * stride)}, {along: float64(i * stride)}})
	}
	for i, p := range b.points {
		k, ok := index[p]
		if !ok {
			continue
		}
		c := &b.crossings[k]
		if i == first[p] {
			c[0].over = count%2 == 0
		} else {
			c[1].over = !c[0].over
		}
		count++
	}
}

// hidden reports whether the head or another part of the body covers a cell.
func (b *body) hidden(c cell) bool {
	if b.mask[c.pos] && c.along <= b.length-stride/2 {
		return true
	}
	for _, other := range b.cellsAt[c.pos] {
		if math.Abs(other.along-c.along) < 1.3*stride {
			continue
		}
		over, nearest := c.along > other.along, 1.6*stride
		for _, v := range b.crossings {
			for i := range v {
				if d := math.Abs(v[i].along-c.along) + math.Abs(v[1-i].along-other.along); d < nearest {
					nearest, over = d, v[i].over
				}
			}
		}
		if !over {
			return true
		}
	}
	return false
}

// blocks reports whether a position is on the body or its fins, apart from the neck
// and the tip of the tail.
func (b *body) blocks(p pos) bool {
	for _, c := range b.cellsAt[p] {
		if c.along > 0.7*stride && c.along < b.length-1.3*stride {
			return true
		}
	}
	return false
}

// drawOutline draws both sides of the body. A side moves inward by one row where the
// tail becomes thinner.
func (b *body) drawOutline() {
	for _, sign := range []int{1, -1} {
		var run []pos
		flush := func() {
			b.line(baseLayer, run)
			run = nil
		}
		for w := 1; w <= halfWidth; w++ {
			for _, c := range b.rows[sign*w] {
				if b.width(c.along) != w {
					continue
				}
				if b.hidden(c) {
					flush()
					continue
				}
				if len(run) > 0 {
					last := run[len(run)-1]
					if last.DistanceTo(c.pos) > 3 {
						flush()
					} else {
						run = append(run, between(last, c.pos)...)
					}
				}
				run = append(run, c.pos)
			}
		}
		flush()
	}
}

// between returns the positions on a shortest way from a to b, without both ends.
func between(a, b pos) []pos {
	var out []pos
	for a.DistanceTo(b) > 1 {
		for _, d := range dirs {
			if next := a.Add(d); next.DistanceTo(b) < a.DistanceTo(b) {
				a = next
				break
			}
		}
		out = append(out, a)
	}
	return out
}

// skin is a pattern along the spine.
type skin struct {
	// gap is the distance between the chips, in lattice steps.
	gap float64
	// radius is the radius of the largest chips, in lattice steps.
	radius float64
	style  hexgrid.ComponentStyle
	lights bool
}

var skinStyles = map[string]skin{
	SkinRings:  {20, 2.6, triple, false},
	SkinLinks:  {14, 2, double, false},
	SkinLights: {9, 2.7, single, true},
}

// drawSkin draws the chips along the spine, the traces between them, and the rows of
// dots and short traces on the belly.
func (b *body) drawSkin(s skin, rng *rand.Rand) {
	taken := map[pos]bool{}
	next := s.gap
	for _, c := range b.rows[1] {
		w := b.width(c.along)
		if c.along < next || w < 3 {
			continue
		}
		next = c.along + s.gap
		free := !b.hidden(c)
		for i := range dirs {
			free = free && !b.hidden(cell{toward(c.pos, i, 3), c.row, c.along}) && !b.mask[toward(c.pos, i, 3)]
		}
		if !free {
			continue
		}
		radius := s.radius * float64(w) / halfWidth
		b.component(baseLayer, c.pos, s.style, radius/unit)
		if s.lights {
			b.component(accentLayer, c.pos, filled, 0.45*radius/unit)
		}
		for _, p := range disc(c.pos, int(radius+0.6)) {
			taken[p] = true
		}
	}

	for row := -halfWidth + 1; row <= halfWidth; row++ {
		var run []pos
		left, layer := 0, baseLayer
		flush := func() {
			if len(run) > 3 {
				b.component(layer, run[0], filled, 0.95)
				b.component(layer, run[len(run)-1], filled, 0.95)
				b.line(layer, run)
			}
			run, left = nil, 10+rng.Intn(46)
			layer = []int{baseLayer, baseLayer, baseLayer, dimLayer, brightLayer}[rng.Intn(5)]
		}
		flush()
		for _, c := range b.rows[row] {
			w := b.width(c.along)
			if row <= -w || row >= w || b.hidden(c) || taken[c.pos] {
				flush()
				continue
			}
			belly := -w + 1 + (2*w-1)/4
			switch {
			case w > 2 && row < belly, w > 3 && mod(row-halfWidth, 2) == 0:
			case w > 2 && row == belly:
				b.component(dimLayer, c.pos, filled, 0.4)
			default:
				if left--; left < 0 {
					flush()
					continue
				}
				run = append(run, c.pos)
			}
		}
		flush()
	}
}

// alongEdge calls draw for places on the back or, with the sign -1, on the belly that
// are straight and visible for a few steps. The direction leads toward the head.
func (b *body) alongEdge(sign int, every float64, draw func(c cell, direction, width int)) {
	const straight = 4
	next := 0.0
	for w := 3; w <= halfWidth; w++ {
		row := b.rows[sign*w]
		for i := 0; i+straight < len(row); i++ {
			c := row[i]
			if b.width(c.along) != w || c.along < next {
				continue
			}
			direction := directionOf(row[i+1].Sub(c.pos))
			ok := row[i+straight].pos == toward(c.pos, direction, straight) && b.width(row[i+straight].along) == w
			for _, near := range row[i : i+straight+1] {
				ok = ok && !b.hidden(near) && !b.mask[near.pos]
			}
			if ok {
				draw(c, direction, w)
				next = c.along + every
			}
		}
	}
}

func directionOf(d pos) int {
	for i := range dirs {
		if dirs[i] == d {
			return i
		}
	}
	return 0
}

// drawEdges draws the fins on the back and the plates on the belly.
func (b *body) drawEdges() {
	b.alongEdge(1, 6, func(c cell, d, w int) {
		size := 2 + (w-2)/2
		top, end := toward(c.pos, d+b.side, size), toward(c.pos, d, size)
		if b.has(accentLayer, c.pos) || b.has(accentLayer, end) || c.along > b.length-stride {
			return
		}
		b.line(accentLayer, join(c.pos, top, end))
		b.component(accentLayer, top, filled, 0.8)
	})
	b.alongEdge(-1, 4, func(c cell, d, w int) {
		b.line(brightLayer, line(c.pos, toward(c.pos, d+b.side, (2*w-1)/4-1)))
	})
}

// drawLegs draws at most the given number of legs. Each leg is five traces that leave
// the belly side by side and splay into claws.
func (b *body) drawLegs(most int, free func(pos) bool) {
	last := b.length
	for i := len(b.dirs) - 2; i > len(b.dirs)/3; i-- {
		for _, part := range []float64{0.5, 0, 0.25, 0.75} {
			along := (float64(i) + part) * stride
			if b.legs == most {
				return
			}
			if part == 0 && b.dirs[i] != b.dirs[i-1] || last-along < 2.2*stride || b.width(along) < halfWidth-1 {
				continue
			}
			hip := toward(b.corner(i), b.dirs[i], int(part*stride))
			// A leg can point forward or back, and a short one fits into a tight coil.
			for _, short := range []int{0, 3} {
				if b.drawLeg(frame{hip, b.dirs[i], b.side}, short, free) || b.drawLeg(frame{hip, mod(b.dirs[i]+3, 6), -b.side}, short, free) {
					b.legs++
					last = along
					break
				}
			}
			if last == along {
				break
			}
		}
	}
}

// claws are the sizes of the parts of a claw.
var claws = []float64{1.9, 1.2, 0.7}

// drawLeg draws a leg if every position near it is free. The parts of the leg are shorter
// by the given number of steps.
func (b *body) drawLeg(f frame, short int, free func(pos) bool) bool {
	const toes = 5
	var paths [toes][]pos
	for i := range paths {
		x := float64(2*i-(toes-1)) + 0.5*float64(mod(halfWidth, 2))
		p := f.walk(x, -halfWidth, db(8-short), df(5-short+2*(toes-1-i)), fw(3+i), df(2+i/2+1))
		for j, q := range p {
			if j < 6 {
				continue
			}
			if !free(q) {
				return false
			}
			for k := range dirs {
				if !free(toward(q, k, 2)) {
					return false
				}
			}
		}
		paths[i] = p
	}
	for i, p := range paths {
		layer := baseLayer
		if i == toes/2 {
			layer = brightLayer
		}
		b.line(layer, p)
		end := p[len(p)-1]
		d := directionOf(end.Sub(p[len(p)-2]))
		for j, size := range claws {
			b.component(brightLayer, toward(end, d, j), filled, size)
		}
	}
	return true
}

// drawTail draws the tuft or the rattle at the end of the tail. It keeps clear of the
// rest of the drawing.
func (b *body) drawTail(rattle bool) {
	end := b.corner(0)
	f := frame{end, mod(b.dirs[0]+3, 6), 1}
	if rattle {
		x := 1
		for i := range 6 {
			b.component(accentLayer, f.at(float64(x), 0), []hexgrid.ComponentStyle{double, filled}[i%2], 3-0.35*float64(i))
			x += 3 - mod(i, 2)
		}
		return
	}
	busy := map[pos]bool{}
	for p := range b.used {
		busy[p] = true
	}
	grow(busy, 1)
	for _, p := range disc(end, 4) {
		delete(busy, p)
	}
	for i := -2; i <= 2; i++ {
		size := max(i, -i)
		out := []move{uf(4 * size), fw(6)}
		if i < 0 {
			out[0] = df(4 * size)
		}
		b.tuft([]int{accentLayer, brightLayer, accentLayer}[size], f.walk(0, 0, append([]move{fw(5 - size)}, out...)...), busy)
	}
}

// tuft draws a strand of hair with a dot at its end. The strand stops in front of the
// body and in front of the busy positions, and very short strands are left out.
func (b *body) tuft(layer int, path []pos, busy map[pos]bool) {
	for i, p := range path {
		if b.blocks(p) || busy[p] {
			path = path[:max(0, i-2)]
			break
		}
	}
	if len(path) < 6 {
		return
	}
	b.component(layer, path[len(path)-1], filled, 1.7)
	b.line(layer, path)
}
