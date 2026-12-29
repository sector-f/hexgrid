package console

import (
	"math"

	"github.com/sector-f/hexgrid/geometry"
	"github.com/sector-f/hexgrid/internal/gridgeom"
)

// isDisplay reports whether an instrument is something that a screen shows. The others are
// switches, lamps, and other solid parts.
func (k kind) isDisplay() bool {
	switch k {
	case meter, bars, scope, radar, diagram, textLog:
		return true
	}
	return false
}

// screens returns the inside of each panel that shows a display.
func (c *console) screens() []geometry.Screen {
	// The plugs on the frame are smaller than this distance, which is in pitches.
	const inset = 0.5
	screens := []geometry.Screen{}
	for _, p := range c.panels {
		if !p.kind.isDisplay() {
			continue
		}
		var corners []geometry.Point
		for _, q := range p.corners() {
			corners = append(corners, gridgeom.PositionToPoint(q.Q, q.R, 0, 0, 1, c.o.Orientation))
		}
		screens = append(screens, geometry.Screen{Outline: shrink(corners, inset)})
	}
	return screens
}

// shrink moves each side of a convex polygon inward by a distance.
func shrink(corners []geometry.Point, distance float64) []geometry.Point {
	n := len(corners)
	var middle geometry.Point
	for _, p := range corners {
		middle.X += p.X / float64(n)
		middle.Y += p.Y / float64(n)
	}
	// inward returns the vector of length 1 from a side toward the middle.
	inward := func(a, b geometry.Point) geometry.Point {
		length := math.Hypot(b.X-a.X, b.Y-a.Y)
		normal := geometry.Point{X: (a.Y - b.Y) / length, Y: (b.X - a.X) / length}
		if normal.X*(middle.X-a.X)+normal.Y*(middle.Y-a.Y) < 0 {
			normal.X, normal.Y = -normal.X, -normal.Y
		}
		return normal
	}
	result := make([]geometry.Point, n)
	for i, p := range corners {
		before, after := inward(corners[(i+n-1)%n], p), inward(p, corners[(i+1)%n])
		// The new corner is at the distance from both sides that meet here.
		k := distance / (1 + before.X*after.X + before.Y*after.Y)
		result[i] = geometry.Point{X: p.X + k*(before.X+after.X), Y: p.Y + k*(before.Y+after.Y)}
	}
	return result
}
