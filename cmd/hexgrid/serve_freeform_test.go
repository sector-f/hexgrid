package main

import (
	"encoding/json"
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
func twoLayerRequest() freeformRequest {
	request := defaultFreeformRequest()
	request.Components = []freeformComponent{
		{Q: -2, R: 0, Style: "double", Scale: 1, Layer: 0},
		{Q: 2, R: 0, Style: "triple", Scale: 1.5, Layer: 1},
	}
	request.Traces = []freeformTrace{
		{Start: freeformPosition{Q: -2, R: 0}, Path: []freeformPosition{{Q: 2, R: 0}}, Lines: 2, HideTerminal: true, Layer: 0},
		{Start: freeformPosition{Q: 2, R: 0}, Path: []freeformPosition{{Q: 2, R: 2}, {Q: 4, R: 2}}, Lines: 1, Layer: 1},
	}
	return request
}

func TestFreeformSceneSplitsTheLayers(t *testing.T) {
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

	if want := []hexgrid.GridComponent{base, hiddenAccent}; !reflect.DeepEqual(scene.Components, want) {
		t.Errorf("base components = %+v, want %+v", scene.Components, want)
	}
	wantBaseTraces := []hexgrid.GridTrace{{Start: base.Position, Path: []hexgrid.GridPosition{accent.Position}, Lines: 2, HideTerminal: true}}
	if !reflect.DeepEqual(scene.Traces, wantBaseTraces) {
		t.Errorf("base traces = %+v, want %+v", scene.Traces, wantBaseTraces)
	}
	if scene.Options.Color != request.Layers[0].Color || scene.Options.GlowEnabled != request.Layers[0].Glow {
		t.Errorf("base color and glow = %q, %v, want the first layer's", scene.Options.Color, scene.Options.GlowEnabled)
	}

	if len(scene.Overlays) != 1 {
		t.Fatalf("got %d overlays, want 1", len(scene.Overlays))
	}
	overlay := scene.Overlays[0]
	if overlay.Name != "layer-2" || overlay.Color != request.Layers[1].Color || !overlay.GlowEnabled {
		t.Errorf("overlay = %q, %q, glow %v, want layer-2 with the second layer's color and glow", overlay.Name, overlay.Color, overlay.GlowEnabled)
	}
	anchor := hexgrid.GridComponent{Position: hexgrid.GridPosition{Q: 4, R: 2}, Style: hexgrid.ComponentStyleSingle, RadiusScale: freeEndAnchorScale, Hidden: true}
	if want := []hexgrid.GridComponent{hiddenBase, accent, anchor}; !reflect.DeepEqual(overlay.Components, want) {
		t.Errorf("overlay components = %+v, want %+v", overlay.Components, want)
	}
	if len(overlay.Traces) != 1 || overlay.Traces[0].Start != accent.Position {
		t.Errorf("overlay traces = %+v, want the accent trace", overlay.Traces)
	}

	svg, err := hexgrid.Render(scene)
	if err != nil {
		t.Fatal(err)
	}
	metadata, err := hexgrid.ReadGenerationMetadata([]byte(svg))
	if err != nil {
		t.Fatal(err)
	}
	if metadata.Generator != "freeform" || metadata.AlgorithmVersion != freeformMetadataVersion {
		t.Errorf("metadata = %q version %d, want freeform version %d", metadata.Generator, metadata.AlgorithmVersion, freeformMetadataVersion)
	}
	var stored freeformRequest
	if err := json.Unmarshal(metadata.Options, &stored); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(stored, request) {
		t.Errorf("the metadata holds %+v, want the request %+v", stored, request)
	}
}

func TestFreeformSceneLeavesOutHiddenLayers(t *testing.T) {
	request := twoLayerRequest()
	request.Layers[1].Hidden = true
	scene, err := request.scene()
	if err != nil {
		t.Fatal(err)
	}
	if len(scene.Overlays) != 0 {
		t.Errorf("got %d overlays, want none for a hidden layer", len(scene.Overlays))
	}
	if len(scene.Traces) != 1 {
		t.Errorf("got %d base traces, want 1", len(scene.Traces))
	}

	request = twoLayerRequest()
	request.Layers[0].Hidden = true
	scene, err = request.scene()
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range scene.Components {
		if !c.Hidden {
			t.Errorf("the hidden base layer draws the component at %+v", c.Position)
		}
	}
	if len(scene.Traces) != 0 {
		t.Errorf("the hidden base layer draws %d traces", len(scene.Traces))
	}
	if len(scene.Overlays) != 1 {
		t.Errorf("got %d overlays, want 1", len(scene.Overlays))
	}
	// The accent trace still starts at a component, although the hidden base
	// layer does not draw the base component that the base trace uses.
	if _, err := hexgrid.Render(scene); err != nil {
		t.Fatal(err)
	}
}

func TestFreeformSceneStacksComponentsOfDifferentLayers(t *testing.T) {
	request := twoLayerRequest()
	// The accent layer adds a small component on top of the base component at
	// (-2, 0), and an accent trace leaves it.
	request.Components = append(request.Components, freeformComponent{Q: -2, R: 0, Style: "single", Scale: 0.5, Layer: 1})
	request.Traces = append(request.Traces, freeformTrace{Start: freeformPosition{Q: -2, R: 0}, Path: []freeformPosition{{Q: -2, R: -2}}, Lines: 1, Layer: 1})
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
	if got := find(scene.Components); !reflect.DeepEqual(got, []hexgrid.GridComponent{base}) {
		t.Errorf("the base layer holds %+v at (-2, 0), want only the base component", got)
	}
	top := hexgrid.GridComponent{Position: at, Style: hexgrid.ComponentStyleSingle, RadiusScale: 0.5}
	if got := find(scene.Overlays[0].Components); !reflect.DeepEqual(got, []hexgrid.GridComponent{top}) {
		t.Errorf("the accent layer holds %+v at (-2, 0), want only its own component", got)
	}
	// The accent trace starts at the accent layer's own small component.
	if _, err := hexgrid.Render(scene); err != nil {
		t.Fatal(err)
	}
}

func TestFreeformRenderReportsTheInvalidTrace(t *testing.T) {
	request := twoLayerRequest()
	// Five lines do not fit inside a component of a fifth of the usual size.
	request.Components = append(request.Components, freeformComponent{Q: 0, R: -2, Style: "single", Scale: 0.2})
	request.Traces = append(request.Traces, freeformTrace{
		Start: freeformPosition{Q: 0, R: -2},
		Path:  []freeformPosition{{Q: 0, R: -4}},
		Lines: 5,
	})
	body, err := json.Marshal(request)
	if err != nil {
		t.Fatal(err)
	}

	response := httptest.NewRecorder()
	newServeMux().ServeHTTP(response, httptest.NewRequest(http.MethodPost, "/api/freeform/render", strings.NewReader(string(body))))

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

func TestFreeformRenderReturnsSVG(t *testing.T) {
	body, err := json.Marshal(twoLayerRequest())
	if err != nil {
		t.Fatal(err)
	}
	response := httptest.NewRecorder()
	newServeMux().ServeHTTP(response, httptest.NewRequest(http.MethodPost, "/api/freeform/render", strings.NewReader(string(body))))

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

func TestFreeformRequestRejectsInvalidLayouts(t *testing.T) {
	tests := []struct {
		name   string
		change func(*freeformRequest)
		want   string
	}{
		{"no layers", func(r *freeformRequest) { r.Layers = nil; r.Components = nil; r.Traces = nil }, "between 1 and 8 layers"},
		{"too many layers", func(r *freeformRequest) {
			for len(r.Layers) <= maxFreeformLayers {
				r.Layers = append(r.Layers, r.Layers[0])
			}
		}, "between 1 and 8 layers"},
		{"wide canvas", func(r *freeformRequest) { r.Width = 101 }, "cannot exceed 100 inches"},
		{"layer color", func(r *freeformRequest) { r.Layers[1].Color = "url(#x)" }, `the color of layer "Accent"`},
		{"layer name", func(r *freeformRequest) { r.Layers[0].Name = strings.Repeat("x", maxFreeformLayerName+1) }, "longer than 64 characters"},
		{"layer glow", func(r *freeformRequest) { r.Layers[1].GlowOpacity = 0 }, `layer "Accent": enabled glow requires`},
		{"component style", func(r *freeformRequest) { r.Components[0].Style = "quadruple" }, `unknown style "quadruple"`},
		{"component size", func(r *freeformRequest) { r.Components[0].Scale = 11 }, "component 0 size"},
		{"component layer", func(r *freeformRequest) { r.Components[1].Layer = 2 }, "component 1 belongs to layer 2"},
		{"shared position", func(r *freeformRequest) { r.Components[1].Q, r.Components[1].Layer = -2, 0 }, `multiple components of layer "Base" occupy grid position (-2, 0)`},
		{"trace layer", func(r *freeformRequest) { r.Traces[1].Layer = -1 }, "trace 1 belongs to layer -1"},
		{"trace lines", func(r *freeformRequest) { r.Traces[0].Lines = 9 }, "trace 0 can have at most 8 lines"},
		{"empty path", func(r *freeformRequest) { r.Traces[1].Path = nil }, "trace 1 must contain at least one path position"},
		{"reversed path", func(r *freeformRequest) {
			r.Traces[1].Path = []freeformPosition{{Q: 2, R: 2}, {Q: 2, R: 1}}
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
