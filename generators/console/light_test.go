package console

import (
	"slices"
	"testing"

	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/generators/genopts"
)

func TestPanelLight(t *testing.T) {
	failures := 0
	for _, arrangement := range arrangements {
		for seed := range int64(4) {
			o := DefaultOptions()
			o.Arrangement = arrangement
			c := build(t, o, seed)
			top, bottom := c.panels[0].top, c.panels[0].bottom
			for _, p := range c.panels {
				top, bottom = min(top, p.top), max(bottom, p.bottom)
			}
			for i, p := range c.panels {
				failing := !p.unpowered && p.light < minHealthyLight
				inCorner := (p.top == top || p.bottom == bottom) && (p.left.rim != 0 || p.right.rim != 0)
				switch {
				case p.light < 0 || p.light > 1:
					t.Errorf("%s, seed %d: panel %d has a light of %g", arrangement, seed, i, p.light)
				case p.unpowered != (p.light == 0):
					t.Errorf("%s, seed %d: panel %d has a light of %g, and unpowered is %t", arrangement, seed, i, p.light, p.unpowered)
				case p.main && !p.unpowered && p.light != 1:
					t.Errorf("%s, seed %d: the main display has a light of %g, want 1", arrangement, seed, p.light)
				case failing && inCorner:
					t.Errorf("%s, seed %d: panel %d is failing in a corner", arrangement, seed, i)
				}
				if failing {
					failures++
				}
			}
		}
	}
	if failures == 0 {
		t.Error("no panel is failing")
	}
}

// TestSceneRecordsLight checks that the light reaches the scene: lamps are
// brighter than lines, and the parts of a panel without power give off none.
func TestSceneRecordsLight(t *testing.T) {
	o := DefaultOptions()
	o.Seed = new(int64(4))
	o.MinUnpoweredShare, o.MaxUnpoweredShare = 0.3, 0.3
	o.BackgroundTiles = genopts.BackgroundTilesHolo
	o.Scale = 1.5
	scene, err := GenerateScene(t.Context(), o)
	if err != nil {
		t.Fatal(err)
	}
	unpowered := false
	for _, layer := range scene.Layers {
		var lamps, outlines, lines []float64
		for _, c := range layer.Components {
			switch {
			case c.Hidden:
			case c.Style == hexgrid.ComponentStyleFilled:
				lamps = append(lamps, 1-c.Dimming)
			default:
				outlines = append(outlines, 1-c.Dimming)
			}
		}
		for _, trace := range layer.Traces {
			lines = append(lines, 1-trace.Dimming)
		}
		switch layer.Name {
		case "unpowered":
			unpowered = true
			if light := slices.Max(slices.Concat(lamps, outlines, lines)); light != 0 {
				t.Errorf("a part without power has a light of %g", light)
			}
		case "base", "accent":
			if slices.Max(lamps) <= max(slices.Max(outlines), slices.Max(lines)) {
				t.Errorf("%s: the brightest lamp is not brighter than every line", layer.Name)
			}
			if slices.Min(lines) <= 0 {
				t.Errorf("%s: a line with power is dark", layer.Name)
			}
		}
	}
	if !unpowered {
		t.Error("the console has no unpowered layer")
	}
	dimming := map[float64]bool{}
	for _, region := range scene.Regions {
		dimming[region.Dimming] = true
	}
	if len(dimming) < 2 {
		t.Errorf("the regions have the dimming %v, want several values", dimming)
	}
	if _, err := hexgrid.RenderLight(scene); err != nil {
		t.Error(err)
	}
}
