package servecmd

import (
	"bytes"
	"encoding/json"
	"errors"
	"math"
	"net/http"
	"net/http/httptest"
	"os/exec"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/generators/drainage"
	"github.com/sector-f/hexgrid/generators/genopts"
	"github.com/sector-f/hexgrid/generators/truchet"
	"github.com/sector-f/hexgrid/geometry"
)

// twoLayerRequest returns a layout with a base component and an accent
// component. A base trace connects the two components and stops at the
// accent component's border, and an accent trace runs from the accent
// component to an empty cell.
func twoLayerRequest() editorRequest {
	request := defaultEditorRequest()
	request.Components = []editorComponent{
		{Q: -2, R: 0, Style: "double", Scale: 1, Layer: 0},
		{Q: 2, R: 0, Style: "triple", Scale: 1.5, Layer: 1},
	}
	request.Traces = []editorTrace{
		{Start: editorPosition{Q: -2, R: 0}, Path: []editorPosition{{Q: 2, R: 0}}, Lines: 2, HideTerminal: true, Layer: 0},
		{Start: editorPosition{Q: 2, R: 0}, Path: []editorPosition{{Q: 2, R: 2}, {Q: 4, R: 2}}, Lines: 1, Layer: 1},
	}
	return request
}

func TestEditorSceneSplitsTheLayers(t *testing.T) {
	request := twoLayerRequest()
	scene, err := request.scene()
	if err != nil {
		t.Fatal(err)
	}

	base := hexgrid.GridComponent{Position: hexgrid.GridPosition{Q: -2, R: 0}, Style: hexgrid.ComponentStyleDouble, RadiusScale: 1}
	accent := hexgrid.GridComponent{Position: hexgrid.GridPosition{Q: 2, R: 0}, Style: hexgrid.ComponentStyleTriple, RadiusScale: 1.5}
	hiddenBase, hiddenAccent := base, accent
	hiddenBase.Hidden = true
	hiddenAccent.Hidden = true

	if want := []hexgrid.GridComponent{base, hiddenAccent}; !reflect.DeepEqual(scene.Layers[0].Components, want) {
		t.Errorf("base components = %+v, want %+v", scene.Layers[0].Components, want)
	}
	wantBaseTraces := []hexgrid.GridTrace{{Start: base.Position, Path: []hexgrid.GridPosition{accent.Position}, Lines: 2, HideTerminal: true}}
	if !reflect.DeepEqual(scene.Layers[0].Traces, wantBaseTraces) {
		t.Errorf("base traces = %+v, want %+v", scene.Layers[0].Traces, wantBaseTraces)
	}
	if len(scene.Layers) != 2 {
		t.Fatalf("got %d layers, want 2", len(scene.Layers))
	}
	first := scene.Layers[0]
	if first.Name != "layer-1" || first.Color != request.Layers[0].Color || first.GlowEnabled != request.Layers[0].Glow {
		t.Errorf("first layer = %q, %q, glow %v, want layer-1 with the first layer's color and glow", first.Name, first.Color, first.GlowEnabled)
	}
	if scene.Options.Color != request.Layers[0].Color {
		t.Errorf("options color = %q, want the first layer's color", scene.Options.Color)
	}

	second := scene.Layers[1]
	if second.Name != "layer-2" || second.Color != request.Layers[1].Color || !second.GlowEnabled {
		t.Errorf("second layer = %q, %q, glow %v, want layer-2 with the second layer's color and glow", second.Name, second.Color, second.GlowEnabled)
	}
	// The accent trace ends at an empty cell, which needs no component.
	if want := []hexgrid.GridComponent{hiddenBase, accent}; !reflect.DeepEqual(second.Components, want) {
		t.Errorf("second layer components = %+v, want %+v", second.Components, want)
	}
	if len(second.Traces) != 1 || second.Traces[0].Start != accent.Position {
		t.Errorf("second layer traces = %+v, want the accent trace", second.Traces)
	}

	svg, err := hexgrid.Render(scene)
	if err != nil {
		t.Fatal(err)
	}
	metadata, err := hexgrid.ReadGenerationMetadata([]byte(svg))
	if err != nil {
		t.Fatal(err)
	}
	if metadata.Generator != "editor" || metadata.AlgorithmVersion != editorMetadataVersion {
		t.Errorf("metadata = %q version %d, want editor version %d", metadata.Generator, metadata.AlgorithmVersion, editorMetadataVersion)
	}
	var stored editorRequest
	if err := json.Unmarshal(metadata.Options, &stored); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(stored, request) {
		t.Errorf("the metadata holds %+v, want the request %+v", stored, request)
	}
}

