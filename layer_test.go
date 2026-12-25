package hexgrid

import (
	"math"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/sector-f/hexgrid/geometry"
	"github.com/sector-f/hexgrid/internal/svgtest"
)

// layerTestScene returns a scene with three layers. Each layer has the same
// trace, and components at the same positions.
func layerTestScene() Scene {
	left, right := GridPosition{Q: -2}, GridPosition{Q: 2}
	components := []GridComponent{
		{Position: left, Style: ComponentStyleSingle},
		{Position: right, Style: ComponentStyleSingle},
	}
	traces := []GridTrace{{Start: left, Path: []GridPosition{right}, Lines: 1}}
	return Scene{
		Options: DefaultOptions(),
		Layers: []Layer{
			{Name: "base", Components: components, Traces: traces},
			{Name: "power", Color: "#ff0000", Components: components, Traces: traces},
			{Name: "inter-cluster", Color: "#00ff00", Components: components, Traces: traces},
		},
	}
}

// groupIDs returns the IDs of the SVG's groups, in document order.
func groupIDs(svg string) []string {
	var ids []string
	for _, match := range regexp.MustCompile(`<g id="([^"]+)"`).FindAllStringSubmatch(svg, -1) {
		ids = append(ids, match[1])
	}
	return ids
}

func TestRenderDrawsLayersInOrder(t *testing.T) {
	svg, err := Render(layerTestScene())
	if err != nil {
		t.Fatal(err)
	}
	svgtest.CheckWellFormed(t, svg)

	want := []string{
		"background-grid",
		"base-traces", "base-components", "base-component-labels", "base-terminal-pads",
		"power-traces", "power-components", "power-component-labels", "power-terminal-pads",
		"inter-cluster-traces", "inter-cluster-components", "inter-cluster-component-labels", "inter-cluster-terminal-pads",
	}
	if ids := groupIDs(svg); !slices.Equal(ids, want) {
		t.Errorf("group IDs = %v, want %v", ids, want)
	}
	if !strings.Contains(svg, `<g id="power-traces" fill="none" stroke="#ff0000"`) {
		t.Error("the power layer does not use its own color")
	}
	if strings.Contains(svg, "<defs>") {
		t.Error("a scene without glow has a <defs> element")
	}
}

// TestLayerColorFallsBackToOptionsColor checks that a layer without a color
// draws in Options.Color.
func TestLayerColorFallsBackToOptionsColor(t *testing.T) {
	scene := layerTestScene()
	scene.Options.Color = "#123456"
	svg, err := Render(scene)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(svg, `<g id="base-traces" fill="none" stroke="#123456"`) {
		t.Error("the base layer, which has no color, does not use Options.Color")
	}
}

func TestRenderGlowsEachLayerIndependently(t *testing.T) {
	scene := layerTestScene()
	scene.Layers[1].GlowEnabled = true
	scene.Layers[1].GlowBlurRadius = 0.05
	scene.Layers[1].GlowOpacity = 0.5
	scene.Layers[0].GlowBlurRadius = DefaultGlowBlurRadius
	scene.Layers[0].GlowOpacity = DefaultGlowOpacity

	for _, baseGlow := range []bool{false, true} {
		scene.Layers[0].GlowEnabled = baseGlow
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
		if got := strings.Count(svg, `filter="url(#base-hexgrid-neon-glow)"`); got != wantBase {
			t.Errorf("base glow %t: %d groups use the base filter, want %d", baseGlow, got, wantBase)
		}
		if strings.Contains(svg, "inter-cluster-hexgrid-neon-glow") {
			t.Errorf("base glow %t: the layer without glow has a filter", baseGlow)
		}
	}
}

