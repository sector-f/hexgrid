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
	"github.com/sector-f/hexgrid/generators/stack"
	"github.com/sector-f/hexgrid/internal/weblimit"
)

func validStackRequest() stackRequest {
	request := defaultStackRequest()
	request.Seed = "42"
	request.SeedSet = true
	return request
}

func TestStackRequestMapsToOptions(t *testing.T) {
	req := stackRequest{
		Options: stack.Options{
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
			Structure:       "stairs",
			LayerCount:      7,
			LinkCount:       3,
			ProcessorWeight: 1,
			MemoryWeight:    2,
			BlockWeight:     3,
			HeatWeight:      4,
			RibbonWeight:    5,
			MeshWeight:      6,
			RoutingWeight:   7,
		},
		Seed:    " 42 ",
		SeedSet: true,
	}

	got, err := req.options()
	if err != nil {
		t.Fatal(err)
	}
	want := stack.Options{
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
		Structure:       "stairs",
		LayerCount:      7,
		LinkCount:       3,
		ProcessorWeight: 1,
		MemoryWeight:    2,
		BlockWeight:     3,
		HeatWeight:      4,
		RibbonWeight:    5,
		MeshWeight:      6,
		RoutingWeight:   7,
		Seed:            new(int64(42)),
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("options = %+v, want %+v", got, want)
	}
}

func TestEmptyStackRequestDescribesDefaultOptions(t *testing.T) {
	req, err := decodeStackRequest(bytes.NewBufferString(`{}`))
	if err != nil {
		t.Fatal(err)
	}
	got, err := req.options()
	if err != nil {
		t.Fatal(err)
	}
	if want := stack.DefaultOptions(); !reflect.DeepEqual(got, want) {
		t.Errorf("options = %+v, want %+v", got, want)
	}
}

func TestStackRequestAllowsRandomSeed(t *testing.T) {
	req := validStackRequest()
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

func TestStackRequestRejectsInvalidOptions(t *testing.T) {
	tests := []struct {
		name string
		edit func(*stackRequest)
	}{
		{"canvas too wide", func(r *stackRequest) { r.Width = 101 }},
		{"canvas too tall", func(r *stackRequest) { r.Height = 101 }},
		{"too many lattice cells", func(r *stackRequest) { r.Pitch = 0.001 }},
		{"too many layers", func(r *stackRequest) { r.LayerCount = 13 }},
		{"invalid base color", func(r *stackRequest) { r.BaseColor = "not a color!" }},
		{"invalid accent color", func(r *stackRequest) { r.AccentColor = "url(#x)" }},
		{"invalid grid color", func(r *stackRequest) { r.GridColor = "not a color!" }},
		{"invalid background", func(r *stackRequest) { r.Background = "rgb(0,0,0)" }},
		{"missing fixed seed", func(r *stackRequest) { r.Seed = " " }},
		{"invalid seed", func(r *stackRequest) { r.Seed = "seed" }},
		{"pointy orientation", func(r *stackRequest) { r.Orientation = "pointy" }},
		{"one layer", func(r *stackRequest) { r.LayerCount = 1 }},
		{"too many links", func(r *stackRequest) { r.LinkCount = 101 }},
		{"unknown structure", func(r *stackRequest) { r.Structure = "heap" }},
		{"all weights zero", func(r *stackRequest) {
			r.ProcessorWeight, r.MemoryWeight, r.BlockWeight = 0, 0, 0
			r.HeatWeight, r.RibbonWeight, r.MeshWeight, r.RoutingWeight = 0, 0, 0, 0
		}},
		{"weight too large", func(r *stackRequest) { r.HeatWeight = 1001 }},
		{"traces too wide", func(r *stackRequest) { r.TraceStrokeWidth = 0.05 }},
		{"base glow opacity above one", func(r *stackRequest) { r.BaseGlowOpacity = 1.1 }},
		{"negative accent glow blur radius", func(r *stackRequest) { r.AccentGlowBlurRadius = -0.1 }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := validStackRequest()
			tt.edit(&req)
			if _, err := req.options(); err == nil {
				t.Fatal("expected invalid request to be rejected")
			}
		})
	}
}

func TestHandleStackGenerateRejectsUnknownJSONFields(t *testing.T) {
	request := httptest.NewRequest(http.MethodPost, "/api/stack/generate", bytes.NewBufferString(`{"unexpected":true}`))
	response := httptest.NewRecorder()

	handleStackGenerate(response, request)

	if response.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusBadRequest)
	}
}

// serveStack sends req to the generation handler with ctx as the request's
// context.
func serveStack(t *testing.T, ctx context.Context, req stackRequest) *httptest.ResponseRecorder {
	t.Helper()
	body, err := json.Marshal(req)
	if err != nil {
		t.Fatal(err)
	}
	request := httptest.NewRequest(http.MethodPost, "/api/stack/generate", bytes.NewReader(body)).WithContext(ctx)
	response := httptest.NewRecorder()
	handleStackGenerate(response, request)
	return response
}

func TestHandleStackGenerateReturnsTheSeededSVG(t *testing.T) {
	slots := weblimit.NewSlots(1)
	setLimits(t, slots, weblimit.Timeout)

	response := serveStack(t, t.Context(), validStackRequest())
	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d; body: %s", response.Code, http.StatusOK, response.Body)
	}
	var body generateResponse
	if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	options := stack.DefaultOptions()
	options.Seed = new(int64(42))
	want, err := stack.Generate(options)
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

func TestHandleStackGenerateReportsATimeout(t *testing.T) {
	slots := weblimit.NewSlots(1)
	setLimits(t, slots, 0)

	response := serveStack(t, t.Context(), validStackRequest())
	if response.Code != http.StatusGatewayTimeout {
		t.Errorf("status = %d, want %d; body: %s", response.Code, http.StatusGatewayTimeout, response.Body)
	}
	if len(slots) != 0 {
		t.Errorf("%d slots are still taken", len(slots))
	}
}
