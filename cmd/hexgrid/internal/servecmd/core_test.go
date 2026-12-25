package servecmd

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"

	"github.com/sector-f/hexgrid/generators/core"
	"github.com/sector-f/hexgrid/generators/genopts"
	"github.com/sector-f/hexgrid/internal/weblimit"
)

func validCoreRequest() coreRequest {
	request := defaultCoreRequest()
	request.Seed = "42"
	request.SeedSet = true
	return request
}

func TestCoreRequestMapsToOptions(t *testing.T) {
	req := coreRequest{
		Options: core.Options{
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
			Layout:         "page",
			Shape:          "triad",
			Fill:           "meters",
			Rim:            "dots",
			Symmetry:       3,
			MinCoreSize:    0.2,
			MaxCoreSize:    0.7,
			MinWireSpacing: 4,
			MaxWireSpacing: 9,
			Tangle:         0.8,
			AccentShare:    0.6,
		},
		Seed:    " 42 ",
		SeedSet: true,
	}

	got, err := req.options()
	if err != nil {
		t.Fatal(err)
	}
	want := core.Options{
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
		Layout:         "page",
		Shape:          "triad",
		Fill:           "meters",
		Rim:            "dots",
		Symmetry:       3,
		MinCoreSize:    0.2,
		MaxCoreSize:    0.7,
		MinWireSpacing: 4,
		MaxWireSpacing: 9,
		Tangle:         0.8,
		AccentShare:    0.6,
		Seed:           new(int64(42)),
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("options = %+v, want %+v", got, want)
	}
}

func TestEmptyCoreRequestDescribesDefaultOptions(t *testing.T) {
	req, err := decodeCoreRequest(bytes.NewBufferString(`{}`))
	if err != nil {
		t.Fatal(err)
	}
	got, err := req.options()
	if err != nil {
		t.Fatal(err)
	}
	if want := core.DefaultOptions(); !reflect.DeepEqual(got, want) {
		t.Errorf("options = %+v, want %+v", got, want)
	}
}

func TestCoreRequestAllowsRandomSeed(t *testing.T) {
	req := validCoreRequest()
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

func TestCoreRequestRejectsInvalidOptions(t *testing.T) {
	tests := []struct {
		name string
		edit func(*coreRequest)
	}{
		{"canvas too wide", func(r *coreRequest) { r.Width = 101 }},
		{"canvas too tall", func(r *coreRequest) { r.Height = 101 }},
		{"too many lattice cells", func(r *coreRequest) { r.Pitch = 0.001 }},
		{"wires too far apart", func(r *coreRequest) { r.MaxWireSpacing = 13 }},
		{"invalid base color", func(r *coreRequest) { r.BaseColor = "not a color!" }},
		{"invalid accent color", func(r *coreRequest) { r.AccentColor = "url(#x)" }},
		{"invalid grid color", func(r *coreRequest) { r.GridColor = "not a color!" }},
		{"invalid background", func(r *coreRequest) { r.Background = "rgb(0,0,0)" }},
		{"missing fixed seed", func(r *coreRequest) { r.Seed = " " }},
		{"invalid seed", func(r *coreRequest) { r.Seed = "seed" }},
		{"unknown orientation", func(r *coreRequest) { r.Orientation = "round" }},
		{"unknown layout", func(r *coreRequest) { r.Layout = "spiral" }},
		{"unknown shape", func(r *coreRequest) { r.Shape = "square" }},
		{"unknown fill", func(r *coreRequest) { r.Fill = "water" }},
		{"unknown rim", func(r *coreRequest) { r.Rim = "gold" }},
		{"symmetry of four", func(r *coreRequest) { r.Symmetry = 4 }},
		{"huge core", func(r *coreRequest) { r.MaxCoreSize = 0.9 }},
		{"tangle above one", func(r *coreRequest) { r.Tangle = 1.1 }},
		{"base glow opacity above one", func(r *coreRequest) { r.BaseGlowOpacity = 1.1 }},
		{"negative accent glow blur radius", func(r *coreRequest) { r.AccentGlowBlurRadius = -0.1 }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := validCoreRequest()
			tt.edit(&req)
			if _, err := req.options(); err == nil {
				t.Fatal("expected invalid request to be rejected")
			}
		})
	}
}

func TestHandleCoreGenerateRejectsUnknownJSONFields(t *testing.T) {
	request := httptest.NewRequest(http.MethodPost, "/api/core/generate", bytes.NewBufferString(`{"unexpected":true}`))
	response := httptest.NewRecorder()

	handleCoreGenerate(response, request)

	if response.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusBadRequest)
	}
}

// serveCore sends req to the generation handler with ctx as the request's
// context.
func serveCore(t *testing.T, ctx context.Context, req coreRequest) *httptest.ResponseRecorder {
	t.Helper()
	body, err := json.Marshal(req)
	if err != nil {
		t.Fatal(err)
	}
	request := httptest.NewRequest(http.MethodPost, "/api/core/generate", bytes.NewReader(body)).WithContext(ctx)
	response := httptest.NewRecorder()
	handleCoreGenerate(response, request)
	return response
}

func TestHandleCoreGenerateReturnsTheSeededSVG(t *testing.T) {
	slots := weblimit.NewSlots(1)
	setLimits(t, slots, weblimit.Timeout)

	response := serveCore(t, t.Context(), validCoreRequest())
	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d; body: %s", response.Code, http.StatusOK, response.Body)
	}
	var body generateResponse
	if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	options := core.DefaultOptions()
	options.Seed = new(int64(42))
	want, err := core.Generate(options)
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

func TestHandleCoreGenerateReportsATimeout(t *testing.T) {
	slots := weblimit.NewSlots(1)
	setLimits(t, slots, 0)

	response := serveCore(t, t.Context(), validCoreRequest())
	if response.Code != http.StatusGatewayTimeout {
		t.Errorf("status = %d, want %d; body: %s", response.Code, http.StatusGatewayTimeout, response.Body)
	}
	if len(slots) != 0 {
		t.Errorf("%d slots are still taken", len(slots))
	}
}
