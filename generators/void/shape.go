package void

import (
	"math"
	"slices"

	"github.com/sector-f/hexgrid/geometry"
)

// Point is a place on the canvas. Its coordinates are multiples of the pitch, measured from
// the middle of the canvas.
type Point = geometry.Point

func add(a, b Point) Point                { return Point{X: a.X + b.X, Y: a.Y + b.Y} }
func sub(a, b Point) Point                { return Point{X: a.X - b.X, Y: a.Y - b.Y} }
func times(p Point, k float64) Point      { return Point{X: p.X * k, Y: p.Y * k} }
func dot(a, b Point) float64              { return a.X*b.X + a.Y*b.Y }
func apart(a, b Point) float64            { return math.Hypot(a.X-b.X, a.Y-b.Y) }
func between(a, b Point, s float64) Point { return add(a, times(sub(b, a), s)) }

// toward returns the point at a distance from the origin, in the direction of an angle.
func toward(angle, distance float64) Point {
	sin, cos := math.Sincos(angle)
	return Point{X: distance * cos, Y: distance * sin}
}

// cross is positive if b points clockwise from a on the canvas, and 0 if they are parallel.
func cross(a, b Point) float64 { return a.X*b.Y - a.Y*b.X }

func angleOf(p Point) float64 { return math.Atan2(p.Y, p.X) }

// arc returns a line that follows a circle. Its corners are too close together to be visible.
func arc(center Point, radius, from, to float64) []Point {
	const step = 0.4
	n := max(2, int(math.Ceil(math.Abs(to-from)*radius/step)))
	points := make([]Point, n+1)
	for i := range points {
		points[i] = add(center, toward(from+(to-from)*float64(i)/float64(n), radius))
	}
	return points
}

// lengthOf returns the length of a line.
func lengthOf(line []Point) float64 {
	length := 0.0
	for i := 1; i < len(line); i++ {
		length += apart(line[i-1], line[i])
	}
	return length
}

// section returns the part of a line between two distances from its start.
func section(line []Point, from, to float64) []Point {
	var part []Point
	traveled := 0.0
	for i := 1; i < len(line); i++ {
		a, b := line[i-1], line[i]
		length := apart(a, b)
		if length == 0 {
			continue
		}
		at := func(distance float64) Point { return between(a, b, (distance-traveled)/length) }
		if from >= traveled && from < traveled+length {
			part = append(part, at(from))
		}
		if to > traveled && to <= traveled+length {
			return append(part, at(to))
		}
		if len(part) > 0 {
			part = append(part, b)
		}
		traveled += length
	}
	return part
}

// distanceAlong returns the distance from the start of a line to the place on it that is closest to p.
func distanceAlong(line []Point, p Point) float64 {
	traveled, closest, distance := 0.0, math.Inf(1), 0.0
	for i := 1; i < len(line); i++ {
		a, b := line[i-1], line[i]
		if d := toSegment(p, a, b); d < closest {
			closest, distance = d, traveled+min(apart(a, p), apart(a, b))
		}
		traveled += apart(a, b)
	}
	return distance
}

// beside returns a line that runs parallel to another one. A positive distance is on its right
// side, seen in the direction of the line.
func beside(line []Point, distance float64) []Point {
	normal := func(i int) Point {
		d := sub(line[i+1], line[i])
		return times(Point{X: -d.Y, Y: d.X}, 1/math.Hypot(d.X, d.Y))
	}
	moved := make([]Point, len(line))
	for i, p := range line {
		before, after := normal(max(0, i-1)), normal(min(i, len(line)-2))
		// The corner moves along the bisector until it is far enough from both sides.
		moved[i] = add(p, times(add(before, after), distance/(1+dot(before, after))))
	}
	return moved
}

// toSegment returns the distance from a point to the line between a and b.
func toSegment(p, a, b Point) float64 {
	d := sub(b, a)
	along := 0.0
	if length := dot(d, d); length > 0 {
		along = min(1, max(0, dot(sub(p, a), d)/length))
	}
	return apart(p, add(a, times(d, along)))
}

// toLine returns the distance from a point to the closest place on a line.
func toLine(p Point, line []Point) float64 {
	closest := math.Inf(1)
	for i := 1; i < len(line); i++ {
		closest = min(closest, toSegment(p, line[i-1], line[i]))
	}
	return closest
}

// stayApart reports whether two lines are at least the given distance apart everywhere.
func stayApart(a, b []Point, distance float64) bool {
	for i := 1; i < len(a); i++ {
		for j := 1; j < len(b); j++ {
			if geometry.SegmentsIntersect(a[i-1], a[i], b[j-1], b[j]) {
				return false
			}
		}
	}
	// If two segments do not cross, their closest places include an end of one of them.
	near := func(points, line []Point) bool {
		return slices.ContainsFunc(points, func(p Point) bool { return toLine(p, line) < distance })
	}
	return !near(a, b) && !near(b, a)
}

// meets returns the distance from a place, in multiples of a step, to where the way in the direction of
// the step crosses the line between a and b.
func meets(from, step, a, b Point) (distance float64, ok bool) {
	along, off := sub(b, a), sub(a, from)
	turn := cross(step, along)
	if math.Abs(turn) < 1e-9 {
		return 0, false
	}
	distance, on := cross(off, along)/turn, cross(off, step)/turn
	return distance, distance > 0 && on >= 0 && on <= 1
}

// closed returns the outline of a polygon as a line that ends where it starts.
func closed(polygon []Point) []Point { return append(slices.Clone(polygon), polygon[0]) }