func TestEditorSceneLeavesOutHiddenLayers(t *testing.T) {
	request := twoLayerRequest()
	request.Layers[1].Hidden = true
	scene, err := request.scene()
	if err != nil {
		t.Fatal(err)
	}
	if len(scene.Layers) != 1 {
		t.Errorf("got %d layers, want only the first layer, because the second layer is hidden", len(scene.Layers))
	}
	if len(scene.Layers[0].Traces) != 1 {
		t.Errorf("got %d base traces, want 1", len(scene.Layers[0].Traces))
	}

	request = twoLayerRequest()
	request.Layers[0].Hidden = true
	scene, err = request.scene()
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range scene.Layers[0].Components {
		if !c.Hidden {
			t.Errorf("the hidden base layer draws the component at %+v", c.Position)
		}
	}
	if len(scene.Layers[0].Traces) != 0 {
		t.Errorf("the hidden base layer draws %d traces", len(scene.Layers[0].Traces))
	}
	if len(scene.Layers) != 2 {
		t.Errorf("got %d layers, want 2, because the scene keeps the hidden first layer", len(scene.Layers))
	}
	// The accent trace still starts at a component, although the hidden base
	// layer does not draw the base component that the base trace uses.
	if _, err := hexgrid.Render(scene); err != nil {
		t.Fatal(err)
	}
}

func TestEditorSceneStacksComponentsOfDifferentLayers(t *testing.T) {
	request := twoLayerRequest()
	// The accent layer adds a small component on top of the base component at
	// (-2, 0), and an accent trace leaves it.
	request.Components = append(request.Components, editorComponent{Q: -2, R: 0, Style: "single", Scale: 0.5, Layer: 1})
	request.Traces = append(request.Traces, editorTrace{Start: editorPosition{Q: -2, R: 0}, Path: []editorPosition{{Q: -2, R: -2}}, Lines: 1, Layer: 1})
	scene, err := request.scene()
	if err != nil {
		t.Fatal(err)
	}

	at := hexgrid.GridPosition{Q: -2, R: 0}
	find := func(components []hexgrid.GridComponent) []hexgrid.GridComponent {
		var found []hexgrid.GridComponent
		for _, c := range components {
			if c.Position == at {
				found = append(found, c)
			}
		}
		return found
	}
	base := hexgrid.GridComponent{Position: at, Style: hexgrid.ComponentStyleDouble, RadiusScale: 1}
	if got := find(scene.Layers[0].Components); !reflect.DeepEqual(got, []hexgrid.GridComponent{base}) {
		t.Errorf("the base layer holds %+v at (-2, 0), want only the base component", got)
	}
	top := hexgrid.GridComponent{Position: at, Style: hexgrid.ComponentStyleSingle, RadiusScale: 0.5}
	if got := find(scene.Layers[1].Components); !reflect.DeepEqual(got, []hexgrid.GridComponent{top}) {
		t.Errorf("the accent layer holds %+v at (-2, 0), want only its own component", got)
	}
	// The accent trace starts at the accent layer's own small component.
	if _, err := hexgrid.Render(scene); err != nil {
		t.Fatal(err)
	}
}

func TestEditorRenderReportsTheInvalidTrace(t *testing.T) {
	request := twoLayerRequest()
	// Five lines do not fit inside a component of a fifth of the usual size.
	request.Components = append(request.Components, editorComponent{Q: 0, R: -2, Style: "single", Scale: 0.2})
	request.Traces = append(request.Traces, editorTrace{
		Start: editorPosition{Q: 0, R: -2},
		Path:  []editorPosition{{Q: 0, R: -4}},
		Lines: 5,
	})
	body, err := json.Marshal(request)
	if err != nil {
		t.Fatal(err)
	}

	response := httptest.NewRecorder()
	newServeMux().ServeHTTP(response, httptest.NewRequest(http.MethodPost, "/api/editor/render", strings.NewReader(string(body))))

	if response.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusBadRequest)
	}
	var got struct {
		Error string `json:"error"`
		Trace *int   `json:"trace"`
	}
	if err := json.NewDecoder(response.Body).Decode(&got); err != nil {
		t.Fatal(err)
	}
	if got.Trace == nil || *got.Trace != 2 {
		t.Errorf("trace = %v, want 2", got.Trace)
	}
	if want := "trace 2 bundle does not fit inside its source component"; got.Error != want {
		t.Errorf("error = %q, want %q", got.Error, want)
	}
}

