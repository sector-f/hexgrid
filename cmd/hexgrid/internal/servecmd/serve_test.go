package servecmd

import (
	"io"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/sector-f/hexgrid/internal/weblimit"
)

// pageSendsField reports whether the script of a generator page sends the
// request field with the given JSON name. createGeneratorPage in
// generator.html adds the background and seed fields to every request. The
// page's own call to createGeneratorPage lists the other fields, each on a
// line of its own in the form "name: value".
func pageSendsField(page, name string) bool {
	switch name {
	case "background", "seed", "seedSet":
		return strings.Contains(page, "function createGeneratorPage(page)")
	}
	_, call, found := strings.Cut(page, "createGeneratorPage({")
	if !found {
		return false
	}
	call, _, _ = strings.Cut(call, "</script>")
	return regexp.MustCompile(`\n\s*` + regexp.QuoteMeta(name) + `: `).MatchString(call)
}

// setLimits replaces the generation limits until the test ends.
func setLimits(t *testing.T, slots weblimit.Slots, timeout time.Duration) {
	t.Helper()
	previousSlots, previousTimeout := generationSlots, generationTimeout
	t.Cleanup(func() { generationSlots, generationTimeout = previousSlots, previousTimeout })
	generationSlots, generationTimeout = slots, timeout
}

func TestServeMuxRoutes(t *testing.T) {
	tests := []struct {
		method string
		path   string
		body   string
		status int
		want   []string
	}{
		{http.MethodGet, "/", "", http.StatusOK, []string{`href="/circuit"`, `href="/pcb"`, `href="/district"`, `href="/truchet"`, `href="/drainage"`, `href="/dendrite"`, `href="/vault"`, `href="/sigil"`, `href="/editor"`, "/images/circuit.svg"}},
		{http.MethodGet, "/images/circuit.svg", "", http.StatusOK, []string{"<svg"}},
		{http.MethodGet, "/images/missing.svg", "", http.StatusNotFound, nil},
		{http.MethodGet, "/images/generate.sh", "", http.StatusNotFound, nil},
		{http.MethodGet, "/images/", "", http.StatusNotFound, nil},
		{http.MethodGet, "/circuit", "", http.StatusOK, []string{"Circuit Motif Generator", "'/api/circuit/generate'"}},
		{http.MethodGet, "/pcb", "", http.StatusOK, []string{"PCB Layout Generator", "'/api/pcb/generate'"}},
		{http.MethodPost, "/api/circuit/generate", "{}", http.StatusOK, []string{`"svg"`}},
		{http.MethodGet, "/district", "", http.StatusOK, []string{"District Map Generator", "'/api/district/generate'"}},
		{http.MethodGet, "/truchet", "", http.StatusOK, []string{"Truchet Tile Generator", "'/api/truchet/generate'"}},
		{http.MethodGet, "/drainage", "", http.StatusOK, []string{"Drainage Network Generator", "'/api/drainage/generate'"}},
		{http.MethodGet, "/dendrite", "", http.StatusOK, []string{"Dendrite Generator", "'/api/dendrite/generate'"}},
		{http.MethodGet, "/vault", "", http.StatusOK, []string{"Data Vault Generator", "'/api/vault/generate'"}},
		{http.MethodGet, "/sigil", "", http.StatusOK, []string{"Sigil Generator", "'/api/sigil/generate'"}},
		{http.MethodGet, "/editor", "", http.StatusOK, []string{"Editor", "'/api/editor/render'", `"layers":[{"name":"Base"`}},
		{http.MethodPost, "/api/pcb/generate", "{}", http.StatusOK, []string{`"svg"`}},
		{http.MethodPost, "/api/district/generate", "{}", http.StatusOK, []string{`"svg"`}},
		{http.MethodPost, "/api/truchet/generate", "{}", http.StatusOK, []string{`"svg"`}},
		{http.MethodPost, "/api/drainage/generate", "{}", http.StatusOK, []string{`"svg"`}},
		{http.MethodPost, "/api/dendrite/generate", "{}", http.StatusOK, []string{`"svg"`}},
		{http.MethodPost, "/api/vault/generate", "{}", http.StatusOK, []string{`"svg"`}},
		{http.MethodPost, "/api/sigil/generate", "{}", http.StatusOK, []string{`"svg"`}},
		{http.MethodPost, "/api/editor/render", "{}", http.StatusOK, []string{`"svg"`}},
		{http.MethodPost, "/api/editor/import", "{}", http.StatusBadRequest, []string{"cannot import"}},
		{http.MethodGet, "/unknown", "", http.StatusNotFound, nil},
		{http.MethodGet, "/api/pcb/generate", "", http.StatusMethodNotAllowed, nil},
	}
	handler := securityHeaders(newServeMux())
	for _, tt := range tests {
		request := httptest.NewRequest(tt.method, tt.path, strings.NewReader(tt.body))
		response := httptest.NewRecorder()

		handler.ServeHTTP(response, request)

		if response.Code != tt.status {
			t.Errorf("%s %s: status = %d, want %d", tt.method, tt.path, response.Code, tt.status)
			continue
		}
		if response.Header().Get("Content-Security-Policy") == "" {
			t.Errorf("%s %s: the response has no content security policy", tt.method, tt.path)
		}
		for _, want := range tt.want {
			if !strings.Contains(response.Body.String(), want) {
				t.Errorf("%s %s: response is missing %q", tt.method, tt.path, want)
			}
		}
	}
}

