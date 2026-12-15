package hexgrid

import (
	"math"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/sector-f/hexgrid/internal/svgtest"
)

// overlayTestScene returns a scene with one base trace and two overlays, whose
// components share positions with the base components.
func overlayTestScene() Scene {
	left, right := GridPosition{Q: -2}, GridPosition{Q: 2}
	components := []GridComponent{
		{Position: left, Style: ComponentStyleSingle},
		{Position: right, Style: ComponentStyleSingle},
	}
	traces := []GridTrace{{Start: left, Path: []GridPosition{right}, Lines: 1}}
	return Scene{
		Options:    DefaultOptions(),
		Components: components,
		Traces:     traces,
		Overlays: []GridOverlay{
			{Name: "power", Color: "#ff0000", Components: components, Traces: traces},
			{Name: "inter-cluster", Color: "#00ff00", Components: components, Traces: traces},
		},
	}
}

func TestRenderDrawsOverlaysAboveBaseLayers(t *testing.T) {
	svg, err := Render(overlayTestScene())
	if err != nil {
		t.Fatal(err)
	}
	svgtest.CheckWellFormed(t, svg)

	var ids []string
	for _, match := range regexp.MustCompile(`<g id="([^"]+)"`).FindAllStringSubmatch(svg, -1) {
		ids = append(ids, match[1])
	}
	want := []string{
		"background-grid", "traces", "components", "component-labels", "terminal-pads",
		"power-traces", "power-components", "power-terminal-pads",
		"inter-cluster-traces", "inter-cluster-components", "inter-cluster-terminal-pads",
	}
	if !slices.Equal(ids, want) {
		t.Errorf("group IDs = %v, want %v", ids, want)
	}
	if !strings.Contains(svg, `<g id="power-traces" fill="none" stroke="#ff0000"`) {
		t.Error("the power overlay does not use its own color")
	}
	if strings.Contains(svg, "<defs>") {
		t.Error("a scene without glow has a <defs> element")
	}
}

func TestRenderGlowsEachOverlayIndependently(t *testing.T) {
	scene := overlayTestScene()
	scene.Overlays[0].GlowEnabled = true
	scene.Overlays[0].GlowBlurRadius = 0.05
	scene.Overlays[0].GlowOpacity = 0.5

	for _, baseGlow := range []bool{false, true} {
		scene.Options.GlowEnabled = baseGlow
		svg, err := Render(scene)
		if err != nil {
			t.Fatal(err)
		}
		svgtest.CheckWellFormed(t, svg)

		if got := strings.Count(svg, "<defs>"); got != 1 {
			t.Errorf("base glow %t: %d <defs> elements, want 1", baseGlow, got)
		}
		if got := strings.Count(svg, `filter="url(#power-hexgrid-neon-glow)"`); got != 3 {
			t.Errorf("base glow %t: %d groups use the power filter, want 3", baseGlow, got)
		}
		wantBase := 0
		if baseGlow {
			wantBase = 3
		}
		if got := strings.Count(svg, `filter="url(#hexgrid-neon-glow)"`); got != wantBase {
			t.Errorf("base glow %t: %d groups use the base filter, want %d", baseGlow, got, wantBase)
		}
		if strings.Contains(svg, "inter-cluster-hexgrid-neon-glow") {
			t.Errorf("base glow %t: the overlay without glow has a filter", baseGlow)
		}
	}
}

func TestRenderRejectsInvalidOverlays(t *testing.T) {
	tests := []struct {
		name string
		edit func(*Scene)
		want string
	}{
		{"empty name", func(s *Scene) { s.Overlays[0].Name = "" }, "overlay 0 name"},
		{"uppercase name", func(s *Scene) { s.Overlays[0].Name = "Power" }, "overlay 0 name"},
		{"name with a quote", func(s *Scene) { s.Overlays[0].Name = `a"b` }, "overlay 0 name"},
		{"duplicate name", func(s *Scene) { s.Overlays[1].Name = "power" }, "multiple overlays"},
		{"empty color", func(s *Scene) { s.Overlays[0].Color = "" }, `overlay "power": color`},
		{"invalid color", func(s *Scene) { s.Overlays[0].Color = "url(#a)" }, `overlay "power": color`},
		{"glow without blur", func(s *Scene) { s.Overlays[0].GlowEnabled = true }, `overlay "power": enabled glow`},
		{"hidden terminal at a base component", func(s *Scene) {
			s.Overlays[0].Components = nil
			s.Overlays[0].Traces = []GridTrace{{Start: GridPosition{Q: -2}, Path: []GridPosition{{Q: 2}}, Lines: 1, HideTerminal: true}}
		}, `overlay "power": trace 0 hides its terminal`},
		{"two components on one cell", func(s *Scene) {
			s.Overlays[0].Components = append(slices.Clone(s.Overlays[0].Components), s.Overlays[0].Components[0])
		}, `overlay "power": multiple components`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			scene := overlayTestScene()
			tt.edit(&scene)
			_, err := Render(scene)
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Errorf("error = %v, want one that contains %q", err, tt.want)
			}
		})
	}
}

