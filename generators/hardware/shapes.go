package hardware

import (
	"math"

	"github.com/sector-f/hexgrid/geometry"
)

// point is a place in inches from the middle of the canvas. Y grows downward.
type point = geometry.Point

func add(a, b point) point                { return point{X: a.X + b.X, Y: a.Y + b.Y} }
func sub(a, b point) point                { return point{X: a.X - b.X, Y: a.Y - b.Y} }
func mul(a point, s float64) point        { return point{X: a.X * s, Y: a.Y * s} }
func dot(a, b point) float64              { return a.X*b.X + a.Y*b.Y }
func dist(a, b point) float64             { return math.Hypot(a.X-b.X, a.Y-b.Y) }
func between(a, b point, t float64) point { return add(a, mul(sub(b, a), t)) }

// direction returns the vector of length 1 that points at the given angle.
func direction(angle float64) point { return point{X: math.Cos(angle), Y: math.Sin(angle)} }

// across returns the vector that is perpendicular to a.
func across(a point) point { return point{X: -a.Y, Y: a.X} }

const (
	// toRadius is the distance from the middle of a hexagon to its corners, if the distance to its
	// sides is 1.
	toRadius = 1.1547005383792515
	sixth    = math.Pi / 3
)

// convex is a convex area. It is the area on the inner side of all of its edges.
type convex []edge

// edge is a straight line. Its normal has a length of 1 and points out of the area, and the line
// is at the given offset from the origin along the normal.
type edge struct {
	normal point
	offset float64
}

// hexagonAt returns a hexagon whose sides are at the given distance from its middle. turn is the
// angle at which one of the sides lies.
func hexagonAt(middle point, apothem, turn float64) convex {
	area := make(convex, 6)
	for i := range area {
		n := direction(turn + float64(i)*sixth)
		area[i] = edge{n, dot(n, middle) + apothem}
	}
	return area
}

// polygonArea returns the area inside the corners of a convex polygon, which run clockwise, with
// a margin around it.
func polygonArea(corners []point, margin float64) convex {
	var area convex
	for i, a := range corners {
		b := corners[(i+1)%len(corners)]
		if length := dist(a, b); length > 0 {
			n := mul(across(sub(b, a)), -1/length)
			area = append(area, edge{n, dot(n, a) + margin})
		}
	}
	return area
}

// distance returns how far p is outside the area. It is negative inside the area.
func (c convex) distance(p point) float64 {
	d := math.Inf(-1)
	for _, e := range c {
		d = max(d, dot(e.normal, p)-e.offset)
	}
	return d
}

// span is a part of a line from a to b. 0 stands for a, and 1 stands for b.
type span struct{ from, to float64 }

// inside returns the part of the line from a to b that is in the area.
func (c convex) inside(a, b point) (span, bool) {
	s := span{0, 1}
	for _, e := range c {
		da, db := dot(e.normal, a)-e.offset, dot(e.normal, b)-e.offset
		switch {
		case da >= 0 && db >= 0:
			return s, false
		case da > 0:
			s.from = max(s.from, da/(da-db))
		case db > 0:
			s.to = min(s.to, da/(da-db))
		}
	}
	return s, s.from < s.to
}

// cut removes the part of the line from a to b that is in the area from the given parts.
func (c convex) cut(parts []span, a, b point) []span {
	hole, ok := c.inside(a, b)
	if !ok {
		return parts
	}
	var rest []span
	for _, s := range parts {
		if s.from < hole.from {
			rest = append(rest, span{s.from, min(s.to, hole.from)})
		}
		if s.to > hole.to {
			rest = append(rest, span{max(s.from, hole.to), s.to})
		}
	}
	return rest
}
