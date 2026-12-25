package servecmd

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"

	"github.com/sector-f/hexgrid/generators/city"
	"github.com/sector-f/hexgrid/generators/genopts"
	"github.com/sector-f/hexgrid/internal/weblimit"
)

func validCityRequest() cityRequest {
	request := defaultCityRequest()
	request.Seed = "42"
	request.SeedSet = true
	return request
}

func TestCityRequestMapsToOptions(t *testing.T) {
	req := cityRequest{
		Options: city.Options{
			Canvas: genopts.Canvas{
				Width:       12,
				Height:      9,
				Orientation: "flat",
				Background:  "#0b0b16",
			},
			Palette: genopts.Palette{
				BaseColor:            "#123456",
				AccentColor:          "#abcdef",
				BaseGlow:             true,
				BaseGlowBlurRadius:   0.04,
				BaseGlowOpacity:      0.3,
				AccentGlow:           true,
				AccentGlowBlurRadius: 0.07,
				AccentGlowOpacity:    0.8,
			},
			Lattice: genopts.Lattice{
				Pitch:                       0.25,
				ComponentStrokeWidth:        0.01,
				ComponentMiddleHexagonScale: 0.65,
				ComponentInnerHexagonScale:  0.3,
				TraceStrokeWidth:            0.008,
				TraceSpacing:                0.03,
				NodeRadius:                  0.015,
				TerminalStyle:               "solid",
			},
			BackgroundGrid: genopts.BackgroundGrid{
				ShowBackgroundGrid: true,
				GridColor:          " #fedcba ",
				GridStrokeWidth:    0.004,
				GridScale:          0.8,
			},
			Layout:           "block",
			DistrictCount:    14,
			DowntownWeight:   1,
			HousingWeight:    2,
			IndustrialWeight: 3,
			DataWeight:       4,
			ParkWeight:       5,
			MinBuildings:     3,
			MaxBuildings:     7,
			MinHeight:        5,
			MaxHeight:        40,
			StreetWidth:      4,
			WindowDensity:    0.4,
			OutlineLines:     3,
			HighwayLines:     1,
		},
		Seed:    " 42 ",
		SeedSet: true,
	}

	got, err := req.options()
	if err != nil {
		t.Fatal(err)
	}
	want := city.Options{
		Canvas: genopts.Canvas{
			Width:       12,
			Height:      9,
			Orientation: "flat",
			Background:  "#0b0b16",
		},
		Palette: genopts.Palette{
			BaseColor:            "#123456",
			AccentColor:          "#abcdef",
			BaseGlow:             true,
			BaseGlowBlurRadius:   0.04,
			BaseGlowOpacity:      0.3,
			AccentGlow:           true,
			AccentGlowBlurRadius: 0.07,
			AccentGlowOpacity:    0.8,
		},
		Lattice: genopts.Lattice{
			Pitch:                       0.25,
			ComponentStrokeWidth:        0.01,
			ComponentMiddleHexagonScale: 0.65,
			ComponentInnerHexagonScale:  0.3,
			TraceStrokeWidth:            0.008,
			TraceSpacing:                0.03,
			NodeRadius:                  0.015,
			TerminalStyle:               "solid",
		},
		BackgroundGrid: genopts.BackgroundGrid{
			ShowBackgroundGrid: true,
			GridColor:          "#fedcba",
			GridStrokeWidth:    0.004,
			GridScale:          0.8,
		},
		Layout:           "block",
		DistrictCount:    14,
		DowntownWeight:   1,
		HousingWeight:    2,
		IndustrialWeight: 3,
		DataWeight:       4,
		ParkWeight:       5,
		MinBuildings:     3,
		MaxBuildings:     7,
		MinHeight:        5,
		MaxHeight:        40,
		StreetWidth:      4,
		WindowDensity:    0.4,
		OutlineLines:     3,
		HighwayLines:     1,
		Seed:             new(int64(42)),
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("options = %+v, want %+v", got, want)
	}
}

func TestEmptyCityRequestDescribesDefaultOptions(t *testing.T) {
	req, err := decodeCityRequest(bytes.NewBufferString(`{}`))
	if err != nil {
		t.Fatal(err)
	}
	got, err := req.options()
	if err != nil {
		t.Fatal(err)
	}
	if want := city.DefaultOptions(); !reflect.DeepEqual(got, want) {
		t.Errorf("options = %+v, want %+v", got, want)
	}
}

