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
	"github.com/sector-f/hexgrid/generators/kowloon"
	"github.com/sector-f/hexgrid/internal/weblimit"
)

func validKowloonRequest() kowloonRequest {
	request := defaultKowloonRequest()
	request.Seed = "42"
	request.SeedSet = true
	return request
}

func TestKowloonRequestMapsToOptions(t *testing.T) {
	req := kowloonRequest{
		Options: kowloon.Options{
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
			SecondColor: "#00ff00",
			ThirdColor:  "gold",
			LampColor:   "#ffffff",
			Place:       "canal",
			SignCount:   20,
			Busyness:    0.3,
			Reflections: "none",
			Light:       kowloon.Light{Signs: 0.9, Lamps: 0.4},
		},
		Words:   " tea, BAR\nhotel ",
		Seed:    " 42 ",
		SeedSet: true,
	}

	got, err := req.options()
	if err != nil {
		t.Fatal(err)
	}
	want := kowloon.Options{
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
		SecondColor: "#00ff00",
		ThirdColor:  "gold",
		LampColor:   "#ffffff",
		Place:       "canal",
		SignCount:   20,
		Busyness:    0.3,
		Reflections: "none",
		Light:       kowloon.Light{Signs: 0.9, Lamps: 0.4},
		Words:       []string{"tea", "BAR", "hotel"},
		Seed:        new(int64(42)),
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("options = %+v, want %+v", got, want)
	}
}

func TestEmptyKowloonRequestDescribesDefaultOptions(t *testing.T) {
	req, err := decodeKowloonRequest(bytes.NewBufferString(`{}`))
	if err != nil {
		t.Fatal(err)
	}
	got, err := req.options()
	if err != nil {
		t.Fatal(err)
	}
	if want := kowloon.DefaultOptions(); !reflect.DeepEqual(got, want) {
		t.Errorf("options = %+v, want %+v", got, want)
	}
}

func TestKowloonRequestAllowsRandomSeed(t *testing.T) {
	req := validKowloonRequest()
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

func TestKowloonRequestRejectsInvalidOptions(t *testing.T) {
	tests := []struct {
		name string
		edit func(*kowloonRequest)
	}{
		{"canvas too wide", func(r *kowloonRequest) { r.Width = 101 }},
		{"canvas too tall", func(r *kowloonRequest) { r.Height = 101 }},
		{"too many lattice cells", func(r *kowloonRequest) { r.Pitch = 0.001 }},
		{"invalid base color", func(r *kowloonRequest) { r.BaseColor = "not a color!" }},
		{"invalid accent color", func(r *kowloonRequest) { r.AccentColor = "url(#x)" }},
		{"invalid grid color", func(r *kowloonRequest) { r.GridColor = "not a color!" }},
		{"invalid background", func(r *kowloonRequest) { r.Background = "rgb(0,0,0)" }},
		{"missing fixed seed", func(r *kowloonRequest) { r.Seed = " " }},
		{"invalid seed", func(r *kowloonRequest) { r.Seed = "seed" }},
		{"pointy orientation", func(r *kowloonRequest) { r.Orientation = "pointy" }},
		{"unknown place", func(r *kowloonRequest) { r.Place = "beach" }},
		{"too many signs", func(r *kowloonRequest) { r.SignCount = 201 }},
		{"busyness above one", func(r *kowloonRequest) { r.Busyness = 1.1 }},
		{"unknown reflections", func(r *kowloonRequest) { r.Reflections = "bright" }},
		{"word with a digit", func(r *kowloonRequest) { r.Words = "TEA, R2D2" }},
		{"invalid second color", func(r *kowloonRequest) { r.SecondColor = "url(#x)" }},
		{"empty lamp color", func(r *kowloonRequest) { r.LampColor = "" }},
		{"light above one", func(r *kowloonRequest) { r.Light.Signs = 1.1 }},
		{"traces too wide", func(r *kowloonRequest) { r.TraceStrokeWidth = 0.05 }},
		{"base glow opacity above one", func(r *kowloonRequest) { r.BaseGlowOpacity = 1.1 }},
		{"negative accent glow blur radius", func(r *kowloonRequest) { r.AccentGlowBlurRadius = -0.1 }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := validKowloonRequest()
			tt.edit(&req)
			if _, err := req.options(); err == nil {
				t.Fatal("expected invalid request to be rejected")
			}
		})
	}
}

func TestHandleKowloonGenerateRejectsUnknownJSONFields(t *testing.T) {
	request := httptest.NewRequest(http.MethodPost, "/api/kowloon/generate", bytes.NewBufferString(`{"unexpected":true}`))
	response := httptest.NewRecorder()

	handleKowloonGenerate(response, request)

	if response.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusBadRequest)
	}
}

// serveKowloon sends req to the generation handler with ctx as the request's
// context.
func serveKowloon(t *testing.T, ctx context.Context, req kowloonRequest) *httptest.ResponseRecorder {
	t.Helper()
	body, err := json.Marshal(req)
	if err != nil {
		t.Fatal(err)
	}
	request := httptest.NewRequest(http.MethodPost, "/api/kowloon/generate", bytes.NewReader(body)).WithContext(ctx)
	response := httptest.NewRecorder()
	handleKowloonGenerate(response, request)
	return response
}

func TestHandleKowloonGenerateReturnsTheSeededSVG(t *testing.T) {
	slots := weblimit.NewSlots(1)
	setLimits(t, slots, weblimit.Timeout)

	response := serveKowloon(t, t.Context(), validKowloonRequest())
	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d; body: %s", response.Code, http.StatusOK, response.Body)
	}
	var body generateResponse
	if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	options := kowloon.DefaultOptions()
	options.Seed = new(int64(42))
	want, err := kowloon.Generate(options)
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

func TestHandleKowloonGenerateReportsATimeout(t *testing.T) {
	slots := weblimit.NewSlots(1)
	setLimits(t, slots, 0)

	response := serveKowloon(t, t.Context(), validKowloonRequest())
	if response.Code != http.StatusGatewayTimeout {
		t.Errorf("status = %d, want %d; body: %s", response.Code, http.StatusGatewayTimeout, response.Body)
	}
	if len(slots) != 0 {
		t.Errorf("%d slots are still taken", len(slots))
	}
}

func TestKowloonColorPresetsAreValid(t *testing.T) {
	color := regexp.MustCompile(`^#[0-9a-f]{6}$`)
	names := map[string]bool{}
	for i, preset := range kowloonColorPresets {
		if names[preset.Name] || preset.Label == "" || (preset.Name == "default") != (i == 0) {
			t.Errorf("preset %d has the name %q and the label %q", i, preset.Name, preset.Label)
		}
		names[preset.Name] = true
		for _, value := range []string{preset.Base, preset.Accent, preset.Second, preset.Third, preset.Lamp, preset.Grid} {
			if !color.MatchString(value) {
				t.Errorf("preset %q has the invalid color %q", preset.Name, value)
			}
		}
		if i > 0 && !color.MatchString(preset.Background) {
			t.Errorf("preset %q has the invalid background %q", preset.Name, preset.Background)
		}
	}
}