func TestEditorSceneReportsTheTraceOfASharedBundle(t *testing.T) {
	request := defaultEditorRequest()
	request.Components = []editorComponent{
		{Q: -3, R: 0, Style: "single", Scale: 1, Layer: 0},
		{Q: 1, R: 0, Style: "single", Scale: 1, Layer: 0},
		{Q: -2, R: 2, Style: "single", Scale: 1, Layer: 0},
	}
	request.Traces = []editorTrace{
		// An accent trace that shares no side with another trace.
		{Start: editorPosition{Q: 1, R: 0}, Path: []editorPosition{{Q: 3, R: 0}}, Lines: 1, Layer: 1},
		// A base trace that joins the next two traces at (0, 0).
		{Start: editorPosition{Q: -2, R: 2}, Path: []editorPosition{{Q: 0, R: 0}, {Q: 1, R: 0}}, Lines: 1, Layer: 0},
		// Two accent traces that run side by side for their whole length.
		// Because the base trace joins them, each would have to move, but
		// neither has a cell where it can.
		{Start: editorPosition{Q: -3, R: 0}, Path: []editorPosition{{Q: 1, R: 0}}, Lines: 1, Layer: 1},
		{Start: editorPosition{Q: -3, R: 0}, Path: []editorPosition{{Q: 1, R: 0}}, Lines: 1, Layer: 1},
	}
	_, err := request.scene()
	traceErr, ok := errors.AsType[*editorTraceError](err)
	if !ok {
		t.Fatalf("error = %v, want a trace error", err)
	}
	if traceErr.Trace != 2 || !strings.HasPrefix(traceErr.Message, "trace 2 cannot move") {
		t.Errorf("trace error names trace %d with %q, want trace 2 and a message that starts with %q", traceErr.Trace, traceErr.Message, "trace 2 cannot move")
	}

	// Hiding the base layer removes the trace that joins the others, so the
	// two accent traces no longer have to move.
	request.Layers[0].Hidden = true
	if _, err := request.scene(); err != nil {
		t.Errorf("with the base layer hidden: %v", err)
	}
}

func TestEditorSceneChecksTheTracesOfHiddenLayers(t *testing.T) {
	request := twoLayerRequest()
	request.Layers[1].Hidden = true
	// The accent trace doubles back on itself.
	request.Traces[1].Path = []editorPosition{{Q: 4, R: 0}, {Q: 3, R: 0}}
	_, err := request.scene()
	traceErr, ok := errors.AsType[*editorTraceError](err)
	if !ok || traceErr.Trace != 1 || traceErr.Message != "trace 1 reverses direction at path position 1" {
		t.Errorf("error = %v, want trace 1 to reverse direction", err)
	}
}

func TestEditorRenderReturnsTraceCenterlines(t *testing.T) {
	request := defaultEditorRequest()
	request.Layers[1].Hidden = true
	request.Components = []editorComponent{
		{Q: -2, R: 0, Style: "single", Scale: 1, Layer: 0},
		{Q: 2, R: 0, Style: "single", Scale: 1, Layer: 0},
		{Q: 0, R: 2, Style: "single", Scale: 1, Layer: 0},
	}
	request.Traces = []editorTrace{
		// Traces 0 and 1 leave the same side of the component at (-2, 0),
		// so they run side by side instead of on the lattice line.
		{Start: editorPosition{Q: -2, R: 0}, Path: []editorPosition{{Q: 2, R: 0}}, Lines: 1, HideTerminal: true, Layer: 0},
		{Start: editorPosition{Q: -2, R: 0}, Path: []editorPosition{{Q: 0, R: 0}, {Q: 0, R: 2}}, Lines: 1, HideTerminal: true, Layer: 0},
		// Trace 2 belongs to the hidden layer, so the SVG leaves it out.
		{Start: editorPosition{Q: 2, R: 0}, Path: []editorPosition{{Q: 2, R: -2}}, Lines: 1, Layer: 1},
	}
	body, err := json.Marshal(request)
	if err != nil {
		t.Fatal(err)
	}
	response := httptest.NewRecorder()
	newServeMux().ServeHTTP(response, httptest.NewRequest(http.MethodPost, "/api/editor/render", strings.NewReader(string(body))))
	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d: %s", response.Code, http.StatusOK, response.Body)
	}
	var got editorRenderResponse
	if err := json.NewDecoder(response.Body).Decode(&got); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(got.SVG, "<svg") || len(got.Centerlines) != 3 {
		t.Fatalf("got %d centerlines and SVG %.40q, want 3 and an SVG", len(got.Centerlines), got.SVG)
	}
	if got.Centerlines[2] != nil {
		t.Errorf("the trace of the hidden layer has the centerline %v, want none", got.Centerlines[2])
	}
	// The lattice line runs horizontally, so the two traces that share it
	// start one trace spacing apart, one on each side of it.
	first, second := got.Centerlines[0][0], got.Centerlines[1][0]
	if gap := second.Y - first.Y; math.Abs(math.Abs(gap)-request.TraceSpacing) > 1e-9 || first.X != second.X {
		t.Errorf("the traces start at %v and %v, want points %g inches apart vertically", first, second, request.TraceSpacing)
	}
}

func TestEditorRenderReturnsSVG(t *testing.T) {
	body, err := json.Marshal(twoLayerRequest())
	if err != nil {
		t.Fatal(err)
	}
	response := httptest.NewRecorder()
	newServeMux().ServeHTTP(response, httptest.NewRequest(http.MethodPost, "/api/editor/render", strings.NewReader(string(body))))

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d: %s", response.Code, http.StatusOK, response.Body)
	}
	var got generateResponse
	if err := json.NewDecoder(response.Body).Decode(&got); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(got.SVG, "<svg") || !strings.Contains(got.SVG, "layer-2") {
		t.Errorf("the response does not hold an SVG with the second layer")
	}
}

