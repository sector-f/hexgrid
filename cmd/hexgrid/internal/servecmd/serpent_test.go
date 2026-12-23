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
	"github.com/sector-f/hexgrid/generators/serpent"
	"github.com/sector-f/hexgrid/internal/weblimit"
)

func validSerpentRequest() serpentRequest {
	request := defaultSerpentRequest()
	request.Seed = "42"
	request.SeedSet = true
	return request
}

func TestSerpentRequestMapsToOptions(t *testing.T) {
	req := serpentRequest{
		Options: serpent.Options{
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
			Pose:       "loop",
			Head:       "wyrm",
			Skin:       "lights",
			Legs:       6,
			Pearl:      true,
			CloudCover: 0.3,
			CloudStyle: "stripes",
		},
		Seed:    " 42 ",
		SeedSet: true,
	}

	got, err := req.options()
	if err != nil {
		t.Fatal(err)
	}
	want := serpent.Options{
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
		Pose:       "loop",
		Head:       "wyrm",
		Skin:       "lights",
		Legs:       6,
		Pearl:      true,
		CloudCover: 0.3,
		CloudStyle: "stripes",
		Seed:       new(int64(42)),
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("options = %+v, want %+v", got, want)
	}
}

func TestEmptySerpentRequestDescribesDefaultOptions(t *testing.T) {
	req, err := decodeSerpentRequest(bytes.NewBufferString(`{}`))
	if err != nil {
		t.Fatal(err)
	}
	got, err := req.options()
	if err != nil {
		t.Fatal(err)
	}
	if want := serpent.DefaultOptions(); !reflect.DeepEqual(got, want) {
		t.Errorf("options = %+v, want %+v", got, want)
	}
}

func TestSerpentRequestAllowsRandomSeed(t *testing.T) {
	req := validSerpentRequest()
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

func TestSerpentRequestRejectsInvalidOptions(t *testing.T) {
	tests := []struct {
		name string
		edit func(*serpentRequest)
	}{
		{"canvas too wide", func(r *serpentRequest) { r.Width = 101 }},
		{"canvas too tall", func(r *serpentRequest) { r.Height = 101 }},
		{"too many lattice cells", func(r *serpentRequest) { r.Pitch = 0.001 }},
		{"too many legs", func(r *serpentRequest) { r.Legs = 9 }},
		{"invalid base color", func(r *serpentRequest) { r.BaseColor = "not a color!" }},
		{"invalid accent color", func(r *serpentRequest) { r.AccentColor = "url(#x)" }},
		{"invalid grid color", func(r *serpentRequest) { r.GridColor = "not a color!" }},
		{"invalid background", func(r *serpentRequest) { r.Background = "rgb(0,0,0)" }},
		{"missing fixed seed", func(r *serpentRequest) { r.Seed = " " }},
		{"invalid seed", func(r *serpentRequest) { r.Seed = "seed" }},
		{"unknown orientation", func(r *serpentRequest) { r.Orientation = "round" }},
		{"unknown pose", func(r *serpentRequest) { r.Pose = "asleep" }},
		{"unknown head", func(r *serpentRequest) { r.Head = "cat" }},
		{"unknown skin", func(r *serpentRequest) { r.Skin = "fur" }},
		{"unknown cloud style", func(r *serpentRequest) { r.CloudStyle = "rain" }},
		{"cloud cover above one", func(r *serpentRequest) { r.CloudCover = 1.1 }},
		{"base glow opacity above one", func(r *serpentRequest) { r.BaseGlowOpacity = 1.1 }},
		{"negative accent glow blur radius", func(r *serpentRequest) { r.AccentGlowBlurRadius = -0.1 }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := validSerpentRequest()
			tt.edit(&req)
			if _, err := req.options(); err == nil {
				t.Fatal("expected invalid request to be rejected")
			}
		})
	}
}

func TestHandleSerpentGenerateRejectsUnknownJSONFields(t *testing.T) {
	request := httptest.NewRequest(http.MethodPost, "/api/serpent/generate", bytes.NewBufferString(`{"unexpected":true}`))
	response := httptest.NewRecorder()

	handleSerpentGenerate(response, request)

	if response.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusBadRequest)
	}
}

// serveSerpent sends req to the generation handler with ctx as the request's
// context.
func serveSerpent(t *testing.T, ctx context.Context, req serpentRequest) *httptest.ResponseRecorder {
	t.Helper()
	body, err := json.Marshal(req)
	if err != nil {
		t.Fatal(err)
	}
	request := httptest.NewRequest(http.MethodPost, "/api/serpent/generate", bytes.NewReader(body)).WithContext(ctx)
	response := httptest.NewRecorder()
	handleSerpentGenerate(response, request)
	return response
}

func TestHandleSerpentGenerateReturnsTheSeededSVG(t *testing.T) {
	slots := weblimit.NewSlots(1)
	setLimits(t, slots, weblimit.Timeout)

	response := serveSerpent(t, t.Context(), validSerpentRequest())
	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d; body: %s", response.Code, http.StatusOK, response.Body)
	}
	var body generateResponse
	if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	options := serpent.DefaultOptions()
	options.Seed = new(int64(42))
	want, err := serpent.Generate(options)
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

func TestHandleSerpentGenerateReportsATimeout(t *testing.T) {
	slots := weblimit.NewSlots(1)
	setLimits(t, slots, 0)

	response := serveSerpent(t, t.Context(), validSerpentRequest())
	if response.Code != http.StatusGatewayTimeout {
		t.Errorf("status = %d, want %d; body: %s", response.Code, http.StatusGatewayTimeout, response.Body)
	}
	if len(slots) != 0 {
		t.Errorf("%d slots are still taken", len(slots))
	}
}
