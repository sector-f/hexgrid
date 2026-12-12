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

	"github.com/sector-f/hexgrid/generators/truchet"
	"github.com/sector-f/hexgrid/internal/weblimit"
)

func validTruchetRequest() truchetRequest {
	request := defaultTruchetRequest()
	request.Seed = "42"
	request.SeedSet = true
	return request
}

func TestTruchetRequestMapsToOptions(t *testing.T) {
	req := truchetRequest{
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
		StraightProbability:         0.5,
		OuterArcProbability:         0.6,
		EmptyTileProbability:        0.1,
		MinLines:                    2,
		MaxLines:                    3,
		AccentLoopProbability:       0.7,
		ViaProbability:              0.2,
		CenterProbability:           0.9,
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
	want := truchet.Options{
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
		StraightProbability:         0.5,
		OuterArcProbability:         0.6,
		EmptyTileProbability:        0.1,
		MinLines:                    2,
		MaxLines:                    3,
		AccentLoopProbability:       0.7,
		ViaProbability:              0.2,
		CenterProbability:           0.9,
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

func TestEmptyTruchetRequestDescribesDefaultOptions(t *testing.T) {
	req, err := decodeTruchetRequest(bytes.NewBufferString(`{}`))
	if err != nil {
		t.Fatal(err)
	}
	got, err := req.options()
	if err != nil {
		t.Fatal(err)
	}
	if want := truchet.DefaultOptions(); !reflect.DeepEqual(got, want) {
		t.Errorf("options = %+v, want %+v", got, want)
	}
}

func TestTruchetRequestAllowsRandomSeed(t *testing.T) {
	req := validTruchetRequest()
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

func TestTruchetRequestRejectsInvalidOptions(t *testing.T) {
	tests := []struct {
		name string
		edit func(*truchetRequest)
	}{
		{"canvas too wide", func(r *truchetRequest) { r.Width = 101 }},
		{"canvas too tall", func(r *truchetRequest) { r.Height = 101 }},
		{"too many lattice cells", func(r *truchetRequest) { r.Pitch = 0.001 }},
		{"invalid base color", func(r *truchetRequest) { r.BaseColor = "not a color!" }},
		{"invalid accent color", func(r *truchetRequest) { r.AccentColor = "url(#x)" }},
		{"invalid grid color", func(r *truchetRequest) { r.GridColor = "not a color!" }},
		{"invalid background", func(r *truchetRequest) { r.Background = "rgb(0,0,0)" }},
		{"missing fixed seed", func(r *truchetRequest) { r.Seed = " " }},
		{"invalid seed", func(r *truchetRequest) { r.Seed = "seed" }},
		{"unknown orientation", func(r *truchetRequest) { r.Orientation = "round" }},
		{"straight probability above one", func(r *truchetRequest) { r.StraightProbability = 1.1 }},
		{"negative via probability", func(r *truchetRequest) { r.ViaProbability = -0.1 }},
		{"four maximum lines", func(r *truchetRequest) { r.MaxLines = 4 }},
		{"inverted line counts", func(r *truchetRequest) { r.MinLines, r.MaxLines = 3, 2 }},
		{"bundles too wide", func(r *truchetRequest) { r.TraceSpacing = 0.2 }},
		{"base glow opacity above one", func(r *truchetRequest) { r.BaseGlowOpacity = 1.1 }},
		{"negative accent glow blur radius", func(r *truchetRequest) { r.AccentGlowBlurRadius = -0.1 }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := validTruchetRequest()
			tt.edit(&req)
			if _, err := req.options(); err == nil {
				t.Fatal("expected invalid request to be rejected")
			}
		})
	}
}

// TestHandleTruchetPageSendsEveryRequestField checks that the page's script
// sends each field of truchetRequest, so that the page and the server stay in
// step when a field is added.
func TestHandleTruchetPageSendsEveryRequestField(t *testing.T) {
	request := httptest.NewRequest(http.MethodGet, "/truchet", nil)
	response := httptest.NewRecorder()

	handleTruchetPage(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusOK)
	}
	if got := response.Header().Get("Content-Type"); got != "text/html; charset=utf-8" {
		t.Fatalf("content type = %q, want HTML", got)
	}
	page := response.Body.String()
	fields := reflect.TypeFor[truchetRequest]()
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

func TestHandleTruchetGenerateRejectsUnknownJSONFields(t *testing.T) {
	request := httptest.NewRequest(http.MethodPost, "/api/truchet/generate", bytes.NewBufferString(`{"unexpected":true}`))
	response := httptest.NewRecorder()

	handleTruchetGenerate(response, request)

	if response.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusBadRequest)
	}
}

// serveTruchet sends req to the generation handler with ctx as the request's
// context.
func serveTruchet(t *testing.T, ctx context.Context, req truchetRequest) *httptest.ResponseRecorder {
	t.Helper()
	body, err := json.Marshal(req)
	if err != nil {
		t.Fatal(err)
	}
	request := httptest.NewRequest(http.MethodPost, "/api/truchet/generate", bytes.NewReader(body)).WithContext(ctx)
	response := httptest.NewRecorder()
	handleTruchetGenerate(response, request)
	return response
}

func TestHandleTruchetGenerateReturnsTheSeededSVG(t *testing.T) {
	slots := weblimit.NewSlots(1)
	setLimits(t, slots, weblimit.Timeout)

	response := serveTruchet(t, t.Context(), validTruchetRequest())
	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d; body: %s", response.Code, http.StatusOK, response.Body)
	}
	var body generateResponse
	if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	options := truchet.DefaultOptions()
	options.Seed = new(int64(42))
	want, err := truchet.Generate(options)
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

func TestHandleTruchetGenerateReportsATimeout(t *testing.T) {
	slots := weblimit.NewSlots(1)
	setLimits(t, slots, 0)

	response := serveTruchet(t, t.Context(), validTruchetRequest())
	if response.Code != http.StatusGatewayTimeout {
		t.Errorf("status = %d, want %d; body: %s", response.Code, http.StatusGatewayTimeout, response.Body)
	}
	if len(slots) != 0 {
		t.Errorf("%d slots are still taken", len(slots))
	}
}
