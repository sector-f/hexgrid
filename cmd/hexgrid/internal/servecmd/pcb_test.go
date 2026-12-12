package servecmd

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"

	"github.com/sector-f/hexgrid/generators/pcb"
	"github.com/sector-f/hexgrid/internal/weblimit"
)

func validPCBRequest() pcbRequest {
	o := pcb.DefaultOptions()
	return pcbRequest{
		Width: o.Width, Height: o.Height, BaseColor: o.BaseColor, GridColor: o.GridColor, AccentColor: o.AccentColor,
		BaseGlow: o.BaseGlow, BaseGlowBlurRadius: o.BaseGlowBlurRadius, BaseGlowOpacity: o.BaseGlowOpacity,
		AccentGlow: o.AccentGlow, AccentGlowBlurRadius: o.AccentGlowBlurRadius, AccentGlowOpacity: o.AccentGlowOpacity,
		Background: o.Background, ComponentCount: o.ComponentCount, ClusterCount: o.ClusterCount,
		MinComponentsPerCluster:   o.MinComponentsPerCluster,
		MinPowerSourcesPerCluster: o.MinPowerSourcesPerCluster, MaxPowerSourcesPerCluster: o.MaxPowerSourcesPerCluster,
		ComponentRadius:             o.ComponentRadius,
		PowerSourceComponentRadius:  o.PowerSourceComponentRadius,
		ComponentMinRadius:          o.ComponentMinRadius,
		ComponentMaxRadius:          o.ComponentMaxRadius,
		ComponentStrokeWidth:        o.ComponentStrokeWidth,
		ComponentMiddleHexagonScale: o.ComponentMiddleHexagonScale,
		ComponentInnerHexagonScale:  o.ComponentInnerHexagonScale,
		Connections:                 o.Connections, DecorativeTraceCount: o.DecorativeTraceCount,
		DecorativeTraceMinLength: o.DecorativeTraceMinLength, DecorativeTraceMaxLength: o.DecorativeTraceMaxLength,
		DecorativeTraceMaxBends: o.DecorativeTraceMaxBends,
		InterClusterTraces:      o.InterClusterTraces, MaxParallel: o.MaxParallel,
		RouteAttempts: o.RouteAttempts, GenerationAttempts: o.GenerationAttempts, Pitch: o.Pitch,
		TraceStrokeWidth: o.TraceStrokeWidth, TraceSpacing: o.TraceSpacing, NodeRadius: o.NodeRadius,
		ShowBackgroundGrid: o.ShowBackgroundGrid, OmitPartialGridHexagons: o.OmitPartialGridHexagons,
		GridRadius: o.GridRadius, GridStrokeWidth: o.GridStrokeWidth,
		TopPowerSourceCount: o.TopPowerSourceCount, BottomPowerSourceCount: o.BottomPowerSourceCount,
		PowerSourceSpacing: string(o.PowerSourceSpacing), PowerSourceStyle: string(o.PowerSourceStyle),
		ConstrainComponentsToPowerSourceSpan:  o.ConstrainComponentsToPowerSourceSpan,
		ConstrainLayoutToPowerSourceTrapezoid: o.ConstrainLayoutToPowerSourceTrapezoid,
		ConnectorInset:                        o.ConnectorInset, Seed: "42", SeedSet: true,
	}
}

// decodePCBWithout encodes req, removes the named JSON fields, and decodes the
// result in the way that handlePCBGenerate does.
func decodePCBWithout(t *testing.T, req pcbRequest, names ...string) pcbRequest {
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
	decoded, err := decodePCBRequest(bytes.NewReader(encoded))
	if err != nil {
		t.Fatal(err)
	}
	return decoded
}

