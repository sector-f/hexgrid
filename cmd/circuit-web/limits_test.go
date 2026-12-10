package main

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/sector-f/hexgrid/internal/weblimit"
)

// setLimits replaces the generation limits until the test ends.
func setLimits(t *testing.T, slots weblimit.Slots, timeout time.Duration) {
	t.Helper()
	previousSlots, previousTimeout := generationSlots, generationTimeout
	t.Cleanup(func() { generationSlots, generationTimeout = previousSlots, previousTimeout })
	generationSlots, generationTimeout = slots, timeout
}

// serveRequest sends req to the generation handler with ctx as the request's context.
func serveRequest(t *testing.T, ctx context.Context, req generateRequest) *httptest.ResponseRecorder {
	t.Helper()
	body, err := json.Marshal(req)
	if err != nil {
		t.Fatal(err)
	}
	request := httptest.NewRequest(http.MethodPost, "/api/generate", bytes.NewReader(body)).WithContext(ctx)
	response := httptest.NewRecorder()
	handleGenerate(response, request)
	return response
}

func TestHandleGenerateReleasesItsSlot(t *testing.T) {
	slots := weblimit.NewSlots(1)
	setLimits(t, slots, weblimit.Timeout)

	response := serveRequest(t, t.Context(), validGenerateRequest())
	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d; body: %s", response.Code, http.StatusOK, response.Body)
	}
	if len(slots) != 0 {
		t.Errorf("%d slots are still taken", len(slots))
	}
}

func TestHandleGenerateReportsABusyServer(t *testing.T) {
	slots := weblimit.NewSlots(1)
	setLimits(t, slots, weblimit.Timeout)
	if !slots.Acquire(t.Context()) {
		t.Fatal("could not take the only slot")
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	response := serveRequest(t, ctx, validGenerateRequest())
	if response.Code != http.StatusServiceUnavailable {
		t.Errorf("status = %d, want %d; body: %s", response.Code, http.StatusServiceUnavailable, response.Body)
	}
}

func TestHandleGenerateReportsATimeout(t *testing.T) {
	slots := weblimit.NewSlots(1)
	setLimits(t, slots, 0)

	response := serveRequest(t, t.Context(), validGenerateRequest())
	if response.Code != http.StatusGatewayTimeout {
		t.Errorf("status = %d, want %d; body: %s", response.Code, http.StatusGatewayTimeout, response.Body)
	}
	if len(slots) != 0 {
		t.Errorf("%d slots are still taken", len(slots))
	}
}

func TestHandleGenerateRejectsTooManyLatticeCells(t *testing.T) {
	req := validGenerateRequest()
	req.RoutingPitch = 0.001

	response := serveRequest(t, t.Context(), req)
	if response.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d; body: %s", response.Code, http.StatusBadRequest, response.Body)
	}
	if !bytes.Contains(response.Body.Bytes(), []byte("lattice cells")) {
		t.Errorf("response %s does not mention the lattice cells", response.Body)
	}
}
