package servecmd

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"

	"github.com/sector-f/hexgrid/generators/circuit"
	"github.com/sector-f/hexgrid/internal/svgtest"
	"github.com/sector-f/hexgrid/internal/weblimit"
)

func validCircuitRequest() circuitRequest {
	o := circuit.DefaultOptions()
	return circuitRequest{
		Width: o.Width, Height: o.Height, Color: o.Color, Background: o.Background,
		Orientation: o.Orientation, ComponentCount: o.ComponentCount,
		ComponentRadius: o.ComponentRadius, RoutingPitch: o.RoutingPitch,
		AutoRoutingPitch: o.AutoRoutingPitch, GridRadius: o.GridRadius,
		GridGap: o.GridGap, GridWidth: o.GridWidth,
		OmitPartialGridHexagons: o.OmitPartialGridHexagons,
		Connections:             o.Connections, MaxParallel: o.MaxParallel,
		TrackCountWeights: "11.1111,44.44445,44.44445",
		ParallelSpacing:   o.ParallelSpacing, StrokeWidth: o.StrokeWidth,
		TraceWidth: o.TraceWidth, NodeRadius: o.NodeRadius,
		TraceClearance: o.TraceClearance, DetailProb: o.DetailProb,
		ShowLabels: o.ShowLabels, LabelFont: o.LabelFont,
		LabelFontSize: o.LabelFontSize, LabelProbability: o.LabelProbability,
		FontColor:     o.FontColor,
		LabelDistance: o.LabelDistance, LabelInsideComponents: o.LabelInsideComponents,
		MaxRouteSteps: o.MaxRouteSteps,
		RouteAttempts: o.RouteAttempts, GenerationAttempts: o.GenerationAttempts, Seed: "42", SeedSet: true,
	}
}

// decodeCircuitWithout encodes req, removes the named JSON fields, and decodes the
// result in the way that handleCircuitGenerate does.
func decodeCircuitWithout(t *testing.T, req circuitRequest, names ...string) circuitRequest {
	t.Helper()
	encoded, err := json.Marshal(req)
	if err != nil {
		t.Fatal(err)
	}
	var object map[string]any
	if err := json.Unmarshal(encoded, &object); err != nil {
		t.Fatal(err)
	}
	for _, name := range names {
		if _, ok := object[name]; !ok {
			t.Fatalf("the request has no %q field", name)
		}
		delete(object, name)
	}
	if encoded, err = json.Marshal(object); err != nil {
		t.Fatal(err)
	}
	decoded, err := decodeCircuitRequest(bytes.NewReader(encoded))
	if err != nil {
		t.Fatal(err)
	}
	return decoded
}

func TestCircuitRequestMapsGenerationAttempts(t *testing.T) {
	req := validCircuitRequest()
	req.GenerationAttempts = 6
	got, err := req.options()
	if err != nil {
		t.Fatal(err)
	}
	if got.GenerationAttempts != 6 {
		t.Fatalf("generation attempts = %d, want 6", got.GenerationAttempts)
	}
}

func TestCircuitRequestDefaultsGenerationAttemptsWhenOmitted(t *testing.T) {
	req := decodeCircuitWithout(t, validCircuitRequest(), "generationAttempts")
	got, err := req.options()
	if err != nil {
		t.Fatal(err)
	}
	if got.GenerationAttempts != circuit.DefaultOptions().GenerationAttempts {
		t.Fatalf("generation attempts = %d, want %d", got.GenerationAttempts, circuit.DefaultOptions().GenerationAttempts)
	}
}

func TestCircuitRequestRejectsInvalidGenerationAttempts(t *testing.T) {
	for _, attempts := range []int{-1, 21} {
		req := validCircuitRequest()
		req.GenerationAttempts = attempts
		if _, err := req.options(); err == nil {
			t.Errorf("generation attempts %d should be rejected", attempts)
		}
	}
}

func TestCircuitRequestMapsGridColor(t *testing.T) {
	req := validCircuitRequest()
	req.Color = "#123456"
	req.GridColor = "#abcdef"

	got, err := req.options()
	if err != nil {
		t.Fatal(err)
	}
	if got.Color != req.Color || got.GridColor != req.GridColor {
		t.Fatalf("colors = (%q, %q), want (%q, %q)", got.Color, got.GridColor, req.Color, req.GridColor)
	}
}