func TestCityRequestAllowsRandomSeed(t *testing.T) {
	req := validCityRequest()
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

func TestCityRequestRejectsInvalidOptions(t *testing.T) {
	tests := []struct {
		name string
		edit func(*cityRequest)
	}{
		{"canvas too wide", func(r *cityRequest) { r.Width = 101 }},
		{"canvas too tall", func(r *cityRequest) { r.Height = 101 }},
		{"too many lattice cells", func(r *cityRequest) { r.Pitch = 0.001 }},
		{"too many districts", func(r *cityRequest) { r.DistrictCount = maxWebDistrictCount + 1 }},
		{"invalid base color", func(r *cityRequest) { r.BaseColor = "not a color!" }},
		{"invalid accent color", func(r *cityRequest) { r.AccentColor = "url(#x)" }},
		{"invalid grid color", func(r *cityRequest) { r.GridColor = "not a color!" }},
		{"invalid background", func(r *cityRequest) { r.Background = "rgb(0,0,0)" }},
		{"missing fixed seed", func(r *cityRequest) { r.Seed = " " }},
		{"invalid seed", func(r *cityRequest) { r.Seed = "seed" }},
		{"pointy orientation", func(r *cityRequest) { r.Orientation = "pointy" }},
		{"no districts", func(r *cityRequest) { r.DistrictCount = 0 }},
		{"four highway lines", func(r *cityRequest) { r.HighwayLines = 4 }},
		{"height above the limit", func(r *cityRequest) { r.MaxHeight = 121 }},
		{"all weights zero", func(r *cityRequest) {
			r.DowntownWeight, r.HousingWeight, r.IndustrialWeight, r.DataWeight, r.ParkWeight = 0, 0, 0, 0, 0
		}},
		{"weight too large", func(r *cityRequest) { r.DataWeight = 1001 }},
		{"density above one", func(r *cityRequest) { r.WindowDensity = 1.1 }},
		{"inverted buildings", func(r *cityRequest) { r.MinBuildings, r.MaxBuildings = 6, 5 }},
		{"bundles too wide", func(r *cityRequest) { r.TraceSpacing = 0.2 }},
		{"base glow opacity above one", func(r *cityRequest) { r.BaseGlowOpacity = 1.1 }},
		{"negative accent glow blur radius", func(r *cityRequest) { r.AccentGlowBlurRadius = -0.1 }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := validCityRequest()
			tt.edit(&req)
			if _, err := req.options(); err == nil {
				t.Fatal("expected invalid request to be rejected")
			}
		})
	}
}

func TestHandleCityGenerateRejectsUnknownJSONFields(t *testing.T) {
	request := httptest.NewRequest(http.MethodPost, "/api/city/generate", bytes.NewBufferString(`{"unexpected":true}`))
	response := httptest.NewRecorder()

	handleCityGenerate(response, request)

	if response.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusBadRequest)
	}
}

// serveCity sends req to the generation handler with ctx as the request's
// context.
func serveCity(t *testing.T, ctx context.Context, req cityRequest) *httptest.ResponseRecorder {
	t.Helper()
	body, err := json.Marshal(req)
	if err != nil {
		t.Fatal(err)
	}
	request := httptest.NewRequest(http.MethodPost, "/api/city/generate", bytes.NewReader(body)).WithContext(ctx)
	response := httptest.NewRecorder()
	handleCityGenerate(response, request)
	return response
}

func TestHandleCityGenerateReturnsTheSeededSVG(t *testing.T) {
	slots := weblimit.NewSlots(1)
	setLimits(t, slots, weblimit.Timeout)

	response := serveCity(t, t.Context(), validCityRequest())
	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d; body: %s", response.Code, http.StatusOK, response.Body)
	}
	var body generateResponse
	if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	options := city.DefaultOptions()
	options.Seed = new(int64(42))
	want, err := city.Generate(options)
	if err != nil {
		t.Fatal(err)
	}
	if withoutScreen(t, body.SVG) != want {
		t.Error("the handler's SVG differs from the generator's SVG for the same options")
	}
	if len(slots) != 0 {
		t.Errorf("%d slots are still taken", len(slots))
	}
}

func TestHandleCityGenerateReportsATimeout(t *testing.T) {
	slots := weblimit.NewSlots(1)
	setLimits(t, slots, 0)

	response := serveCity(t, t.Context(), validCityRequest())
	if response.Code != http.StatusGatewayTimeout {
		t.Errorf("status = %d, want %d; body: %s", response.Code, http.StatusGatewayTimeout, response.Body)
	}
	if len(slots) != 0 {
		t.Errorf("%d slots are still taken", len(slots))
	}
}