func TestEditorRequestRejectsInvalidLayouts(t *testing.T) {
	tests := []struct {
		name   string
		change func(*editorRequest)
		want   string
	}{
		{"no layers", func(r *editorRequest) { r.Layers = nil; r.Components = nil; r.Traces = nil }, "between 1 and 32 layers"},
		{"too many layers", func(r *editorRequest) {
			for len(r.Layers) <= maxEditorLayers {
				r.Layers = append(r.Layers, r.Layers[0])
			}
		}, "between 1 and 32 layers"},
		{"wide canvas", func(r *editorRequest) { r.Width = 101 }, "cannot exceed 100 inches"},
		{"layer color", func(r *editorRequest) { r.Layers[1].Color = "url(#x)" }, `the color of layer "Accent"`},
		{"layer name", func(r *editorRequest) { r.Layers[0].Name = strings.Repeat("x", maxEditorLayerName+1) }, "longer than 64 characters"},
		{"layer glow", func(r *editorRequest) { r.Layers[1].GlowOpacity = 0 }, `layer "Accent": enabled glow requires`},
		{"component style", func(r *editorRequest) { r.Components[0].Style = "quadruple" }, `unknown style "quadruple"`},
		{"component size", func(r *editorRequest) { r.Components[0].Scale = 1001 }, "component 0 size"},
		{"component layer", func(r *editorRequest) { r.Components[1].Layer = 2 }, "component 1 belongs to layer 2"},
		{"shared position", func(r *editorRequest) { r.Components[1].Q, r.Components[1].Layer = -2, 0 }, `multiple components of layer "Base" occupy grid position (-2, 0)`},
		{"trace layer", func(r *editorRequest) { r.Traces[1].Layer = -1 }, "trace 1 belongs to layer -1"},
		{"trace lines", func(r *editorRequest) { r.Traces[0].Lines = 9 }, "trace 0 can have at most 8 lines"},
		{"empty path", func(r *editorRequest) { r.Traces[1].Path = nil }, "trace 1 must contain at least one path position"},
		{"reversed path", func(r *editorRequest) {
			r.Traces[1].Path = []editorPosition{{Q: 2, R: 2}, {Q: 2, R: 1}}
		}, "trace 1 reverses direction at path position 1"},
	}
	for _, tt := range tests {
		request := twoLayerRequest()
		tt.change(&request)
		_, err := request.scene()
		if err == nil || !strings.Contains(err.Error(), tt.want) {
			t.Errorf("%s: error = %v, want one that contains %q", tt.name, err, tt.want)
		}
	}
}

// TestEditorSceneAcceptsFilledComponentsAndFreeStarts checks that a layout can
// hold a filled component and a trace that starts at an empty cell, and that
// the import API's conversion keeps the filled style.
func TestEditorSceneAcceptsFilledComponentsAndFreeStarts(t *testing.T) {
	request := defaultEditorRequest()
	request.Components = []editorComponent{{Q: 2, R: 0, Style: "filled", Scale: 1, Layer: 0}}
	request.Traces = []editorTrace{
		{Start: editorPosition{Q: -2, R: 0}, Path: []editorPosition{{Q: 2, R: 0}}, Lines: 2, Layer: 0},
		{Start: editorPosition{Q: -2, R: 2}, Path: []editorPosition{{Q: 2, R: 2}}, Lines: 1, Layer: 1},
	}
	scene, err := request.scene()
	if err != nil {
		t.Fatal(err)
	}
	if got := scene.Layers[0].Components[0].Style; got != hexgrid.ComponentStyleFilled {
		t.Errorf("component style = %d, want %d", got, hexgrid.ComponentStyleFilled)
	}
	svg, err := hexgrid.Render(scene)
	if err != nil {
		t.Fatal(err)
	}
	// The base trace has a pad at the start of each line and none at the
	// filled component, and the accent trace has a pad at each end.
	if got := strings.Count(svg, "<circle"); got != 4 {
		t.Errorf("the SVG has %d terminal pads, want 4", got)
	}

	layout, _, err := layoutFromScene(scene)
	if err != nil {
		t.Fatal(err)
	}
	if len(layout.Components) != 1 || layout.Components[0].Style != "filled" {
		t.Errorf("imported components = %+v, want one filled component", layout.Components)
	}
}

