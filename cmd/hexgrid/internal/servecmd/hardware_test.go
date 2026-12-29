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
	"github.com/sector-f/hexgrid/generators/hardware"
	"github.com/sector-f/hexgrid/internal/weblimit"
)

func validHardwareRequest() hardwareRequest {
	request := defaultHardwareRequest()
	request.Seed = "42"
	request.SeedSet = true
	return request
}

func TestHardwareRequestMapsToOptions(t *testing.T) {
	req := hardwareRequest{
		Options: hardware.Options{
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
			SecondColor: "#00ff00",
			ThirdColor:  "#0000ff",
			FourthColor: "#ffff00",
			Image:       "processor",
			Position:    "top-left",
			Lit:         0.6,
			ImageShare:  0.7,
			Metal:       0.4,
			Light:       hardware.Light{Metal: 0.9, Displays: 0.4},
		},
		Seed:    " 42 ",
		SeedSet: true,
	}

	got, err := req.options()
	if err != nil {
		t.Fatal(err)
	}
	want := hardware.Options{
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
		SecondColor: "#00ff00",
		ThirdColor:  "#0000ff",
		FourthColor: "#ffff00",
		Image:       "processor",
		Position:    "top-left",
		Lit:         0.6,
		ImageShare:  0.7,
		Metal:       0.4,
		Light:       hardware.Light{Metal: 0.9, Displays: 0.4},
		Seed:        new(int64(42)),
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("options = %+v, want %+v", got, want)
	}
}

func TestEmptyHardwareRequestDescribesDefaultOptions(t *testing.T) {
	req, err := decodeHardwareRequest(bytes.NewBufferString(`{}`))
	if err != nil {
		t.Fatal(err)
	}
	got, err := req.options()
	if err != nil {
		t.Fatal(err)
	}
	if want := hardware.DefaultOptions(); !reflect.DeepEqual(got, want) {
		t.Errorf("options = %+v, want %+v", got, want)
	}
}

func TestHardwareRequestAllowsRandomSeed(t *testing.T) {
	req := validHardwareRequest()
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

func TestHardwareRequestRejectsInvalidOptions(t *testing.T) {
	tests := []struct {
		name string
		edit func(*hardwareRequest)
	}{
		{"canvas too wide", func(r *hardwareRequest) { r.Width = 101 }},
		{"canvas too tall", func(r *hardwareRequest) { r.Height = 101 }},
		{"too many lattice cells", func(r *hardwareRequest) { r.Pitch = 0.001 }},
		{"invalid base color", func(r *hardwareRequest) { r.BaseColor = "not a color!" }},
		{"invalid accent color", func(r *hardwareRequest) { r.AccentColor = "url(#x)" }},
		{"invalid grid color", func(r *hardwareRequest) { r.GridColor = "not a color!" }},
		{"invalid background", func(r *hardwareRequest) { r.Background = "rgb(0,0,0)" }},
		{"missing fixed seed", func(r *hardwareRequest) { r.Seed = " " }},
		{"invalid seed", func(r *hardwareRequest) { r.Seed = "seed" }},
		{"unknown orientation", func(r *hardwareRequest) { r.Orientation = "round" }},
		{"unknown image", func(r *hardwareRequest) { r.Image = "cat" }},
		{"invalid second color", func(r *hardwareRequest) { r.SecondColor = "url(#x)" }},
		{"empty fourth color", func(r *hardwareRequest) { r.FourthColor = "" }},
		{"too many panels", func(r *hardwareRequest) { r.Scale, r.Pitch, r.TraceSpacing = 0.1, 1, 0.2 }},
		{"unknown position", func(r *hardwareRequest) { r.Position = "north" }},
		{"too many lines", func(r *hardwareRequest) { r.TraceSpacing = 0.0001 }},
		{"too many lit panels", func(r *hardwareRequest) { r.Lit = 1.1 }},
		{"light above one", func(r *hardwareRequest) { r.Light.Metal = 1.1 }},
		{"base glow opacity above one", func(r *hardwareRequest) { r.BaseGlowOpacity = 1.1 }},
		{"negative accent glow blur radius", func(r *hardwareRequest) { r.AccentGlowBlurRadius = -0.1 }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := validHardwareRequest()
			tt.edit(&req)
			if _, err := req.options(); err == nil {
				t.Fatal("expected invalid request to be rejected")
			}
		})
	}
}

func TestHandleHardwareGenerateRejectsUnknownJSONFields(t *testing.T) {
	request := httptest.NewRequest(http.MethodPost, "/api/hardware/generate", bytes.NewBufferString(`{"unexpected":true}`))
	response := httptest.NewRecorder()

	handleHardwareGenerate(response, request)

	if response.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusBadRequest)
	}
}

// serveHardware sends req to the generation handler with ctx as the request's
// context.
func serveHardware(t *testing.T, ctx context.Context, req hardwareRequest) *httptest.ResponseRecorder {
	t.Helper()
	body, err := json.Marshal(req)
	if err != nil {
		t.Fatal(err)
	}
	request := httptest.NewRequest(http.MethodPost, "/api/hardware/generate", bytes.NewReader(body)).WithContext(ctx)
	response := httptest.NewRecorder()
	handleHardwareGenerate(response, request)
	return response
}

func TestHandleHardwareGenerateReturnsTheSeededSVG(t *testing.T) {
	slots := weblimit.NewSlots(1)
	setSlots(t, slots)

	response := serveHardware(t, t.Context(), validHardwareRequest())
	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d; body: %s", response.Code, http.StatusOK, response.Body)
	}
	var body generateResponse
	if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	options := hardware.DefaultOptions()
	options.Seed = new(int64(42))
	want, err := hardware.Generate(options)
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

func TestHandleHardwareGenerateStopsWhenCancelled(t *testing.T) {
	slots := weblimit.NewSlots(1)
	setSlots(t, slots)

	response := serveHardware(t, cancelledContext(t), validHardwareRequest())
	if response.Body.Len() != 0 {
		t.Errorf("the handler answered a cancelled request with status %d and body %s", response.Code, response.Body)
	}
	if len(slots) != 0 {
		t.Errorf("%d slots are still taken", len(slots))
	}
}

func TestHardwareColorPresetsAreValid(t *testing.T) {
	color := regexp.MustCompile(`^#[0-9a-f]{6}$`)
	names := map[string]bool{}
	for i, preset := range hardwareColorPresets {
		if names[preset.Name] || preset.Label == "" || (preset.Name == "default") != (i == 0) {
			t.Errorf("preset %d has the name %q and the label %q", i, preset.Name, preset.Label)
		}
		names[preset.Name] = true
		for _, value := range []string{preset.Base, preset.Accent, preset.Second, preset.Third, preset.Fourth, preset.Grid} {
			if !color.MatchString(value) {
				t.Errorf("preset %q has the invalid color %q", preset.Name, value)
			}
		}
		if i > 0 && !color.MatchString(preset.Background) {
			t.Errorf("preset %q has the invalid background %q", preset.Name, preset.Background)
		}
	}
}
