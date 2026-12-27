// Package outlinetest checks that a generated scene stays inside its outline.
package outlinetest

import (
	"testing"

	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/geometry"
	"github.com/sector-f/hexgrid/internal/gridgeom"
)

// CheckInside fails the test if the center of a component, or a position on
// a trace, of scene lies outside the outline in scene.Options. A trace runs
// in straight lines between its positions, and the outline is convex, so the
// whole trace lies inside the outline if its positions do.
func CheckInside(t testing.TB, scene hexgrid.Scene) {
	t.Helper()
	CheckWithin(t, scene, 0)
}

// CheckWithin is like CheckInside, but it accepts the positions that lie up to
// beyond inches outside the outline. It checks a generator whose lines run
// past the edges of the outline, which the renderer then crops. CheckWithin
// allows a tolerance of one nanoinch for the rounding error of a position
// that lies exactly beyond inches outside the outline.
func CheckWithin(t testing.TB, scene hexgrid.Scene, beyond float64) {
	t.Helper()
	o := scene.Options
	contains := func(p geometry.Point) bool {
		return o.Outline.Contains(p, o.Width, o.Height, -beyond-1e-9)
	}
	inside := func(p hexgrid.GridPosition) bool {
		return contains(gridgeom.PositionToPoint(p.Q, p.R, o.Width, o.Height, o.Grid.Pitch, o.Orientation))
	}
	insideFree := func(p geometry.Point) bool {
		return contains(geometry.Point{X: o.Width/2 + p.X*o.Grid.Pitch, Y: o.Height/2 + p.Y*o.Grid.Pitch})
	}
	for _, layer := range scene.Layers {
		for _, component := range layer.Components {
			if !inside(component.Position) {
				t.Errorf("layer %q: the component at %v lies outside the outline", layer.Name, component.Position)
			}
		}
		for _, component := range layer.FreeComponents {
			if !insideFree(component.Center) {
				t.Errorf("layer %q: the free component at %v lies outside the outline", layer.Name, component.Center)
			}
		}
		for i, trace := range layer.FreeTraces {
			for _, p := range trace.Points {
				if !insideFree(p) {
					t.Errorf("layer %q: free trace %d passes %v, which lies outside the outline", layer.Name, i, p)
					break
				}
			}
		}
		for i, trace := range layer.Traces {
			for _, position := range append([]hexgrid.GridPosition{trace.Start}, trace.Path...) {
				if !inside(position) {
					t.Errorf("layer %q: trace %d passes %v, which lies outside the outline", layer.Name, i, position)
					break
				}
			}
		}
	}
}
