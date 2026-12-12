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

	"github.com/sector-f/hexgrid/generators/district"
	"github.com/sector-f/hexgrid/internal/weblimit"
)

func validDistrictRequest() districtRequest {
	request := defaultDistrictRequest()
	request.Seed = "42"
	request.SeedSet = true
	return request
}

func TestDistrictRequestMapsToOptions(t *testing.T) {
	req := districtRequest{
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
		DistrictCount:               14,
		BorderLines:                 3,
		BorderStep:                  2,
		GridWeight:                  1,
		HubWeight:                   2,
		IndustrialWeight:            3,
		ParkWeight:                  4,
		BuildingDensity:             0.4,
		MinStreetSpacing:            3,
		MaxStreetSpacing:            5,
		Pitch:                       0.25,
		ComponentStrokeWidth:        0.01,
		ComponentMiddleHexagonScale: 0.65,
		ComponentInnerHexagonScale:  0.3,
		TraceStrokeWidth:            0.008,
		TraceSpacing:                0.03,
		NodeRadius:                  0.015,
		ShowBackgroundGrid:          true,
		GridStrokeWidth:             0.004,
		Seed:                        " 42 ",
		SeedSet:                     true,
	}

	got, err := req.options()
	if err != nil {
		t.Fatal(err)
	}
	want := district.Options{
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
		DistrictCount:               14,
		BorderLines:                 3,
		BorderStep:                  2,
		GridWeight:                  1,
		HubWeight:                   2,
		IndustrialWeight:            3,
		ParkWeight:                  4,
		BuildingDensity:             0.4,
		MinStreetSpacing:            3,
		MaxStreetSpacing:            5,
		Pitch:                       0.25,
		ComponentStrokeWidth:        0.01,
		ComponentMiddleHexagonScale: 0.65,
		ComponentInnerHexagonScale:  0.3,
		TraceStrokeWidth:            0.008,
		TraceSpacing:                0.03,
		NodeRadius:                  0.015,
		ShowBackgroundGrid:          true,
		GridStrokeWidth:             0.004,
		Seed:                        new(int64(42)),
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("options = %+v, want %+v", got, want)
	}
}

func TestEmptyDistrictRequestDescribesDefaultOptions(t *testing.T) {
	req, err := decodeDistrictRequest(bytes.NewBufferString(`{}`))
	if err != nil {
		t.Fatal(err)
	}
	got, err := req.options()
	if err != nil {
		t.Fatal(err)
	}
	if want := district.DefaultOptions(); !reflect.DeepEqual(got, want) {
		t.Errorf("options = %+v, want %+v", got, want)
	}
}

func TestDistrictRequestAllowsRandomSeed(t *testing.T) {
	req := validDistrictRequest()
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

func TestDistrictRequestRejectsInvalidOptions(t *testing.T) {
	tests := []struct {
		name string
		edit func(*districtRequest)
	}{
		{"canvas too wide", func(r *districtRequest) { r.Width = 101 }},
		{"canvas too tall", func(r *districtRequest) { r.Height = 101 }},
		{"too many lattice cells", func(r *districtRequest) { r.Pitch = 0.001 }},
		{"too many districts", func(r *districtRequest) { r.DistrictCount = maxWebDistrictCount + 1 }},
		{"invalid base color", func(r *districtRequest) { r.BaseColor = "not a color!" }},
		{"invalid accent color", func(r *districtRequest) { r.AccentColor = "url(#x)" }},
		{"invalid grid color", func(r *districtRequest) { r.GridColor = "not a color!" }},
		{"invalid background", func(r *districtRequest) { r.Background = "rgb(0,0,0)" }},
		{"missing fixed seed", func(r *districtRequest) { r.Seed = " " }},
		{"invalid seed", func(r *districtRequest) { r.Seed = "seed" }},
		{"unknown orientation", func(r *districtRequest) { r.Orientation = "round" }},
		{"no districts", func(r *districtRequest) { r.DistrictCount = 0 }},
		{"four border lines", func(r *districtRequest) { r.BorderLines = 4 }},
		{"border step too large", func(r *districtRequest) { r.BorderStep = 5 }},
		{"all weights zero", func(r *districtRequest) { r.GridWeight, r.HubWeight, r.IndustrialWeight, r.ParkWeight = 0, 0, 0, 0 }},
		{"weight too large", func(r *districtRequest) { r.HubWeight = 1001 }},
		{"density above one", func(r *districtRequest) { r.BuildingDensity = 1.1 }},
		{"inverted street spacing", func(r *districtRequest) { r.MinStreetSpacing, r.MaxStreetSpacing = 6, 5 }},
		{"bundles too wide", func(r *districtRequest) { r.TraceSpacing = 0.2 }},
		{"base glow opacity above one", func(r *districtRequest) { r.BaseGlowOpacity = 1.1 }},
		{"negative accent glow blur radius", func(r *districtRequest) { r.AccentGlowBlurRadius = -0.1 }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := validDistrictRequest()
			tt.edit(&req)
			if _, err := req.options(); err == nil {
				t.Fatal("expected invalid request to be rejected")
			}
		})
	}
}

// TestHandleDistrictPageSendsEveryRequestField checks that the page's script
// sends each field of districtRequest, so that the page and the server stay in
// step when a field is added.
func TestHandleDistrictPageSendsEveryRequestField(t *testing.T) {
	request := httptest.NewRequest(http.MethodGet, "/district", nil)
	response := httptest.NewRecorder()

	handleDistrictPage(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusOK)
	}
	if got := response.Header().Get("Content-Type"); got != "text/html; charset=utf-8" {
		t.Fatalf("content type = %q, want HTML", got)
	}
	page := response.Body.String()
	fields := reflect.TypeFor[districtRequest]()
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

func TestHandleDistrictGenerateRejectsUnknownJSONFields(t *testing.T) {
	request := httptest.NewRequest(http.MethodPost, "/api/district/generate", bytes.NewBufferString(`{"unexpected":true}`))
	response := httptest.NewRecorder()

	handleDistrictGenerate(response, request)

	if response.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusBadRequest)
	}
}

// serveDistrict sends req to the generation handler with ctx as the request's
// context.
func serveDistrict(t *testing.T, ctx context.Context, req districtRequest) *httptest.ResponseRecorder {
	t.Helper()
	body, err := json.Marshal(req)
	if err != nil {
		t.Fatal(err)
	}
	request := httptest.NewRequest(http.MethodPost, "/api/district/generate", bytes.NewReader(body)).WithContext(ctx)
	response := httptest.NewRecorder()
	handleDistrictGenerate(response, request)
	return response
}

func TestHandleDistrictGenerateReturnsTheSeededSVG(t *testing.T) {
	slots := weblimit.NewSlots(1)
	setLimits(t, slots, weblimit.Timeout)

	response := serveDistrict(t, t.Context(), validDistrictRequest())
	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d; body: %s", response.Code, http.StatusOK, response.Body)
	}
	var body generateResponse
	if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	options := district.DefaultOptions()
	options.Seed = new(int64(42))
	want, err := district.Generate(options)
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

func TestHandleDistrictGenerateReportsATimeout(t *testing.T) {
	slots := weblimit.NewSlots(1)
	setLimits(t, slots, 0)

	response := serveDistrict(t, t.Context(), validDistrictRequest())
	if response.Code != http.StatusGatewayTimeout {
		t.Errorf("status = %d, want %d; body: %s", response.Code, http.StatusGatewayTimeout, response.Body)
	}
	if len(slots) != 0 {
		t.Errorf("%d slots are still taken", len(slots))
	}
}
