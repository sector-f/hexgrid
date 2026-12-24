package kowloon

// pictures are the drawings on the signs without words. Each character is a cell of
// the wall: "#" and "o" are parts in two colors, and "." is empty.
var pictures = [][]string{
	{ // a bowl of noodles
		"...o..o..o...",
		"...o..o..o...",
		".............",
		"#############",
		"#############",
		".###########.",
		".###########.",
		"..#########..",
		"....#####....",
	},
	{ // a cocktail
		"###########",
		".#ooooooo#.",
		"..#ooooo#..",
		"...#####...",
		"....###....",
		".....#.....",
		".....#.....",
		".....#.....",
		"...#####...",
	},
	{ // an eye
		"....#####....",
		"..#########..",
		".####ooo####.",
		"#####ooo#####",
		".####ooo####.",
		"..#########..",
		"....#####....",
	},
	{ // a fish
		"....#####....#",
		"..#########.##",
		".#oo##########",
		"##oo##########",
		".#############",
		"..#########.##",
		"....#####....#",
	},
	{ // an arrow that points at the shops
		"...###...",
		"...###...",
		"...###...",
		"...###...",
		"#########",
		".#######.",
		"..#####..",
		"...###...",
		"....#....",
	},
	{ // the cross of a pharmacy
		"...###...",
		"...###...",
		"...###...",
		"#########",
		"#########",
		"#########",
		"...###...",
		"...###...",
		"...###...",
	},
	{ // a heart
		"..##...##..",
		".####.####.",
		"###########",
		"###########",
		".#########.",
		"..#######..",
		"...#####...",
		"....###....",
		".....#.....",
	},
	{ // a skull
		"..#######..",
		".#########.",
		"###########",
		"#ooo###ooo#",
		"#ooo###ooo#",
		"#####o#####",
		".####o####.",
		"..#######..",
		"..#.#.#.#..",
		"..#.#.#.#..",
	},
}

// drawPicture draws a picture in the middle of a face. It draws the outlines of the
// parts as traces, which follow the perspective of the wall. If solid is true, it also
// fills the parts with dots.
func (t *town) drawPicture(f face, picture []string, m, detail mark, solid bool) {
	u0, v0 := (f.w-len(picture[0]))/2, (f.h+len(picture))/2
	at := func(p corner) v3 { return f.at(u0+p.column, v0-p.row) }
	paint := func(a, b byte) mark {
		if a == 'o' || b == 'o' {
			return detail
		}
		return m
	}

	// Slopes consist of steps. The grid has a line along one of the two diagonals of a
	// cell, and it replaces the steps in that direction, which would look jagged.
	down := 1
	a, b := t.project(at(corner{0, 0})), t.project(at(corner{1, 1}))
	if dy := a.y - b.y; dy != 1 && dy != -1 {
		down = -1
	}
	replaced := map[[2]corner]bool{}
	for row := range len(picture) + 1 {
		for column := range len(picture[0]) + 1 {
			p := corner{column, row}
			// The part has only the cell on this side of the corner.
			for _, side := range []int{-1, 1} {
				dc, dr := side, -side*down
				a, b := corner{column + dc, row}, corner{column, row + dr}
				c := cellAt(picture, column+min(dc, 0), row+min(dr, 0))
				if c == '.' || p.count(picture, c) != 1 || a.count(picture, c) != 3 && b.count(picture, c) != 3 {
					continue
				}
				replaced[edgeOf(p, a)], replaced[edgeOf(p, b)] = true, true
				t.line3(paint(c, cellAt(picture, column+min(-dc, 0), row+min(dr, 0))), at(a), at(b))
			}
		}
	}

	for row := range len(picture) + 1 {
		for column := range len(picture[0]) + 1 {
			p := corner{column, row}
			c, left, above := cellAt(picture, column, row), cellAt(picture, column-1, row), cellAt(picture, column, row-1)
			if q := (corner{column, row + 1}); c != left && !replaced[edgeOf(p, q)] {
				t.line3(paint(c, left), at(p), at(q))
			}
			if q := (corner{column + 1, row}); c != above && !replaced[edgeOf(p, q)] {
				t.line3(paint(c, above), at(p), at(q))
			}
			if solid && c != '.' && p.count(picture, c) == 4 {
				inside := paint(c, c)
				t.dot3(inside.at(inside.light*0.55), at(p), 0.5, filled)
			}
		}
	}
}

// cellAt returns a cell of a picture, which is empty beyond its edges.
func cellAt(picture []string, column, row int) byte {
	if row < 0 || row >= len(picture) || column < 0 || column >= len(picture[row]) {
		return '.'
	}
	return picture[row][column]
}

// corner is a point where four cells of a picture meet. The cell with the same column
// and row is to the lower right of it.
type corner struct{ column, row int }

// count returns how many of the cells around the corner are c.
func (p corner) count(picture []string, c byte) (n int) {
	for _, d := range []corner{{0, 0}, {-1, 0}, {0, -1}, {-1, -1}} {
		if cellAt(picture, p.column+d.column, p.row+d.row) == c {
			n++
		}
	}
	return n
}

// edgeOf returns the edge between two neighboring corners, in either order.
func edgeOf(p, q corner) [2]corner {
	if q.column < p.column || q.row < p.row {
		p, q = q, p
	}
	return [2]corner{p, q}
}
