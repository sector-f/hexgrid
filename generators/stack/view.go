package stack

import (
	"github.com/sector-f/hexgrid"
)

const sqrt3 = 1.7320508075688772935

type pos = hexgrid.GridPosition

// A point is a corner of the cubes that the boxes consist of. Each axis is a
// lattice direction, so every point projects onto a lattice position.
type point struct{ x, y, z int }

// project returns the lattice position at which p appears.
func (p point) project() pos { return pos{Q: p.x - p.y, R: p.y - p.z} }

// near is larger for a point that is nearer to the viewer.
func (p point) near() int { return p.x + p.y + p.z }

// side is the direction that a face of a box faces. The other three sides of a
// box are never visible.
type side uint8

const (
	roof side = iota
	// rightWall faces along the x axis.
	rightWall
	// leftWall faces along the y axis.
	leftWall
)

// surface is a visible side of a box.
type surface struct {
	// box is one more than the index of the box, so that the zero value stands for
	// the empty background.
	box  int32
	side side
}

// view holds what is visible of some boxes. Each lattice position p owns two
// triangles, whose corners are p, p+(1,0), and either p+(0,1) or p+(1,-1).
type view struct {
	boxes                    []box
	minQ, columns, minRow, n int
	facets                   [][2]facet
}

// facet is what is visible in one triangle of the lattice.
type facet struct {
	surface
	depth int
}

// row returns the row of p in its column of lattice positions.
func row(p pos) int { return p.R + p.Q>>1 }

func (v *view) index(p pos) (int, bool) {
	c, r := p.Q-v.minQ, row(p)-v.minRow
	if c < 0 || c >= v.columns || r < 0 || r >= v.n {
		return 0, false
	}
	return c*v.n + r, true
}

// positions returns every position of the view in a fixed order.
func (v *view) positions() []pos {
	cells := make([]pos, 0, len(v.facets))
	for c := range v.columns {
		q := v.minQ + c
		for r := range v.n {
			cells = append(cells, pos{Q: q, R: r + v.minRow - q>>1})
		}
	}
	return cells
}

// look finds what is visible of the boxes, which must not be empty.
func look(boxes []box) *view {
	minCol, maxCol, minRow2, maxRow2 := extent(boxes)
	v := &view{boxes: boxes, minQ: minCol - 1, columns: maxCol - minCol + 3, minRow: minRow2>>1 - 2}
	v.n = maxRow2>>1 + 3 - v.minRow
	v.facets = make([][2]facet, v.columns*v.n)

	paint := func(p pos, half int, f facet) {
		if i, ok := v.index(p); ok && (v.facets[i][half].box == 0 || f.depth > v.facets[i][half].depth) {
			v.facets[i][half] = f
		}
	}
	for i, b := range boxes {
		id := int32(i + 1)
		for x := b.x; x < b.x+b.dx; x++ {
			for y := b.y; y < b.y+b.dy; y++ {
				p := point{x, y, b.top()}
				f := facet{surface{id, roof}, p.near()}
				paint(p.project(), 0, f)
				paint(p.project().Add(pos{Q: -1, R: 1}), 1, f)
			}
		}
		for z := b.z; z < b.top(); z++ {
			for y := b.y; y < b.y+b.dy; y++ {
				p := point{b.x + b.dx, y, z}
				f := facet{surface{id, rightWall}, p.near()}
				paint(p.project().Add(pos{Q: -1}), 0, f)
				paint(p.project().Add(pos{Q: -1}), 1, f)
			}
			for x := b.x; x < b.x+b.dx; x++ {
				p := point{x, b.y + b.dy, z}
				f := facet{surface{id, leftWall}, p.near()}
				paint(p.project(), 1, f)
				paint(p.project().Add(pos{R: -1}), 0, f)
			}
		}
	}
	return v
}

// at returns the point of the surface that appears at p. The surface must not be
// the background.
func (v *view) at(s surface, p pos) point {
	b := v.boxes[s.box-1]
	switch s.side {
	case roof:
		y := p.R + b.top()
		return point{p.Q + y, y, b.top()}
	case rightWall:
		y := b.x + b.dx - p.Q
		return point{b.x + b.dx, y, y - p.R}
	default:
		return point{p.Q + b.y + b.dy, b.y + b.dy, b.y + b.dy - p.R}
	}
}

// around returns the surfaces in the six triangles that have p as a corner.
// Triangle i lies between latticepath.Direction(i) and latticepath.Direction(i+1).
func (v *view) around(p pos) [6]surface {
	get := func(q, r, half int) surface {
		if i, ok := v.index(pos{Q: p.Q + q, R: p.R + r}); ok {
			return v.facets[i][half].surface
		}
		return surface{}
	}
	return [6]surface{get(0, 0, 0), get(-1, 1, 1), get(-1, 0, 0), get(-1, 0, 1), get(0, -1, 0), get(0, 0, 1)}
}

// plain returns the surface around p. It reports false if the background or an
// edge of a surface touches p.
func (v *view) plain(p pos) (surface, bool) {
	around := v.around(p)
	for _, s := range around {
		if s.box == 0 || s != around[0] {
			return surface{}, false
		}
	}
	return around[0], true
}