// TestOverlayTraceCanEndAtEmptyCell checks that an overlay trace, like a base
// trace, can end at a cell without a component, and that the overlay draws a
// terminal pad at that cell.
func TestOverlayTraceCanEndAtEmptyCell(t *testing.T) {
	scene := overlayTestScene()
	scene.Overlays[0].Traces = []GridTrace{{Start: GridPosition{Q: 2}, Path: []GridPosition{{Q: 4}}, Lines: 1}}
	visual, err := BuildGeometry(scene)
	if err != nil {
		t.Fatal(err)
	}
	power := visual.Overlays[0]
	if len(power.Traces) != 1 || len(power.Terminals) != 1 {
		t.Fatalf("the power overlay has %d traces and %d terminal pads, want 1 and 1", len(power.Traces), len(power.Terminals))
	}
	end := pointAt(scene.Options, GridPosition{Q: 4})
	if got := power.Terminals[0]; math.Abs(got.X-end.X) > 1e-9 || math.Abs(got.Y-end.Y) > 1e-9 {
		t.Errorf("terminal pad at (%g, %g), want (%g, %g)", got.X, got.Y, end.X, end.Y)
	}
}

// TestOverlayTraceStopsOutsideLowerWalls checks where the ends of a trace stop
// at a component. A layer draws its traces beneath its own components, so a
// trace stops at the middle of its own component's wall. An overlay trace that
// connects components that only the base layer draws would cover the base
// walls, so it stops at the outside of each wall and has flat ends, which
// leaves it flush with the walls.
func TestOverlayTraceStopsOutsideLowerWalls(t *testing.T) {
	left, right := GridPosition{Q: -2}, GridPosition{Q: 2}
	hidden := []GridComponent{
		{Position: left, Style: ComponentStyleSingle, Hidden: true},
		{Position: right, Style: ComponentStyleSingle, Hidden: true},
	}
	trace := GridTrace{Start: left, Path: []GridPosition{right}, Lines: 1, HideTerminal: true}
	o := DefaultOptions()
	middle := o.ComponentRadius * sqrt3 / 2
	outside := middle + o.ComponentStrokeWidth/2

	tests := []struct {
		name     string
		edit     func(*Scene)
		want     float64
		wantFlat bool
	}{
		{"base components", func(*Scene) {}, outside, true},
		{"overlay components", func(s *Scene) {
			s.Overlays[0].Components = s.Components
			s.Components = hidden
		}, middle, false},
		{"higher overlay components", func(s *Scene) {
			s.Overlays = append(s.Overlays, GridOverlay{Name: "top", Color: "#00ff00", Components: s.Components})
		}, middle, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			scene := Scene{
				Options:    o,
				Components: components(left, right),
				Overlays:   []GridOverlay{{Name: "power", Color: "#ff0000", Components: hidden, Traces: []GridTrace{trace}}},
			}
			tt.edit(&scene)
			visual, err := BuildGeometry(scene)
			if err != nil {
				t.Fatal(err)
			}
			drawn := visual.Overlays[0].Traces[0]
			if drawn.FlatEnds != tt.wantFlat {
				t.Errorf("FlatEnds = %t, want %t", drawn.FlatEnds, tt.wantFlat)
			}
			points := drawn.Points
			start, end := points[0], points[len(points)-1]
			if got := start.X - pointAt(o, left).X; math.Abs(got-tt.want) > 1e-6 {
				t.Errorf("the trace starts %g in from the left center, want %g", got, tt.want)
			}
			if got := pointAt(o, right).X - end.X; math.Abs(got-tt.want) > 1e-6 {
				t.Errorf("the trace ends %g in from the right center, want %g", got, tt.want)
			}
		})
	}
}

// TestHiddenComponentsAnchorTracesWithoutDrawing checks that a hidden component
// lets a base trace start and end at a component that only an overlay draws.
func TestHiddenComponentsAnchorTracesWithoutDrawing(t *testing.T) {
	left, right := GridPosition{Q: -2}, GridPosition{Q: 2}
	visible := []GridComponent{
		{Position: left, Style: ComponentStyleTriple},
		{Position: right, Style: ComponentStyleTriple},
	}
	hidden := []GridComponent{
		{Position: left, Style: ComponentStyleTriple, Hidden: true},
		{Position: right, Style: ComponentStyleTriple, Hidden: true},
	}
	trace := []GridTrace{{Start: left, Path: []GridPosition{right}, Lines: 1, HideTerminal: true}}
	scene := Scene{
		Options:    DefaultOptions(),
		Components: hidden,
		Traces:     trace,
		Overlays:   []GridOverlay{{Name: "accent", Color: "#ff0000", Components: visible}},
	}

	built, err := BuildGeometry(scene)
	if err != nil {
		t.Fatal(err)
	}
	if len(built.Components) != 0 {
		t.Errorf("the base layer draws %d components, want none", len(built.Components))
	}
	if len(built.Overlays[0].Components) != 2 {
		t.Errorf("the overlay draws %d components, want 2", len(built.Overlays[0].Components))
	}

	// The hidden anchors clip the base trace at the same outline as the
	// visible components would.
	scene.Components = visible
	reference, err := BuildGeometry(scene)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(built.Traces[0].Points, reference.Traces[0].Points) {
		t.Errorf("trace points = %v, want %v", built.Traces[0].Points, reference.Traces[0].Points)
	}

	scene.Components = hidden
	scene.Labels = []GridLabelRequest{{Component: left, Candidates: []GridLabelCandidate{{Text: "X"}}}}
	if _, err := BuildGeometry(scene); err == nil || !strings.Contains(err.Error(), "hidden component") {
		t.Errorf("error for a label on a hidden component = %v, want a hidden-component error", err)
	}
}
