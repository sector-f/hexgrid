package console

import (
	"math"
	"slices"
	"strings"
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

// TestSceneRecordsLight checks that the light reaches the scene, and that every
// field of Light changes its own parts.
func TestSceneRecordsLight(t *testing.T) {
	o := DefaultOptions()
	o.Seed = new(int64(4))
	o.MinUnpoweredShare, o.MaxUnpoweredShare = 0.3, 0.3
	o.BackgroundTiles = genopts.BackgroundTilesHolo
	o.Scale = 1.5
	o.Light = Light{Lamps: 0.75, Connectors: 0.875, Panels: 0.25, Edges: 0.5, Lines: 0.125, Unpowered: 0.0625}
	scene, err := GenerateScene(t.Context(), o)
	if err != nil {
		t.Fatal(err)
	}
	unpowered := false
	var connectors []float64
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
			for _, light := range slices.Concat(lamps, outlines, lines) {
				if light != 0.0625 {
					t.Errorf("a part without power has a light of %g, want 0.0625", light)
				}
			}
		case "base", "accent":
			// The brightest panel has a light of at most 1, and the edges are
			// brighter than the lines.
			for name, light := range map[string]float64{"outline": slices.Max(outlines), "line": slices.Max(lines)} {
				if light <= 0.5*minHealthyLight || light > 0.5 {
					t.Errorf("%s: the brightest %s has a light of %g, want that of an edge", layer.Name, name, light)
				}
			}
			if least := slices.Min(lines); least <= 0 || least > 0.125 {
				t.Errorf("%s: the darkest line has a light of %g, want that of an instrument", layer.Name, least)
			}
			if most := slices.Max(lamps); most <= 0.5 || most > 0.75 {
				t.Errorf("%s: the brightest lamp has a light of %g, want more than an edge and at most 0.75", layer.Name, most)
			}
		case "base-plugs", "accent-plugs":
			connectors = append(connectors, lamps...)
		}
	}
	if len(connectors) == 0 {
		t.Error("the console has no connectors")
	} else if most := slices.Max(connectors); most <= 0.75 || most > 0.875 {
		t.Errorf("the brightest connector has a light of %g, want more than a lamp and at most 0.875", most)
	}
	if !unpowered {
		t.Error("the console has no unpowered layer")
	}
	dimming := map[float64]bool{}
	for _, region := range scene.Regions {
		dimming[region.Dimming] = true
		if light := 1 - region.Dimming; light <= 0 || light > 0.25 {
			t.Errorf("a region has a light of %g, want at most 0.25", light)
		}
	}
	if len(dimming) < 2 {
		t.Errorf("the regions have the dimming %v, want several values", dimming)
	}
	if _, err := hexgrid.RenderLight(scene); err != nil {
		t.Error(err)
	}
}

// TestLightDoesNotChangeTheConsole checks that the light changes nothing in the
// SVG but the metadata, and that the metadata omits only the default light.
func TestLightDoesNotChangeTheConsole(t *testing.T) {
	generate := func(light Light) hexgrid.Scene {
		t.Helper()
		o := DefaultOptions()
		o.Seed = new(int64(4))
		o.Light = light
		scene, err := GenerateScene(t.Context(), o)
		if err != nil {
			t.Fatal(err)
		}
		return scene
	}
	render := func(scene hexgrid.Scene) string {
		t.Helper()
		svg, err := hexgrid.Render(scene)
		if err != nil {
			t.Fatal(err)
		}
		return svg
	}
	custom := Light{Panels: 0.1, Edges: 0.2, Lines: 0.3}
	plain, zero, changed := generate(DefaultLight()), generate(Light{}), generate(custom)
	if strings.Contains(plain.Metadata, "Light") || render(plain) != render(zero) {
		t.Error("the default light changes the SVG")
	}
	metadata, err := hexgrid.ReadGenerationMetadata([]byte(render(changed)))
	if err != nil {
		t.Fatal(err)
	}
	if o, err := OptionsFromMetadata(metadata); err != nil || o.Light != custom {
		t.Errorf("the metadata holds the light %+v (error %v), want %+v", o.Light, err, custom)
	}
	changed.Metadata = plain.Metadata
	if render(plain) != render(changed) {
		t.Error("the light changes the design")
	}
}

func TestInvalidLight(t *testing.T) {
	for _, value := range []float64{-0.1, 1.1, math.NaN()} {
		for name, light := range map[string]Light{"lamp": {Lamps: value}, "connector": {Connectors: value}, "panel": {Panels: value}, "edge": {Edges: value}, "line": {Lines: value}, "unpowered": {Unpowered: value}} {
			o := DefaultOptions()
			o.Light = light
			if err := o.Validate(); err == nil || !strings.Contains(err.Error(), name+" light") {
				t.Errorf("a %s light of %g gave the error %v", name, value, err)
			}
		}
	}
}