// postEditorRender posts a layout to the render API and decodes the response.
func postEditorRender(t *testing.T, request editorRequest) (int, map[string]json.RawMessage) {
	t.Helper()
	body, err := json.Marshal(request)
	if err != nil {
		t.Fatal(err)
	}
	response := httptest.NewRecorder()
	newServeMux().ServeHTTP(response, httptest.NewRequest(http.MethodPost, "/api/editor/render", strings.NewReader(string(body))))
	var got map[string]json.RawMessage
	if err := json.NewDecoder(response.Body).Decode(&got); err != nil {
		t.Fatal(err)
	}
	return response.Code, got
}

// TestEditorRenderPlacesLabelsOnTheirSides checks that each label sits on the
// side that the layout names, in both orientations, and that the response
// gives null bounds for a label that does not fit and for a label of a hidden
// layer.
func TestEditorRenderPlacesLabelsOnTheirSides(t *testing.T) {
	for _, orientation := range []string{"pointy", "flat"} {
		request := twoLayerRequest()
		request.Orientation = orientation
		request.Components = append(request.Components, editorComponent{Q: -2, R: 2, Style: "single", Scale: 1, Layer: 0})
		request.Labels = []editorLabel{
			// Side 3 faces the neighbor (-1, 0), away from the trace.
			{Q: -2, R: 0, Layer: 0, Side: 3, Text: "WEST"},
			// Side 0 faces the base trace, so the label does not fit there.
			{Q: -2, R: 2, Layer: 0, Side: 0, Text: strings.Repeat("LONG", 10)},
			{Q: 2, R: 0, Layer: 1, Inside: true, Text: "IN"},
		}
		code, got := postEditorRender(t, request)
		if code != http.StatusOK {
			t.Fatalf("%s: status = %d: %s", orientation, code, got["error"])
		}
		var bounds []*editorRect
		if err := json.Unmarshal(got["labels"], &bounds); err != nil {
			t.Fatal(err)
		}
		if len(bounds) != 3 || bounds[0] == nil || bounds[1] != nil || bounds[2] == nil {
			t.Fatalf("%s: label bounds = %v, want the first and third labels placed", orientation, bounds)
		}
		// The neighbor (-1, 0) lies to the west in the pointy orientation and
		// to the northwest in the flat orientation, so the first label lies
		// left of its component in both orientations.
		scene, err := request.scene()
		if err != nil {
			t.Fatal(err)
		}
		visual, err := hexgrid.BuildGeometry(scene)
		if err != nil {
			t.Fatal(err)
		}
		center := toEditorPoint(t, visual, 0, 0)
		if right := bounds[0].X + bounds[0].Width; right >= center.X {
			t.Errorf("%s: the west label ends at x = %g, right of its component's center at %g", orientation, right, center.X)
		}
		inside := bounds[2]
		accent := toEditorPoint(t, visual, 1, 1)
		if inside.X >= accent.X || inside.X+inside.Width <= accent.X || inside.Y >= accent.Y || inside.Y+inside.Height <= accent.Y {
			t.Errorf("%s: the inside label %+v does not cover its component's center %+v", orientation, *inside, accent)
		}

		request.Layers[1].Hidden = true
		code, got = postEditorRender(t, request)
		if code != http.StatusOK {
			t.Fatalf("%s: hidden layer: status = %d: %s", orientation, code, got["error"])
		}
		bounds = nil
		if err := json.Unmarshal(got["labels"], &bounds); err != nil {
			t.Fatal(err)
		}
		if len(bounds) != 3 || bounds[2] != nil {
			t.Errorf("%s: hidden layer: label bounds = %v, want null bounds for the hidden layer's label", orientation, bounds)
		}
	}
}

// toEditorPoint returns the center of the component with the given index in
// one layer of visual.
func toEditorPoint(t *testing.T, visual geometry.Scene, layer, index int) editorPoint {
	t.Helper()
	for _, c := range visual.Layers[layer].Components {
		if c.Index == index {
			return editorPoint{X: c.X, Y: c.Y}
		}
	}
	t.Fatalf("layer %d has no component %d", layer, index)
	return editorPoint{}
}

func TestEditorRenderReportsTheInvalidLabel(t *testing.T) {
	tests := []struct {
		name  string
		label editorLabel
		want  string
	}{
		{"no component", editorLabel{Q: 5, R: 5, Layer: 0, Text: "X"}, "label 1 refers to grid position (5, 5), which has no component"},
		{"other layer", editorLabel{Q: 2, R: 0, Layer: 0, Text: "X"}, `which has no component on layer "Base"`},
		{"second label", editorLabel{Q: -2, R: 0, Layer: 0, Side: 1, Text: "X"}, "label 1 labels a component that already has a label"},
		{"side", editorLabel{Q: 2, R: 0, Layer: 1, Side: 6, Text: "X"}, "label 1 has side 6"},
		{"no text", editorLabel{Q: 2, R: 0, Layer: 1, Text: " "}, "label 1 has no text"},
		{"long text", editorLabel{Q: 2, R: 0, Layer: 1, Text: strings.Repeat("x", maxEditorLabelText+1)}, "label 1 is longer than 256 characters"},
	}
	for _, tt := range tests {
		request := twoLayerRequest()
		request.Labels = []editorLabel{{Q: -2, R: 0, Layer: 0, Side: 3, Text: "OK"}, tt.label}
		code, got := postEditorRender(t, request)
		var message string
		_ = json.Unmarshal(got["error"], &message)
		if code != http.StatusBadRequest || !strings.Contains(message, tt.want) || string(got["label"]) != "1" {
			t.Errorf("%s: status %d, error %q, label %s, want status 400, an error that contains %q, and label 1", tt.name, code, message, got["label"], tt.want)
		}
	}
}

