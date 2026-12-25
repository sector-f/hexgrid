package servecmd

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"

	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/generators/breakout"
	"github.com/sector-f/hexgrid/generators/genopts"
	"github.com/sector-f/hexgrid/internal/weblimit"
)

func validBreakoutRequest() breakoutRequest {
	request := defaultBreakoutRequest()
	request.Seed = "42"
	request.SeedSet = true
	return request
}

func TestBreakoutRequestMapsToOptions(t *testing.T) {
	req := breakoutRequest{
		Options: breakout.Options{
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
			MinChips:       3,
			MaxChips:       9,
			MinChipSize:    4,
			MaxChipSize:    5,
			ConnectorCount: 6,
			MinPadSpacing:  4,
			MaxPadSpacing:  7,
			PartShare:      0.3,
			Wander:         0.9,
			MaxTraceLines:  2,
			AccentShare:    0.6,
		},
		Seed:    " 42 ",
		SeedSet: true,
	}

	got, err := req.options()
	if err != nil {
		t.Fatal(err)
	}
	want := breakout.Options{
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
		MinChips:       3,
		MaxChips:       9,
		MinChipSize:    4,
		MaxChipSize:    5,
		ConnectorCount: 6,
		MinPadSpacing:  4,
		MaxPadSpacing:  7,
		PartShare:      0.3,
		Wander:         0.9,
		MaxTraceLines:  2,
		AccentShare:    0.6,
		Seed:           new(int64(42)),
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("options = %+v, want %+v", got, want)
	}
}

func TestBreakoutRequestKeepsShortTrees(t *testing.T) {
	want := breakout.DefaultOptions()
	want.Reach, want.CenterChip, want.FilledChips, want.RingCount, want.Scatter = 1.3, true, true, 4, 0.6
	want.Seed = new(int64(5))
	body, err := json.Marshal(newBreakoutRequest(want))
	if err != nil {
		t.Fatal(err)
	}
	request, err := decodeBreakoutRequest(bytes.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	if got, err := request.options(); err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("options = %+v (error %v), want %+v", got, err, want)
	}
}

func TestEmptyBreakoutRequestDescribesDefaultOptions(t *testing.T) {
	req, err := decodeBreakoutRequest(bytes.NewBufferString(`{}`))
	if err != nil {
		t.Fatal(err)
	}
	got, err := req.options()
	if err != nil {
		t.Fatal(err)
	}
	if want := breakout.DefaultOptions(); !reflect.DeepEqual(got, want) {
		t.Errorf("options = %+v, want %+v", got, want)
	}
}

func TestBreakoutRequestAllowsRandomSeed(t *testing.T) {
	req := validBreakoutRequest()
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

func TestBreakoutRequestRejectsInvalidOptions(t *testing.T) {
	tests := []struct {
		name string
		edit func(*breakoutRequest)
	}{
		{"canvas too wide", func(r *breakoutRequest) { r.Width = 101 }},
		{"canvas too tall", func(r *breakoutRequest) { r.Height = 101 }},
		{"too many lattice cells", func(r *breakoutRequest) { r.Pitch = 0.001 }},
		{"too many chips", func(r *breakoutRequest) { r.MaxChips = 101 }},
		{"invalid base color", func(r *breakoutRequest) { r.BaseColor = "not a color!" }},
		{"invalid accent color", func(r *breakoutRequest) { r.AccentColor = "url(#x)" }},
		{"invalid grid color", func(r *breakoutRequest) { r.GridColor = "not a color!" }},
		{"invalid background", func(r *breakoutRequest) { r.Background = "rgb(0,0,0)" }},
		{"missing fixed seed", func(r *breakoutRequest) { r.Seed = " " }},
		{"invalid seed", func(r *breakoutRequest) { r.Seed = "seed" }},
		{"unknown orientation", func(r *breakoutRequest) { r.Orientation = "round" }},
		{"no chips", func(r *breakoutRequest) { r.MinChips = 0 }},
		{"huge chips", func(r *breakoutRequest) { r.MaxChipSize = 31 }},
		{"too many connectors", func(r *breakoutRequest) { r.ConnectorCount = 51 }},
		{"pads too close", func(r *breakoutRequest) { r.MinPadSpacing = 2 }},
		{"wander above one", func(r *breakoutRequest) { r.Wander = 1.1 }},
		{"too many lines", func(r *breakoutRequest) { r.MaxTraceLines = 6 }},
		{"bundles too wide", func(r *breakoutRequest) { r.TraceSpacing = 0.2 }},
		{"base glow opacity above one", func(r *breakoutRequest) { r.BaseGlowOpacity = 1.1 }},
		{"negative accent glow blur radius", func(r *breakoutRequest) { r.AccentGlowBlurRadius = -0.1 }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := validBreakoutRequest()
			tt.edit(&req)
			if _, err := req.options(); err == nil {
				t.Fatal("expected invalid request to be rejected")
			}
		})
	}
}