// TestGeneratorPagesMatchRoutesAndImages checks that every entry of
// generatorPages has a page whose navigation bar marks the entry as the current
// page, a card image, and a card on the landing page.
func TestGeneratorPagesMatchRoutesAndImages(t *testing.T) {
	handler := newServeMux()
	get := func(path string) *httptest.ResponseRecorder {
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, path, nil))
		return response
	}

	landing := get("/").Body.String()
	for _, page := range append(generatorPages, editorPage) {
		response := get("/" + page.Name)
		if response.Code != http.StatusOK {
			t.Errorf("/%s: status = %d, want %d", page.Name, response.Code, http.StatusOK)
			continue
		}
		// The editor's link has a class attribute after aria-current.
		current := `<a href="/` + page.Name + `" aria-current="page"`
		if !strings.Contains(response.Body.String(), current) {
			t.Errorf("/%s: the navigation bar does not contain %q", page.Name, current)
		}
		if got := strings.Count(response.Body.String(), `" aria-current="page"`); got != 1 {
			t.Errorf("/%s: the navigation bar marks %d links as current, want 1", page.Name, got)
		}

		// Every generator page can open its design in the editor.
		if page != editorPage && !strings.Contains(response.Body.String(), `id="openInEditorButton"`) {
			t.Errorf("/%s: the page has no Open in Editor button", page.Name)
		}

		image := "/images/" + page.Name + ".svg"
		if response := get(image); response.Code != http.StatusOK {
			t.Errorf("%s: status = %d, want %d", image, response.Code, http.StatusOK)
		}
		if !strings.Contains(landing, image) {
			t.Errorf("the landing page does not use %s", image)
		}
	}
}

func TestGenerateHandlersRejectOversizedBodies(t *testing.T) {
	body := `{"seed":"` + strings.Repeat("1", maxRequestBody) + `"}`
	for _, path := range []string{"/api/circuit/generate", "/api/pcb/generate", "/api/district/generate", "/api/truchet/generate", "/api/drainage/generate", "/api/dendrite/generate", "/api/vault/generate", "/api/sigil/generate", "/api/editor/render", "/api/editor/import"} {
		request := httptest.NewRequest(http.MethodPost, path, strings.NewReader(body))
		response := httptest.NewRecorder()

		newServeMux().ServeHTTP(response, request)

		if response.Code != http.StatusBadRequest {
			t.Errorf("%s: status = %d, want %d", path, response.Code, http.StatusBadRequest)
		}
	}
}

func TestServeReportsAnInvalidAddress(t *testing.T) {
	cmd := NewCommand()
	cmd.SetArgs([]string{"--addr=127.0.0.1:-1"})
	cmd.SetOut(io.Discard)
	cmd.SetErr(io.Discard)
	if err := cmd.Execute(); err == nil {
		t.Fatal("expected an error")
	}
}
