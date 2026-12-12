package servecmd

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"github.com/sector-f/hexgrid/generators/drainage"
	"github.com/sector-f/hexgrid/internal/weblimit"
)

func validDrainageRequest() drainageRequest {
	request := defaultDrainageRequest()
	request.Seed = "42"
	request.SeedSet = true
	return request
}

func TestDrainageRequestMapsToOptions(t *testing.T) {
	req := drainageRequest{
		Width:                       12,
		Height:                      9,
		Orientation:                 "flat",
		BaseColor:                   "#123456",
		AccentColor:                 "#abcdef",
		GridColor:                   " #fedcba ",
		Background:                  "#0b0b16",
		BaseGlow:                    true,
		BaseGlowBlurRadius:          0.04,
		BaseGlowOpacity:             0.3,
		AccentGlow:                  true,
		AccentGlowBlurRadius:        0.07,
		AccentGlowOpacity:           0.8,
		OutletCount:                 5,
		OutletEdge:                  "bottom",
		ChannelStep:                 3,
		ChannelThreshold:            7,
		Roughness:                   0.8,
		MaxLines:                    2,
		AccentRivers:                4,
		Pitch:                       0.2,
		ComponentStrokeWidth:        0.01,
		ComponentMiddleHexagonScale: 0.65,
		ComponentInnerHexagonScale:  0.3,
		TraceStrokeWidth:            0.008,
		TraceSpacing:                0.025,
		NodeRadius:                  0.012,
		ShowBackgroundGrid:          true,
		GridStrokeWidth:             0.004,
		Seed:                        " 42 ",
		SeedSet:                     true,
	}

	got, err := req.options()
	if err != nil {
		t.Fatal(err)
	}
	want := drainage.Options{
		Width:                       12,
		Height:                      9,
		Orientation:                 "flat",
		BaseColor:                   "#123456",
		AccentColor:                 "#abcdef",
		GridColor:                   "#fedcba",
		Background:                  "#0b0b16",
		BaseGlow:                    true,
		BaseGlowBlurRadius:          0.04,
		BaseGlowOpacity:             0.3,
		AccentGlow:                  true,
		AccentGlowBlurRadius:        0.07,
		AccentGlowOpacity:           0.8,
		OutletCount:                 5,
		OutletEdge:                  "bottom",
		ChannelStep:                 3,
		ChannelThreshold:            7,
		Roughness:                   0.8,
		MaxLines:                    2,
		AccentRivers:                4,
		Pitch:                       0.2,
		ComponentStrokeWidth:        0.01,
		ComponentMiddleHexagonScale: 0.65,
		ComponentInnerHexagonScale:  0.3,
		TraceStrokeWidth:            0.008,
		TraceSpacing:                0.025,
		NodeRadius:                  0.012,
		ShowBackgroundGrid:          true,
		GridStrokeWidth:             0.004,
		Seed:                        new(int64(42)),
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("options = %+v, want %+v", got, want)
	}
}

func TestEmptyDrainageRequestDescribesDefaultOptions(t *testing.T) {
	req, err := decodeDrainageRequest(bytes.NewBufferString(`{}`))
	if err != nil {
		t.Fatal(err)
	}
	got, err := req.options()
	if err != nil {
		t.Fatal(err)
	}
	if want := drainage.DefaultOptions(); !reflect.DeepEqual(got, want) {
		t.Errorf("options = %+v, want %+v", got, want)
	}
}

