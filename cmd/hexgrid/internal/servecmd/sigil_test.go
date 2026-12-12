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

	"github.com/sector-f/hexgrid/generators/sigil"
	"github.com/sector-f/hexgrid/internal/weblimit"
)

func validSigilRequest() sigilRequest {
	request := defaultSigilRequest()
	request.Seed = "42"
	request.SeedSet = true
	return request
}

func TestSigilRequestMapsToOptions(t *testing.T) {
	req := sigilRequest{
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
		BreachColor:                 "#00ff00",
		BreachGlow:                  true,
		BreachGlowBlurRadius:        0.06,
		BreachGlowOpacity:           0.9,
		Symmetry:                    "mirror",
		ComponentGroups:             12,
		CenterRadius:                3,
		MinComponentRadius:          0.5,
		MaxComponentRadius:          2,
		ExtraConnections:            4,
		MinLines:                    2,
		MaxLines:                    3,
		RayProbability:              0.7,
		AccentProbability:           0.5,
		AccentCenter:                false,
		Corruption:                  0.2,
		Breaches:                    3,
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
	want := sigil.Options{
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
		BreachColor:                 "#00ff00",
		BreachGlow:                  true,
		BreachGlowBlurRadius:        0.06,
		BreachGlowOpacity:           0.9,
		Symmetry:                    "mirror",
		ComponentGroups:             12,
		CenterRadius:                3,
		MinComponentRadius:          0.5,
		MaxComponentRadius:          2,
		ExtraConnections:            4,
		MinLines:                    2,
		MaxLines:                    3,
		RayProbability:              0.7,
		AccentProbability:           0.5,
		AccentCenter:                false,
		Corruption:                  0.2,
		Breaches:                    3,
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

func TestEmptySigilRequestDescribesDefaultOptions(t *testing.T) {
	req, err := decodeSigilRequest(bytes.NewBufferString(`{}`))
	if err != nil {
		t.Fatal(err)
	}
	got, err := req.options()
	if err != nil {
		t.Fatal(err)
	}
	if want := sigil.DefaultOptions(); !reflect.DeepEqual(got, want) {
		t.Errorf("options = %+v, want %+v", got, want)
	}
}

func TestSigilRequestAllowsRandomSeed(t *testing.T) {
	req := validSigilRequest()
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

func TestSigilRequestRejectsInvalidOptions(t *testing.T) {
	tests := []struct {
		name string
		edit func(*sigilRequest)
	}{
		{"canvas too wide", func(r *sigilRequest) { r.Width = 101 }},
		{"canvas too tall", func(r *sigilRequest) { r.Height = 101 }},
		{"too many lattice cells", func(r *sigilRequest) { r.Pitch = 0.001 }},
		{"invalid base color", func(r *sigilRequest) { r.BaseColor = "not a color!" }},
		{"invalid accent color", func(r *sigilRequest) { r.AccentColor = "url(#x)" }},
		{"invalid breach color", func(r *sigilRequest) { r.BreachColor = "not a color!" }},
		{"breach glow opacity above one", func(r *sigilRequest) { r.BreachGlowOpacity = 1.1 }},
		{"invalid grid color", func(r *sigilRequest) { r.GridColor = "not a color!" }},
		{"invalid background", func(r *sigilRequest) { r.Background = "rgb(0,0,0)" }},
		{"missing fixed seed", func(r *sigilRequest) { r.Seed = " " }},
		{"invalid seed", func(r *sigilRequest) { r.Seed = "seed" }},
		{"unknown orientation", func(r *sigilRequest) { r.Orientation = "round" }},
		{"unknown symmetry", func(r *sigilRequest) { r.Symmetry = "d4" }},
		{"too many groups", func(r *sigilRequest) { r.ComponentGroups = 41 }},
		{"center radius above six", func(r *sigilRequest) { r.CenterRadius = 7 }},
		{"inverted component radii", func(r *sigilRequest) { r.MinComponentRadius, r.MaxComponentRadius = 2, 1 }},
		{"too many extra connections", func(r *sigilRequest) { r.ExtraConnections = 21 }},
		{"four maximum lines", func(r *sigilRequest) { r.MaxLines = 4 }},
		{"ray probability above one", func(r *sigilRequest) { r.RayProbability = 1.1 }},
		{"negative accent probability", func(r *sigilRequest) { r.AccentProbability = -0.1 }},
		{"corruption above one", func(r *sigilRequest) { r.Corruption = 1.5 }},
		{"too many breaches", func(r *sigilRequest) { r.Breaches = 9 }},
		{"bundles too wide", func(r *sigilRequest) { r.TraceSpacing = 0.2 }},
		{"base glow opacity above one", func(r *sigilRequest) { r.BaseGlowOpacity = 1.1 }},
		{"negative accent glow blur radius", func(r *sigilRequest) { r.AccentGlowBlurRadius = -0.1 }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := validSigilRequest()
			tt.edit(&req)
			if _, err := req.options(); err == nil {
				t.Fatal("expected invalid request to be rejected")
			}
		})
	}
}

// TestHandleSigilPageSendsEveryRequestField checks that the page's script
// sends each field of sigilRequest, so that the page and the server stay in
// step when a field is added.
func TestHandleSigilPageSendsEveryRequestField(t *testing.T) {
	request := httptest.NewRequest(http.MethodGet, "/sigil", nil)
	response := httptest.NewRecorder()

	handleSigilPage(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusOK)
	}
	if got := response.Header().Get("Content-Type"); got != "text/html; charset=utf-8" {
		t.Fatalf("content type = %q, want HTML", got)
	}
	page := response.Body.String()
	fields := reflect.TypeFor[sigilRequest]()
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

func TestHandleSigilGenerateRejectsUnknownJSONFields(t *testing.T) {
	request := httptest.NewRequest(http.MethodPost, "/api/sigil/generate", bytes.NewBufferString(`{"unexpected":true}`))
	response := httptest.NewRecorder()

	handleSigilGenerate(response, request)

	if response.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusBadRequest)
	}
}

// serveSigil sends req to the generation handler with ctx as the request's
// context.
func serveSigil(t *testing.T, ctx context.Context, req sigilRequest) *httptest.ResponseRecorder {
	t.Helper()
	body, err := json.Marshal(req)
	if err != nil {
		t.Fatal(err)
	}
	request := httptest.NewRequest(http.MethodPost, "/api/sigil/generate", bytes.NewReader(body)).WithContext(ctx)
	response := httptest.NewRecorder()
	handleSigilGenerate(response, request)
	return response
}

func TestHandleSigilGenerateReturnsTheSeededSVG(t *testing.T) {
	slots := weblimit.NewSlots(1)
	setLimits(t, slots, weblimit.Timeout)

	response := serveSigil(t, t.Context(), validSigilRequest())
	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d; body: %s", response.Code, http.StatusOK, response.Body)
	}
	var body generateResponse
	if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	options := sigil.DefaultOptions()
	options.Seed = new(int64(42))
	want, err := sigil.Generate(options)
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

func TestHandleSigilGenerateReportsATimeout(t *testing.T) {
	slots := weblimit.NewSlots(1)
	setLimits(t, slots, 0)

	response := serveSigil(t, t.Context(), validSigilRequest())
	if response.Code != http.StatusGatewayTimeout {
		t.Errorf("status = %d, want %d; body: %s", response.Code, http.StatusGatewayTimeout, response.Body)
	}
	if len(slots) != 0 {
		t.Errorf("%d slots are still taken", len(slots))
	}
}