func TestPCBRequestMapsToOptions(t *testing.T) {
	req := validPCBRequest()
	req.BaseColor = "#123456"
	req.GridColor = "#fedcba"
	req.AccentColor = "#abcdef"
	req.ComponentMinRadius = 0.17
	req.ComponentMaxRadius = 0.23
	req.PowerSourceComponentRadius = 0.21
	req.TopPowerSourceCount = 8
	req.BottomPowerSourceCount = 9
	req.PowerSourceSpacing = "adjacent"
	req.PowerSourceStyle = "double"
	req.ConstrainComponentsToPowerSourceSpan = true
	req.ConstrainLayoutToPowerSourceTrapezoid = true
	req.InterClusterTraces = true
	req.DecorativeTraceCount = 5
	req.DecorativeTraceMinLength = 3
	req.DecorativeTraceMaxLength = 6
	req.DecorativeTraceMaxBends = 2
	req.RouteAttempts = 7
	req.GenerationAttempts = 6
	req.BaseGlow = true
	req.BaseGlowBlurRadius = 0.035
	req.BaseGlowOpacity = 0.25
	req.AccentGlow = true
	req.AccentGlowBlurRadius = 0.085
	req.AccentGlowOpacity = 0.75

	got, err := req.options()
	if err != nil {
		t.Fatal(err)
	}
	if got.BaseColor != req.BaseColor || got.AccentColor != req.AccentColor || got.GridColor != req.GridColor {
		t.Fatalf("colors = (base %q, grid %q, accent %q), want (base %q, grid %q, accent %q)",
			got.BaseColor, got.GridColor, got.AccentColor, req.BaseColor, req.GridColor, req.AccentColor)
	}
	if !got.BaseGlow || got.BaseGlowBlurRadius != req.BaseGlowBlurRadius || got.BaseGlowOpacity != req.BaseGlowOpacity {
		t.Fatalf("base glow settings = (%v, %v, %v), want (%v, %v, %v)",
			got.BaseGlow, got.BaseGlowBlurRadius, got.BaseGlowOpacity,
			req.BaseGlow, req.BaseGlowBlurRadius, req.BaseGlowOpacity)
	}
	if !got.AccentGlow || got.AccentGlowBlurRadius != req.AccentGlowBlurRadius || got.AccentGlowOpacity != req.AccentGlowOpacity {
		t.Fatalf("accent glow settings = (%v, %v, %v), want (%v, %v, %v)",
			got.AccentGlow, got.AccentGlowBlurRadius, got.AccentGlowOpacity,
			req.AccentGlow, req.AccentGlowBlurRadius, req.AccentGlowOpacity)
	}
	if got.ComponentMinRadius != req.ComponentMinRadius || got.ComponentMaxRadius != req.ComponentMaxRadius {
		t.Fatalf("component radius bounds = (%g, %g), want (%g, %g)",
			got.ComponentMinRadius, got.ComponentMaxRadius, req.ComponentMinRadius, req.ComponentMaxRadius)
	}
	if got.PowerSourceComponentRadius != req.PowerSourceComponentRadius {
		t.Fatalf("power-source component radius = %g, want %g", got.PowerSourceComponentRadius, req.PowerSourceComponentRadius)
	}
	if got.MinPowerSourcesPerCluster != 1 || got.MaxPowerSourcesPerCluster != 1 {
		t.Fatalf("power-source range = %d..%d, want 1..1", got.MinPowerSourcesPerCluster, got.MaxPowerSourcesPerCluster)
	}
	if got.TopPowerSourceCount != 8 || got.BottomPowerSourceCount != 9 {
		t.Fatalf("power source counts = (%d, %d), want (8, 9)", got.TopPowerSourceCount, got.BottomPowerSourceCount)
	}
	if got.PowerSourceSpacing != pcb.PowerSourceSpacingAdjacent || got.PowerSourceStyle != pcb.PowerSourceStyleDouble {
		t.Fatalf("power-source enums = (%q, %q), want adjacent/double", got.PowerSourceSpacing, got.PowerSourceStyle)
	}
	if !got.ConstrainComponentsToPowerSourceSpan || !got.ConstrainLayoutToPowerSourceTrapezoid {
		t.Fatal("layout constraints were not mapped")
	}
	if !got.InterClusterTraces {
		t.Fatal("inter-cluster trace option was not mapped")
	}
	if got.DecorativeTraceCount != req.DecorativeTraceCount || got.DecorativeTraceMinLength != req.DecorativeTraceMinLength || got.DecorativeTraceMaxLength != req.DecorativeTraceMaxLength || got.DecorativeTraceMaxBends != req.DecorativeTraceMaxBends {
		t.Fatalf("decorative-trace options = (%d, %d, %d), want (%d, %d, %d)",
			got.DecorativeTraceCount, got.DecorativeTraceMinLength, got.DecorativeTraceMaxLength,
			req.DecorativeTraceCount, req.DecorativeTraceMinLength, req.DecorativeTraceMaxLength)
	}
	if got.RouteAttempts != 7 {
		t.Fatalf("route attempts = %d, want 7", got.RouteAttempts)
	}
	if got.GenerationAttempts != 6 {
		t.Fatalf("generation attempts = %d, want 6", got.GenerationAttempts)
	}
	if got.Seed == nil || *got.Seed != 42 {
		t.Fatalf("seed = %v, want a pointer to 42", got.Seed)
	}
}

