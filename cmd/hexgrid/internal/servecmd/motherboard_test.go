package servecmd

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"

	"github.com/sector-f/hexgrid/generators/genopts"
	"github.com/sector-f/hexgrid/generators/motherboard"
	"github.com/sector-f/hexgrid/internal/weblimit"
)

func validMotherboardRequest() motherboardRequest {
	request := defaultMotherboardRequest()
	request.Seed = "42"
	request.SeedSet = true
	return request
}

func TestMotherboardRequestMapsToOptions(t *testing.T) {
	req := motherboardRequest{
		Options: motherboard.Options{
			Canvas: genopts.Canvas{
				Width:       12,
				Height:      9,
				Orientation: "pointy",
				Background:  "#0b0b16",
			},
			Palette: genopts.Palette{
				BaseColor:            "#123456",
				AccentColor:          "#abcdef",
				BaseGlow:             true,
				BaseGlowBlurRadius:   0.04,
				BaseGlowOpacity:      0.3,
				AccentGlow:           false,
				AccentGlowBlurRadius: 0.07,
				AccentGlowOpacity:    0.8,
			},
			Lattice: genopts.Lattice{
				Pitch:                       0.2,
				ComponentStrokeWidth:        0.01,
				ComponentMiddleHexagonScale: 0.65,
				ComponentInnerHexagonScale:  0.3,
				TraceStrokeWidth:            0.008,
				TraceSpacing:                0.02,
				NodeRadius:                  0.012,
				TerminalStyle:               "solid",
			},
			BackgroundGrid: genopts.BackgroundGrid{
				ShowBackgroundGrid: true,
				GridColor:          " #fedcba ",
				GridStrokeWidth:    0.004,
				GridScale:          0.8,
			},
			ClusterCount:              9,
			MinComponentsPerCluster:   4,
			MaxComponentsPerCluster:   7,
			MinPowerSourcesPerCluster: 0,
			MaxPowerSourcesPerCluster: 2,
			TopPowerSourceCount:       12,
			BottomPowerSourceCount:    9,
			SeparatePowerSources:      false,
			Connections:               20,
			InterClusterTraces:        6,
			MaxParallel:               2,
			ComponentMinSize:          0.3,
			ComponentMaxSize:          0.4,
			PowerSourceSize:           0.45,
			ClusterHueVariation:       25,
			FillerDensity:             0.4,
			FillerMaxLines:            2,
			FillerViaSize:             0.25,
			FillerColor:               "#00ff88",
			FillerHueVariation:        20,
		},
		Seed:    " 42 ",
		SeedSet: true,
	}

	got, err := req.options()
	if err != nil {
		t.Fatal(err)
	}
	want := req.Options
	want.GridColor = "#fedcba"
	want.Seed = new(int64(42))
	if !reflect.DeepEqual(got, want) {
		t.Errorf("options = %+v, want %+v", got, want)
	}
}

func TestEmptyMotherboardRequestDescribesDefaultOptions(t *testing.T) {
	req, err := decodeMotherboardRequest(bytes.NewBufferString(`{}`))
	if err != nil {
		t.Fatal(err)
	}
	got, err := req.options()
	if err != nil {
		t.Fatal(err)
	}
	if want := motherboard.DefaultOptions(); !reflect.DeepEqual(got, want) {
		t.Errorf("options = %+v, want %+v", got, want)
	}
}

