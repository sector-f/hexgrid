package hexgrid

import (
	"math"
	"strings"
	"testing"

	"github.com/sector-f/hexgrid/geometry"
)

// dimmingScene has a component, a trace with a free end, and a region, all with
// the given dimming.
func dimmingScene(dimming float64) Scene {
	scene := regionScene("pointy", Region{Color: "#00ff00", Cells: []RegionCell{{Position: GridPosition{R: 3}, Level: 1}}, Dimming: dimming})
	scene.Layers = []Layer{{
		Name:       "base",
		Color:      "#ff0000",
		Components: []GridComponent{{Style: ComponentStyleSingle, Dimming: dimming}},
		Traces:     []GridTrace{{Path: []GridPosition{{Q: 4}}, Lines: 2, Dimming: dimming}},
	}}
	return scene
}

func TestDimmingReachesEveryPart(t *testing.T) {
	built, err := BuildGeometry(dimmingScene(0.5))
	if err != nil {
		t.Fatal(err)
	}
	layer := built.Layers[0]
	if len(layer.Components) != 1 || len(layer.Traces) != 2 || len(layer.Terminals) != 2 || len(built.Regions) != 1 {
		t.Fatalf("got %d components, %d traces, %d terminals, and %d regions, want 1, 2, 2, and 1",
			len(layer.Components), len(layer.Traces), len(layer.Terminals), len(built.Regions))
	}
	got := []float64{layer.Components[0].Dimming, built.Regions[0].Dimming}
	for _, trace := range layer.Traces {
		got = append(got, trace.Dimming)
	}
	for _, terminal := range layer.Terminals {
		got = append(got, terminal.Dimming)
	}
	for i, dimming := range got {
		if dimming != 0.5 {
			t.Errorf("part %d has a dimming of %g, want 0.5", i, dimming)
		}
	}
}

func TestDimmingChangesOnlyTheLight(t *testing.T) {
	render := func(f func(Scene) (string, error), dimming float64) string {
		t.Helper()
		svg, err := f(dimmingScene(dimming))
		if err != nil {
			t.Fatal(err)
		}
		return svg
	}
	if render(Render, 0) != render(Render, 0.5) {
		t.Error("dimming changes the output of Render")
	}
	if light := render(RenderLight, 0.5); !strings.Contains(light, "#bc0000") || !strings.Contains(light, "#00bc00") {
		t.Errorf("the light lacks a dimmed color:\n%s", light)
	}
}

func TestInvalidDimming(t *testing.T) {
	for _, dimming := range []float64{-0.1, 1.1, math.NaN()} {
		for part, clear := range map[string]func(*Scene){
			"component": func(s *Scene) { s.Layers[0].Traces, s.Regions = nil, nil },
			"trace":     func(s *Scene) { s.Layers[0].Components, s.Regions = nil, nil },
			"region":    func(s *Scene) { s.Layers = []Layer{{Name: "base"}} },
		} {
			scene := dimmingScene(dimming)
			clear(&scene)
			if _, err := RenderLight(scene); err == nil || !strings.Contains(err.Error(), part) || !strings.Contains(err.Error(), "dimming") {
				t.Errorf("a %s with a dimming of %g gave the error %v", part, dimming, err)
			}
		}
	}
}

func TestScreens(t *testing.T) {
	scene := dimmingScene(0)
	corners := []geometry.Point{{X: -1, Y: -1}, {X: 1, Y: -1}, {X: 0, Y: 2}}
	scene.Screens = []geometry.Screen{{Outline: corners, Covers: [][]geometry.Point{corners}}}
	visual, err := BuildGeometry(scene)
	if err != nil {
		t.Fatal(err)
	}
	o := scene.Options
	want := geometry.Point{X: o.Width / 2, Y: o.Height/2 + 2*o.Grid.Pitch}
	if s := visual.Screens[0]; s.Outline[2] != want || s.Covers[0][2] != want {
		t.Errorf("the screen is at %v, want a corner at %v", s, want)
	}
	if corners[2] != (geometry.Point{X: 0, Y: 2}) {
		t.Error("BuildGeometry changed the scene")
	}
	for name, screen := range map[string]geometry.Screen{
		"two corners":            {Outline: corners[:2]},
		"a cover with no corner": {Outline: corners, Covers: [][]geometry.Point{{}}},
		"an infinite corner":     {Outline: []geometry.Point{{}, {X: 1}, {Y: math.Inf(1)}}},
	} {
		scene.Screens = []geometry.Screen{screen}
		if _, err := BuildGeometry(scene); err == nil {
			t.Errorf("BuildGeometry accepted a screen with %s", name)
		}
	}
}