func TestPCBRequestAllowsUnpoweredClusters(t *testing.T) {
	req := validPCBRequest()
	req.MinPowerSourcesPerCluster = 0
	req.MaxPowerSourcesPerCluster = 0
	req.TopPowerSourceCount = 0
	req.BottomPowerSourceCount = 0

	got, err := req.options()
	if err != nil {
		t.Fatalf("zero-source request should be valid: %v", err)
	}
	if got.MinPowerSourcesPerCluster != 0 || got.MaxPowerSourcesPerCluster != 0 ||
		got.TopPowerSourceCount != 0 || got.BottomPowerSourceCount != 0 {
		t.Fatalf("zero-source options were not preserved: min/max=%d/%d, rows=%d/%d",
			got.MinPowerSourcesPerCluster, got.MaxPowerSourcesPerCluster,
			got.TopPowerSourceCount, got.BottomPowerSourceCount)
	}
}

func TestPCBRequestDefaultsGenerationAttemptsWhenOmitted(t *testing.T) {
	req := decodePCBWithout(t, validPCBRequest(), "generationAttempts")
	got, err := req.options()
	if err != nil {
		t.Fatal(err)
	}
	if got.GenerationAttempts != pcb.DefaultOptions().GenerationAttempts {
		t.Fatalf("generation attempts = %d, want %d", got.GenerationAttempts, pcb.DefaultOptions().GenerationAttempts)
	}
}

func TestPCBRequestDefaultsRouteAttemptsWhenOmitted(t *testing.T) {
	req := decodePCBWithout(t, validPCBRequest(), "routeAttempts")
	got, err := req.options()
	if err != nil {
		t.Fatal(err)
	}
	if got.RouteAttempts != pcb.DefaultOptions().RouteAttempts {
		t.Fatalf("route attempts = %d, want %d", got.RouteAttempts, pcb.DefaultOptions().RouteAttempts)
	}
}

func TestPCBRequestDefaultsGlowParametersWhenOmitted(t *testing.T) {
	req := decodePCBWithout(t, validPCBRequest(), "baseGlowBlurRadius", "baseGlowOpacity", "accentGlowBlurRadius", "accentGlowOpacity")
	got, err := req.options()
	if err != nil {
		t.Fatal(err)
	}
	defaults := pcb.DefaultOptions()
	if got.BaseGlowBlurRadius != defaults.BaseGlowBlurRadius ||
		got.BaseGlowOpacity != defaults.BaseGlowOpacity ||
		got.AccentGlowBlurRadius != defaults.AccentGlowBlurRadius ||
		got.AccentGlowOpacity != defaults.AccentGlowOpacity {
		t.Fatalf("glow defaults = (%v, %v, %v, %v), want (%v, %v, %v, %v)",
			got.BaseGlowBlurRadius, got.BaseGlowOpacity, got.AccentGlowBlurRadius, got.AccentGlowOpacity,
			defaults.BaseGlowBlurRadius, defaults.BaseGlowOpacity, defaults.AccentGlowBlurRadius, defaults.AccentGlowOpacity)
	}
}

func TestPCBRequestAllowsRandomSeed(t *testing.T) {
	req := validPCBRequest()
	req.SeedSet = false
	req.Seed = ""
	got, err := req.options()
	if err != nil {
		t.Fatal(err)
	}
	if got.Seed != nil {
		t.Fatalf("seed = %d, want nil when the seed is not fixed", *got.Seed)
	}
}