func TestDrainageRequestAllowsRandomSeed(t *testing.T) {
	req := validDrainageRequest()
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

func TestDrainageRequestRejectsInvalidOptions(t *testing.T) {
	tests := []struct {
		name string
		edit func(*drainageRequest)
	}{
		{"canvas too wide", func(r *drainageRequest) { r.Width = 101 }},
		{"canvas too tall", func(r *drainageRequest) { r.Height = 101 }},
		{"too many lattice cells", func(r *drainageRequest) { r.Pitch = 0.001 }},
		{"invalid base color", func(r *drainageRequest) { r.BaseColor = "not a color!" }},
		{"invalid accent color", func(r *drainageRequest) { r.AccentColor = "url(#x)" }},
		{"invalid grid color", func(r *drainageRequest) { r.GridColor = "not a color!" }},
		{"invalid background", func(r *drainageRequest) { r.Background = "rgb(0,0,0)" }},
		{"missing fixed seed", func(r *drainageRequest) { r.Seed = " " }},
		{"invalid seed", func(r *drainageRequest) { r.Seed = "seed" }},
		{"unknown orientation", func(r *drainageRequest) { r.Orientation = "round" }},
		{"unknown outlet edge", func(r *drainageRequest) { r.OutletEdge = "middle" }},
		{"too many outlets", func(r *drainageRequest) { r.OutletCount = 13 }},
		{"channel step above four", func(r *drainageRequest) { r.ChannelStep = 5 }},
		{"zero channel threshold", func(r *drainageRequest) { r.ChannelThreshold = 0 }},
		{"roughness above one", func(r *drainageRequest) { r.Roughness = 1.1 }},
		{"four maximum lines", func(r *drainageRequest) { r.MaxLines = 4 }},
		{"too many accent rivers", func(r *drainageRequest) { r.AccentRivers = 13 }},
		{"bundles too wide", func(r *drainageRequest) { r.TraceSpacing = 0.2 }},
		{"base glow opacity above one", func(r *drainageRequest) { r.BaseGlowOpacity = 1.1 }},
		{"negative accent glow blur radius", func(r *drainageRequest) { r.AccentGlowBlurRadius = -0.1 }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := validDrainageRequest()
			tt.edit(&req)
			if _, err := req.options(); err == nil {
				t.Fatal("expected invalid request to be rejected")
			}
		})
	}
}

// TestHandleDrainagePageSendsEveryRequestField checks that the page's script
// sends each field of drainageRequest, so that the page and the server stay in
// step when a field is added.
func TestHandleDrainagePageSendsEveryRequestField(t *testing.T) {
	request := httptest.NewRequest(http.MethodGet, "/drainage", nil)
	response := httptest.NewRecorder()

	handleDrainagePage(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusOK)
	}
	if got := response.Header().Get("Content-Type"); got != "text/html; charset=utf-8" {
		t.Fatalf("content type = %q, want HTML", got)
	}
	page := response.Body.String()
	fields := reflect.TypeFor[drainageRequest]()
	for i := range fields.NumField() {
		name := fields.Field(i).Tag.Get("json")
		// The script writes each field either as "name: value" or, when a
		// variable has the field's name, in the shorthand form "name,".
		line := "\n          " + name
		if !strings.Contains(page, line+":") && !strings.Contains(page, line+",") {
			t.Errorf("the page does not send the %q field", name)
		}
	}
	if strings.Contains(page, "{{.Seed}}") {
		t.Error("rendered HTML still contains the seed template placeholder")
	}
}

func TestHandleDrainageGenerateRejectsUnknownJSONFields(t *testing.T) {
	request := httptest.NewRequest(http.MethodPost, "/api/drainage/generate", bytes.NewBufferString(`{"unexpected":true}`))
	response := httptest.NewRecorder()

	handleDrainageGenerate(response, request)

	if response.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusBadRequest)
	}
}

// serveDrainage sends req to the generation handler with ctx as the request's
// context.
func serveDrainage(t *testing.T, ctx context.Context, req drainageRequest) *httptest.ResponseRecorder {
	t.Helper()
	body, err := json.Marshal(req)
	if err != nil {
		t.Fatal(err)
	}
	request := httptest.NewRequest(http.MethodPost, "/api/drainage/generate", bytes.NewReader(body)).WithContext(ctx)
	response := httptest.NewRecorder()
	handleDrainageGenerate(response, request)
	return response
}

func TestHandleDrainageGenerateReturnsTheSeededSVG(t *testing.T) {
	slots := weblimit.NewSlots(1)
	setLimits(t, slots, weblimit.Timeout)

	response := serveDrainage(t, t.Context(), validDrainageRequest())
	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d; body: %s", response.Code, http.StatusOK, response.Body)
	}
	var body generateResponse
	if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	options := drainage.DefaultOptions()
	options.Seed = new(int64(42))
	want, err := drainage.Generate(options)
	if err != nil {
		t.Fatal(err)
	}
	if body.SVG != want {
		t.Error("the handler's SVG differs from the generator's SVG for the same options")
	}
	if len(slots) != 0 {
		t.Errorf("%d slots are still taken", len(slots))
	}
}

func TestHandleDrainageGenerateReportsATimeout(t *testing.T) {
	slots := weblimit.NewSlots(1)
	setLimits(t, slots, 0)

	response := serveDrainage(t, t.Context(), validDrainageRequest())
	if response.Code != http.StatusGatewayTimeout {
		t.Errorf("status = %d, want %d; body: %s", response.Code, http.StatusGatewayTimeout, response.Body)
	}
	if len(slots) != 0 {
		t.Errorf("%d slots are still taken", len(slots))
	}
}