func TestRenderRejectsInvalidLayers(t *testing.T) {
	tests := []struct {
		name string
		edit func(*Scene)
		want string
	}{
		{"empty name", func(s *Scene) { s.Layers[1].Name = "" }, "layer 1 name"},
		{"uppercase name", func(s *Scene) { s.Layers[1].Name = "Power" }, "layer 1 name"},
		{"name with a quote", func(s *Scene) { s.Layers[1].Name = `a"b` }, "layer 1 name"},
		{"empty name of the first layer", func(s *Scene) { s.Layers[0].Name = "" }, "layer 0 name"},
		{"duplicate name", func(s *Scene) { s.Layers[2].Name = "power" }, "multiple layers"},
		{"invalid color", func(s *Scene) { s.Layers[1].Color = "url(#a)" }, `layer "power": color`},
		{"glow without blur", func(s *Scene) { s.Layers[1].GlowEnabled = true }, `layer "power": enabled glow`},
		{"hidden terminal at a component of another layer", func(s *Scene) {
			s.Layers[1].Components = nil
			s.Layers[1].Traces = []GridTrace{{Start: GridPosition{Q: -2}, Path: []GridPosition{{Q: 2}}, Lines: 1, HideTerminal: true}}
		}, `layer "power": trace 0 hides its terminal`},
		{"two components on one cell", func(s *Scene) {
			s.Layers[1].Components = append(slices.Clone(s.Layers[1].Components), s.Layers[1].Components[0])
		}, `layer "power": multiple components`},
		{"label at a component of another layer", func(s *Scene) {
			s.Layers[1].Components = s.Layers[1].Components[:1]
			s.Layers[1].Labels = []GridLabelRequest{{Component: GridPosition{Q: 2}, Candidates: []GridLabelCandidate{{Text: "X"}}}}
		}, `layer "power": label 0 refers to grid position (2, 0), which has no component`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			scene := layerTestScene()
			tt.edit(&scene)
			_, err := Render(scene)
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Errorf("error = %v, want one that contains %q", err, tt.want)
			}
		})
	}
}

// TestLabelsBelongToTheirLayers checks that each layer draws its own labels in
// its own color, that the labels of different layers share the counts of
// numbered labels, and that Options.LabelColor overrides the layers' colors.
func TestLabelsBelongToTheirLayers(t *testing.T) {
	left, right := GridPosition{Q: -2}, GridPosition{Q: 2}
	label := func(position GridPosition) []GridLabelRequest {
		return []GridLabelRequest{{
			Component:  position,
			Candidates: []GridLabelCandidate{{Text: "VCO"}},
			Numbered:   true,
			Gap:        0.05,
		}}
	}
	scene := Scene{
		Options: DefaultOptions(),
		Layers: []Layer{
			{Name: "base", Components: components(left), Labels: label(left)},
			{Name: "power", Color: "#ff0000", Components: components(right), Labels: label(right)},
		},
	}
	visual, err := BuildGeometry(scene)
	if err != nil {
		t.Fatal(err)
	}
	for l, want := range []string{"VCO 1", "VCO 2"} {
		labels := visual.Layers[l].Labels
		if len(labels) != 1 || labels[0].Text != want {
			t.Errorf("layer %d has the labels %+v, want one label %q", l, labels, want)
		}
	}

	svg, err := Render(scene)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(svg, `<g id="power-component-labels" fill="#ff0000"`) {
		t.Error("the power layer does not draw its labels in its own color")
	}

	scene.Options.LabelColor = "#0000ff"
	svg, err = Render(scene)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(svg, `<g id="power-component-labels" fill="#0000ff"`) {
		t.Error("the power layer does not draw its labels in Options.LabelColor")
	}
}

// TestLayerTraceCanEndAtEmptyCell checks that the trace of a later layer, like
// a trace of the first layer, can end at a cell without a component, and that
// the layer draws a terminal pad at that cell.
func TestLayerTraceCanEndAtEmptyCell(t *testing.T) {
	scene := layerTestScene()
	scene.Layers[1].Traces = []GridTrace{{Start: GridPosition{Q: 2}, Path: []GridPosition{{Q: 4}}, Lines: 1}}
	visual, err := BuildGeometry(scene)
	if err != nil {
		t.Fatal(err)
	}
	power := visual.Layers[1]
	if len(power.Traces) != 1 || len(power.Terminals) != 1 {
		t.Fatalf("the power layer has %d traces and %d terminal pads, want 1 and 1", len(power.Traces), len(power.Terminals))
	}
	end := pointAt(scene.Options, GridPosition{Q: 4})
	if got := power.Terminals[0]; math.Abs(got.X-end.X) > 1e-9 || math.Abs(got.Y-end.Y) > 1e-9 {
		t.Errorf("terminal pad at (%g, %g), want (%g, %g)", got.X, got.Y, end.X, end.Y)
	}
}

