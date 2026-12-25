package servecmd

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"regexp"
	"testing"

	"github.com/sector-f/hexgrid/generators/genopts"
	"github.com/sector-f/hexgrid/generators/rupture"
	"github.com/sector-f/hexgrid/internal/weblimit"
)

func validRuptureRequest() ruptureRequest {
	request := defaultRuptureRequest()
	request.Seed = "42"
	request.SeedSet = true
	return request
}

func TestRuptureRequestMapsToOptions(t *testing.T) {
	req := ruptureRequest{
		Options: rupture.Options{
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
			SecondColor:    "#00ff00",
			Kind:           "tear",
			Count:          3,
			Size:           0.6,
			MinLineSpacing: 3,
			MaxLineSpacing: 8,
			SecondShare:    0.4,
			Splinters:      0.2,
			Light:          rupture.Light{Lines: 0.9, Cores: 0.4},
		},
		Seed:    " 42 ",
		SeedSet: true,
	}

	got, err := req.options()
	if err != nil {
		t.Fatal(err)
	}
	want := rupture.Options{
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
		SecondColor:    "#00ff00",
		Kind:           "tear",
		Count:          3,
		Size:           0.6,
		MinLineSpacing: 3,
		MaxLineSpacing: 8,
		SecondShare:    0.4,
		Splinters:      0.2,
		Light:          rupture.Light{Lines: 0.9, Cores: 0.4},
		Seed:           new(int64(42)),
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("options = %+v, want %+v", got, want)
	}
}

func TestEmptyRuptureRequestDescribesDefaultOptions(t *testing.T) {
	req, err := decodeRuptureRequest(bytes.NewBufferString(`{}`))
	if err != nil {
		t.Fatal(err)
	}
	got, err := req.options()
	if err != nil {
		t.Fatal(err)
	}
	if want := rupture.DefaultOptions(); !reflect.DeepEqual(got, want) {
		t.Errorf("options = %+v, want %+v", got, want)
	}
}

func TestRuptureRequestAllowsRandomSeed(t *testing.T) {
	req := validRuptureRequest()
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

func TestRuptureRequestRejectsInvalidOptions(t *testing.T) {
	tests := []struct {
		name string
		edit func(*ruptureRequest)
	}{
		{"canvas too wide", func(r *ruptureRequest) { r.Width = 101 }},
		{"canvas too tall", func(r *ruptureRequest) { r.Height = 101 }},
		{"too many lattice cells", func(r *ruptureRequest) { r.Pitch = 0.001 }},
		{"invalid base color", func(r *ruptureRequest) { r.BaseColor = "not a color!" }},
		{"invalid accent color", func(r *ruptureRequest) { r.AccentColor = "url(#x)" }},
		{"invalid grid color", func(r *ruptureRequest) { r.GridColor = "not a color!" }},
		{"invalid background", func(r *ruptureRequest) { r.Background = "rgb(0,0,0)" }},
		{"missing fixed seed", func(r *ruptureRequest) { r.Seed = " " }},
		{"invalid seed", func(r *ruptureRequest) { r.Seed = "seed" }},
		{"unknown orientation", func(r *ruptureRequest) { r.Orientation = "round" }},
		{"unknown kind", func(r *ruptureRequest) { r.Kind = "crack" }},
		{"too many ruptures", func(r *ruptureRequest) { r.Count = 9 }},
		{"huge ruptures", func(r *ruptureRequest) { r.Size = 1.1 }},
		{"lines too close", func(r *ruptureRequest) { r.MinLineSpacing = 1 }},
		{"second share above one", func(r *ruptureRequest) { r.SecondShare = 1.1 }},
		{"negative splinters", func(r *ruptureRequest) { r.Splinters = -0.1 }},
		{"invalid second color", func(r *ruptureRequest) { r.SecondColor = "url(#x)" }},
		{"empty second color", func(r *ruptureRequest) { r.SecondColor = "" }},
		{"light above one", func(r *ruptureRequest) { r.Light.Lines = 1.1 }},
		{"traces too wide", func(r *ruptureRequest) { r.TraceStrokeWidth = 0.05 }},
		{"base glow opacity above one", func(r *ruptureRequest) { r.BaseGlowOpacity = 1.1 }},
		{"negative accent glow blur radius", func(r *ruptureRequest) { r.AccentGlowBlurRadius = -0.1 }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := validRuptureRequest()
			tt.edit(&req)
			if _, err := req.options(); err == nil {
				t.Fatal("expected invalid request to be rejected")
			}
		})
	}
}

func TestHandleRuptureGenerateRejectsUnknownJSONFields(t *testing.T) {
	request := httptest.NewRequest(http.MethodPost, "/api/rupture/generate", bytes.NewBufferString(`{"unexpected":true}`))
	response := httptest.NewRecorder()

	handleRuptureGenerate(response, request)

	if response.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusBadRequest)
	}
}

// serveRupture sends req to the generation handler with ctx as the request's
// context.
func serveRupture(t *testing.T, ctx context.Context, req ruptureRequest) *httptest.ResponseRecorder {
	t.Helper()
	body, err := json.Marshal(req)
	if err != nil {
		t.Fatal(err)
	}
	request := httptest.NewRequest(http.MethodPost, "/api/rupture/generate", bytes.NewReader(body)).WithContext(ctx)
	response := httptest.NewRecorder()
	handleRuptureGenerate(response, request)
	return response
}

func TestHandleRuptureGenerateReturnsTheSeededSVG(t *testing.T) {
	slots := weblimit.NewSlots(1)
	setLimits(t, slots, weblimit.Timeout)

	response := serveRupture(t, t.Context(), validRuptureRequest())
	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d; body: %s", response.Code, http.StatusOK, response.Body)
	}
	var body generateResponse
	if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	options := rupture.DefaultOptions()
	options.Seed = new(int64(42))
	want, err := rupture.Generate(options)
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

func TestHandleRuptureGenerateReportsATimeout(t *testing.T) {
	slots := weblimit.NewSlots(1)
	setLimits(t, slots, 0)

	response := serveRupture(t, t.Context(), validRuptureRequest())
	if response.Code != http.StatusGatewayTimeout {
		t.Errorf("status = %d, want %d; body: %s", response.Code, http.StatusGatewayTimeout, response.Body)
	}
	if len(slots) != 0 {
		t.Errorf("%d slots are still taken", len(slots))
	}
}

func TestRuptureColorPresetsAreValid(t *testing.T) {
	color := regexp.MustCompile(`^#[0-9a-f]{6}$`)
	names := map[string]bool{}
	for i, preset := range ruptureColorPresets {
		if names[preset.Name] || preset.Label == "" || (preset.Name == "default") != (i == 0) {
			t.Errorf("preset %d has the name %q and the label %q", i, preset.Name, preset.Label)
		}
		names[preset.Name] = true
		for _, value := range []string{preset.Base, preset.Accent, preset.Second, preset.Grid} {
			if !color.MatchString(value) {
				t.Errorf("preset %q has the invalid color %q", preset.Name, value)
			}
		}
		if i > 0 && !color.MatchString(preset.Background) {
			t.Errorf("preset %q has the invalid background %q", preset.Name, preset.Background)
		}
	}
}
