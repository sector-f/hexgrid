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
	"github.com/sector-f/hexgrid/generators/void"
	"github.com/sector-f/hexgrid/internal/weblimit"
)

func validVoidRequest() voidRequest {
	request := defaultVoidRequest()
	request.Seed = "42"
	request.SeedSet = true
	return request
}

func TestVoidRequestMapsToOptions(t *testing.T) {
	req := voidRequest{
		Options: void.Options{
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
			Kind:       "nothing",
			Shape:      "circle",
			Ending:     "cut",
			From:       "top",
			Sides:      true,
			Fill:       0.4,
			DeadColor:  " #8a93a6 ",
			Breaches:   3,
			Position:   "left",
			Size:       0.6,
			Moat:       4,
			Spill:      5,
			PadSpacing: 4,
			MaxBundle:  5,
			Wander:     0.5,
			Light:      void.Light{Traces: 0.9, Object: 0.4},
		},
		Drain:     12,
		DrainFrom: "edge",
		Seed:      " 42 ",
		SeedSet:   true,
	}

	got, err := req.options()
	if err != nil {
		t.Fatal(err)
	}
	want := void.Options{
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
		Kind:       "nothing",
		Shape:      "circle",
		Ending:     "cut",
		From:       "top",
		Sides:      true,
		Fill:       0.4,
		DeadColor:  "#8a93a6",
		Breaches:   3,
		Position:   "left",
		Size:       0.6,
		Moat:       4,
		Spill:      5,
		Drain:      12,
		DrainFrom:  "edge",
		PadSpacing: 4,
		MaxBundle:  5,
		Wander:     0.5,
		Light:      void.Light{Traces: 0.9, Object: 0.4},
		Seed:       new(int64(42)),
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("options = %+v, want %+v", got, want)
	}
}

// TestVoidRequestWithoutPowerFailure checks that the page can keep a distance for a power failure
// that is off.
func TestVoidRequestWithoutPowerFailure(t *testing.T) {
	request := defaultVoidRequest()
	if request.Drain == 0 || request.DrainFrom != noDrain {
		t.Errorf("the page starts with the power failure %g from %q", request.Drain, request.DrainFrom)
	}
	options, err := request.options()
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(options, void.DefaultOptions()) {
		t.Errorf("options = %+v, want the defaults", options)
	}
	for body, want := range map[string]float64{`{}`: 0, `{"Drain": 12}`: 12, `{"Drain": 12, "DrainFrom": "none"}`: 0} {
		request, err := decodeVoidRequest(bytes.NewBufferString(body))
		if err != nil {
			t.Fatal(err)
		}
		if options, err := request.options(); err != nil || options.Drain != want {
			t.Errorf("%s: the power fails at %g with the error %v, want %g", body, options.Drain, err, want)
		}
	}
}

func TestEmptyVoidRequestDescribesDefaultOptions(t *testing.T) {
	req, err := decodeVoidRequest(bytes.NewBufferString(`{}`))
	if err != nil {
		t.Fatal(err)
	}
	got, err := req.options()
	if err != nil {
		t.Fatal(err)
	}
	if want := void.DefaultOptions(); !reflect.DeepEqual(got, want) {
		t.Errorf("options = %+v, want %+v", got, want)
	}
}