// TestLayerTraceStopsOutsideLowerWalls checks where the ends of a trace stop
// at a component. A layer draws its traces beneath its own components, so a
// trace stops at the middle of its own component's wall. A trace of the second
// layer that connects components that only the first layer draws would cover
// the walls of the first layer, so it stops at the outside of each wall and has
// flat ends, which leaves it flush with the walls. A trace that is wider than
// the wall that covers its end also has flat ends, because the wall would not
// hide a round cap.
func TestLayerTraceStopsOutsideLowerWalls(t *testing.T) {
	left, right := GridPosition{Q: -2}, GridPosition{Q: 2}
	hidden := []GridComponent{
		{Position: left, Style: ComponentStyleSingle, Hidden: true},
		{Position: right, Style: ComponentStyleSingle, Hidden: true},
	}
	smaller := []GridComponent{
		{Position: left, Style: ComponentStyleSingle, RadiusScale: 0.5},
		{Position: right, Style: ComponentStyleSingle, RadiusScale: 0.5},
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
		{"components of the first layer", func(*Scene) {}, outside, true},
		{"components of the trace's layer", func(s *Scene) {
			s.Layers[1].Components = s.Layers[0].Components
			s.Layers[0].Components = hidden
		}, middle, false},
		{"components of a higher layer", func(s *Scene) {
			s.Layers = append(s.Layers, Layer{Name: "top", Color: "#00ff00", Components: s.Layers[0].Components})
		}, middle, false},
		{"smaller components of a higher layer", func(s *Scene) {
			s.Layers = append(s.Layers, Layer{Name: "top", Color: "#00ff00", Components: smaller})
		}, outside, true},
		{"smaller components of a lower layer in between", func(s *Scene) {
			s.Layers = slices.Insert(s.Layers, 1, Layer{Name: "between", Color: "#00ff00", Components: smaller})
		}, outside, true},
		{"larger component around one that the trace's layer hides", func(s *Scene) {
			ring := []GridComponent{{Position: left, Style: ComponentStyleSingle, RadiusScale: 9}}
			s.Layers = slices.Insert(s.Layers, 0, Layer{Name: "ring", Color: "#00ff00", Components: ring})
			s.Layers[2].Components = hidden
		}, outside, true},
		{"wide trace at components of its layer", func(s *Scene) {
			s.Options.TraceStrokeWidth = 2 * o.ComponentStrokeWidth
			s.Layers[1].Components = s.Layers[0].Components
			s.Layers[0].Components = hidden
		}, middle, true},
		{"wide trace at filled components of its layer", func(s *Scene) {
			s.Options.TraceStrokeWidth = 2 * o.ComponentStrokeWidth
			s.Layers[1].Components = []GridComponent{
				{Position: left, Style: ComponentStyleFilled},
				{Position: right, Style: ComponentStyleFilled},
			}
			s.Layers[0].Components = hidden
		}, middle, false},
		{"wide trace at components of a higher layer", func(s *Scene) {
			s.Options.TraceStrokeWidth = 2 * o.ComponentStrokeWidth
			s.Layers = append(s.Layers, Layer{Name: "top", Color: "#00ff00", Components: s.Layers[0].Components})
		}, middle, true},
		{"wide trace at components that no layer draws", func(s *Scene) {
			s.Options.TraceStrokeWidth = 2 * o.ComponentStrokeWidth
			s.Layers[0].Components = hidden
		}, middle, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			scene := Scene{
				Options: o,
				Layers: []Layer{
					{Name: "base", Components: components(left, right)},
					{Name: "power", Color: "#ff0000", Components: hidden, Traces: []GridTrace{trace}},
				},
			}
			tt.edit(&scene)
			visual, err := BuildGeometry(scene)
			if err != nil {
				t.Fatal(err)
			}
			power := slices.IndexFunc(visual.Layers, func(l geometry.Layer) bool { return l.Name == "power" })
			drawn := visual.Layers[power].Traces[0]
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
// lets a trace of the first layer start and end at a component that only the
// second layer draws.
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
		Options: DefaultOptions(),
		Layers: []Layer{
			{Name: "base", Components: hidden, Traces: trace},
			{Name: "accent", Color: "#ff0000", Components: visible},
		},
	}

	built, err := BuildGeometry(scene)
	if err != nil {
		t.Fatal(err)
	}
	if len(built.Layers[0].Components) != 0 {
		t.Errorf("the base layer draws %d components, want none", len(built.Layers[0].Components))
	}
	if len(built.Layers[1].Components) != 2 {
		t.Errorf("the accent layer draws %d components, want 2", len(built.Layers[1].Components))
	}

	// The hidden anchors clip the base trace at the same outline as the
	// visible components would.
	scene.Layers[0].Components = visible
	reference, err := BuildGeometry(scene)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(built.Layers[0].Traces[0].Points, reference.Layers[0].Traces[0].Points) {
		t.Errorf("trace points = %v, want %v", built.Layers[0].Traces[0].Points, reference.Layers[0].Traces[0].Points)
	}

	scene.Layers[0].Components = hidden
	scene.Layers[0].Labels = []GridLabelRequest{{Component: left, Candidates: []GridLabelCandidate{{Text: "X"}}}}
	if _, err := BuildGeometry(scene); err == nil || !strings.Contains(err.Error(), "hidden component") {
		t.Errorf("error for a label on a hidden component = %v, want a hidden-component error", err)
	}
}

// TestFitFlatEnd checks that fitFlatEnd leaves a line alone if the line meets
// one side of a hexagon squarely, and that it otherwise keeps the line outside the
// hexagon and returns a polygon that reaches the hexagon's outline without entering it.
func TestFitFlatEnd(t *testing.T) {
	const radius, width = 1.0, 0.4
	baseAngle := geometry.OrientationBaseAngle("pointy")
	component := geometry.Component{Radius: radius}
	side := radius * sqrt3 / 2
	tests := []struct {
		name  string
		track []geometry.Point
		want  bool
	}{
		{"square to a side", []geometry.Point{{X: 3}, {X: side}}, false},
		{"across a corner", []geometry.Point{{X: 3, Y: 0.45}, {X: side, Y: 0.45}}, true},
		{"onto a corner", []geometry.Point{{Y: 3}, {Y: radius}}, true},
		{"oblique to a side", []geometry.Point{{X: side + 1, Y: 1}, {X: side}}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			track, endCap := fitFlatEnd(tt.track, component, baseAngle, 0, width)
			if got := endCap != nil; got != tt.want {
				t.Fatalf("got a polygon = %t, want %t", got, tt.want)
			}
			if !tt.want {
				if !slices.Equal(track, tt.track) {
					t.Errorf("track = %v, want %v", track, tt.track)
				}
				return
			}
			onOutline := 0
			for _, point := range endCap {
				if geometry.PointInsideHexWithMargin(point, geometry.Point{}, radius, baseAngle, 1e-6) {
					t.Errorf("the polygon's corner %v lies inside the hexagon", point)
				}
				if geometry.PointInsideHexWithMargin(point, geometry.Point{}, radius, baseAngle, -1e-6) {
					onOutline++
				}
			}
			if onOutline < 2 {
				t.Errorf("%d corners of the polygon lie on the outline, want at least 2", onOutline)
			}
			before, after := tt.track[0], track[len(track)-1]
			if math.Hypot(after.X-before.X, after.Y-before.Y) > math.Hypot(tt.track[1].X-before.X, tt.track[1].Y-before.Y)+1e-9 {
				t.Errorf("the track ends at %v, which is beyond %v", after, tt.track[1])
			}
		})
	}
}
