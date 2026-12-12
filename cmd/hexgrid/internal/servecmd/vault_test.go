package servecmd

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"github.com/sector-f/hexgrid/generators/vault"
	"github.com/sector-f/hexgrid/internal/weblimit"
)

func validVaultRequest() vaultRequest {
	request := defaultVaultRequest()
	request.Seed = "42"
	request.SeedSet = true
	return request
}

func TestVaultRequestMapsToOptions(t *testing.T) {
	req := vaultRequest{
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
		AccentGlow:                  true,
		AccentGlowBlurRadius:        0.07,
		AccentGlowOpacity:           0.8,
		VaultCount:                  4,
		Walls:                       3,
		GatesPerWall:                3,
		WallLines:                   2,
		CorridorStep:                3,
		Straightness:                0.2,
		IntrusionRoute:              false,
		Trunks:                      false,
		TrunkLines:                  1,
		Pitch:                       0.2,
		ComponentStrokeWidth:        0.01,
		ComponentMiddleHexagonScale: 0.65,
		ComponentInnerHexagonScale:  0.3,
		TraceStrokeWidth:            0.008,
		TraceSpacing:                0.025,
		NodeRadius:                  0.012,
		ShowBackgroundGrid:          true,
		GridStrokeWidth:             0.004,
		Seed:                        " 42 ",
		SeedSet:                     true,
	}

	got, err := req.options()
	if err != nil {
		t.Fatal(err)
	}
	want := vault.Options{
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
		AccentGlow:                  true,
		AccentGlowBlurRadius:        0.07,
		AccentGlowOpacity:           0.8,
		VaultCount:                  4,
		Walls:                       3,
		GatesPerWall:                3,
		WallLines:                   2,
		CorridorStep:                3,
		Straightness:                0.2,
		IntrusionRoute:              false,
		Trunks:                      false,
		TrunkLines:                  1,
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

func TestEmptyVaultRequestDescribesDefaultOptions(t *testing.T) {
	req, err := decodeVaultRequest(bytes.NewBufferString(`{}`))
	if err != nil {
		t.Fatal(err)
	}
	got, err := req.options()
	if err != nil {
		t.Fatal(err)
	}
	if want := vault.DefaultOptions(); !reflect.DeepEqual(got, want) {
		t.Errorf("options = %+v, want %+v", got, want)
	}
}

func TestVaultRequestAllowsRandomSeed(t *testing.T) {
	req := validVaultRequest()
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

func TestVaultRequestRejectsInvalidOptions(t *testing.T) {
	tests := []struct {
		name string
		edit func(*vaultRequest)
	}{
		{"canvas too wide", func(r *vaultRequest) { r.Width = 101 }},
		{"canvas too tall", func(r *vaultRequest) { r.Height = 101 }},
		{"too many lattice cells", func(r *vaultRequest) { r.Pitch = 0.001 }},
		{"invalid base color", func(r *vaultRequest) { r.BaseColor = "not a color!" }},
		{"invalid accent color", func(r *vaultRequest) { r.AccentColor = "url(#x)" }},
		{"invalid grid color", func(r *vaultRequest) { r.GridColor = "not a color!" }},
		{"invalid background", func(r *vaultRequest) { r.Background = "rgb(0,0,0)" }},
		{"missing fixed seed", func(r *vaultRequest) { r.Seed = " " }},
		{"invalid seed", func(r *vaultRequest) { r.Seed = "seed" }},
		{"unknown orientation", func(r *vaultRequest) { r.Orientation = "round" }},
		{"too many vaults", func(r *vaultRequest) { r.VaultCount = 9 }},
		{"zero walls", func(r *vaultRequest) { r.Walls = 0 }},
		{"too many gates", func(r *vaultRequest) { r.GatesPerWall = 5 }},
		{"four wall lines", func(r *vaultRequest) { r.WallLines = 4 }},
		{"corridor step above four", func(r *vaultRequest) { r.CorridorStep = 5 }},
		{"straightness above one", func(r *vaultRequest) { r.Straightness = 1.1 }},
		{"zero trunk lines", func(r *vaultRequest) { r.TrunkLines = 0 }},
		{"bundles too wide", func(r *vaultRequest) { r.TraceSpacing = 0.2 }},
		{"base glow opacity above one", func(r *vaultRequest) { r.BaseGlowOpacity = 1.1 }},
		{"negative accent glow blur radius", func(r *vaultRequest) { r.AccentGlowBlurRadius = -0.1 }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := validVaultRequest()
			tt.edit(&req)
			if _, err := req.options(); err == nil {
				t.Fatal("expected invalid request to be rejected")
			}
		})
	}
}

// TestHandleVaultPageSendsEveryRequestField checks that the page's script
// sends each field of vaultRequest, so that the page and the server stay in
// step when a field is added.
func TestHandleVaultPageSendsEveryRequestField(t *testing.T) {
	request := httptest.NewRequest(http.MethodGet, "/vault", nil)
	response := httptest.NewRecorder()

	handleVaultPage(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusOK)
	}
	if got := response.Header().Get("Content-Type"); got != "text/html; charset=utf-8" {
		t.Fatalf("content type = %q, want HTML", got)
	}
	page := response.Body.String()
	fields := reflect.TypeFor[vaultRequest]()
	for i := range fields.NumField() {
		name := fields.Field(i).Tag.Get("json")
		// The script writes each field either as "name: value" or, when a
		// variable has the field's name, in the shorthand form "name,".
		line := "\n          " + name
		if !strings.Contains(page, line+":") && !strings.Contains(page, line+",") {
			t.Errorf("the page does not send the %q field", name)
		}
	}
	if strings.Contains(page, "{{.Seed}}") {
		t.Error("rendered HTML still contains the seed template placeholder")
	}
}

func TestHandleVaultGenerateRejectsUnknownJSONFields(t *testing.T) {
	request := httptest.NewRequest(http.MethodPost, "/api/vault/generate", bytes.NewBufferString(`{"unexpected":true}`))
	response := httptest.NewRecorder()

	handleVaultGenerate(response, request)

	if response.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusBadRequest)
	}
}

// serveVault sends req to the generation handler with ctx as the request's
// context.
func serveVault(t *testing.T, ctx context.Context, req vaultRequest) *httptest.ResponseRecorder {
	t.Helper()
	body, err := json.Marshal(req)
	if err != nil {
		t.Fatal(err)
	}
	request := httptest.NewRequest(http.MethodPost, "/api/vault/generate", bytes.NewReader(body)).WithContext(ctx)
	response := httptest.NewRecorder()
	handleVaultGenerate(response, request)
	return response
}

func TestHandleVaultGenerateReturnsTheSeededSVG(t *testing.T) {
	slots := weblimit.NewSlots(1)
	setLimits(t, slots, weblimit.Timeout)

	response := serveVault(t, t.Context(), validVaultRequest())
	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d; body: %s", response.Code, http.StatusOK, response.Body)
	}
	var body generateResponse
	if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	options := vault.DefaultOptions()
	options.Seed = new(int64(42))
	want, err := vault.Generate(options)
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

func TestHandleVaultGenerateReportsATimeout(t *testing.T) {
	slots := weblimit.NewSlots(1)
	setLimits(t, slots, 0)

	response := serveVault(t, t.Context(), validVaultRequest())
	if response.Code != http.StatusGatewayTimeout {
		t.Errorf("status = %d, want %d; body: %s", response.Code, http.StatusGatewayTimeout, response.Body)
	}
	if len(slots) != 0 {
		t.Errorf("%d slots are still taken", len(slots))
	}
}
