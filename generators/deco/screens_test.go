package deco

import (
	"testing"

	"github.com/sector-f/hexgrid/geometry"
)

// TestScreens checks that the screens are the visible parts of the lit panels, without their frames.
func TestScreens(t *testing.T) {
	for _, orientation := range []string{"pointy", "flat"} {
		p := draw(t, 2, func(o *Options) { o.Orientation = orientation })
		lit := map[slot]bool{}
		for _, panel := range p.panels {
			lit[panel.slot] = panel.lit
		}
		area := func(corners []geometry.Point) convex {
			placed := make([]point, len(corners))
			for i, c := range corners {
				placed[i] = mul(c, p.o.Pitch)
			}
			return polygonArea(placed, 0)
		}
		type screen struct {
			outline convex
			covers  []convex
		}
		var screens []screen
		for _, s := range p.screens() {
			shape := screen{outline: area(s.Outline)}
			for _, cover := range s.Covers {
				shape.covers = append(shape.covers, area(cover))
			}
			screens = append(screens, shape)
		}
		inside := 0
		for x := -p.o.Width / 2; x < p.o.Width/2; x += 0.0513 {
			for y := -p.o.Height / 2; y < p.o.Height/2; y += 0.0517 {
				at := point{X: x, Y: y}
				shown := false
				for _, s := range screens {
					hidden := s.outline.distance(at) > 0
					for _, cover := range s.covers {
						hidden = hidden || cover.distance(at) < 0
					}
					shown = shown || !hidden
				}
				panel := p.wall.at(at)
				want := lit[panel] && p.wall.panel(p.wall.center(panel), glass*p.wall.apothem).distance(at) <= 0
				for _, cover := range p.wall.covers(panel) {
					want = want && cover.distance(at) >= 0
				}
				if shown != want {
					t.Fatalf("%s: a screen shows %v: %t, want %t", orientation, at, shown, want)
				}
				if shown {
					inside++
				}
			}
		}
		if inside == 0 {
			t.Errorf("%s: the wall has no screens", orientation)
		}
	}
	if p := draw(t, 2, func(o *Options) { o.Image, o.Lit = ImageNone, 0 }); p.screens() == nil || len(p.screens()) > 0 {
		t.Errorf("a dark wall has the screens %v, want an empty list", p.screens())
	}
}
