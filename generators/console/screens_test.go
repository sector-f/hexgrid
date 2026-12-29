package console

import (
	"math"
	"testing"

	"github.com/sector-f/hexgrid/geometry"
	"github.com/sector-f/hexgrid/internal/gridgeom"
)

// TestScreens checks that each display is a screen that leaves out the frame of its panel, and that
// no other panel is one.
func TestScreens(t *testing.T) {
	for _, arrangement := range arrangements {
		o := DefaultOptions()
		o.Arrangement = arrangement
		c := build(t, o, 3)
		screens := c.screens()
		for i, p := range c.panels {
			if !p.kind.isDisplay() {
				if p.main {
					t.Errorf("%s: the main display is not a screen", arrangement)
				}
				continue
			}
			if len(screens) == 0 {
				t.Fatalf("%s: panel %d has no screen", arrangement, i)
			}
			outline := screens[0].Outline
			screens = screens[1:]
			corners := p.corners()
			for j, q := range corners {
				at := func(q pos) geometry.Point {
					return gridgeom.PositionToPoint(q.Q, q.R, 0, 0, 1, c.o.Orientation)
				}
				// Each side of the screen is parallel to a side of the frame, half a pitch inside of it.
				a, b := at(q), at(corners[(j+1)%len(corners)])
				for _, s := range []geometry.Point{outline[j], outline[(j+1)%len(outline)]} {
					distance := ((b.X-a.X)*(s.Y-a.Y) - (b.Y-a.Y)*(s.X-a.X)) / math.Hypot(b.X-a.X, b.Y-a.Y)
					if math.Abs(distance-0.5) > 1e-9 {
						t.Errorf("%s: a side of screen %d is %g pitches inside the frame, want 0.5", arrangement, i, distance)
					}
				}
			}
		}
		if len(screens) > 0 {
			t.Errorf("%s: %d screens belong to no panel", arrangement, len(screens))
		}
	}
}