func TestVoidRequestAllowsRandomSeed(t *testing.T) {
	req := validVoidRequest()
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

func TestVoidRequestRejectsInvalidOptions(t *testing.T) {
	tests := []struct {
		name string
		edit func(*voidRequest)
	}{
		{"canvas too wide", func(r *voidRequest) { r.Width = 101 }},
		{"canvas too tall", func(r *voidRequest) { r.Height = 101 }},
		{"too many lattice cells", func(r *voidRequest) { r.Pitch = 0.001 }},
		{"invalid base color", func(r *voidRequest) { r.BaseColor = "not a color!" }},
		{"invalid accent color", func(r *voidRequest) { r.AccentColor = "url(#x)" }},
		{"invalid grid color", func(r *voidRequest) { r.GridColor = "not a color!" }},
		{"invalid background", func(r *voidRequest) { r.Background = "rgb(0,0,0)" }},
		{"missing fixed seed", func(r *voidRequest) { r.Seed = " " }},
		{"invalid seed", func(r *voidRequest) { r.Seed = "seed" }},
		{"unknown orientation", func(r *voidRequest) { r.Orientation = "round" }},
		{"unknown kind", func(r *voidRequest) { r.Kind = "cat" }},
		{"unknown shape", func(r *voidRequest) { r.Shape = "cat" }},
		{"unknown ending", func(r *voidRequest) { r.Ending = "happy" }},
		{"unknown position", func(r *voidRequest) { r.Position = "north" }},
		{"too many breaches", func(r *voidRequest) { r.Breaches = 7 }},
		{"overfull board", func(r *voidRequest) { r.Fill = 1.1 }},
		{"large void", func(r *voidRequest) { r.Size = 1.1 }},
		{"invalid dead color", func(r *voidRequest) { r.DeadColor = "url(#x)" }},
		{"negative drain", func(r *voidRequest) { r.Drain, r.DrainFrom = -1, void.DrainFromEdge }},
		{"light above one", func(r *voidRequest) { r.Light.Traces = 1.1 }},
		{"merged traces", func(r *voidRequest) { r.TraceStrokeWidth = 0.05 }},
		{"base glow opacity above one", func(r *voidRequest) { r.BaseGlowOpacity = 1.1 }},
		{"negative accent glow blur radius", func(r *voidRequest) { r.AccentGlowBlurRadius = -0.1 }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := validVoidRequest()
			tt.edit(&req)
			if _, err := req.options(); err == nil {
				t.Fatal("expected invalid request to be rejected")
			}
		})
	}
}

func TestHandleVoidGenerateRejectsUnknownJSONFields(t *testing.T) {
	request := httptest.NewRequest(http.MethodPost, "/api/void/generate", bytes.NewBufferString(`{"unexpected":true}`))
	response := httptest.NewRecorder()

	handleVoidGenerate(response, request)

	if response.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusBadRequest)
	}
}

// serveVoid sends req to the generation handler with ctx as the request's
// context.
func serveVoid(t *testing.T, ctx context.Context, req voidRequest) *httptest.ResponseRecorder {
	t.Helper()
	body, err := json.Marshal(req)
	if err != nil {
		t.Fatal(err)
	}
	request := httptest.NewRequest(http.MethodPost, "/api/void/generate", bytes.NewReader(body)).WithContext(ctx)
	response := httptest.NewRecorder()
	handleVoidGenerate(response, request)
	return response
}

func TestHandleVoidGenerateReturnsTheSeededSVG(t *testing.T) {
	slots := weblimit.NewSlots(1)
	setSlots(t, slots)

	response := serveVoid(t, t.Context(), validVoidRequest())
	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d; body: %s", response.Code, http.StatusOK, response.Body)
	}
	var body generateResponse
	if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	options := void.DefaultOptions()
	options.Seed = new(int64(42))
	want, err := void.Generate(options)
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

func TestHandleVoidGenerateStopsWhenCancelled(t *testing.T) {
	slots := weblimit.NewSlots(1)
	setSlots(t, slots)

	response := serveVoid(t, cancelledContext(t), validVoidRequest())
	if response.Body.Len() != 0 {
		t.Errorf("the handler answered a cancelled request with status %d and body %s", response.Code, response.Body)
	}
	if len(slots) != 0 {
		t.Errorf("%d slots are still taken", len(slots))
	}
}

func TestVoidColorPresetsAreValid(t *testing.T) {
	color := regexp.MustCompile(`^#[0-9a-f]{6}$`)
	names := map[string]bool{}
	for i, preset := range voidColorPresets {
		if names[preset.Name] || preset.Label == "" || (preset.Name == "default") != (i == 0) {
			t.Errorf("preset %d has the name %q and the label %q", i, preset.Name, preset.Label)
		}
		names[preset.Name] = true
		for _, value := range []string{preset.Base, preset.Accent, preset.Grid} {
			if !color.MatchString(value) {
				t.Errorf("preset %q has the invalid color %q", preset.Name, value)
			}
		}
		if i > 0 && !color.MatchString(preset.Background) {
			t.Errorf("preset %q has the invalid background %q", preset.Name, preset.Background)
		}
	}
}
