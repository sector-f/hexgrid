package city

import (
	"math"
	"math/bits"

	"github.com/sector-f/hexgrid"
)

const sqrt3 = 1.7320508075688772935

// groundLevel is the height of the ground above the bottom of the model. The
// base below it is visible with LayoutBlock.
const groundLevel = 2

// groundID is the building number of the ground.
const groundID = 0

// A point is a corner of the model's cubes. The x axis runs down and to the
// right on the canvas, the y axis runs down and to the left, and the z axis runs
// up. Each axis is a lattice direction, so every point projects onto a lattice
// position.
type point struct{ x, y, z int }

// project returns the lattice position at which p appears.
func (p point) project() hexgrid.GridPosition {
	return hexgrid.GridPosition{Q: p.x - p.y, R: p.y - p.z}
}

// column is a stack of cubes. Bit z of the two words is set if the cube between
// the heights z and z+1 is solid. The cubes below groundLevel belong to the
// ground, and the others belong to one building.
type column struct {
	solid    [2]uint64
	building int32
}

func (c *column) has(z int) bool {
	return z >= 0 && z < 128 && c.solid[z>>6]>>(z&63)&1 != 0
}

// model holds the city as cubes.
type model struct {
	// size is the number of columns along each side of the ground.
	size    int
	columns []column
}

func newModel(size int) *model {
	m := &model{size: size, columns: make([]column, size*size)}
	for i := range m.columns {
		m.columns[i].solid[0] = 1<<groundLevel - 1
	}
	return m
}

// at returns the column at (x, y), or nil if it lies outside the model.
func (m *model) at(x, y int) *column {
	if x < 0 || y < 0 || x >= m.size || y >= m.size {
		return nil
	}
	return &m.columns[x*m.size+y]
}

func (m *model) solid(x, y, z int) bool {
	c := m.at(x, y)
	return c != nil && c.has(z)
}

// rect is a rectangle of columns.
type rect struct{ x, y, dx, dy int }

func (r rect) area() int { return r.dx * r.dy }

// inset returns r without a border of the given width.
func (r rect) inset(by int) rect {
	return rect{r.x + by, r.y + by, r.dx - 2*by, r.dy - 2*by}
}

// fill makes the cubes above r solid from height z to z+h, or empty if building
// is negative.
func (m *model) fill(r rect, z, h, building int) {
	for x := r.x; x < r.x+r.dx; x++ {
		for y := r.y; y < r.y+r.dy; y++ {
			c := m.at(x, y)
			if c == nil {
				continue
			}
			for k := z; k < min(z+h, 128); k++ {
				if building < 0 {
					c.solid[k>>6] &^= 1 << (k & 63)
				} else {
					c.solid[k>>6] |= 1 << (k & 63)
				}
			}
			if building >= 0 {
				c.building = int32(building)
			}
		}
	}
}

// side is the direction that a face of a cube faces. The other three sides of a
// cube are never visible.
type side uint8

const (
	roof side = iota
	// rightWall faces along the x axis.
	rightWall
	// leftWall faces along the y axis.
	leftWall
)

// surface is a plane that belongs to one building. Two parts of a building in
// the same plane are the same surface.
type surface struct {
	building int32
	side     side
	// plane is the coordinate of the surface on the axis that it faces along.
	plane int32
}

// facet is what is visible in one triangle of the lattice.
type facet struct {
	surface
	// depth is larger for a facet that is nearer. A facet with depth zero is
	// empty.
	depth int32
}

// at returns the point of the surface that appears at p.
func (s surface) at(p hexgrid.GridPosition) point {
	c := int(s.plane)
	switch s.side {
	case roof:
		y := p.R + c
		return point{p.Q + y, y, c}
	case rightWall:
		y := c - p.Q
		return point{c, y, y - p.R}
	default:
		return point{p.Q + c, c, c - p.R}
	}
}

// view holds what is visible of a model. Each lattice position p owns two
// triangles, whose corners are p, p+(1,0), and either p+(0,1) or p+(1,-1).
type view struct {
	minQ, maxQ, minRow, rows int
	facets                   [][2]facet
	// positions lists the positions on the canvas in a fixed order.
	positions []hexgrid.GridPosition
	inside    map[hexgrid.GridPosition]bool
}

// row returns the row of p in its column of lattice positions.
func row(p hexgrid.GridPosition) int { return p.R + p.Q>>1 }