func TestCircuitRequestAllowsUnspecifiedGridColor(t *testing.T) {
	req := validCircuitRequest()
	req.GridColor = ""

	got, err := req.options()
	if err != nil {
		t.Fatal(err)
	}
	if got.GridColor != "" {
		t.Fatalf("unspecified grid color = %q, want empty fallback value", got.GridColor)
	}
}

func TestCircuitRequestRejectsInvalidGridColor(t *testing.T) {
	req := validCircuitRequest()
	req.GridColor = "not a color"

	if _, err := req.options(); err == nil {
		t.Fatal("expected invalid grid color to be rejected")
	}
}

func TestCircuitRequestMapsFontColorOnlyWhenSpecified(t *testing.T) {
	for _, specified := range []bool{false, true} {
		req := validCircuitRequest()
		req.FontColor = "#123456"
		req.FontColorSpecified = specified

		got, err := req.options()
		if err != nil {
			t.Fatal(err)
		}
		want := ""
		if specified {
			want = "#123456"
		}
		if got.FontColor != want {
			t.Errorf("specified = %t: font color = %q, want %q", specified, got.FontColor, want)
		}
	}
}

func TestCircuitRequestMapsSeed(t *testing.T) {
	req := validCircuitRequest()
	got, err := req.options()
	if err != nil {
		t.Fatal(err)
	}
	if got.Seed == nil || *got.Seed != 42 {
		t.Errorf("seed = %v, want a pointer to 42", got.Seed)
	}

	req.SeedSet = false
	got, err = req.options()
	if err != nil {
		t.Fatal(err)
	}
	if got.Seed != nil {
		t.Errorf("seed = %d, want nil when the seed is not fixed", *got.Seed)
	}
}

func TestEmptyCircuitRequestDescribesDefaultOptions(t *testing.T) {
	req, err := decodeCircuitRequest(bytes.NewBufferString(`{}`))
	if err != nil {
		t.Fatal(err)
	}
	got, err := req.options()
	if err != nil {
		t.Fatal(err)
	}
	if want := circuit.DefaultOptions(); !reflect.DeepEqual(got, want) {
		t.Errorf("options = %+v, want %+v", got, want)
	}
}

func TestCircuitRequestRejectsValuesAboveResourceLimits(t *testing.T) {
	tests := []struct {
		name string
		edit func(*circuitRequest)
	}{
		{"width", func(r *circuitRequest) { r.Width = 101 }},
		{"height", func(r *circuitRequest) { r.Height = 101 }},
		{"component count", func(r *circuitRequest) { r.ComponentCount = 501 }},
		{"connections", func(r *circuitRequest) { r.Connections = 1001 }},
		{"max parallel", func(r *circuitRequest) { r.MaxParallel = 13 }},
		{"max route steps", func(r *circuitRequest) { r.MaxRouteSteps = 1001 }},
		{"route attempts", func(r *circuitRequest) { r.RouteAttempts = 1001 }},
		{"generation attempts", func(r *circuitRequest) { r.GenerationAttempts = 21 }},
	}
	for _, tt := range tests {
		req := validCircuitRequest()
		tt.edit(&req)
		if _, err := req.options(); err == nil {
			t.Errorf("%s: expected the request to be rejected", tt.name)
		}
	}
}

// postCircuit sends body to the generation handler.
func postCircuit(body []byte) *httptest.ResponseRecorder {
	request := httptest.NewRequest(http.MethodPost, "/api/circuit/generate", bytes.NewReader(body))
	response := httptest.NewRecorder()
	handleCircuitGenerate(response, request)
	return response
}

// validCircuitBody returns the JSON encoding of validCircuitRequest.
func validCircuitBody(t *testing.T) []byte {
	t.Helper()
	body, err := json.Marshal(validCircuitRequest())
	if err != nil {
		t.Fatal(err)
	}
	return body
}

func TestHandleCircuitPageRendersInterface(t *testing.T) {
	request := httptest.NewRequest(http.MethodGet, "/circuit", nil)
	response := httptest.NewRecorder()

	handleCircuitPage(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusOK)
	}
	if got := response.Header().Get("Content-Type"); got != "text/html; charset=utf-8" {
		t.Fatalf("content type = %q, want HTML", got)
	}
	for _, want := range []string{"componentCount", "routingPitch", "trackCountWeights", "traceClearance", "gridColor", "showLabels", "labelFontSize", "generationAttempts"} {
		if !bytes.Contains(response.Body.Bytes(), []byte(want)) {
			t.Errorf("rendered HTML is missing %q", want)
		}
	}
	if bytes.Contains(response.Body.Bytes(), []byte("{{.Seed}}")) {
		t.Fatal("rendered HTML still contains the seed template placeholder")
	}
	if !bytes.Contains(response.Body.Bytes(), []byte("value=\"")) {
		t.Fatal("rendered HTML does not contain form values")
	}
}

