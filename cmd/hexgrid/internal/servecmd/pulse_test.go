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
	"github.com/sector-f/hexgrid/generators/pulse"
	"github.com/sector-f/hexgrid/internal/weblimit"
)

func validPulseRequest() pulseRequest {
	request := defaultPulseRequest()
	request.Seed = "42"
	request.SeedSet = true
	return request
}

func TestPulseRequestMapsToOptions(t *testing.T) {
	req := pulseRequest{
		Options: pulse.Options{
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
			Emitters:      7,
			RingSpacing:   4,
			MinRings:      2,
			MaxRings:      20,
			AccentRings:   30,
			BaseLines:     2,
			AccentLines:   3,
			GapMargin:     2,
			Align:         true,
			JunctionScale: 0.35,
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

func TestEmptyPulseRequestDescribesDefaultOptions(t *testing.T) {
	req, err := decodePulseRequest(bytes.NewBufferString(`{}`))
	if err != nil {
		t.Fatal(err)
	}
	got, err := req.options()
	if err != nil {
		t.Fatal(err)
	}
	if want := pulse.DefaultOptions(); !reflect.DeepEqual(got, want) {
		t.Errorf("options = %+v, want %+v", got, want)
	}
}

func TestPulseRequestAllowsRandomSeed(t *testing.T) {
	req := validPulseRequest()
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

func TestPulseRequestRejectsInvalidOptions(t *testing.T) {
	tests := []struct {
		name string
		edit func(*pulseRequest)
	}{
		{"canvas too wide", func(r *pulseRequest) { r.Width = 101 }},
		{"canvas too tall", func(r *pulseRequest) { r.Height = 101 }},
		{"too many lattice cells", func(r *pulseRequest) { r.Pitch = 0.001 }},
		{"invalid base color", func(r *pulseRequest) { r.BaseColor = "not a color!" }},
		{"invalid accent color", func(r *pulseRequest) { r.AccentColor = "url(#x)" }},
		{"invalid grid color", func(r *pulseRequest) { r.GridColor = "not a color!" }},
		{"invalid background", func(r *pulseRequest) { r.Background = "rgb(0,0,0)" }},
		{"missing fixed seed", func(r *pulseRequest) { r.Seed = " " }},
		{"invalid seed", func(r *pulseRequest) { r.Seed = "seed" }},
		{"unknown orientation", func(r *pulseRequest) { r.Orientation = "round" }},
		{"too many emitters", func(r *pulseRequest) { r.Emitters = 13 }},
		{"ring spacing too small", func(r *pulseRequest) { r.RingSpacing = 1 }},
		{"inverted ring counts", func(r *pulseRequest) { r.MinRings, r.MaxRings = 8, 7 }},
		{"too many accent rings", func(r *pulseRequest) { r.AccentRings = 41 }},
		{"four accent lines", func(r *pulseRequest) { r.AccentLines = 4 }},
		{"large gap margin", func(r *pulseRequest) { r.GapMargin = 4 }},
		{"zero junction scale", func(r *pulseRequest) { r.JunctionScale = 0 }},
		{"junctions too small for the rings", func(r *pulseRequest) { r.JunctionScale = 0.2 }},
		{"bundle too wide", func(r *pulseRequest) { r.AccentLines, r.TraceSpacing = 3, 0.2 }},
		{"base glow opacity above one", func(r *pulseRequest) { r.BaseGlowOpacity = 1.1 }},
		{"negative accent glow blur radius", func(r *pulseRequest) { r.AccentGlowBlurRadius = -0.1 }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := validPulseRequest()
			tt.edit(&req)
			if _, err := req.options(); err == nil {
				t.Fatal("expected invalid request to be rejected")
			}
		})
	}
}

func TestHandlePulseGenerateRejectsUnknownJSONFields(t *testing.T) {
	request := httptest.NewRequest(http.MethodPost, "/api/pulse/generate", bytes.NewBufferString(`{"unexpected":true}`))
	response := httptest.NewRecorder()

	handlePulseGenerate(response, request)

	if response.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusBadRequest)
	}
}

// servePulse sends req to the generation handler with ctx as the request's
// context.
func servePulse(t *testing.T, ctx context.Context, req pulseRequest) *httptest.ResponseRecorder {
	t.Helper()
	body, err := json.Marshal(req)
	if err != nil {
		t.Fatal(err)
	}
	request := httptest.NewRequest(http.MethodPost, "/api/pulse/generate", bytes.NewReader(body)).WithContext(ctx)
	response := httptest.NewRecorder()
	handlePulseGenerate(response, request)
	return response
}

func TestHandlePulseGenerateReturnsTheSeededSVG(t *testing.T) {
	slots := weblimit.NewSlots(1)
	setLimits(t, slots, weblimit.Timeout)

	response := servePulse(t, t.Context(), validPulseRequest())
	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d; body: %s", response.Code, http.StatusOK, response.Body)
	}
	var body generateResponse
	if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	options := pulse.DefaultOptions()
	options.Seed = new(int64(42))
	want, err := pulse.Generate(options)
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

func TestHandlePulseGenerateReportsATimeout(t *testing.T) {
	slots := weblimit.NewSlots(1)
	setLimits(t, slots, 0)

	response := servePulse(t, t.Context(), validPulseRequest())
	if response.Code != http.StatusGatewayTimeout {
		t.Errorf("status = %d, want %d; body: %s", response.Code, http.StatusGatewayTimeout, response.Body)
	}
	if len(slots) != 0 {
		t.Errorf("%d slots are still taken", len(slots))
	}
}
