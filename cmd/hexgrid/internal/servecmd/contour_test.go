package servecmd

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"

	"github.com/sector-f/hexgrid/generators/contour"
	"github.com/sector-f/hexgrid/generators/genopts"
	"github.com/sector-f/hexgrid/internal/weblimit"
)

// validContourRequest returns a request on a small canvas, which keeps the
// tests fast.
func validContourRequest() contourRequest {
	request := defaultContourRequest()
	request.Width, request.Height = 5, 4
	request.Seed = "42"
	request.SeedSet = true
	return request
}

func TestContourRequestMapsToOptions(t *testing.T) {
	options := contour.Options{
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
		FeatureSize:          6,
		Mountains:            2,
		Warp:                 0.8,
		Erosion:              3,
		WaterFraction:        0.4,
		MinLakeArea:          0.5,
		RiverArea:            2,
		LandStyle:            "contours",
		WaterStyle:           "rings",
		RiverStyle:           "traces",
		ContourLevels:        20,
		IndexEvery:           4,
		ContourLines:         2,
		IndexLines:           3,
		WaterInterval:        0.5,
		WaterLines:           5,
		HalftoneLevels:       6,
		HalftoneMinScale:     0.4,
		HillshadeRelief:      30,
		Pitch:                0.2,
		Grout:                0.02,
		ComponentStrokeWidth: 0.01,
		TraceStrokeWidth:     0.008,
		TraceSpacing:         0.02,
	}
	req := contourRequest{Options: options, Seed: " 42 ", SeedSet: true}

	got, err := req.options()
	if err != nil {
		t.Fatal(err)
	}
	want := options
	want.Seed = new(int64(42))
	if !reflect.DeepEqual(got, want) {
		t.Errorf("options = %+v, want %+v", got, want)
	}
}

func TestEmptyContourRequestDescribesDefaultOptions(t *testing.T) {
	req, err := decodeContourRequest(bytes.NewBufferString(`{}`))
	if err != nil {
		t.Fatal(err)
	}
	got, err := req.options()
	if err != nil {
		t.Fatal(err)
	}
	if want := contour.DefaultOptions(); !reflect.DeepEqual(got, want) {
		t.Errorf("options = %+v, want %+v", got, want)
	}
}

func TestContourRequestAllowsRandomSeed(t *testing.T) {
	req := validContourRequest()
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

func TestContourRequestRejectsInvalidOptions(t *testing.T) {
	tests := []struct {
		name string
		edit func(*contourRequest)
	}{
		{"canvas too wide", func(r *contourRequest) { r.Width = 101 }},
		{"canvas too tall", func(r *contourRequest) { r.Height = 101 }},
		{"canvas area too large", func(r *contourRequest) { r.Width, r.Height = 60, 50 }},
		{"too many lattice cells", func(r *contourRequest) { r.Pitch = 0.001 }},
		{"invalid base color", func(r *contourRequest) { r.BaseColor = "not a color!" }},
		{"invalid accent color", func(r *contourRequest) { r.AccentColor = "url(#x)" }},
		{"invalid background", func(r *contourRequest) { r.Background = "rgb(0,0,0)" }},
		{"missing fixed seed", func(r *contourRequest) { r.Seed = " " }},
		{"invalid seed", func(r *contourRequest) { r.Seed = "seed" }},
		{"unknown orientation", func(r *contourRequest) { r.Orientation = "round" }},
		{"unknown land style", func(r *contourRequest) { r.LandStyle = "relief" }},
		{"unknown water style", func(r *contourRequest) { r.WaterStyle = "waves" }},
		{"unknown river style", func(r *contourRequest) { r.RiverStyle = "streams" }},
		{"no water", func(r *contourRequest) { r.WaterFraction = 0 }},
		{"too much erosion", func(r *contourRequest) { r.Erosion = 20 }},
		{"one contour level", func(r *contourRequest) { r.ContourLevels = 1 }},
		{"contours too wide", func(r *contourRequest) { r.LandStyle, r.TraceSpacing = "contours", 0.2 }},
		{"base glow opacity above one", func(r *contourRequest) { r.BaseGlowOpacity = 1.1 }},
		{"negative accent glow blur radius", func(r *contourRequest) { r.AccentGlowBlurRadius = -0.1 }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := validContourRequest()
			tt.edit(&req)
			if _, err := req.options(); err == nil {
				t.Fatal("expected invalid request to be rejected")
			}
		})
	}
}

func TestHandleContourGenerateRejectsUnknownJSONFields(t *testing.T) {
	request := httptest.NewRequest(http.MethodPost, "/api/contour/generate", bytes.NewBufferString(`{"unexpected":true}`))
	response := httptest.NewRecorder()

	handleContourGenerate(response, request)

	if response.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusBadRequest)
	}
}

// serveContour sends req to the generation handler with ctx as the request's
// context.
func serveContour(t *testing.T, ctx context.Context, req contourRequest) *httptest.ResponseRecorder {
	t.Helper()
	body, err := json.Marshal(req)
	if err != nil {
		t.Fatal(err)
	}
	request := httptest.NewRequest(http.MethodPost, "/api/contour/generate", bytes.NewReader(body)).WithContext(ctx)
	response := httptest.NewRecorder()
	handleContourGenerate(response, request)
	return response
}

func TestHandleContourGenerateReturnsTheSeededSVG(t *testing.T) {
	slots := weblimit.NewSlots(1)
	setLimits(t, slots, weblimit.Timeout)

	response := serveContour(t, t.Context(), validContourRequest())
	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d; body: %s", response.Code, http.StatusOK, response.Body)
	}
	var body generateResponse
	if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	options := contour.DefaultOptions()
	options.Width, options.Height = 5, 4
	options.Seed = new(int64(42))
	want, err := contour.Generate(options)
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

func TestHandleContourGenerateReportsATimeout(t *testing.T) {
	slots := weblimit.NewSlots(1)
	setLimits(t, slots, 0)

	response := serveContour(t, t.Context(), validContourRequest())
	if response.Code != http.StatusGatewayTimeout {
		t.Errorf("status = %d, want %d; body: %s", response.Code, http.StatusGatewayTimeout, response.Body)
	}
	if len(slots) != 0 {
		t.Errorf("%d slots are still taken", len(slots))
	}
}