func TestHandleCircuitGenerateRejectsUnknownJSONFields(t *testing.T) {
	// The rest of the request is valid, so only the unknown field can cause the
	// rejection.
	body := bytes.Replace(validCircuitBody(t), []byte("{"), []byte(`{"unexpected":true,`), 1)

	response := postCircuit(body)

	if response.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusBadRequest)
	}
	if !bytes.Contains(response.Body.Bytes(), []byte("unknown field")) {
		t.Fatalf("response %s does not mention the unknown field", response.Body)
	}
}

func TestHandleCircuitGenerateRejectsTrailingJSONValues(t *testing.T) {
	// The first value is a valid request, so only the trailing value can cause
	// the rejection.
	body := append(validCircuitBody(t), []byte(" {}")...)

	response := postCircuit(body)

	if response.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusBadRequest)
	}
}

func TestHandleCircuitGenerateReturnsSVG(t *testing.T) {
	response := postCircuit(validCircuitBody(t))

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d; body: %s", response.Code, http.StatusOK, response.Body)
	}
	if got := response.Header().Get("Content-Type"); got != "application/json; charset=utf-8" {
		t.Fatalf("content type = %q, want JSON", got)
	}
	var result generateResponse
	if err := json.Unmarshal(response.Body.Bytes(), &result); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	svgtest.CheckWellFormed(t, result.SVG)
}

// serveCircuit sends req to the generation handler with ctx as the request's context.
func serveCircuit(t *testing.T, ctx context.Context, req circuitRequest) *httptest.ResponseRecorder {
	t.Helper()
	body, err := json.Marshal(req)
	if err != nil {
		t.Fatal(err)
	}
	request := httptest.NewRequest(http.MethodPost, "/api/circuit/generate", bytes.NewReader(body)).WithContext(ctx)
	response := httptest.NewRecorder()
	handleCircuitGenerate(response, request)
	return response
}

func TestHandleCircuitGenerateReleasesItsSlot(t *testing.T) {
	slots := weblimit.NewSlots(1)
	setLimits(t, slots, weblimit.Timeout)

	response := serveCircuit(t, t.Context(), validCircuitRequest())
	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d; body: %s", response.Code, http.StatusOK, response.Body)
	}
	if len(slots) != 0 {
		t.Errorf("%d slots are still taken", len(slots))
	}
}

func TestHandleCircuitGenerateReportsABusyServer(t *testing.T) {
	slots := weblimit.NewSlots(1)
	setLimits(t, slots, weblimit.Timeout)
	if !slots.Acquire(t.Context()) {
		t.Fatal("could not take the only slot")
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	response := serveCircuit(t, ctx, validCircuitRequest())
	if response.Code != http.StatusServiceUnavailable {
		t.Errorf("status = %d, want %d; body: %s", response.Code, http.StatusServiceUnavailable, response.Body)
	}
}

func TestHandleCircuitGenerateReportsATimeout(t *testing.T) {
	slots := weblimit.NewSlots(1)
	setLimits(t, slots, 0)

	response := serveCircuit(t, t.Context(), validCircuitRequest())
	if response.Code != http.StatusGatewayTimeout {
		t.Errorf("status = %d, want %d; body: %s", response.Code, http.StatusGatewayTimeout, response.Body)
	}
	if len(slots) != 0 {
		t.Errorf("%d slots are still taken", len(slots))
	}
}

func TestHandleCircuitGenerateRejectsTooManyLatticeCells(t *testing.T) {
	req := validCircuitRequest()
	req.RoutingPitch = 0.001

	response := serveCircuit(t, t.Context(), req)
	if response.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d; body: %s", response.Code, http.StatusBadRequest, response.Body)
	}
	if !bytes.Contains(response.Body.Bytes(), []byte("lattice cells")) {
		t.Errorf("response %s does not mention the lattice cells", response.Body)
	}
}
