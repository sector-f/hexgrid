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

	"github.com/sector-f/hexgrid/generators/dendrite"
	"github.com/sector-f/hexgrid/internal/weblimit"
)

func validDendriteRequest() dendriteRequest {
	request := defaultDendriteRequest()
	request.Seed = "42"
	request.SeedSet = true
	return request
}

func TestDendriteRequestMapsToOptions(t *testing.T) {
	req := dendriteRequest{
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
		Growth:                      "colonization",
		RootCount:                   5,
		RootPlacement:               "bottom",
		GrowthStep:                  3,
		Density:                     0.2,
		Stickiness:                  0.4,
		Reach:                       9,
		BranchThreshold:             7,
		MaxLines:                    2,
		AccentTrees:                 4,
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
	want := dendrite.Options{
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
		Growth:                      "colonization",
		RootCount:                   5,
		RootPlacement:               "bottom",
		GrowthStep:                  3,
		Density:                     0.2,
		Stickiness:                  0.4,
		Reach:                       9,
		BranchThreshold:             7,
		MaxLines:                    2,
		AccentTrees:                 4,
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

func TestEmptyDendriteRequestDescribesDefaultOptions(t *testing.T) {
	req, err := decodeDendriteRequest(bytes.NewBufferString(`{}`))
	if err != nil {
		t.Fatal(err)
	}
	got, err := req.options()
	if err != nil {
		t.Fatal(err)
	}
	if want := dendrite.DefaultOptions(); !reflect.DeepEqual(got, want) {
		t.Errorf("options = %+v, want %+v", got, want)
	}
}

func TestDendriteRequestAllowsRandomSeed(t *testing.T) {
	req := validDendriteRequest()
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

func TestDendriteRequestRejectsInvalidOptions(t *testing.T) {
	tests := []struct {
		name string
		edit func(*dendriteRequest)
	}{
		{"canvas too wide", func(r *dendriteRequest) { r.Width = 101 }},
		{"canvas too tall", func(r *dendriteRequest) { r.Height = 101 }},
		{"too many lattice cells", func(r *dendriteRequest) { r.Pitch = 0.001 }},
		{"invalid base color", func(r *dendriteRequest) { r.BaseColor = "not a color!" }},
		{"invalid accent color", func(r *dendriteRequest) { r.AccentColor = "url(#x)" }},
		{"invalid grid color", func(r *dendriteRequest) { r.GridColor = "not a color!" }},
		{"invalid background", func(r *dendriteRequest) { r.Background = "rgb(0,0,0)" }},
		{"missing fixed seed", func(r *dendriteRequest) { r.Seed = " " }},
		{"invalid seed", func(r *dendriteRequest) { r.Seed = "seed" }},
		{"unknown orientation", func(r *dendriteRequest) { r.Orientation = "round" }},
		{"unknown growth", func(r *dendriteRequest) { r.Growth = "crystal" }},
		{"unknown root placement", func(r *dendriteRequest) { r.RootPlacement = "middle" }},
		{"too many roots", func(r *dendriteRequest) { r.RootCount = 13 }},
		{"growth step above four", func(r *dendriteRequest) { r.GrowthStep = 5 }},
		{"zero density", func(r *dendriteRequest) { r.Density = 0 }},
		{"stickiness above one", func(r *dendriteRequest) { r.Stickiness = 1.1 }},
		{"reach above 16", func(r *dendriteRequest) { r.Reach = 17 }},
		{"zero branch threshold", func(r *dendriteRequest) { r.BranchThreshold = 0 }},
		{"four maximum lines", func(r *dendriteRequest) { r.MaxLines = 4 }},
		{"too many accent trees", func(r *dendriteRequest) { r.AccentTrees = 13 }},
		{"bundles too wide", func(r *dendriteRequest) { r.TraceSpacing = 0.2 }},
		{"base glow opacity above one", func(r *dendriteRequest) { r.BaseGlowOpacity = 1.1 }},
		{"negative accent glow blur radius", func(r *dendriteRequest) { r.AccentGlowBlurRadius = -0.1 }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := validDendriteRequest()
			tt.edit(&req)
			if _, err := req.options(); err == nil {
				t.Fatal("expected invalid request to be rejected")
			}
		})
	}
}

// TestHandleDendritePageSendsEveryRequestField checks that the page's script
// sends each field of dendriteRequest, so that the page and the server stay in
// step when a field is added.
func TestHandleDendritePageSendsEveryRequestField(t *testing.T) {
	request := httptest.NewRequest(http.MethodGet, "/dendrite", nil)
	response := httptest.NewRecorder()

	handleDendritePage(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusOK)
	}
	if got := response.Header().Get("Content-Type"); got != "text/html; charset=utf-8" {
		t.Fatalf("content type = %q, want HTML", got)
	}
	page := response.Body.String()
	fields := reflect.TypeFor[dendriteRequest]()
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

func TestHandleDendriteGenerateRejectsUnknownJSONFields(t *testing.T) {
	request := httptest.NewRequest(http.MethodPost, "/api/dendrite/generate", bytes.NewBufferString(`{"unexpected":true}`))
	response := httptest.NewRecorder()

	handleDendriteGenerate(response, request)

	if response.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusBadRequest)
	}
}

// serveDendrite sends req to the generation handler with ctx as the request's
// context.
func serveDendrite(t *testing.T, ctx context.Context, req dendriteRequest) *httptest.ResponseRecorder {
	t.Helper()
	body, err := json.Marshal(req)
	if err != nil {
		t.Fatal(err)
	}
	request := httptest.NewRequest(http.MethodPost, "/api/dendrite/generate", bytes.NewReader(body)).WithContext(ctx)
	response := httptest.NewRecorder()
	handleDendriteGenerate(response, request)
	return response
}

func TestHandleDendriteGenerateReturnsTheSeededSVG(t *testing.T) {
	slots := weblimit.NewSlots(1)
	setLimits(t, slots, weblimit.Timeout)

	response := serveDendrite(t, t.Context(), validDendriteRequest())
	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d; body: %s", response.Code, http.StatusOK, response.Body)
	}
	var body generateResponse
	if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	options := dendrite.DefaultOptions()
	options.Seed = new(int64(42))
	want, err := dendrite.Generate(options)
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

func TestHandleDendriteGenerateReportsATimeout(t *testing.T) {
	slots := weblimit.NewSlots(1)
	setLimits(t, slots, 0)

	response := serveDendrite(t, t.Context(), validDendriteRequest())
	if response.Code != http.StatusGatewayTimeout {
		t.Errorf("status = %d, want %d; body: %s", response.Code, http.StatusGatewayTimeout, response.Body)
	}
	if len(slots) != 0 {
		t.Errorf("%d slots are still taken", len(slots))
	}
}