func TestPCBRequestRejectsInvalidOptions(t *testing.T) {
	tests := []struct {
		name string
		edit func(*pcbRequest)
	}{
		{"invalid color", func(r *pcbRequest) { r.BaseColor = "not a color!" }},
		{"invalid grid color", func(r *pcbRequest) { r.GridColor = "not a color!" }},
		{"unknown spacing", func(r *pcbRequest) { r.PowerSourceSpacing = "wide" }},
		{"unknown source style", func(r *pcbRequest) { r.PowerSourceStyle = "triple" }},
		{"too few source contacts", func(r *pcbRequest) { r.TopPowerSourceCount = 1; r.BottomPowerSourceCount = 1 }},
		{"invalid power-source range", func(r *pcbRequest) { r.MinPowerSourcesPerCluster = 3; r.MaxPowerSourcesPerCluster = 2 }},
		{"canvas too wide", func(r *pcbRequest) { r.Width = 101 }},
		{"too many components", func(r *pcbRequest) { r.ComponentCount = 501 }},
		{"too many clusters", func(r *pcbRequest) { r.ComponentCount = 60; r.ClusterCount = 51 }},
		{"too many extra connections", func(r *pcbRequest) { r.Connections = 1001 }},
		{"too many top contacts", func(r *pcbRequest) { r.TopPowerSourceCount = 101 }},
		{"too many power feeds", func(r *pcbRequest) { r.MaxPowerSourcesPerCluster = 7 }},
		{"trapezoid without both rows", func(r *pcbRequest) { r.ConstrainLayoutToPowerSourceTrapezoid = true; r.TopPowerSourceCount = 0 }},
		{"invalid component scales", func(r *pcbRequest) { r.ComponentInnerHexagonScale = 0.8 }},
		{"negative power-source component radius", func(r *pcbRequest) { r.PowerSourceComponentRadius = -0.1 }},
		{"negative minimum component radius", func(r *pcbRequest) { r.ComponentMinRadius = -0.1 }},
		{"negative maximum component radius", func(r *pcbRequest) { r.ComponentMaxRadius = -0.1 }},
		{"minimum component radius exceeds maximum", func(r *pcbRequest) { r.ComponentMinRadius = 0.25; r.ComponentMaxRadius = 0.20 }},
		{"negative route attempts", func(r *pcbRequest) { r.RouteAttempts = -1 }},
		{"too many route attempts", func(r *pcbRequest) { r.RouteAttempts = 1001 }},
		{"negative generation attempts", func(r *pcbRequest) { r.GenerationAttempts = -1 }},
		{"too many generation attempts", func(r *pcbRequest) { r.GenerationAttempts = 21 }},
		{"negative decorative-trace count", func(r *pcbRequest) { r.DecorativeTraceCount = -1 }},
		{"decorative-trace count too large", func(r *pcbRequest) { r.DecorativeTraceCount = 1001 }},
		{"decorative-trace minimum too short", func(r *pcbRequest) { r.DecorativeTraceMinLength = 2 }},
		{"decorative-trace max bends too large", func(r *pcbRequest) { r.DecorativeTraceMaxBends = 11 }},
		{"decorative-trace maximum below minimum", func(r *pcbRequest) { r.DecorativeTraceMinLength = 4; r.DecorativeTraceMaxLength = 3 }},
		{"decorative-trace maximum too large", func(r *pcbRequest) { r.DecorativeTraceMaxLength = 101 }},
		{"invalid seed", func(r *pcbRequest) { r.Seed = "seed" }},
		{"negative base glow blur radius", func(r *pcbRequest) { r.BaseGlowBlurRadius = -0.1 }},
		{"base glow opacity above one", func(r *pcbRequest) { r.BaseGlowOpacity = 1.1 }},
		{"negative accent glow blur radius", func(r *pcbRequest) { r.AccentGlowBlurRadius = -0.1 }},
		{"accent glow opacity above one", func(r *pcbRequest) { r.AccentGlowOpacity = 1.1 }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := validPCBRequest()
			tt.edit(&req)
			if _, err := req.options(); err == nil {
				t.Fatal("expected invalid request to be rejected")
			}
		})
	}
}

func TestHandlePCBPageRendersInterface(t *testing.T) {
	request := httptest.NewRequest(http.MethodGet, "/pcb", nil)
	response := httptest.NewRecorder()

	handlePCBPage(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusOK)
	}
	if got := response.Header().Get("Content-Type"); got != "text/html; charset=utf-8" {
		t.Fatalf("content type = %q, want HTML", got)
	}
	for _, want := range []string{"PCB Layout Generator", "constrainLayoutToPowerSourceTrapezoid", "powerSourceSpacing", "minPowerSourcesPerCluster", "maxPowerSourcesPerCluster", "interClusterTraces", "decorativeTraceCount", "decorativeTraceMinLength", "decorativeTraceMaxLength", "decorativeTraceMaxBends", "gridColor", "routeAttempts", "generationAttempts", "componentMinRadius", "componentMaxRadius", "powerSourceComponentRadius", "baseGlowEnabled", "baseGlowBlurRadius", "baseGlowOpacity", "accentGlowEnabled", "accentGlowBlurRadius", "accentGlowOpacity"} {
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

func TestHandlePCBGenerateRejectsUnknownJSONFields(t *testing.T) {
	request := httptest.NewRequest(http.MethodPost, "/api/pcb/generate", bytes.NewBufferString(`{"unexpected":true}`))
	response := httptest.NewRecorder()

	handlePCBGenerate(response, request)

	if response.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusBadRequest)
	}
}

