package servecmd

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"

	"github.com/sector-f/hexgrid/generators/fault"
	"github.com/sector-f/hexgrid/internal/weblimit"
)

func validFaultRequest() faultRequest {
	request := defaultFaultRequest()
	request.Seed = "42"
	request.SeedSet = true
	return request
}

func TestFaultRequestMapsToOptions(t *testing.T) {
	req := faultRequest{
		Options: fault.Options{
			Width:                       12,
			Height:                      9,
			Orientation:                 "flat",
			BaseColor:                   "#123456",
			AccentColor:                 "#abcdef",
			GridColor:                   " #fedcba ",
			Background:                  "#0b0b16",
			BaseGlow:                    true,
			BaseGlowBlurRadius:          0.04,
			BaseGlowOpacity:             0.3,
			AccentGlow:                  false,
			AccentGlowBlurRadius:        0.07,
			AccentGlowOpacity:           0.8,
			SubstrateSpacing:            5,
			SubstrateAxes:               3,
			Impacts:                     7,
			MinRays:                     2,
			MaxRays:                     6,
			CrackLength:                 90,
			TurnProbability:             0.4,
			BendProbability:             0.3,
			ForkProbability:             0.1,
			TrunkLines:                  3,
			ComponentDamage:             "buckle",
			Pitch:                       0.2,
			ComponentStrokeWidth:        0.01,
			ComponentMiddleHexagonScale: 0.65,
			ComponentInnerHexagonScale:  0.3,
			TraceStrokeWidth:            0.008,
			TraceSpacing:                0.025,
			NodeRadius:                  0.012,
			ShowBackgroundGrid:          true,
			GridStrokeWidth:             0.004,
		},
		Seed:    " 42 ",
		SeedSet: true,
	}

	got, err := req.options()
	if err != nil {
		t.Fatal(err)
	}
	want := fault.Options{
		Width:                       12,
		Height:                      9,
		Orientation:                 "flat",
		BaseColor:                   "#123456",
		AccentColor:                 "#abcdef",
		GridColor:                   "#fedcba",
		Background:                  "#0b0b16",
		BaseGlow:                    true,
		BaseGlowBlurRadius:          0.04,
		BaseGlowOpacity:             0.3,
		AccentGlow:                  false,
		AccentGlowBlurRadius:        0.07,
		AccentGlowOpacity:           0.8,
		SubstrateSpacing:            5,
		SubstrateAxes:               3,
		Impacts:                     7,
		MinRays:                     2,
		MaxRays:                     6,
		CrackLength:                 90,
		TurnProbability:             0.4,
		BendProbability:             0.3,
		ForkProbability:             0.1,
		TrunkLines:                  3,
		ComponentDamage:             "buckle",
		Pitch:                       0.2,
		ComponentStrokeWidth:        0.01,
		ComponentMiddleHexagonScale: 0.65,
		ComponentInnerHexagonScale:  0.3,
		TraceStrokeWidth:            0.008,
		TraceSpacing:                0.025,
		NodeRadius:                  0.012,
		ShowBackgroundGrid:          true,
		GridStrokeWidth:             0.004,
		Seed:                        new(int64(42)),
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("options = %+v, want %+v", got, want)
	}
}

func TestEmptyFaultRequestDescribesDefaultOptions(t *testing.T) {
	req, err := decodeFaultRequest(bytes.NewBufferString(`{}`))
	if err != nil {
		t.Fatal(err)
	}
	got, err := req.options()
	if err != nil {
		t.Fatal(err)
	}
	if want := fault.DefaultOptions(); !reflect.DeepEqual(got, want) {
		t.Errorf("options = %+v, want %+v", got, want)
	}
}

