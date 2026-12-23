package serpent

import (
	"math"

	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/internal/gridgeom"
	"github.com/sector-f/hexgrid/internal/latticepath"
)

type pos = hexgrid.GridPosition

var dirs = latticepath.Directions

// mod returns a modulo n, which is never negative.
func mod(a, n int) int { return (a%n + n) % n }

func times(p pos, n int) pos { return pos{Q: p.Q * n, R: p.R * n} }

// toward returns the position n steps from p in a direction, which can be any
// integer.
func toward(p pos, direction, n int) pos {
	return p.Add(times(latticepath.Direction(direction), n))
}

// line returns the positions from a to b, which must lie on a lattice line.
func line(a, b pos) []pos {
	n := a.DistanceTo(b)
	d := b.Sub(a)
	out := []pos{a}
	for i := 1; i <= n; i++ {
		out = append(out, a.Add(pos{Q: d.Q * i / n, R: d.R * i / n}))
	}
	return out
}

// join returns the positions on the straight lines between the given corners.
func join(corners ...pos) []pos {
	out := corners[:1:1]
	for i := 1; i < len(corners); i++ {
		if corners[i] != corners[i-1] {
			out = append(out, line(corners[i-1], corners[i])[1:]...)
		}
	}
	return out
}

// disc returns the positions at most n steps from p.
func disc(p pos, n int) []pos {
	var out []pos
	for q := -n; q <= n; q++ {
		for r := max(-n, -q-n); r <= min(n, -q+n); r++ {
			out = append(out, p.Add(pos{Q: q, R: r}))
		}
	}
	return out
}

// hexagon returns the closed ring at n steps from p.
func hexagon(p pos, n int) []pos {
	var corners []pos
	for i := range 7 {
		corners = append(corners, toward(p, i, n))
	}
	return join(corners...)
}

// grow adds the positions at most n steps from the set to it.
func grow(set map[pos]bool, n int) {
	var edge []pos
	for p := range set {
		edge = append(edge, p)
	}
	for range n {
		var next []pos
		for _, p := range edge {
			for _, d := range dirs {
				if q := p.Add(d); !set[q] {
					set[q] = true
					next = append(next, q)
				}
			}
		}
		edge = next
	}
}

// vector is a distance on the canvas in units of the pitch. Y points down.
type vector struct{ x, y float64 }

func (o Options) center(p pos) (x, y float64) {
	c := gridgeom.PositionToPoint(p.Q, p.R, o.Width, o.Height, o.Pitch, o.Orientation)
	return c.X, c.Y
}

// inside reports whether a position is at least margin inches from every edge of
// the canvas.
func (o Options) inside(p pos, margin float64) bool {
	c := gridgeom.PositionToPoint(p.Q, p.R, o.Width, o.Height, o.Pitch, o.Orientation)
	return o.Outline().Contains(c, o.Width, o.Height, margin)
}

// plane converts lattice positions to vectors from the origin.
type plane struct{ q, r vector }

func (o Options) plane() plane {
	x0, y0 := o.center(pos{})
	qx, qy := o.center(pos{Q: 1})
	rx, ry := o.center(pos{R: 1})
	return plane{vector{(qx - x0) / o.Pitch, (qy - y0) / o.Pitch}, vector{(rx - x0) / o.Pitch, (ry - y0) / o.Pitch}}
}

func (l plane) at(p pos) vector {
	return vector{float64(p.Q)*l.q.x + float64(p.R)*l.r.x, float64(p.Q)*l.q.y + float64(p.R)*l.r.y}
}

// nearest returns the position closest to a vector.
func (l plane) nearest(v vector) pos {
	det := l.q.x*l.r.y - l.q.y*l.r.x
	guess := pos{Q: int(math.Round((v.x*l.r.y - v.y*l.r.x) / det)), R: int(math.Round((l.q.x*v.y - l.q.y*v.x) / det))}
	best, bestDistance := guess, math.Inf(1)
	for _, p := range disc(guess, 1) {
		at := l.at(p)
		if d := math.Hypot(at.x-v.x, at.y-v.y); d < bestDistance {
			best, bestDistance = p, d
		}
	}
	return best
}

// back returns the side of a body that runs in a direction on which its back is:
// 1 if it is clockwise from the direction and -1 if it is counterclockwise. The back
// is on the upper side.
func (l plane) back(direction int) int {
	if l.at(latticepath.Direction(direction-1)).y < l.at(latticepath.Direction(direction+1)).y {
		return -1
	}
	return 1
}

// frame is a coordinate system on the lattice whose x axis runs in a direction. Rows
// count upward, toward the back of the dragon. Odd rows have half-integer x.
type frame struct {
	origin          pos
	direction, side int
}

func (f frame) at(x float64, row int) pos {
	return toward(toward(f.origin, f.direction, int(math.Round(x-float64(row)/2))), f.direction+f.side, row)
}

// point is a place in a frame.
type point struct {
	x   float64
	row int
}

func (f frame) path(points ...point) []pos {
	corners := make([]pos, len(points))
	for i, p := range points {
		corners[i] = f.at(p.x, p.row)
	}
	return join(corners...)
}

// move is a number of steps in one of the directions of a frame.
type move struct {
	x   float64
	row int
	n   int
}

// The directions of a frame, for a dragon that looks to the right. fw is forward, bk is
// back, and the others are the diagonals: up or down, and forward or back.
func fw(n int) move { return move{1, 0, n} }
func bk(n int) move { return move{-1, 0, n} }
func uf(n int) move { return move{0.5, 1, n} }
func ub(n int) move { return move{-0.5, 1, n} }
func df(n int) move { return move{0.5, -1, n} }
func db(n int) move { return move{-0.5, -1, n} }

// walk returns the positions on the way from a point along the moves.
func (f frame) walk(x float64, row int, moves ...move) []pos {
	points := []point{{x, row}}
	for _, m := range moves {
		x, row = x+m.x*float64(m.n), row+m.row*m.n
		points = append(points, point{x, row})
	}
	return f.path(points...)
}
