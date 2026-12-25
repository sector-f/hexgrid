// Package sixfold helps to draw pictures whose parts surround the middle of the canvas
// in six sections. The lines of a section run away from the middle, along one of the six
// directions of the lattice.
package sixfold

import (
	"cmp"
	"math"

	"github.com/sector-f/hexgrid"
)

// columnWidth is the distance between neighboring columns, in pitches.
const columnWidth = 1.7320508075688772935 / 2

// slope is the tangent of 30 degrees, the angle between the middle of a section and its
// borders.
const slope = 1 / 1.7320508075688772935

// Point is a lattice position relative to the middle of the canvas. The comments in this
// package describe it as it looks in the flat orientation: the columns are 0.87 pitches
// apart, and Row counts half pitches downward. Column+Row is always even.
type Point struct{ Column, Row int }

// Directions are the steps to the neighbors of a position, clockwise from the top.
// Section d of a picture lies around Directions[d].
var Directions = [6]Point{{0, -2}, {1, -1}, {1, 1}, {0, 2}, {-1, 1}, {-1, -1}}

// Add returns the sum of p and q.
func (p Point) Add(q Point) Point { return Point{p.Column + q.Column, p.Row + q.Row} }

// Times returns p multiplied by k.
func (p Point) Times(k int) Point { return Point{p.Column * k, p.Row * k} }

// X and Y return the place of p, in pitches from the middle of the canvas.
func (p Point) X() float64 { return float64(p.Column) * columnWidth }
func (p Point) Y() float64 { return float64(p.Row) / 2 }

// Position returns the position of p in a scene.
func (p Point) Position() hexgrid.GridPosition {
	return hexgrid.GridPosition{Q: p.Column, R: (p.Row - p.Column) / 2}
}

// PointAt is the inverse of Position.
func PointAt(p hexgrid.GridPosition) Point { return Point{p.Q, 2*p.R + p.Q} }

// Compare orders points by column and then by row, as slices.SortFunc needs it.
func Compare(a, b Point) int {
	return cmp.Or(cmp.Compare(a.Column, b.Column), cmp.Compare(a.Row, b.Row))
}

// Turn turns p clockwise around the middle by k sixths of a full turn.
func (p Point) Turn(k int) Point {
	for range ((k % 6) + 6) % 6 {
		// p is a sum of steps in the first two directions, and each direction becomes
		// the next one.
		second := p.Column
		first := (-p.Row - second) / 2
		p = Directions[1].Times(first).Add(Directions[2].Times(second))
	}
	return p
}

// Flip exchanges left and right.
func (p Point) Flip() Point { return Point{-p.Column, p.Row} }

// Apart returns the distance of two hexagons whose sizes are 0, measured between their
// sides, in pitches. A hexagon around a whose opposite sides are s apart holds b if
// Apart(a, b) is at most s/2.
func Apart(a, b Point) float64 {
	x, y := 0.75*float64(a.Column-b.Column), 0.25*float64(a.Row-b.Row)
	return max(math.Abs(2*y), math.Abs(x+y), math.Abs(x-y))
}

// Radius returns the distance from the middle of the canvas to the sides of the hexagon
// around it that has p on its outline.
func (p Point) Radius() float64 { return Apart(p, Point{}) }

// Section returns the section that holds p. A point on a border belongs to one of its two
// sections.
func (p Point) Section() int {
	best, most := 0, math.Inf(-1)
	for d, step := range Directions {
		if along := p.X()*step.X() + p.Y()*step.Y(); along > most+1e-9 {
			best, most = d, along
		}
	}
	return best
}

// Channel returns the point at a radius on a channel of a section. The channels of a
// section are parallel lines that run away from the middle. Channel 0 is in the middle of
// the section, and the channels 1 and -1 are its neighbors, 0.87 pitches away. For odd
// channels, the radius of the point is half a pitch smaller than radius.
func Channel(section, channel, radius int) Point {
	side := 1
	if channel < 0 {
		side, channel = 5, -channel
	}
	return Directions[section].Times(radius - (channel+1)/2).Add(Directions[(section+side)%6].Times(channel))
}

// LastChannel returns the number of the outermost channel that is at least margin pitches
// away from the borders of its section at a radius. It is negative if there is none.
func LastChannel(radius, margin float64) int {
	return int(math.Floor((radius*slope - margin) / columnWidth))
}

// FirstRadius returns the smallest radius at which a channel is at least margin pitches
// away from the borders of its section.
func FirstRadius(channel int, margin float64) int {
	return int(math.Ceil((math.Abs(float64(channel))*columnWidth + margin) / slope))
}

// Leg is a straight part of a path: a number of steps in one of the Directions.
type Leg struct{ Direction, Steps int }

// Walk returns all points of a path that starts at p.
func Walk(p Point, legs ...Leg) []Point {
	path := []Point{p}
	for _, l := range legs {
		for range l.Steps {
			p = p.Add(Directions[(l.Direction+6)%6])
			path = append(path, p)
		}
	}
	return path
}
