package main

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/sector-f/hexgrid/internal/svgtest"
	"github.com/sector-f/hexgrid/internal/weblimit"
)

// webGenerators describes the page and the API of each generator.
var webGenerators = []struct {
	name string
	// validRequest returns a request that the API accepts.
	validRequest func() any
	// finePitchRequest returns a request with far too many lattice cells.
	finePitchRequest func() any
	// pageContains lists strings that the rendered page must contain.
	pageContains []string
}{
	{
		name:         "circuit",
		validRequest: func() any { return validCircuitRequest() },
		finePitchRequest: func() any {
			req := validCircuitRequest()
			req.RoutingPitch = 0.001
			return req
		},
		pageContains: []string{"componentCount", "routingPitch", "trackCountWeights", "traceClearance", "gridColor", "showLabels", "labelFontSize", "generationAttempts"},
	},
	{
		name:         "pcb",
		validRequest: func() any { return validPCBRequest() },
		finePitchRequest: func() any {
			req := validPCBRequest()
			req.Pitch = 0.001
			return req
		},
		pageContains: []string{"PCB Layout Generator", "constrainLayoutToPowerSourceTrapezoid", "powerSourceSpacing", "minPowerSourcesPerCluster", "maxPowerSourcesPerCluster", "interClusterTraces", "decorativeTraceCount", "decorativeTraceMinLength", "decorativeTraceMaxLength", "decorativeTraceMaxBends", "gridColor", "routeAttempts", "generationAttempts", "componentMinRadius", "componentMaxRadius", "powerSourceComponentRadius", "baseGlowEnabled", "baseGlowBlurRadius", "baseGlowOpacity", "accentGlowEnabled", "accentGlowBlurRadius", "accentGlowOpacity"},
	},
}

// decodeWithout encodes req, removes the named JSON fields, and decodes the
// result into defaults, in the way that the generation handlers do.
func decodeWithout[T any](t *testing.T, req, defaults T, names ...string) T {
	t.Helper()
	var object map[string]any
	if err := json.Unmarshal(encode(t, req), &object); err != nil {
		t.Fatal(err)
	}
	for _, name := range names {
		if _, ok := object[name]; !ok {
			t.Fatalf("the request has no %q field", name)
		}
		delete(object, name)
	}
	if err := decodeRequest(bytes.NewReader(encode(t, object)), &defaults); err != nil {
		t.Fatal(err)
	}
	return defaults
}

func encode(t *testing.T, value any) []byte {
	t.Helper()
	encoded, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	return encoded
}

// serve sends a request through the routes of the server, with ctx as the
// request's context.
func serve(ctx context.Context, method, path string, body []byte) *httptest.ResponseRecorder {
	request := httptest.NewRequest(method, path, bytes.NewReader(body)).WithContext(ctx)
	response := httptest.NewRecorder()
	newHandler().ServeHTTP(response, request)
	return response
}

// setLimits replaces the generation limits until the test ends.
func setLimits(t *testing.T, slots weblimit.Slots, timeout time.Duration) {
	t.Helper()
	previousSlots, previousTimeout := generationSlots, generationTimeout
	t.Cleanup(func() { generationSlots, generationTimeout = previousSlots, previousTimeout })
	generationSlots, generationTimeout = slots, timeout
}

func TestLandingPageLinksToBothGenerators(t *testing.T) {
	response := serve(t.Context(), http.MethodGet, "/", nil)
	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusOK)
	}
	for _, g := range webGenerators {
		if !strings.Contains(response.Body.String(), `href="/`+g.name+`"`) {
			t.Errorf("the landing page does not link to /%s", g.name)
		}
	}
}

func TestUnknownPathIsNotFound(t *testing.T) {
	if response := serve(t.Context(), http.MethodGet, "/nothing", nil); response.Code != http.StatusNotFound {
		t.Errorf("status = %d, want %d", response.Code, http.StatusNotFound)
	}
}

