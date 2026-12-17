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
	"github.com/sector-f/hexgrid/generators/hive"
	"github.com/sector-f/hexgrid/internal/weblimit"
)

func validHiveRequest() hiveRequest {
	request := defaultHiveRequest()
	request.Seed = "42"
	request.SeedSet = true
	return request
}

func TestHiveRequestMapsToOptions(t *testing.T) {
	options := hive.Options{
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
		ClusterCount:         10,
		LargeClusters:        3,
		MinLargeClusterCells: 100,
		MaxLargeClusterCells: 200,
		MinClusterCells:      10,
		MaxClusterCells:      30,
		HoneyWeight:          2,
		HalftoneWeight:       1,
		HalftoneMinScale:     0.4,
		HoneyFill:            0.6,
		FringeRings:          3,
		InfectedClusters:     2,
		InfectionFraction:    0.5,
		Traces:               true,
		RibbonTraces:         6,
		RibbonLines:          1,
		LoopFill:             0.4,
		LoopLines:            2,
		Pitch:                0.2,
		Grout:                0.02,
		ComponentStrokeWidth: 0.01,
		TraceStrokeWidth:     0.008,
		TraceSpacing:         0.025,
	}
	req := hiveRequest{Options: options, Seed: " 42 ", SeedSet: true}

	got, err := req.options()
	if err != nil {
		t.Fatal(err)
	}
	want := options
	want.Seed = new(int64(42))
	if !reflect.DeepEqual(got, want) {
		t.Errorf("options = %+v, want %+v", got, want)
	}
}

func TestEmptyHiveRequestDescribesDefaultOptions(t *testing.T) {
	req, err := decodeHiveRequest(bytes.NewBufferString(`{}`))
	if err != nil {
		t.Fatal(err)
	}
	got, err := req.options()
	if err != nil {
		t.Fatal(err)
	}
	if want := hive.DefaultOptions(); !reflect.DeepEqual(got, want) {
		t.Errorf("options = %+v, want %+v", got, want)
	}
}

func TestHiveRequestAllowsRandomSeed(t *testing.T) {
	req := validHiveRequest()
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

func TestHiveRequestRejectsInvalidOptions(t *testing.T) {
	tests := []struct {
		name string
		edit func(*hiveRequest)
	}{
		{"canvas too wide", func(r *hiveRequest) { r.Width = 101 }},
		{"canvas too tall", func(r *hiveRequest) { r.Height = 101 }},
		{"too many lattice cells", func(r *hiveRequest) { r.Pitch = 0.001 }},
		{"invalid base color", func(r *hiveRequest) { r.BaseColor = "not a color!" }},
		{"invalid accent color", func(r *hiveRequest) { r.AccentColor = "url(#x)" }},
		{"invalid background", func(r *hiveRequest) { r.Background = "rgb(0,0,0)" }},
		{"missing fixed seed", func(r *hiveRequest) { r.Seed = " " }},
		{"invalid seed", func(r *hiveRequest) { r.Seed = "seed" }},
		{"unknown orientation", func(r *hiveRequest) { r.Orientation = "round" }},
		{"zero clusters", func(r *hiveRequest) { r.ClusterCount = 0 }},
		{"too many clusters", func(r *hiveRequest) { r.ClusterCount = 17 }},
		{"no style weight", func(r *hiveRequest) { r.HoneyWeight, r.HalftoneWeight = 0, 0 }},
		{"honey fill above one", func(r *hiveRequest) { r.HoneyFill = 1.5 }},
		{"one ribbon trace", func(r *hiveRequest) { r.RibbonTraces = 1 }},
		{"ribbon traces too wide", func(r *hiveRequest) { r.TraceSpacing = 0.2 }},
		{"base glow opacity above one", func(r *hiveRequest) { r.BaseGlowOpacity = 1.1 }},
		{"negative accent glow blur radius", func(r *hiveRequest) { r.AccentGlowBlurRadius = -0.1 }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := validHiveRequest()
			tt.edit(&req)
			if _, err := req.options(); err == nil {
				t.Fatal("expected invalid request to be rejected")
			}
		})
	}
}

func TestHandleHiveGenerateRejectsUnknownJSONFields(t *testing.T) {
	request := httptest.NewRequest(http.MethodPost, "/api/hive/generate", bytes.NewBufferString(`{"unexpected":true}`))
	response := httptest.NewRecorder()

	handleHiveGenerate(response, request)

	if response.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusBadRequest)
	}
}

// serveHive sends req to the generation handler with ctx as the request's
// context.
func serveHive(t *testing.T, ctx context.Context, req hiveRequest) *httptest.ResponseRecorder {
	t.Helper()
	body, err := json.Marshal(req)
	if err != nil {
		t.Fatal(err)
	}
	request := httptest.NewRequest(http.MethodPost, "/api/hive/generate", bytes.NewReader(body)).WithContext(ctx)
	response := httptest.NewRecorder()
	handleHiveGenerate(response, request)
	return response
}

func TestHandleHiveGenerateReturnsTheSeededSVG(t *testing.T) {
	slots := weblimit.NewSlots(1)
	setLimits(t, slots, weblimit.Timeout)

	response := serveHive(t, t.Context(), validHiveRequest())
	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d; body: %s", response.Code, http.StatusOK, response.Body)
	}
	var body generateResponse
	if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	options := hive.DefaultOptions()
	options.Seed = new(int64(42))
	want, err := hive.Generate(options)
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

func TestHandleHiveGenerateReportsATimeout(t *testing.T) {
	slots := weblimit.NewSlots(1)
	setLimits(t, slots, 0)

	response := serveHive(t, t.Context(), validHiveRequest())
	if response.Code != http.StatusGatewayTimeout {
		t.Errorf("status = %d, want %d; body: %s", response.Code, http.StatusGatewayTimeout, response.Body)
	}
	if len(slots) != 0 {
		t.Errorf("%d slots are still taken", len(slots))
	}
}
