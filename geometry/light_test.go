package geometry

import (
	"image/color"
	"slices"
	"strings"
	"testing"
)

func TestDimRGBAScalesLinearLight(t *testing.T) {
	full := color.RGBA{R: 255, G: 128, B: 4, A: 255}
	if got := dimRGBA(full, 1); got != full {
		t.Errorf("full brightness = %v, want %v", got, full)
	}
	if got, want := dimRGBA(full, 0), (color.RGBA{A: 255}); got != want {
		t.Errorf("no brightness = %v, want %v", got, want)
	}
	// Half the light of white is sRGB 188, not 128.
	if got, want := dimRGBA(color.RGBA{R: 255, G: 255, B: 255, A: 255}, 0.5), (color.RGBA{R: 188, G: 188, B: 188, A: 255}); got != want {
		t.Errorf("half of white = %v, want %v", got, want)
	}
}

func TestRenderLightDimsEveryKindOfPart(t *testing.T) {
	const half, dark = "#bc0000", "#000000" // half and none of the light of #ff0000
	scene := glowTestScene(GlowStyleLaser)
	layer := &scene.Layers[0]
	for i := range layer.Components {
		layer.Components[i].Index = i
		layer.Components[i].Dimming = 0.5
	}
	layer.Traces = []Trace{
		{Points: []Point{{X: 1, Y: 2}, {X: 3, Y: 2}}, Dimming: 0.5},
		{Points: []Point{{X: 1, Y: 1}, {X: 2, Y: 2}, {X: 1, Y: 2}, {X: 1, Y: 1}}, Closed: true, Dimming: 1},
		{Points: []Point{{X: 1, Y: 2.5}, {X: 3, Y: 2.5}}, FlatEnds: true, EndCaps: [][]Point{{{X: 1}, {X: 2}, {Y: 1}}}, Dimming: 0.5},
	}
	for i := range layer.Terminals {
		layer.Terminals[i].Dimming = 0.5
	}
	svg := RenderLight(scene)
	for _, want := range []string{
		"stroke-width:16px;stroke:" + half,            // an inner hexagon
		"fill:" + half + ";stroke:" + half,            // the filled component
		`style="stroke:` + half + `"`,                 // the outline of a component, a trace, and a pad
		`style="stroke:` + dark + `"`,                 // the closed trace
		"stroke-linecap:butt;stroke:" + half,          // the trace with flat ends
		"fill:" + half + ";stroke:none",               // the end cap and the solid pad
		"text-anchor:middle;fill:" + half,             // the label
		`<rect x="0" y="0" width="4000" height="3000`, // the background
	} {
		if !strings.Contains(svg, want) {
			t.Errorf("the light does not contain %q:\n%s", want, svg)
		}
	}
	for _, unwanted := range []string{"halo", "core", "filter", "#fff"} {
		if strings.Contains(svg, unwanted) {
			t.Errorf("the light contains %q", unwanted)
		}
	}
	// A layer without white cores draws its parts in this order.
	if got, want := groupIDs(t, svg), []string{"background-fill", "base-traces", "base-components", "base-component-labels", "base-terminal-pads"}; !slices.Equal(got, want) {
		t.Errorf("groups = %v, want %v", got, want)
	}
	if !layer.GlowEnabled {
		t.Error("RenderLight changed the layers of the scene")
	}
}

func TestRenderIgnoresDimming(t *testing.T) {
	plain := glowTestScene(GlowStyleSoft)
	dimmed := glowTestScene(GlowStyleSoft)
	for i := range dimmed.Layers[0].Components {
		dimmed.Layers[0].Components[i].Dimming = 1
	}
	dimmed.Layers[0].Traces[0].Dimming = 1
	dimmed.Layers[0].Terminals[0].Dimming = 1
	if Render(plain) != Render(dimmed) {
		t.Error("dimming changes the output of Render")
	}
}

func TestRenderLightShowsOnlyTilesThatAreLight(t *testing.T) {
	for style, lit := range map[string]bool{TileStyleMosaic: false, TileStyleRegions: false, TileStyleShield: true, TileStyleHolo: true} {
		scene := Scene{
			Width: 4, Height: 3, Orientation: "pointy", Color: "#123456", Background: "#abcdef",
			ComponentStrokeWidth: 0.02, TraceStrokeWidth: 0.04,
			Grid:     Grid{Pitch: 0.5, Radius: 0.25, StrokeWidth: 0.01},
			Tiles:    Tiles{Style: style, Color: "#202020", Variation: 0.5, Radius: 0.25, Opacity: 1},
			Metadata: "secret",
			Frame:    Frame{Style: FrameStyleHUD, Color: "#fedcba"},
			Regions: []Region{
				{Color: "#ff0000", Cells: []RegionCell{{Level: 1}}, Dimming: 0.5},
				{Color: "#00ff00", Cells: []RegionCell{{Q: 2, Level: 1}}},
			},
		}
		svg := RenderLight(scene)
		if got := strings.Contains(svg, "#bc0000") && strings.Contains(svg, "#00ff00"); got != lit {
			t.Errorf("%s: the light shows the regions: %t, want %t", style, got, lit)
		}
		for _, unwanted := range []string{"secret", "background-grid", "#123456", "#abcdef", "#fedcba", "#ff0000", `filter="`} {
			if strings.Contains(svg, unwanted) {
				t.Errorf("%s: the light contains %q", style, unwanted)
			}
		}
	}
}