func TestHandleBreakoutGenerateRejectsUnknownJSONFields(t *testing.T) {
	request := httptest.NewRequest(http.MethodPost, "/api/breakout/generate", bytes.NewBufferString(`{"unexpected":true}`))
	response := httptest.NewRecorder()

	handleBreakoutGenerate(response, request)

	if response.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusBadRequest)
	}
}

// serveBreakout sends req to the generation handler with ctx as the request's
// context.
func serveBreakout(t *testing.T, ctx context.Context, req breakoutRequest) *httptest.ResponseRecorder {
	t.Helper()
	body, err := json.Marshal(req)
	if err != nil {
		t.Fatal(err)
	}
	request := httptest.NewRequest(http.MethodPost, "/api/breakout/generate", bytes.NewReader(body)).WithContext(ctx)
	response := httptest.NewRecorder()
	handleBreakoutGenerate(response, request)
	return response
}

func TestHandleBreakoutGenerateReturnsTheSeededSVG(t *testing.T) {
	slots := weblimit.NewSlots(1)
	setLimits(t, slots, weblimit.Timeout)

	response := serveBreakout(t, t.Context(), validBreakoutRequest())
	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d; body: %s", response.Code, http.StatusOK, response.Body)
	}
	var body generateResponse
	if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	options := breakout.DefaultOptions()
	options.Seed = new(int64(42))
	want, err := breakout.Generate(options)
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

func TestHandleBreakoutGenerateReportsATimeout(t *testing.T) {
	slots := weblimit.NewSlots(1)
	setLimits(t, slots, 0)

	response := serveBreakout(t, t.Context(), validBreakoutRequest())
	if response.Code != http.StatusGatewayTimeout {
		t.Errorf("status = %d, want %d; body: %s", response.Code, http.StatusGatewayTimeout, response.Body)
	}
	if len(slots) != 0 {
		t.Errorf("%d slots are still taken", len(slots))
	}
}

// TestEditorKeepsShortTrees checks that the editor draws a board with short trees the
// same way. The rings, the cells, and the chips share positions, and a trace that ended
// at the wrong one would have another length in the frame.
func TestEditorKeepsShortTrees(t *testing.T) {
	for _, seed := range []string{"1", "2", "3", "4"} {
		generated := postJSON[generateResponse](t, "/api/breakout/generate", `{"Seed": "`+seed+`", "SeedSet": true, "Frame": "schematic",
			"Reach": 0.3, "FilledChips": true, "RingCount": 4, "Scatter": 0.5, "MaxChipSize": 9, "AccentShare": 0.4}`)
		metadata, err := hexgrid.ReadGenerationMetadata([]byte(generated.SVG))
		if err != nil {
			t.Fatal(err)
		}
		body, err := json.Marshal(metadata)
		if err != nil {
			t.Fatal(err)
		}
		layout := postJSON[editorImportResponse](t, "/api/editor/import", string(body)).Layout
		if response := renderLayout(t, layout); !reflect.DeepEqual(response.Frame, generated.Frame) || len(response.Notices) != 0 {
			t.Errorf("seed %s: the editor shows %+v and %q, want %+v", seed, response.Frame, response.Notices, generated.Frame)
		}
	}
}