func TestMotherboardRequestAllowsRandomSeed(t *testing.T) {
	req := validMotherboardRequest()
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

func TestMotherboardRequestRejectsInvalidOptions(t *testing.T) {
	tests := []struct {
		name string
		edit func(*motherboardRequest)
	}{
		{"canvas too wide", func(r *motherboardRequest) { r.Width = 101 }},
		{"canvas too tall", func(r *motherboardRequest) { r.Height = 101 }},
		{"too many lattice cells", func(r *motherboardRequest) { r.Pitch = 0.001 }},
		{"invalid base color", func(r *motherboardRequest) { r.BaseColor = "not a color!" }},
		{"invalid accent color", func(r *motherboardRequest) { r.AccentColor = "url(#x)" }},
		{"invalid grid color", func(r *motherboardRequest) { r.GridColor = "not a color!" }},
		{"invalid background", func(r *motherboardRequest) { r.Background = "rgb(0,0,0)" }},
		{"missing fixed seed", func(r *motherboardRequest) { r.Seed = " " }},
		{"invalid seed", func(r *motherboardRequest) { r.Seed = "seed" }},
		{"flat orientation", func(r *motherboardRequest) { r.Orientation = "flat" }},
		{"zero clusters", func(r *motherboardRequest) { r.ClusterCount = 0 }},
		{"inverted component counts", func(r *motherboardRequest) { r.MinComponentsPerCluster, r.MaxComponentsPerCluster = 20, 10 }},
		{"inverted feed counts", func(r *motherboardRequest) { r.MinPowerSourcesPerCluster, r.MaxPowerSourcesPerCluster = 2, 1 }},
		{"too many contacts", func(r *motherboardRequest) { r.TopPowerSourceCount = 1000 }},
		{"negative connections", func(r *motherboardRequest) { r.Connections = -1 }},
		{"negative inter-cluster traces", func(r *motherboardRequest) { r.InterClusterTraces = -1 }},
		{"zero component size", func(r *motherboardRequest) { r.ComponentMinSize = 0 }},
		{"negative hue variation", func(r *motherboardRequest) { r.ClusterHueVariation = -1 }},
		{"invalid filler color", func(r *motherboardRequest) { r.FillerColor = "url(#x)" }},
		{"filler density above 1", func(r *motherboardRequest) { r.FillerDensity = 2 }},
		{"base glow opacity above one", func(r *motherboardRequest) { r.BaseGlowOpacity = 1.1 }},
		{"negative accent glow blur radius", func(r *motherboardRequest) { r.AccentGlowBlurRadius = -0.1 }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := validMotherboardRequest()
			tt.edit(&req)
			if _, err := req.options(); err == nil {
				t.Fatal("expected invalid request to be rejected")
			}
		})
	}
}

func TestHandleMotherboardGenerateRejectsUnknownJSONFields(t *testing.T) {
	request := httptest.NewRequest(http.MethodPost, "/api/motherboard/generate", bytes.NewBufferString(`{"unexpected":true}`))
	response := httptest.NewRecorder()

	handleMotherboardGenerate(response, request)

	if response.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusBadRequest)
	}
}

// serveMotherboard sends req to the generation handler with ctx as the request's
// context.
func serveMotherboard(t *testing.T, ctx context.Context, req motherboardRequest) *httptest.ResponseRecorder {
	t.Helper()
	body, err := json.Marshal(req)
	if err != nil {
		t.Fatal(err)
	}
	request := httptest.NewRequest(http.MethodPost, "/api/motherboard/generate", bytes.NewReader(body)).WithContext(ctx)
	response := httptest.NewRecorder()
	handleMotherboardGenerate(response, request)
	return response
}

func TestHandleMotherboardGenerateReturnsTheSeededSVG(t *testing.T) {
	slots := weblimit.NewSlots(1)
	setLimits(t, slots, weblimit.Timeout)

	response := serveMotherboard(t, t.Context(), validMotherboardRequest())
	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d; body: %s", response.Code, http.StatusOK, response.Body)
	}
	var body generateResponse
	if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	options := motherboard.DefaultOptions()
	options.Seed = new(int64(42))
	want, err := motherboard.Generate(options)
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

func TestHandleMotherboardGenerateReportsATimeout(t *testing.T) {
	slots := weblimit.NewSlots(1)
	setLimits(t, slots, 0)

	response := serveMotherboard(t, t.Context(), validMotherboardRequest())
	if response.Code != http.StatusGatewayTimeout {
		t.Errorf("status = %d, want %d; body: %s", response.Code, http.StatusGatewayTimeout, response.Body)
	}
	if len(slots) != 0 {
		t.Errorf("%d slots are still taken", len(slots))
	}
}
