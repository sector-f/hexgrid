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

	"github.com/sector-f/hexgrid/generators/genopts"
	"github.com/sector-f/hexgrid/generators/landscape"
	"github.com/sector-f/hexgrid/internal/weblimit"
)

// validLandscapeRequest returns a request with a small canvas, a coarse
// lattice, and a small world, which keeps the tests fast.
func validLandscapeRequest() landscapeRequest {
	request := defaultLandscapeRequest()
	request.Width, request.Height = 3, 2
	request.Pitch = 0.1
	request.WorldWidth, request.WorldHeight = 12, 12
	request.Seed = "42"
	request.SeedSet = true
	return request
}

func TestLandscapeRequestMapsToOptions(t *testing.T) {
	options := landscape.Options{
		Canvas: genopts.Canvas{
			Width:       8,
			Height:      5,
			Orientation: "flat",
			Background:  "#0b0b16",
		},
		LandColor:            "#123456",
		WaterColor:           "#abcdef",
		SkyColor:             "#654321",
		SunColor:             "#fedcba",
		LandGlow:             true,
		WaterGlow:            true,
		SkyGlow:              true,
		SunGlow:              false,
		GlowBlurRadius:       0.05,
		GlowOpacity:          0.4,
		WorldWidth:           30,
		WorldHeight:          20,
		FeatureSize:          6,
		Mountains:            2,
		Warp:                 0.8,
		Erosion:              3,
		Relief:               1500,
		WaterFraction:        0.4,
		Island:               0.5,
		MinLakeArea:          2,
		Detail:               100,
		DetailSize:           0.5,
		Waves:                0.3,
		CameraX:              -5,
		CameraY:              4,
		CameraHeight:         200,
		CameraHeading:        45,
		CameraTilt:           -10,
		FieldOfView:          40,
		SunAzimuth:           120,
		SunElevation:         5,
		SunSize:              1,
		HazeDistance:         12,
		HazeLevels:           6,
		HalftoneMinScale:     0.2,
		Samples:              2,
		Pitch:                0.08,
		Grout:                0.012,
		ComponentStrokeWidth: 0.004,
	}
	req := landscapeRequest{Options: options, Seed: " 42 ", SeedSet: true}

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

func TestEmptyLandscapeRequestDescribesDefaultOptions(t *testing.T) {
	req, err := decodeLandscapeRequest(bytes.NewBufferString(`{}`))
	if err != nil {
		t.Fatal(err)
	}
	got, err := req.options()
	if err != nil {
		t.Fatal(err)
	}
	if want := landscape.DefaultOptions(); !reflect.DeepEqual(got, want) {
		t.Errorf("options = %+v, want %+v", got, want)
	}
}

func TestLandscapeRequestAllowsRandomSeed(t *testing.T) {
	req := validLandscapeRequest()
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

func TestLandscapeRequestRejectsInvalidOptions(t *testing.T) {
	tests := []struct {
		name string
		edit func(*landscapeRequest)
	}{
		{"canvas too wide", func(r *landscapeRequest) { r.Width = 101 }},
		{"canvas too tall", func(r *landscapeRequest) { r.Height = 101 }},
		{"world area too large", func(r *landscapeRequest) { r.WorldWidth, r.WorldHeight = 100, 80 }},
		{"too many lattice cells", func(r *landscapeRequest) { r.Pitch = 0.001 }},
		{"too many rays", func(r *landscapeRequest) { r.Width, r.Height, r.Pitch, r.Samples = 20, 12, 0.05, 6 }},
		{"named land color", func(r *landscapeRequest) { r.LandColor = "orange" }},
		{"invalid sky color", func(r *landscapeRequest) { r.SkyColor = "url(#x)" }},
		{"invalid background", func(r *landscapeRequest) { r.Background = "rgb(0,0,0)" }},
		{"missing fixed seed", func(r *landscapeRequest) { r.Seed = " " }},
		{"invalid seed", func(r *landscapeRequest) { r.Seed = "seed" }},
		{"unknown orientation", func(r *landscapeRequest) { r.Orientation = "round" }},
		{"camera outside the world", func(r *landscapeRequest) { r.CameraX = 7 }},
		{"camera tilted past straight down", func(r *landscapeRequest) { r.CameraTilt = -100 }},
		{"sun far below the horizon", func(r *landscapeRequest) { r.SunElevation = -45 }},
		{"one haze level", func(r *landscapeRequest) { r.HazeLevels = 1 }},
		{"glow opacity above one", func(r *landscapeRequest) { r.GlowOpacity = 1.1 }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := validLandscapeRequest()
			tt.edit(&req)
			if _, err := req.options(); err == nil {
				t.Fatal("expected invalid request to be rejected")
			}
		})
	}
}

func TestHandleLandscapeGenerateRejectsUnknownJSONFields(t *testing.T) {
	request := httptest.NewRequest(http.MethodPost, "/api/landscape/generate", bytes.NewBufferString(`{"unexpected":true}`))
	response := httptest.NewRecorder()

	handleLandscapeGenerate(response, request)

	if response.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusBadRequest)
	}
}

// serveLandscape sends req to the generation handler with ctx as the
// request's context.
func serveLandscape(t *testing.T, ctx context.Context, req landscapeRequest) *httptest.ResponseRecorder {
	t.Helper()
	body, err := json.Marshal(req)
	if err != nil {
		t.Fatal(err)
	}
	request := httptest.NewRequest(http.MethodPost, "/api/landscape/generate", bytes.NewReader(body)).WithContext(ctx)
	response := httptest.NewRecorder()
	handleLandscapeGenerate(response, request)
	return response
}

func TestHandleLandscapeGenerateReturnsTheSeededSVG(t *testing.T) {
	slots := weblimit.NewSlots(1)
	setLimits(t, slots, weblimit.Timeout)

	response := serveLandscape(t, t.Context(), validLandscapeRequest())
	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d; body: %s", response.Code, http.StatusOK, response.Body)
	}
	var body generateResponse
	if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	options := landscape.DefaultOptions()
	options.Width, options.Height = 3, 2
	options.Pitch = 0.1
	options.WorldWidth, options.WorldHeight = 12, 12
	options.Seed = new(int64(42))
	want, err := landscape.Generate(options)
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

func TestHandleLandscapeGenerateReportsATimeout(t *testing.T) {
	slots := weblimit.NewSlots(1)
	setLimits(t, slots, 0)

	response := serveLandscape(t, t.Context(), validLandscapeRequest())
	if response.Code != http.StatusGatewayTimeout {
		t.Errorf("status = %d, want %d; body: %s", response.Code, http.StatusGatewayTimeout, response.Body)
	}
	if len(slots) != 0 {
		t.Errorf("%d slots are still taken", len(slots))
	}
}

// TestEditorRefusesLandscapes checks that the editor reports that it cannot
// import a landscape. A default landscape has more dots and layers than the
// editor holds, so the landscape page hides its Open in Editor button.
func TestEditorRefusesLandscapes(t *testing.T) {
	body := `{"generator":"landscape","algorithmVersion":1,"seed":1,"options":{}}`
	request := httptest.NewRequest(http.MethodPost, "/api/editor/import", bytes.NewBufferString(body))
	response := httptest.NewRecorder()
	handleEditorImport(response, request)
	if response.Code != http.StatusBadRequest || !strings.Contains(response.Body.String(), "cannot import") {
		t.Errorf("status = %d, body = %s, want %d and a message that the editor cannot import it", response.Code, response.Body, http.StatusBadRequest)
	}
}