func TestEditorSceneUsesTheLabelSettings(t *testing.T) {
	request := twoLayerRequest()
	request.LabelFontFamily = " monospace "
	request.LabelFontSize = 6
	request.LabelColor = "#ff0000"
	request.LabelGap, request.LabelPadding, request.LabelObjectGap = 0.03, 0.002, 0.004
	request.Labels = []editorLabel{{Q: -2, R: 0, Layer: 0, Side: 3, Text: "U1"}}
	scene, err := request.scene()
	if err != nil {
		t.Fatal(err)
	}
	o := scene.Options
	if o.LabelFontFamily != "monospace" || o.LabelFontSize != 6 || o.LabelColor != "#ff0000" {
		t.Errorf("label options = %q, %v, %q, want monospace, 6, and #ff0000", o.LabelFontFamily, o.LabelFontSize, o.LabelColor)
	}
	want := []hexgrid.GridLabelRequest{{
		Component:  hexgrid.GridPosition{Q: -2, R: 0},
		Candidates: []hexgrid.GridLabelCandidate{{Text: "U1", SideOrder: []int{4}}},
		Gap:        0.03,
		Padding:    0.002,
		ObjectGap:  0.004,
	}}
	if !reflect.DeepEqual(scene.Layers[0].Labels, want) {
		t.Errorf("label requests = %+v, want %+v", scene.Layers[0].Labels, want)
	}

	request.LabelColor = "url(#x)"
	if _, err := request.scene(); err == nil || !strings.Contains(err.Error(), "label color") {
		t.Errorf("error = %v, want one about the label color", err)
	}
}

// TestEditorKeepsTheTerminalStyle checks that the terminal style survives the
// conversion of a layout to a scene and back, and that a layout without a style
// still renders.
func TestEditorKeepsTheTerminalStyle(t *testing.T) {
	request := twoLayerRequest()
	request.TerminalStyle = hexgrid.TerminalStyleSolid
	scene, err := request.scene()
	if err != nil {
		t.Fatal(err)
	}
	if got := scene.Options.TerminalStyle; got != hexgrid.TerminalStyleSolid {
		t.Errorf("scene terminal style = %q, want %q", got, hexgrid.TerminalStyleSolid)
	}
	layout, _, err := layoutFromScene(scene)
	if err != nil {
		t.Fatal(err)
	}
	if layout.TerminalStyle != hexgrid.TerminalStyleSolid {
		t.Errorf("layout terminal style = %q, want %q", layout.TerminalStyle, hexgrid.TerminalStyleSolid)
	}

	request.TerminalStyle = ""
	if scene, err = request.scene(); err != nil {
		t.Fatal(err)
	}
	if _, err := hexgrid.Render(scene); err != nil {
		t.Errorf("a layout without a terminal style does not render: %v", err)
	}
}

// TestEditorKeepsTheGlowStyle checks that the glow style of a layer survives
// the conversion of a layout to a scene and back.
func TestEditorKeepsTheGlowStyle(t *testing.T) {
	request := twoLayerRequest()
	request.Layers[1].Glow = true
	request.Layers[1].GlowStyle = hexgrid.GlowStyleLaser
	scene, err := request.scene()
	if err != nil {
		t.Fatal(err)
	}
	layout, _, err := layoutFromScene(scene)
	if err != nil {
		t.Fatal(err)
	}
	for i, want := range []string{"", hexgrid.GlowStyleLaser} {
		if got := scene.Layers[i].GlowStyle; got != want {
			t.Errorf("scene layer %d has the glow style %q, want %q", i, got, want)
		}
		if got := layout.Layers[i].GlowStyle; got != want {
			t.Errorf("layout layer %d has the glow style %q, want %q", i, got, want)
		}
	}

	request.Layers[1].GlowStyle = "fog"
	if _, err := request.scene(); err == nil || !strings.Contains(err.Error(), "glow style must be") {
		t.Errorf("error = %v, want one about the glow style", err)
	}
}