func TestHandlePCBGenerateRejectsTrailingJSONValues(t *testing.T) {
	request := httptest.NewRequest(http.MethodPost, "/api/pcb/generate", bytes.NewBufferString(`{} {}`))
	response := httptest.NewRecorder()

	handlePCBGenerate(response, request)

	if response.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusBadRequest)
	}
}

func TestPCBRequestDefaultsDecorativeTraceSettingsWhenOmitted(t *testing.T) {
	req := decodePCBWithout(t, validPCBRequest(), "decorativeTraceMinLength", "decorativeTraceMaxLength", "decorativeTraceMaxBends")
	got, err := req.options()
	if err != nil {
		t.Fatal(err)
	}
	defaults := pcb.DefaultOptions()
	if got.DecorativeTraceMinLength != defaults.DecorativeTraceMinLength || got.DecorativeTraceMaxLength != defaults.DecorativeTraceMaxLength || got.DecorativeTraceMaxBends != defaults.DecorativeTraceMaxBends {
		t.Fatalf("decorative-trace defaults = (%d, %d, %d), want (%d, %d, %d)",
			got.DecorativeTraceMinLength, got.DecorativeTraceMaxLength, got.DecorativeTraceMaxBends,
			defaults.DecorativeTraceMinLength, defaults.DecorativeTraceMaxLength, defaults.DecorativeTraceMaxBends)
	}
}

func TestEmptyPCBRequestDescribesDefaultOptions(t *testing.T) {
	req, err := decodePCBRequest(bytes.NewBufferString(`{}`))
	if err != nil {
		t.Fatal(err)
	}
	got, err := req.options()
	if err != nil {
		t.Fatal(err)
	}
	if want := pcb.DefaultOptions(); !reflect.DeepEqual(got, want) {
		t.Errorf("options = %+v, want %+v", got, want)
	}
}

// servePCB sends req to the generation handler with ctx as the request's context.
func servePCB(t *testing.T, ctx context.Context, req pcbRequest) *httptest.ResponseRecorder {
	t.Helper()
	body, err := json.Marshal(req)
	if err != nil {
		t.Fatal(err)
	}
	request := httptest.NewRequest(http.MethodPost, "/api/pcb/generate", bytes.NewReader(body)).WithContext(ctx)
	response := httptest.NewRecorder()
	handlePCBGenerate(response, request)
	return response
}

func TestHandlePCBGenerateReleasesItsSlot(t *testing.T) {
	slots := weblimit.NewSlots(1)
	setLimits(t, slots, weblimit.Timeout)

	response := servePCB(t, t.Context(), validPCBRequest())
	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d; body: %s", response.Code, http.StatusOK, response.Body)
	}
	if len(slots) != 0 {
		t.Errorf("%d slots are still taken", len(slots))
	}
}

func TestHandlePCBGenerateReportsABusyServer(t *testing.T) {
	slots := weblimit.NewSlots(1)
	setLimits(t, slots, weblimit.Timeout)
	if !slots.Acquire(t.Context()) {
		t.Fatal("could not take the only slot")
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	response := servePCB(t, ctx, validPCBRequest())
	if response.Code != http.StatusServiceUnavailable {
		t.Errorf("status = %d, want %d; body: %s", response.Code, http.StatusServiceUnavailable, response.Body)
	}
}

func TestHandlePCBGenerateReportsATimeout(t *testing.T) {
	slots := weblimit.NewSlots(1)
	setLimits(t, slots, 0)

	response := servePCB(t, t.Context(), validPCBRequest())
	if response.Code != http.StatusGatewayTimeout {
		t.Errorf("status = %d, want %d; body: %s", response.Code, http.StatusGatewayTimeout, response.Body)
	}
	if len(slots) != 0 {
		t.Errorf("%d slots are still taken", len(slots))
	}
}

func TestHandlePCBGenerateRejectsTooManyLatticeCells(t *testing.T) {
	req := validPCBRequest()
	req.Pitch = 0.001

	response := servePCB(t, t.Context(), req)
	if response.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d; body: %s", response.Code, http.StatusBadRequest, response.Body)
	}
	if !bytes.Contains(response.Body.Bytes(), []byte("lattice cells")) {
		t.Errorf("response %s does not mention the lattice cells", response.Body)
	}
}