func (v *view) index(p hexgrid.GridPosition) (int, bool) {
	r := row(p) - v.minRow
	if p.Q < v.minQ || p.Q > v.maxQ || r < 0 || r >= v.rows {
		return 0, false
	}
	return (p.Q-v.minQ)*v.rows + r, true
}

// look finds what is visible of m at the given positions, which must not be
// empty. A triangle is visible only if all its corners are among the positions.
func look(m *model, positions []hexgrid.GridPosition) *view {
	v := &view{minQ: math.MaxInt, maxQ: math.MinInt, positions: positions, inside: make(map[hexgrid.GridPosition]bool, len(positions))}
	minRow, maxRow := math.MaxInt, math.MinInt
	for _, p := range positions {
		v.minQ, v.maxQ = min(v.minQ, p.Q), max(v.maxQ, p.Q)
		minRow, maxRow = min(minRow, row(p)), max(maxRow, row(p))
		v.inside[p] = true
	}
	v.minRow, v.rows = minRow, maxRow-minRow+1
	v.facets = make([][2]facet, (v.maxQ-v.minQ+1)*v.rows)

	paint := func(p hexgrid.GridPosition, half int, f facet) {
		if i, ok := v.index(p); ok && f.depth > v.facets[i][half].depth {
			v.facets[i][half] = f
		}
	}
	for x := range m.size {
		for y := max(0, x-v.maxQ-1); y < min(m.size, x-v.minQ+2); y++ {
			c := m.at(x, y)
			for word, set := range c.solid {
				for ; set != 0; set &= set - 1 {
					z := word<<6 + bits.TrailingZeros64(set)
					id := c.building
					if z < groundLevel {
						id = groundID
					}
					depth := int32(x + y + z + 1)
					if !c.has(z + 1) {
						a := point{x, y, z + 1}.project()
						f := facet{surface{id, roof, int32(z + 1)}, depth}
						paint(a, 0, f)
						paint(a.Add(hexgrid.GridPosition{Q: -1, R: 1}), 1, f)
					}
					if !m.solid(x+1, y, z) {
						a := point{x + 1, y, z}.project().Add(hexgrid.GridPosition{Q: -1})
						f := facet{surface{id, rightWall, int32(x + 1)}, depth}
						paint(a, 0, f)
						paint(a, 1, f)
					}
					if !m.solid(x, y+1, z) {
						a := point{x, y + 1, z}.project()
						f := facet{surface{id, leftWall, int32(y + 1)}, depth}
						paint(a, 1, f)
						paint(a.Add(hexgrid.GridPosition{R: -1}), 0, f)
					}
				}
			}
		}
	}
	// Clear the triangles that reach outside the canvas.
	for q := v.minQ; q <= v.maxQ; q++ {
		for r := range v.rows {
			p := hexgrid.GridPosition{Q: q, R: r + v.minRow - q>>1}
			i, _ := v.index(p)
			right := v.inside[p] && v.inside[p.Add(hexgrid.GridPosition{Q: 1})]
			if !right || !v.inside[p.Add(hexgrid.GridPosition{R: 1})] {
				v.facets[i][0] = facet{}
			}
			if !right || !v.inside[p.Add(hexgrid.GridPosition{Q: 1, R: -1})] {
				v.facets[i][1] = facet{}
			}
		}
	}
	return v
}

// around returns the six triangles that have p as a corner. Triangle i lies
// between latticepath.Direction(i) and latticepath.Direction(i+1).
func (v *view) around(p hexgrid.GridPosition) [6]facet {
	get := func(q, r, half int) facet {
		if i, ok := v.index(hexgrid.GridPosition{Q: p.Q + q, R: p.R + r}); ok {
			return v.facets[i][half]
		}
		return facet{}
	}
	return [6]facet{get(0, 0, 0), get(-1, 1, 1), get(-1, 0, 0), get(-1, 0, 1), get(0, -1, 0), get(0, 0, 1)}
}

// plain returns the surface around p. It reports false if an edge of a surface
// touches p.
func (v *view) plain(p hexgrid.GridPosition) (surface, bool) {
	around := v.around(p)
	for _, f := range around {
		if f.depth == 0 || f.surface != around[0].surface {
			return surface{}, false
		}
	}
	return around[0].surface, true
}
