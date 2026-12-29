package hexgrid

import (
	"math"
	"strings"
	"testing"

	"github.com/sector-f/hexgrid/geometry"
	"github.com/sector-f/hexgrid/internal/svgtest"
)

// freeScene returns a scene with one free trace and two free components.
func freeScene() Scene {
	return Scene{Options: DefaultOptions(), Layers: []Layer{{
		Name:  "free",
		Color: "#ff0000",
		FreeTraces: []FreeTrace{
			{Points: []geometry.Point{{X: -1}, {X: 0.5, Y: 0.25}, {X: 2}}, Color: "#00ff00", Dimming: 0.5},
		},
		FreeComponents: []FreeComponent{
			{Center: geometry.Point{X: 1.5}, Style: ComponentStyleFilled, RadiusScale: 0.5, Color: "#0000ff"},
			{Style: ComponentStyleSingle},
		},
	}}}
}

func TestFreePartsLieAtTheirPoints(t *testing.T) {
	scene := freeScene()
	built, err := BuildGeometry(scene)
	if err != nil {
		t.Fatal(err)
	}
	o, layer := scene.Options, built.Layers[0]
	if len(layer.Traces) != 1 || len(layer.Components) != 2 || len(layer.Terminals) != 0 {
		t.Fatalf("got %d traces, %d components, and %d terminals, want 1, 2, and 0", len(layer.Traces), len(layer.Components), len(layer.Terminals))
	}
	want := geometry.Point{X: o.Width/2 + 0.5*o.Grid.Pitch, Y: o.Height/2 + 0.25*o.Grid.Pitch}
	if got := layer.Traces[0].Points[1]; math.Hypot(got.X-want.X, got.Y-want.Y) > 1e-9 {
		t.Errorf("the trace passes %v, want %v", got, want)
	}
	first, second := layer.Components[0], layer.Components[1]
	if math.Abs(first.X-(o.Width/2+1.5*o.Grid.Pitch)) > 1e-9 || first.Radius != 0.5*o.ComponentRadius {
		t.Errorf("the first component is at %g with the radius %g", first.X, first.Radius)
	}
	if second.Radius != o.ComponentRadius {
		t.Errorf("a component without a radius scale has the radius %g, want %g", second.Radius, o.ComponentRadius)
	}
}

func TestFreePartsHaveTheirOwnColors(t *testing.T) {
	scene := freeScene()
	svg, err := Render(scene)
	if err != nil {
		t.Fatal(err)
	}
	svgtest.CheckWellFormed(t, svg)
	for _, want := range []string{"stroke:#00ff00", "fill:#0000ff"} {
		if !strings.Contains(svg, want) {
			t.Errorf("the SVG lacks %q", want)
		}
	}
	light, err := RenderLight(scene)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(light, "#00ff00") || !strings.Contains(light, "#0000ff") {
		t.Error("the light does not show the dimmed trace darker than the component")
	}

	// The crisp glow draws white lines on top, whatever the color of a part is.
	glowing := &scene.Layers[0]
	glowing.GlowEnabled, glowing.GlowStyle = true, GlowStyleCrisp
	glowing.GlowBlurRadius, glowing.GlowOpacity = 0.02, 0.5
	if svg, err = Render(scene); err != nil {
		t.Fatal(err)
	}
	if n := strings.Count(svg, "stroke:#00ff00"); n != 1 {
		t.Errorf("the crisp glow draws %d traces in the color of the trace, want 1", n)
	}
}

func TestFreeTraceWithColorStops(t *testing.T) {
	scene := freeScene()
	trace := &scene.Layers[0].FreeTraces[0]
	trace.Color, trace.Stops = "", []geometry.ColorStop{{Offset: 0, Color: "#00ff00"}, {Offset: 1, Color: "#0000ff"}}
	for _, style := range []string{GlowStyleSoft, GlowStyleLaser, GlowStyleCrisp} {
		glowing := &scene.Layers[0]
		glowing.GlowEnabled, glowing.GlowStyle, glowing.GlowBlurRadius, glowing.GlowOpacity = true, style, 0.02, 0.5
		svg, err := Render(scene)
		if err != nil {
			t.Fatal(err)
		}
		svgtest.CheckWellFormed(t, svg)
		// Only the laser glow draws a halo apart from the lines, and the white cores have no gradient.
		want := 1
		if style == GlowStyleLaser {
			want = 2
		}
		if n := strings.Count(svg, "<linearGradient"); n != want {
			t.Errorf("%s: the SVG has %d gradients, want %d", style, n, want)
		}
	}
}

func TestFreeTraceWithItsOwnWidth(t *testing.T) {
	scene := freeScene()
	scene.Options.TraceStrokeWidth = 0.01
	layer := &scene.Layers[0]
	layer.FreeTraces[0].WidthScale = 3
	layer.GlowEnabled, layer.GlowStyle, layer.GlowBlurRadius, layer.GlowOpacity = true, GlowStyleLaser, 0.02, 0.5
	svg, err := Render(scene)
	if err != nil {
		t.Fatal(err)
	}
	svgtest.CheckWellFormed(t, svg)
	// The halo is 0.03 inches wider than the line, and the core is half as wide.
	for _, want := range []string{"stroke-width:30px", "stroke-width:60px", "stroke-width:15px"} {
		if n := strings.Count(svg, want); n != 1 {
			t.Errorf("the SVG has %d lines with %q, want 1", n, want)
		}
	}
}

func TestRenderRejectsInvalidFreeParts(t *testing.T) {
	for name, change := range map[string]func(*Layer){
		"one point":      func(l *Layer) { l.FreeTraces[0].Points = l.FreeTraces[0].Points[:1] },
		"infinite point": func(l *Layer) { l.FreeTraces[0].Points[0].X = math.Inf(1) },
		"trace color":    func(l *Layer) { l.FreeTraces[0].Color = "url(#x)" },
		"trace stops": func(l *Layer) {
			l.FreeTraces[0].Color, l.FreeTraces[0].Stops = "", []geometry.ColorStop{{Offset: 2, Color: "red"}}
		},
		"color and stops":    func(l *Layer) { l.FreeTraces[0].Stops = []geometry.ColorStop{{Color: "red"}} },
		"trace dimming":      func(l *Layer) { l.FreeTraces[0].Dimming = 2 },
		"trace width":        func(l *Layer) { l.FreeTraces[0].WidthScale = -1 },
		"negative radius":    func(l *Layer) { l.FreeComponents[0].RadiusScale = -1 },
		"component center":   func(l *Layer) { l.FreeComponents[0].Center.Y = math.NaN() },
		"component color":    func(l *Layer) { l.FreeComponents[0].Color = "#12" },
		"component dimming":  func(l *Layer) { l.FreeComponents[0].Dimming = -1 },
		"style of component": func(l *Layer) { l.FreeComponents[0].Style = 99 },
	} {
		scene := freeScene()
		change(&scene.Layers[0])
		if _, err := Render(scene); err == nil {
			t.Errorf("%s: Render() returned no error", name)
		}
	}
}
