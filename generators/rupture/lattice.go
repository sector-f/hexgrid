package rupture

import (
	"math"

	"github.com/sector-f/hexgrid"
)

const sqrt3 = 1.7320508075688772935

// pt is a lattice position in the frame of the lines, in which all calm lines run
// along y. The columns x are columnWidth apart, and y counts half steps, so one step
// along a line adds 2 to y. x+y is even.
type pt struct{ x, y int }

// columnWidth is the distance between neighboring columns, in pitches.
const columnWidth = sqrt3 / 2

func (p pt) add(q pt) pt  { return pt{p.x + q.x, p.y + q.y} }
func (p pt) mul(k int) pt { return pt{p.x * k, p.y * k} }

// X and Y return the place of p in the frame, in pitches.
func (p pt) X() float64 { return float64(p.x) * columnWidth }
func (p pt) Y() float64 { return float64(p.y) / 2 }

// at returns the position that is nearest to a place in the frame.
func at(X, Y float64) pt {
	x := int(math.Round(X / columnWidth))
	return pt{x, 2*int(math.Round((2*Y-float64(x))/2)) + x}
}

// directions are the steps to the neighbors of a position.
var directions = [6]pt{{0, -2}, {1, -1}, {1, 1}, {0, 2}, {-1, 1}, {-1, -1}}

// across returns the step to a next but one neighbor, which lies between directions.
func across(d int) pt { return directions[(d+1)%6].add(directions[(d+2)%6]) }

// apart returns the distance of two hexagons whose sizes are 0, measured between
// their sides, in pitches. A hexagon with the inner radius r around a holds b if
// apart(a, b) is at most r.
func apart(a, b pt) float64 {
	x, y := 0.75*float64(a.x-b.x), 0.25*float64(a.y-b.y)
	return max(math.Abs(2*y), math.Abs(x+y), math.Abs(x-y))
}

// area calls do for each position in a hexagon with the inner radius r around p.
func area(p pt, r float64, do func(pt)) {
	k := int(r*1.4) + 1
	for x := -k; x <= k; x++ {
		for y := -2*k - 2; y <= 2*k+2; y++ {
			if q := (pt{p.x + x, p.y + y}); (x+y)&1 == 0 && apart(p, q) <= r {
				do(q)
			}
		}
	}
}

// view turns the frame of the lines onto the canvas. turns is how many sixths of a
// turn the lines have.
type view struct{ turns int }

// cell returns the position of p on the canvas.
func (v view) cell(p pt) hexgrid.GridPosition {
	q, r := p.x, (p.y-p.x)/2
	for range v.turns {
		q, r = -r, q+r
	}
	return hexgrid.GridPosition{Q: q, R: r}
}

// point is the inverse of cell.
func (v view) point(p hexgrid.GridPosition) pt {
	q, r := p.Q, p.R
	for range v.turns {
		q, r = q+r, -q
	}
	return pt{q, 2*r + q}
}

// even returns the number next to n in the direction by that has the parity of the
// rows of column x.
func even(n, x, by int) int {
	if (n+x)%2 != 0 {
		return n + by
	}
	return n
}
