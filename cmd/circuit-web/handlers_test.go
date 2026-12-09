package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/sector-f/hexgrid/internal/svgtest"
)

// postGenerate sends body to the generation handler.
func postGenerate(body []byte) *httptest.ResponseRecorder {
	request := httptest.NewRequest(http.MethodPost, "/api/generate", bytes.NewReader(body))
	response := httptest.NewRecorder()
	handleGenerate(response, request)
	return response
}

// validRequestBody returns the JSON encoding of validGenerateRequest.
func validRequestBody(t *testing.T) []byte {
	t.Helper()
	body, err := json.Marshal(validGenerateRequest())
	if err != nil {
		t.Fatal(err)
	}
	return body
}

func TestHandleIndexRendersCircuitInterface(t *testing.T) {
	request := httptest.NewRequest(http.MethodGet, "/", nil)
	response := httptest.NewRecorder()

	handleIndex(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusOK)
	}
	if got := response.Header().Get("Content-Type"); got != "text/html; charset=utf-8" {
		t.Fatalf("content type = %q, want HTML", got)
	}
	for _, want := range []string{"componentCount", "routingPitch", "trackCountWeights", "traceClearance", "gridColor", "showLabels", "labelFontSize", "fallbackEdgeOrder", "useDeterministicRouteCost", "generationAttempts"} {
		if !bytes.Contains(response.Body.Bytes(), []byte(want)) {
			t.Errorf("rendered HTML is missing %q", want)
		}
	}
	if bytes.Contains(response.Body.Bytes(), []byte("{{.Seed}}")) {
		t.Fatal("rendered HTML still contains the seed template placeholder")
	}
	if !bytes.Contains(response.Body.Bytes(), []byte("value=\"")) {
		t.Fatal("rendered HTML does not contain form values")
	}
}

func TestHandleGenerateRejectsUnknownJSONFields(t *testing.T) {
	// The rest of the request is valid, so only the unknown field can cause the
	// rejection.
	body := bytes.Replace(validRequestBody(t), []byte("{"), []byte(`{"unexpected":true,`), 1)

	response := postGenerate(body)

	if response.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusBadRequest)
	}
	if !bytes.Contains(response.Body.Bytes(), []byte("unknown field")) {
		t.Fatalf("response %s does not mention the unknown field", response.Body)
	}
}

func TestHandleGenerateRejectsTrailingJSONValues(t *testing.T) {
	// handleGenerate decodes only the first JSON value, so it currently returns
	// 200 for this request. pcb-web returns 400. Remove this skip when
	// circuit-web rejects trailing values.
	t.Skip("known bug: circuit-web accepts trailing JSON values")

	// The first value is a valid request, so only the trailing value can cause
	// the rejection.
	body := append(validRequestBody(t), []byte(" {}")...)

	response := postGenerate(body)

	if response.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusBadRequest)
	}
}

func TestHandleGenerateReturnsSVG(t *testing.T) {
	response := postGenerate(validRequestBody(t))

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d; body: %s", response.Code, http.StatusOK, response.Body)
	}
	if got := response.Header().Get("Content-Type"); got != "application/json; charset=utf-8" {
		t.Fatalf("content type = %q, want JSON", got)
	}
	var result generateResponse
	if err := json.Unmarshal(response.Body.Bytes(), &result); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	svgtest.CheckWellFormed(t, result.SVG)
}
