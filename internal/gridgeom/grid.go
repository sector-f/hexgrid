// Package gridgeom contains repository-internal conversions between axial grid
// positions and physical drawing coordinates. It is shared by hexgrid and generators;
// it is not part of the public grid API.
package gridgeom

import (
	"math"

	"github.com/sector-f/hexgrid/geometry"
)

type Cell struct {
	Q, R   int
	Center geometry.Point
}

func PositionToPoint(qPosition, rPosition int, width, height, pitch float64, orientation string) geometry.Point {
	baseAngle := geometry.OrientationBaseAngle(orientation)
	qGrid, rGrid := GridAxes(qPosition, rPosition, orientation)
	q, r := float64(qGrid), float64(rGrid)
	theta1 := baseAngle + math.Pi/3
	return geometry.Point{
		X: width/2 + pitch*(q*math.Cos(baseAngle)+r*math.Cos(theta1)),
		Y: height/2 + pitch*(q*math.Sin(baseAngle)+r*math.Sin(theta1)),
	}
}

// GridAxes converts a lattice position to the axes along which geometry.Render
// counts the cells of the background grid. The first of those axes points in
// the direction of geometry.OrientationBaseAngle, and the second is turned from
// it by 60 degrees.
func GridAxes(q, r int, orientation string) (gridQ, gridR int) {
	if orientation != "flat" {
		return -r, q + r
	}
	return q, r
}

// SearchSize returns the size of the search that Cells makes. Cells examines the
// candidate positions whose two lattice indices each run from -limit to limit, so
// candidates is (2*limit+1) squared. The background grid that geometry.Render
// draws uses the same limit. SearchSize returns floating-point numbers so that a
// very small pitch cannot overflow them. All three arguments are in inches, and
// pitch must be positive.
func SearchSize(width, height, pitch float64) (limit, candidates float64) {
	limit = math.Ceil((width+height)/pitch) + 3
	side := 2*limit + 1
	return limit, side * side
}

// Cells returns the lattice cells of a canvas of the given size whose centers
// lie inside outline and at least margin away from each of its edges, as
// geometry.Outline.Contains measures the margin. A negative margin also
// returns cells whose centers lie up to -margin outside the outline. The zero
// outline is the whole canvas. All lengths are in inches.
func Cells(width, height, pitch float64, orientation string, margin float64, outline geometry.Outline) []Cell {
	if pitch <= 0 || math.IsNaN(pitch) || math.IsInf(pitch, 0) ||
		width < 0 || height < 0 || math.IsNaN(width) || math.IsNaN(height) ||
		math.IsInf(width, 0) || math.IsInf(height, 0) {
		return nil
	}
	searchLimit, _ := SearchSize(width, height, pitch)
	limit := int(searchLimit)
	result := make([]Cell, 0)
	for q := -limit; q <= limit; q++ {
		for r := -limit; r <= limit; r++ {
			positionQ, positionR := q, r
			if orientation != "flat" {
				positionQ, positionR = q+r, -q
			}
			center := PositionToPoint(positionQ, positionR, width, height, pitch, orientation)
			if outline.Contains(center, width, height, margin) {
				result = append(result, Cell{Q: positionQ, R: positionR, Center: center})
			}
		}
	}
	return result
}
