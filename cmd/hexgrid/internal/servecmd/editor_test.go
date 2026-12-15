package servecmd

import (
	"encoding/json"
	"errors"
	"math"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"github.com/sector-f/hexgrid"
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
		{"no layers", func(r *editorRequest) { r.Layers = nil; r.Components = nil; r.Traces = nil }, "between 1 and 8 layers"},
		{"too many layers", func(r *editorRequest) {
			for len(r.Layers) <= maxEditorLayers {
				r.Layers = append(r.Layers, r.Layers[0])
			}
		}, "between 1 and 8 layers"},
		{"wide canvas", func(r *editorRequest) { r.Width = 101 }, "cannot exceed 100 inches"},
		{"layer color", func(r *editorRequest) { r.Layers[1].Color = "url(#x)" }, `the color of layer "Accent"`},
		{"layer name", func(r *editorRequest) { r.Layers[0].Name = strings.Repeat("x", maxEditorLayerName+1) }, "longer than 64 characters"},
		{"layer glow", func(r *editorRequest) { r.Layers[1].GlowOpacity = 0 }, `layer "Accent": enabled glow requires`},
		{"component style", func(r *editorRequest) { r.Components[0].Style = "quadruple" }, `unknown style "quadruple"`},
		{"component size", func(r *editorRequest) { r.Components[0].Scale = 11 }, "component 0 size"},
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

	layout, _ := layoutFromScene(scene)
	if len(layout.Components) != 1 || layout.Components[0].Style != "filled" {
		t.Errorf("imported components = %+v, want one filled component", layout.Components)
	}
}
