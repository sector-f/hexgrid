package servecmd

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"

	"github.com/sector-f/hexgrid/generators/console"
	"github.com/sector-f/hexgrid/generators/genopts"
	"github.com/sector-f/hexgrid/internal/weblimit"
)

func validConsoleRequest() consoleRequest {
	request := defaultConsoleRequest()
	request.Seed = "42"
	request.SeedSet = true
	return request
}

func TestConsoleRequestMapsToOptions(t *testing.T) {
	req := consoleRequest{
		Options: console.Options{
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
			Arrangement:       "core",
			PanelCount:        14,
			Gap:               5,
			Wiring:            "all",
			RibbonLines:       4,
			MainDisplay:       "radar",
			MinAccentShare:    0.2,
			MaxAccentShare:    0.4,
			MinUnpoweredShare: 0.1,
			MaxUnpoweredShare: 0.3,
			ButtonWeight:      1,
			KeypadWeight:      2,
			LampWeight:        3,
			MeterWeight:       4,
			BarWeight:         5,
			SliderWeight:      6,
			ScopeWeight:       7,
			RadarWeight:       8,
			DiagramWeight:     9,
			LogWeight:         10,
			VentWeight:        11,
			PatchWeight:       12,
			Labels:            true,
			LabelFont:         "monospace",
			LabelFontSize:     8,
		},
		Seed:    " 42 ",
		SeedSet: true,
	}

	got, err := req.options()
	if err != nil {
		t.Fatal(err)
	}
	want := console.Options{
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
		Arrangement:       "core",
		PanelCount:        14,
		Gap:               5,
		Wiring:            "all",
		RibbonLines:       4,
		MainDisplay:       "radar",
		MinAccentShare:    0.2,
		MaxAccentShare:    0.4,
		MinUnpoweredShare: 0.1,
		MaxUnpoweredShare: 0.3,
		ButtonWeight:      1,
		KeypadWeight:      2,
		LampWeight:        3,
		MeterWeight:       4,
		BarWeight:         5,
		SliderWeight:      6,
		ScopeWeight:       7,
		RadarWeight:       8,
		DiagramWeight:     9,
		LogWeight:         10,
		VentWeight:        11,
		PatchWeight:       12,
		Labels:            true,
		LabelFont:         "monospace",
		LabelFontSize:     8,
		Seed:              new(int64(42)),
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("options = %+v, want %+v", got, want)
	}
}

func TestEmptyConsoleRequestDescribesDefaultOptions(t *testing.T) {
	req, err := decodeConsoleRequest(bytes.NewBufferString(`{}`))
	if err != nil {
		t.Fatal(err)
	}
	got, err := req.options()
	if err != nil {
		t.Fatal(err)
	}
	if want := console.DefaultOptions(); !reflect.DeepEqual(got, want) {
		t.Errorf("options = %+v, want %+v", got, want)
	}
}

func TestConsoleRequestAllowsRandomSeed(t *testing.T) {
	req := validConsoleRequest()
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

func TestConsoleRequestRejectsInvalidOptions(t *testing.T) {
	tests := []struct {
		name string
		edit func(*consoleRequest)
	}{
		{"canvas too wide", func(r *consoleRequest) { r.Width = 101 }},
		{"canvas too tall", func(r *consoleRequest) { r.Height = 101 }},
		{"too many lattice cells", func(r *consoleRequest) { r.Pitch = 0.001 }},
		{"too many panels", func(r *consoleRequest) { r.PanelCount = maxWebPanelCount + 1 }},
		{"invalid base color", func(r *consoleRequest) { r.BaseColor = "not a color!" }},
		{"invalid accent color", func(r *consoleRequest) { r.AccentColor = "url(#x)" }},
		{"invalid grid color", func(r *consoleRequest) { r.GridColor = "not a color!" }},
		{"invalid background", func(r *consoleRequest) { r.Background = "rgb(0,0,0)" }},
		{"missing fixed seed", func(r *consoleRequest) { r.Seed = " " }},
		{"invalid seed", func(r *consoleRequest) { r.Seed = "seed" }},
		{"flat orientation", func(r *consoleRequest) { r.Orientation = "flat" }},
		{"no panels", func(r *consoleRequest) { r.PanelCount = 0 }},
		{"unknown arrangement", func(r *consoleRequest) { r.Arrangement = "desk" }},
		{"unknown wiring", func(r *consoleRequest) { r.Wiring = "" }},
		{"inverted accent shares", func(r *consoleRequest) { r.MinAccentShare, r.MaxAccentShare = 0.5, 0.4 }},
		{"weight too large", func(r *consoleRequest) { r.LogWeight = 1001 }},
		{"bundles too wide", func(r *consoleRequest) { r.TraceSpacing = 0.2 }},
		{"base glow opacity above one", func(r *consoleRequest) { r.BaseGlowOpacity = 1.1 }},
		{"negative accent glow blur radius", func(r *consoleRequest) { r.AccentGlowBlurRadius = -0.1 }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := validConsoleRequest()
			tt.edit(&req)
			if _, err := req.options(); err == nil {
				t.Fatal("expected invalid request to be rejected")
			}
		})
	}
}

func TestHandleConsoleGenerateRejectsUnknownJSONFields(t *testing.T) {
	request := httptest.NewRequest(http.MethodPost, "/api/console/generate", bytes.NewBufferString(`{"unexpected":true}`))
	response := httptest.NewRecorder()

	handleConsoleGenerate(response, request)

	if response.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusBadRequest)
	}
}

// serveConsole sends req to the generation handler with ctx as the request's
// context.
func serveConsole(t *testing.T, ctx context.Context, req consoleRequest) *httptest.ResponseRecorder {
	t.Helper()
	body, err := json.Marshal(req)
	if err != nil {
		t.Fatal(err)
	}
	request := httptest.NewRequest(http.MethodPost, "/api/console/generate", bytes.NewReader(body)).WithContext(ctx)
	response := httptest.NewRecorder()
	handleConsoleGenerate(response, request)
	return response
}

func TestHandleConsoleGenerateReturnsTheSeededSVG(t *testing.T) {
	slots := weblimit.NewSlots(1)
	setLimits(t, slots, weblimit.Timeout)

	response := serveConsole(t, t.Context(), validConsoleRequest())
	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d; body: %s", response.Code, http.StatusOK, response.Body)
	}
	var body generateResponse
	if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	options := console.DefaultOptions()
	options.Seed = new(int64(42))
	want, err := console.Generate(options)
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

func TestHandleConsoleGenerateReportsATimeout(t *testing.T) {
	slots := weblimit.NewSlots(1)
	setLimits(t, slots, 0)

	response := serveConsole(t, t.Context(), validConsoleRequest())
	if response.Code != http.StatusGatewayTimeout {
		t.Errorf("status = %d, want %d; body: %s", response.Code, http.StatusGatewayTimeout, response.Body)
	}
	if len(slots) != 0 {
		t.Errorf("%d slots are still taken", len(slots))
	}
}