// TestEditorKeepsTheMosaic checks that the background tiles survive the
// conversion of a layout to a scene and back.
func TestEditorKeepsTheMosaic(t *testing.T) {
	request := twoLayerRequest()
	request.BackgroundTiles = genopts.BackgroundTilesMosaic
	request.TileColor = "#203040"
	request.TileVariation = 0.3
	request.TileScale = 0.87
	request.TileSeed = 4000000000
	scene, err := request.scene()
	if err != nil {
		t.Fatal(err)
	}
	layout, _, err := layoutFromScene(scene)
	if err != nil {
		t.Fatal(err)
	}
	if layout.BackgroundTiles != request.BackgroundTiles || layout.TileColor != request.TileColor ||
		layout.TileVariation != request.TileVariation || layout.TileScale != request.TileScale || layout.TileSeed != request.TileSeed {
		t.Errorf("the tiles became %q %q %g %g %d, want %q %q %g %g %d",
			layout.BackgroundTiles, layout.TileColor, layout.TileVariation, layout.TileScale, layout.TileSeed,
			request.BackgroundTiles, request.TileColor, request.TileVariation, request.TileScale, request.TileSeed)
	}
}

func TestEditorDrawsNoTilesByDefault(t *testing.T) {
	scene, err := twoLayerRequest().scene()
	if err != nil {
		t.Fatal(err)
	}
	if scene.Options.Tiles != (geometry.Tiles{}) {
		t.Errorf("Tiles = %+v, want none", scene.Options.Tiles)
	}
	layout, _, err := layoutFromScene(scene)
	if err != nil {
		t.Fatal(err)
	}
	if layout.BackgroundTiles != genopts.BackgroundTilesNone || layout.TileColor != genopts.DefaultTileColor {
		t.Errorf("layout has the tiles %q in %q, want none in the default color", layout.BackgroundTiles, layout.TileColor)
	}
}

func TestEditorRejectsInvalidTiles(t *testing.T) {
	for name, change := range map[string]func(*editorRequest){
		"background tiles": func(r *editorRequest) { r.BackgroundTiles = "bricks" },
		"tile color":       func(r *editorRequest) { r.TileColor = "url(#x)" },
		"tile variation":   func(r *editorRequest) { r.TileVariation = 2 },
		"tile radius":      func(r *editorRequest) { r.TileScale = 0 },
	} {
		request := twoLayerRequest()
		request.BackgroundTiles = genopts.BackgroundTilesMosaic
		change(&request)
		if _, err := request.scene(); err == nil || !strings.Contains(err.Error(), name) {
			t.Errorf("error = %v, want one about the %s", err, name)
		}
	}
}

// TestEditorImportsAGeneratedMosaicAndGlow checks that the editor draws the
// same tiles and the same glow as the generator that made an SVG.
func TestEditorImportsAGeneratedMosaicAndGlow(t *testing.T) {
	options := truchet.DefaultOptions()
	options.Width, options.Height = 4, 3
	options.BaseGlow = true
	options.BaseGlowStyle = hexgrid.GlowStyleLaser
	options.AccentGlow = true
	options.AccentGlowStyle = hexgrid.GlowStyleCrisp
	options.BackgroundTiles = genopts.BackgroundTilesMosaic
	options.TileColor = "teal"
	seed := int64(-7)
	options.Seed = &seed
	scene, err := truchet.GenerateScene(t.Context(), options)
	if err != nil {
		t.Fatal(err)
	}
	layout, _, err := layoutFromScene(scene)
	if err != nil {
		t.Fatal(err)
	}
	edited, err := layout.scene()
	if err != nil {
		t.Fatal(err)
	}
	want, got := scene.Options.Tiles, edited.Options.Tiles
	if math.Abs(want.Radius-got.Radius) > 1e-9 {
		t.Errorf("tile radius = %g, want %g", got.Radius, want.Radius)
	}
	got.Radius = want.Radius
	want.Color = "#008080"
	if got != want {
		t.Errorf("mosaic = %+v, want %+v", got, want)
	}
	for i, want := range []string{hexgrid.GlowStyleLaser, hexgrid.GlowStyleCrisp} {
		if got := edited.Layers[i].GlowStyle; got != want {
			t.Errorf("layer %d has the glow style %q, want %q", i, got, want)
		}
	}
}

// TestEditorKeepsTheRegions checks that the editor draws the same region tiles
// as the generator, also after the layout has passed through JSON.
func TestEditorKeepsTheRegions(t *testing.T) {
	options := drainage.DefaultOptions()
	options.Width, options.Height = 5, 4
	options.BackgroundTiles = genopts.BackgroundTilesHolo
	options.TileOpacity = 0.35
	options.TileDamage = 0.4
	options.Seed = new(int64(4))
	scene, err := drainage.GenerateScene(t.Context(), options)
	if err != nil {
		t.Fatal(err)
	}
	layout, _, err := layoutFromScene(scene)
	if err != nil {
		t.Fatal(err)
	}
	encoded, err := json.Marshal(layout)
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := decodeEditorRequest(bytes.NewReader(encoded))
	if err != nil {
		t.Fatal(err)
	}
	edited, err := decoded.scene()
	if err != nil {
		t.Fatal(err)
	}
	tiles := func(scene hexgrid.Scene) string {
		svg, err := hexgrid.Render(scene)
		if err != nil {
			t.Fatal(err)
		}
		_, svg, found := strings.Cut(svg, `<g id="background-tiles"`)
		if !found {
			t.Fatal("the SVG has no tiles")
		}
		// The borders are the last part of the tiles.
		rest, borders, _ := strings.Cut(svg, `<g id="background-borders"`)
		borders, _, _ = strings.Cut(borders, "</g>")
		return rest + borders
	}
	if tiles(edited) != tiles(scene) {
		t.Error("the editor draws different tiles")
	}
}