func TestFaultRequestAllowsRandomSeed(t *testing.T) {
	req := validFaultRequest()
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

func TestFaultRequestRejectsInvalidOptions(t *testing.T) {
	tests := []struct {
		name string
		edit func(*faultRequest)
	}{
		{"canvas too wide", func(r *faultRequest) { r.Width = 101 }},
		{"canvas too tall", func(r *faultRequest) { r.Height = 101 }},
		{"too many lattice cells", func(r *faultRequest) { r.Pitch = 0.001 }},
		{"invalid base color", func(r *faultRequest) { r.BaseColor = "not a color!" }},
		{"invalid accent color", func(r *faultRequest) { r.AccentColor = "url(#x)" }},
		{"invalid grid color", func(r *faultRequest) { r.GridColor = "not a color!" }},
		{"invalid background", func(r *faultRequest) { r.Background = "rgb(0,0,0)" }},
		{"missing fixed seed", func(r *faultRequest) { r.Seed = " " }},
		{"invalid seed", func(r *faultRequest) { r.Seed = "seed" }},
		{"unknown orientation", func(r *faultRequest) { r.Orientation = "round" }},
		{"turn probability above one", func(r *faultRequest) { r.TurnProbability = 1.1 }},
		{"negative fork probability", func(r *faultRequest) { r.ForkProbability = -0.1 }},
		{"too many impacts", func(r *faultRequest) { r.Impacts = 21 }},
		{"inverted ray counts", func(r *faultRequest) { r.MinRays, r.MaxRays = 5, 4 }},
		{"four trunk lines", func(r *faultRequest) { r.TrunkLines = 4 }},
		{"unknown component damage", func(r *faultRequest) { r.ComponentDamage = "melt" }},
		{"trunk too wide", func(r *faultRequest) { r.TrunkLines, r.TraceSpacing = 3, 0.2 }},
		{"base glow opacity above one", func(r *faultRequest) { r.BaseGlowOpacity = 1.1 }},
		{"negative accent glow blur radius", func(r *faultRequest) { r.AccentGlowBlurRadius = -0.1 }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := validFaultRequest()
			tt.edit(&req)
			if _, err := req.options(); err == nil {
				t.Fatal("expected invalid request to be rejected")
			}
		})
	}
}

func TestHandleFaultGenerateRejectsUnknownJSONFields(t *testing.T) {
	request := httptest.NewRequest(http.MethodPost, "/api/fault/generate", bytes.NewBufferString(`{"unexpected":true}`))
	response := httptest.NewRecorder()

	handleFaultGenerate(response, request)

	if response.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusBadRequest)
	}
}

// serveFault sends req to the generation handler with ctx as the request's
// context.
func serveFault(t *testing.T, ctx context.Context, req faultRequest) *httptest.ResponseRecorder {
	t.Helper()
	body, err := json.Marshal(req)
	if err != nil {
		t.Fatal(err)
	}
	request := httptest.NewRequest(http.MethodPost, "/api/fault/generate", bytes.NewReader(body)).WithContext(ctx)
	response := httptest.NewRecorder()
	handleFaultGenerate(response, request)
	return response
}

func TestHandleFaultGenerateReturnsTheSeededSVG(t *testing.T) {
	slots := weblimit.NewSlots(1)
	setLimits(t, slots, weblimit.Timeout)

	response := serveFault(t, t.Context(), validFaultRequest())
	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d; body: %s", response.Code, http.StatusOK, response.Body)
	}
	var body generateResponse
	if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	options := fault.DefaultOptions()
	options.Seed = new(int64(42))
	want, err := fault.Generate(options)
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

func TestHandleFaultGenerateReportsATimeout(t *testing.T) {
	slots := weblimit.NewSlots(1)
	setLimits(t, slots, 0)

	response := serveFault(t, t.Context(), validFaultRequest())
	if response.Code != http.StatusGatewayTimeout {
		t.Errorf("status = %d, want %d; body: %s", response.Code, http.StatusGatewayTimeout, response.Body)
	}
	if len(slots) != 0 {
		t.Errorf("%d slots are still taken", len(slots))
	}
}
