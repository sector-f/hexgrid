package console

import (
	"cmp"
	"math"

	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/internal/latticepath"
)

const sqrt3 = 1.7320508075688772935

type pos = hexgrid.GridPosition

// The hexagons have a point at the top, so the directions of latticepath are the
// following.
const (
	east = iota
	southeast
	southwest
	west
	northwest
	northeast
)

// step returns the position n steps from p in the given direction, which can be
// any integer.
func step(p pos, direction, n int) pos {
	d := latticepath.Direction(direction)
	return pos{Q: p.Q + n*d.Q, R: p.R + n*d.R}
}

// This package describes a position by its row r, which counts down from the
// middle of the canvas, and by x, which counts half pitches to the right of the
// middle. The positions of a row have every second x: x and r are both even or
// both odd.

// cell returns the position at x in row r, or its right neighbor if there is none
// at x.
func cell(x, r int) pos { return pos{Q: (x - r + 1) >> 1, R: r} }

// xOf returns the x of p.
func xOf(p pos) int { return 2*p.Q + p.R }

// board is the area that the panels divide.
type board struct {
	// bottom is the last row, and -bottom is the first one.
	bottom int
	// reach holds, for each row from the first one, the largest x in the outline.
	// The smallest one is its negative.
	reach []int
	// width is the number of cells that each row has in the slices that index
	// addresses.
	width int
	// owner holds the index of the panel that covers each cell plus one, or zero
	// for a cell between the panels.
	owner []int
	// next holds the indices of the six neighbors of each cell, in the order of the
	// directions. It is -1 for a neighbor outside the board.
	next [][6]int32

	router router
}

// newBoard returns the board for the canvas of o. Its reach is negative in the
// rows that the outline leaves no room in.
func newBoard(o Options) *board {
	b := &board{bottom: int(o.Height/2/(o.Pitch*sqrt3/2) - 1)}
	if b.bottom < 1 {
		return nil
	}
	top, low := cmp.Or(o.TopWidth, o.Width), cmp.Or(o.BottomWidth, o.Width)
	most := 0
	for r := -b.bottom; r <= b.bottom; r++ {
		down := 0.5 + float64(r)*o.Pitch*sqrt3/2/o.Height
		x := int(math.Floor((top+(low-top)*down)/o.Pitch)) - 2
		x -= (x ^ r) & 1
		b.reach = append(b.reach, x)
		most = max(most, x)
	}
	b.width = most + 2
	b.owner = make([]int, b.width*len(b.reach))
	b.next = make([][6]int32, len(b.owner))
	for r := -b.bottom; r <= b.bottom; r++ {
		for x := -b.limit(r); x <= b.limit(r); x += 2 {
			p := cell(x, r)
			for d := range 6 {
				b.next[b.index(p)][d] = int32(b.index(step(p, d, 1)))
			}
		}
	}
	return b
}

// limit returns the largest x of row r, or of the nearest row on the board.
func (b *board) limit(r int) int {
	return b.reach[max(0, min(len(b.reach)-1, r+b.bottom))]
}

// index returns the index of p in the slices that hold a value for each cell. It
// returns -1 for a position outside the board.
func (b *board) index(p pos) int {
	x := xOf(p)
	if p.R < -b.bottom || p.R > b.bottom || max(x, -x) > b.limit(p.R) {
		return -1
	}
	return (p.R+b.bottom)*b.width + (x+b.width)>>1
}

// edge is the left or the right side of an area. It is a line that moves by slope
// half pitches in each row.
type edge struct {
	x, slope int
	// bent mirrors the part of the edge below the middle row, as the sides of the
	// hexagonal display do.
	bent bool
	// rim follows the outline of the canvas instead. It is -1 for the left side of
	// the canvas and 1 for the right side.
	rim int
}

func (b *board) edgeAt(e edge, r int) int {
	switch {
	case e.rim != 0:
		return e.rim * b.limit(r)
	case e.bent:
		return e.x + e.slope*max(r, -r)
	}
	return e.x + e.slope*r
}

// moved returns e, moved to the right by an amount of about dx that keeps it on
// the lattice.
func (e edge) moved(dx int) edge {
	if e.rim == 0 {
		e.x += dx + dx&1*cmp.Compare(dx, 0)
	}
	return e
}

// area is a part of the board from the row top to the row bottom.
type area struct {
	board       *board
	top, bottom int
	left, right edge
}

func (a area) leftAt(r int) int  { return a.board.edgeAt(a.left, r) }
func (a area) rightAt(r int) int { return a.board.edgeAt(a.right, r) }
func (a area) rows() int         { return a.bottom - a.top }

// widthAt returns the width of a in row r, in half pitches.
func (a area) widthAt(r int) int { return a.rightAt(r) - a.leftAt(r) }

