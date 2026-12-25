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

	"github.com/sector-f/hexgrid/generators/containment"
	"github.com/sector-f/hexgrid/generators/genopts"
	"github.com/sector-f/hexgrid/internal/weblimit"
)

func validContainmentRequest() containmentRequest {
	request := defaultContainmentRequest()
	request.Seed = "42"
	request.SeedSet = true
	return request
}

func TestContainmentRequestMapsToOptions(t *testing.T) {
	req := containmentRequest{
		Options: containment.Options{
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
			Specimen:       "crystal",
			Size:           0.6,
			Magnets:        "corners",
			Cables:         true,
			Damaged:        2,
			MinLineSpacing: 3,
			MaxLineSpacing: 8,
			Light:          containment.Light{Lines: 0.9, Limbs: 0.4},
		},
		Seed:    " 42 ",
		SeedSet: true,
	}

	got, err := req.options()
	if err != nil {
		t.Fatal(err)
	}
	want := containment.Options{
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
		Specimen:       "crystal",
		Size:           0.6,
		Magnets:        "corners",
		Cables:         true,
		Damaged:        2,
		MinLineSpacing: 3,
		MaxLineSpacing: 8,
		Light:          containment.Light{Lines: 0.9, Limbs: 0.4},
		Seed:           new(int64(42)),
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("options = %+v, want %+v", got, want)
	}
}

func TestEmptyContainmentRequestDescribesDefaultOptions(t *testing.T) {
	req, err := decodeContainmentRequest(bytes.NewBufferString(`{}`))
	if err != nil {
		t.Fatal(err)
	}
	got, err := req.options()
	if err != nil {
		t.Fatal(err)
	}
	if want := containment.DefaultOptions(); !reflect.DeepEqual(got, want) {
		t.Errorf("options = %+v, want %+v", got, want)
	}
}

func TestContainmentRequestAllowsRandomSeed(t *testing.T) {
	req := validContainmentRequest()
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

func TestContainmentRequestRejectsInvalidOptions(t *testing.T) {
	tests := []struct {
		name string
		edit func(*containmentRequest)
	}{
		{"canvas too wide", func(r *containmentRequest) { r.Width = 101 }},
		{"canvas too tall", func(r *containmentRequest) { r.Height = 101 }},
		{"too many lattice cells", func(r *containmentRequest) { r.Pitch = 0.001 }},
		{"invalid base color", func(r *containmentRequest) { r.BaseColor = "not a color!" }},
		{"invalid accent color", func(r *containmentRequest) { r.AccentColor = "url(#x)" }},
		{"invalid grid color", func(r *containmentRequest) { r.GridColor = "not a color!" }},
		{"invalid background", func(r *containmentRequest) { r.Background = "rgb(0,0,0)" }},
		{"missing fixed seed", func(r *containmentRequest) { r.Seed = " " }},
		{"invalid seed", func(r *containmentRequest) { r.Seed = "seed" }},
		{"pointy orientation", func(r *containmentRequest) { r.Orientation = "pointy" }},
		{"unknown specimen", func(r *containmentRequest) { r.Specimen = "cat" }},
		{"unknown magnets", func(r *containmentRequest) { r.Magnets = "fridge" }},
		{"large opening", func(r *containmentRequest) { r.Size = 1 }},
		{"lines too close", func(r *containmentRequest) { r.MinLineSpacing = 1 }},
		{"too much damage", func(r *containmentRequest) { r.Damaged = 7 }},
		{"invalid second color", func(r *containmentRequest) { r.SecondColor = "url(#x)" }},
		{"empty second color", func(r *containmentRequest) { r.SecondColor = "" }},
		{"light above one", func(r *containmentRequest) { r.Light.Lines = 1.1 }},
		{"traces too wide", func(r *containmentRequest) { r.TraceStrokeWidth = 0.05 }},
		{"base glow opacity above one", func(r *containmentRequest) { r.BaseGlowOpacity = 1.1 }},
		{"negative accent glow blur radius", func(r *containmentRequest) { r.AccentGlowBlurRadius = -0.1 }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := validContainmentRequest()
			tt.edit(&req)
			if _, err := req.options(); err == nil {
				t.Fatal("expected invalid request to be rejected")
			}
		})
	}
}

func TestHandleContainmentGenerateRejectsUnknownJSONFields(t *testing.T) {
	request := httptest.NewRequest(http.MethodPost, "/api/containment/generate", bytes.NewBufferString(`{"unexpected":true}`))
	response := httptest.NewRecorder()

	handleContainmentGenerate(response, request)

	if response.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusBadRequest)
	}
}

// serveContainment sends req to the generation handler with ctx as the request's
// context.
func serveContainment(t *testing.T, ctx context.Context, req containmentRequest) *httptest.ResponseRecorder {
	t.Helper()
	body, err := json.Marshal(req)
	if err != nil {
		t.Fatal(err)
	}
	request := httptest.NewRequest(http.MethodPost, "/api/containment/generate", bytes.NewReader(body)).WithContext(ctx)
	response := httptest.NewRecorder()
	handleContainmentGenerate(response, request)
	return response
}

func TestHandleContainmentGenerateReturnsTheSeededSVG(t *testing.T) {
	slots := weblimit.NewSlots(1)
	setLimits(t, slots, weblimit.Timeout)

	response := serveContainment(t, t.Context(), validContainmentRequest())
	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d; body: %s", response.Code, http.StatusOK, response.Body)
	}
	var body generateResponse
	if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	options := containment.DefaultOptions()
	options.Seed = new(int64(42))
	want, err := containment.Generate(options)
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

func TestHandleContainmentGenerateReportsATimeout(t *testing.T) {
	slots := weblimit.NewSlots(1)
	setLimits(t, slots, 0)

	response := serveContainment(t, t.Context(), validContainmentRequest())
	if response.Code != http.StatusGatewayTimeout {
		t.Errorf("status = %d, want %d; body: %s", response.Code, http.StatusGatewayTimeout, response.Body)
	}
	if len(slots) != 0 {
		t.Errorf("%d slots are still taken", len(slots))
	}
}

func TestContainmentColorPresetsAreValid(t *testing.T) {
	color := regexp.MustCompile(`^#[0-9a-f]{6}$`)
	names := map[string]bool{}
	for i, preset := range containmentColorPresets {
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