func TestGeneratorPages(t *testing.T) {
	for _, g := range webGenerators {
		t.Run(g.name, func(t *testing.T) {
			response := serve(t.Context(), http.MethodGet, "/"+g.name, nil)
			if response.Code != http.StatusOK {
				t.Fatalf("status = %d, want %d", response.Code, http.StatusOK)
			}
			if got := response.Header().Get("Content-Type"); got != "text/html; charset=utf-8" {
				t.Errorf("content type = %q, want HTML", got)
			}
			if got := response.Header().Get("X-Content-Type-Options"); got != "nosniff" {
				t.Errorf("X-Content-Type-Options = %q, want nosniff", got)
			}
			if response.Header().Get("Content-Security-Policy") == "" {
				t.Error("the page has no Content-Security-Policy")
			}
			body := response.Body.String()
			for _, want := range append([]string{`value="`, "fetch('/api/" + g.name + "/generate'"}, g.pageContains...) {
				if !strings.Contains(body, want) {
					t.Errorf("rendered HTML is missing %q", want)
				}
			}
			if strings.Contains(body, "{{.Seed}}") {
				t.Error("rendered HTML still contains the seed template placeholder")
			}
		})
	}
}

func TestGenerateAPI(t *testing.T) {
	for _, g := range webGenerators {
		path := "/api/" + g.name + "/generate"

		t.Run(g.name+" returns an SVG and releases its slot", func(t *testing.T) {
			slots := weblimit.NewSlots(1)
			setLimits(t, slots, weblimit.Timeout)

			response := serve(t.Context(), http.MethodPost, path, encode(t, g.validRequest()))
			if response.Code != http.StatusOK {
				t.Fatalf("status = %d, want %d; body: %s", response.Code, http.StatusOK, response.Body)
			}
			if got := response.Header().Get("Content-Type"); got != "application/json; charset=utf-8" {
				t.Errorf("content type = %q, want JSON", got)
			}
			var result generateResponse
			if err := json.Unmarshal(response.Body.Bytes(), &result); err != nil {
				t.Fatalf("decode response: %v", err)
			}
			svgtest.CheckWellFormed(t, result.SVG)
			if len(slots) != 0 {
				t.Errorf("%d slots are still taken", len(slots))
			}
		})

		// Apart from the part under test, each body below is a valid request, so
		// only that part can cause the rejection.
		valid := encode(t, g.validRequest())
		rejected := []struct {
			name    string
			body    []byte
			message string
		}{
			{"unknown field", bytes.Replace(valid, []byte("{"), []byte(`{"unexpected":true,`), 1), "unknown field"},
			{"trailing value", append(bytes.Clone(valid), " {}"...), "single JSON object"},
			{"oversized body", append(bytes.Repeat([]byte(" "), maxRequestBody), valid...), "too large"},
			{"too many lattice cells", encode(t, g.finePitchRequest()), "lattice cells"},
		}
		for _, tt := range rejected {
			t.Run(g.name+" rejects "+tt.name, func(t *testing.T) {
				response := serve(t.Context(), http.MethodPost, path, tt.body)
				if response.Code != http.StatusBadRequest {
					t.Fatalf("status = %d, want %d; body: %s", response.Code, http.StatusBadRequest, response.Body)
				}
				if !strings.Contains(response.Body.String(), tt.message) {
					t.Errorf("response %s does not mention %q", response.Body, tt.message)
				}
			})
		}

		t.Run(g.name+" reports a busy server", func(t *testing.T) {
			slots := weblimit.NewSlots(1)
			setLimits(t, slots, weblimit.Timeout)
			if !slots.Acquire(t.Context()) {
				t.Fatal("could not take the only slot")
			}
			ctx, cancel := context.WithCancel(t.Context())
			cancel()

			response := serve(ctx, http.MethodPost, path, valid)
			if response.Code != http.StatusServiceUnavailable {
				t.Errorf("status = %d, want %d; body: %s", response.Code, http.StatusServiceUnavailable, response.Body)
			}
		})

		t.Run(g.name+" reports a timeout", func(t *testing.T) {
			slots := weblimit.NewSlots(1)
			setLimits(t, slots, 0)

			response := serve(t.Context(), http.MethodPost, path, valid)
			if response.Code != http.StatusGatewayTimeout {
				t.Errorf("status = %d, want %d; body: %s", response.Code, http.StatusGatewayTimeout, response.Body)
			}
			if len(slots) != 0 {
				t.Errorf("%d slots are still taken", len(slots))
			}
		})
	}
}