// narrow returns the smallest width of a. The edges are straight, or bent
// outward, so it is the width of the first or the last row.
func (a area) narrow() int { return min(a.widthAt(a.top), a.widthAt(a.bottom)) }

// size returns the size of a, in rows times half pitches.
func (a area) size() int {
	middle := (a.top + a.bottom) / 2
	return a.rows() * (a.widthAt(a.top) + 2*a.widthAt(middle) + a.widthAt(a.bottom)) / 4
}

// cutRow divides a at row r.
func (a area) cutRow(r int) (above, below area) {
	above, below = a, a
	above.bottom, below.top = r, r
	return above, below
}

// cutAt divides a with a line that passes x in the middle row and moves by slope
// in each row.
func (a area) cutAt(x, slope int) (left, right area) {
	left, right = a, a
	x -= slope * ((a.top + a.bottom) / 2)
	line := edge{x: x + x&1, slope: slope}
	left.right, right.left = line, line
	return left, right
}

// side is one straight side of a panel.
type side struct {
	// cells lists the positions of the side clockwise, without those near the
	// corners. It is empty for a side at the edge of the canvas.
	cells []pos
	// angle is the direction in which the side faces, in radians clockwise from
	// the right.
	angle float64
}

// panel is an instrument panel. Its frame runs along the edges of its area.
type panel struct {
	area
	sides []side
	// main marks the main display.
	main bool
	// twin is the panel that this one is the mirror image of, or nil.
	twin *panel
	// row is the number of the row that a panel of a rack belongs to, from 1.
	row int
	// kind is the instrument that a rack chooses for the panel, if row is not 0.
	kind kind

	accent, unpowered bool
	// light is how bright the lamps of the panel are, from 0 to 1. It is 0 if the
	// panel has no power.
	light float64
	// bay marks a patch bay.
	bay bool
	// feeds lists the ends of the traces of each ribbon that is wired to the panel.
	feeds [][]pos

	label string
	// labelRows is the number of rows below the upper edge that the label needs.
	labelRows int
}

func (p *panel) hexagonal() bool { return p.left.bent }

// middle returns the position in the middle of the instrument.
func (p *panel) middle() pos {
	top, bottom := p.inner()
	r := (top + bottom) / 2
	a, b := p.leftAt(r), p.rightAt(r)
	return cell((a+b)/2, r)
}

// inner returns the first and the last row that the instrument can use, including
// the row of the frame.
func (p *panel) inner() (top, bottom int) { return p.top + p.labelRows, p.bottom }

// span returns the range of x in row r at a distance of margin cells from the
// frame.
func (p *panel) span(r, margin int) (from, to int) {
	return p.leftAt(r) + 2*margin, p.rightAt(r) - 2*margin
}

// has reports whether q lies inside p, at least margin cells from its frame.
func (p *panel) has(q pos, margin int) bool {
	top, bottom := p.inner()
	from, to := p.span(q.R, margin)
	return q.R >= top+margin && q.R <= bottom-margin && xOf(q) >= from && xOf(q) <= to
}

// corners returns the corners of the frame, clockwise from the upper left one.
func (p *panel) corners() []pos {
	corners := []pos{cell(p.leftAt(p.top), p.top), cell(p.rightAt(p.top), p.top), cell(p.rightAt(p.bottom), p.bottom), cell(p.leftAt(p.bottom), p.bottom)}
	if p.hexagonal() {
		corners = []pos{corners[0], corners[1], cell(p.rightAt(0), 0), corners[2], corners[3], cell(p.leftAt(0), 0)}
	}
	return corners
}

// findSides fills in p.sides. The side at index i starts at the corner at index i.
func (p *panel) findSides() {
	corners := p.corners()
	angles := []float64{-90, 0, 90, 180}
	if p.hexagonal() {
		angles = []float64{-90, -30, 30, 90, 150, 210}
	}
	p.sides = make([]side, len(corners))
	for i, from := range corners {
		p.sides[i].angle = angles[i] * math.Pi / 180
		if !p.hexagonal() && (i == 1 && p.right.rim != 0 || i == 3 && p.left.rim != 0) {
			continue
		}
		if line := straight(from, corners[(i+1)%len(corners)]); len(line) > 4 {
			p.sides[i].cells = line[2 : len(line)-2]
		}
	}
}

// straight returns the positions from a to b, which must lie on one lattice line.
func straight(a, b pos) []pos {
	line := []pos{a}
	n := a.DistanceTo(b)
	for i := 1; i <= n; i++ {
		line = append(line, pos{Q: a.Q + (b.Q-a.Q)*i/n, R: a.R + (b.R-a.R)*i/n})
	}
	return line
}