func TestEditorRejectsInvalidRegions(t *testing.T) {
	for name, region := range map[string]editorRegion{
		"color":    {Color: "url(#x)"},
		"run":      {Color: "red", Runs: []editorRegionRun{{0.5, 0, 1, 1}}},
		"empty":    {Color: "red", Runs: []editorRegionRun{{0, 0, 0, 1}}},
		"too many": {Color: "red", Runs: []editorRegionRun{{0, 0, maxEditorRegionCells, 1}, {0, 1, 1, 1}}},
		"level":    {Color: "red", Runs: []editorRegionRun{{0, 0, 1, 2}}},
	} {
		request := twoLayerRequest()
		request.BackgroundTiles = genopts.BackgroundTilesShield
		request.Regions = []editorRegion{region}
		scene, err := request.scene()
		if err == nil {
			_, err = hexgrid.Render(scene)
		}
		if err == nil {
			t.Errorf("%s: the editor accepted %+v", name, region)
		}
	}
}

// TestEditorDimsLayersAndTiles checks that the brightness of a layer and of the
// tiles multiplies the brightness of the parts.
func TestEditorDimsLayersAndTiles(t *testing.T) {
	r := twoLayerRequest()
	r.Components[1].Dimming, r.Traces[1].Dimming = 0.5, 0.2
	r.Layers[1].Dimming = 0.5
	r.Regions = []editorRegion{{Color: "#ffffff", Runs: []editorRegionRun{{0, 0, 1, 1}}, Dimming: 0.5}}
	r.TileBrightness = 0.2
	scene, err := r.scene()
	if err != nil {
		t.Fatal(err)
	}
	var got []float64
	components, traces := drawnByLayer(scene)
	for i := range components {
		for _, c := range components[i] {
			got = append(got, c.Dimming)
		}
		for _, trace := range traces[i] {
			got = append(got, trace.Dimming)
		}
	}
	got = append(got, scene.Regions[0].Dimming)
	want := []float64{0, 0, 0.75, 0.6, 0.9}
	if !slices.EqualFunc(got, want, func(a, b float64) bool { return math.Abs(a-b) < 1e-9 }) {
		t.Errorf("the parts have the dimmings %v, want %v", got, want)
	}
}

// TestEditorViews checks that the views do not change the design, and that its
// metadata records the settings of the screen view but not the view.
func TestEditorViews(t *testing.T) {
	render := func(view string) editorRenderResponse {
		request := editorRenderRequest{twoLayerRequest(), defaultViewOptions()}
		request.Width, request.Height, request.View = 4, 3, view
		request.Layers[1].Dimming = 0.5
		request.Screen.Glow = 2.5
		body, err := json.Marshal(request)
		if err != nil {
			t.Fatal(err)
		}
		return postJSON[editorRenderResponse](t, "/api/editor/render", string(body))
	}
	design, light := render(viewDesign), render(viewLight)
	if design.Light != "" || design.Image != nil || strings.Contains(design.SVG, `"View"`) {
		t.Error("the design view returns or records more than the design")
	}
	metadata, err := hexgrid.ReadGenerationMetadata([]byte(design.SVG))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(metadata.Screen), `"Glow":2.5`) {
		t.Errorf("the metadata records the screen settings %s, want a glow of 2.5", metadata.Screen)
	}
	if light.SVG != design.SVG || !strings.Contains(light.Light, "<svg") || light.Light == light.SVG {
		t.Error("the light view does not return the design and its light")
	}
	w := httptest.NewRecorder()
	newServeMux().ServeHTTP(w, httptest.NewRequest(http.MethodPost, "/api/editor/render", strings.NewReader(`{"View": "photo"}`)))
	if w.Code != http.StatusBadRequest || !strings.Contains(w.Body.String(), "view must be") {
		t.Errorf("an unknown view gives status %d and body %s", w.Code, w.Body)
	}
	if _, err := exec.LookPath("rsvg-convert"); err != nil {
		t.Skip("rsvg-convert is not installed")
	}
	if screen := render(viewScreen); screen.SVG != design.SVG || !bytes.HasPrefix(screen.Image, []byte("\xff\xd8")) {
		t.Error("the screen view does not return the design and a JPEG file")
	}
}
