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

// closed returns the outline of a polygon as a line that ends where it starts.
func closed(polygon []Point) []Point { return append(slices.Clone(polygon), polygon[0]) }

// cutOut returns the parts of a line that lie outside of a polygon.
func cutOut(line, polygon []Point) [][]Point {
	outline := closed(polygon)
	var pieces [][]Point
	var piece []Point
	inside := geometry.PointInPolygon(line[0], polygon)
	if !inside {
		piece = []Point{line[0]}
	}
	for i := 1; i < len(line); i++ {
		a, b := line[i-1], line[i]
		for _, share := range crossings(a, b, outline) {
			cut := between(a, b, share)
			if inside = !inside; inside {
				pieces = append(pieces, append(piece, cut))
				piece = nil
			} else {
				piece = []Point{cut}
			}
		}
		if !inside {
			piece = append(piece, b)
		}
	}
	if len(piece) > 1 {
		pieces = append(pieces, piece)
	}
	return pieces
}

// crossings returns where the segment from a to b crosses a line, in order, as shares of the way
// from a to b.
func crossings(a, b Point, line []Point) []float64 {
	var shares []float64
	d := sub(b, a)
	for i := 1; i < len(line); i++ {
		side, offset := sub(line[i], line[i-1]), sub(line[i-1], a)
		cross := d.X*side.Y - d.Y*side.X
		if math.Abs(cross) < 1e-12 {
			continue
		}
		along := (offset.X*side.Y - offset.Y*side.X) / cross
		share := (offset.X*d.Y - offset.Y*d.X) / cross
		if share >= 0 && share < 1 && along > 0 && along <= 1 {
			shares = append(shares, along)
		}
	}
	slices.Sort(shares)
	return shares
}
