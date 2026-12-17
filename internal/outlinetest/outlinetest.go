// Package outlinetest checks that a generated scene stays inside its outline.
package outlinetest

import (
	"testing"

	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/internal/gridgeom"
)

// CheckInside fails the test if the center of a component, or a position on
// a trace, of scene lies outside the outline in scene.Options. A trace runs
// in straight lines between its positions, and the outline is convex, so the
// whole trace lies inside the outline if its positions do.
func CheckInside(t testing.TB, scene hexgrid.Scene) {
	t.Helper()
	o := scene.Options
	inside := func(p hexgrid.GridPosition) bool {
		center := gridgeom.PositionToPoint(p.Q, p.R, o.Width, o.Height, o.Grid.Pitch, o.Orientation)
		return o.Outline.Contains(center, o.Width, o.Height, 0)
	}
	for _, layer := range scene.Layers {
		for _, component := range layer.Components {
			if !inside(component.Position) {
				t.Errorf("layer %q: the component at %v lies outside the outline", layer.Name, component.Position)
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
