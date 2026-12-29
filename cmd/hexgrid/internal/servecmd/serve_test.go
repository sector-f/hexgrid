package servecmd

import (
	"context"
	"encoding/json"
	"io"
	"io/fs"
	"maps"
	"net/http"
	"net/http/httptest"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/sector-f/hexgrid/internal/weblimit"
)

// setSlots replaces the generation slots until the test ends.
func setSlots(t *testing.T, slots weblimit.Slots) {
	t.Helper()
	previous := generationSlots
	t.Cleanup(func() { generationSlots = previous })
	generationSlots = slots
}

// cancelledContext returns the context of a request whose client is gone.
func cancelledContext(t *testing.T) context.Context {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	return ctx
}

func TestServeMuxRoutes(t *testing.T) {
	tests := []struct {
		method string
		path   string
		body   string
		status int
		want   []string
	}{
		{http.MethodGet, "/", "", http.StatusOK, []string{`href="/circuit"`, `href="/pcb"`, `href="/motherboard"`, `href="/breakout"`, `href="/district"`, `href="/city"`, `href="/kowloon"`, `href="/console"`, `href="/stack"`, `href="/truchet"`, `href="/drainage"`, `href="/dendrite"`, `href="/vault"`, `href="/sigil"`, `href="/core"`, `href="/serpent"`, `href="/hive"`, `href="/contour"`, `href="/landscape"`, `href="/fault"`, `href="/rupture"`, `href="/containment"`, `href="/void"`, `href="/deco"`, `href="/collision"`, `href="/pulse"`, `href="/virus"`, `href="/editor"`, "/images/circuit.svg"}},
		{http.MethodGet, "/images/circuit.svg", "", http.StatusOK, []string{"<svg"}},
		{http.MethodGet, "/images/missing.svg", "", http.StatusNotFound, nil},
		{http.MethodGet, "/images/generate.sh", "", http.StatusNotFound, nil},
		{http.MethodGet, "/images/", "", http.StatusNotFound, nil},
		{http.MethodGet, "/circuit", "", http.StatusOK, []string{"<h1>Circuit", `src="/static/circuit.js"`}},
		{http.MethodGet, "/pcb", "", http.StatusOK, []string{"<h1>PCB", `src="/static/pcb.js"`}},
		{http.MethodPost, "/api/circuit/generate", "{}", http.StatusOK, []string{`"svg"`}},
		{http.MethodGet, "/city", "", http.StatusOK, []string{"<h1>City", `src="/static/city.js"`}},
		{http.MethodGet, "/kowloon", "", http.StatusOK, []string{"<h1>Kowloon", `src="/static/kowloon.js"`}},
		{http.MethodGet, "/rupture", "", http.StatusOK, []string{"<h1>Rupture", `src="/static/rupture.js"`}},
		{http.MethodGet, "/console", "", http.StatusOK, []string{"<h1>Console", `src="/static/console.js"`}},
		{http.MethodGet, "/deco", "", http.StatusOK, []string{"<h1>Deco", `src="/static/deco.js"`}},
		{http.MethodGet, "/void", "", http.StatusOK, []string{"<h1>Void", `src="/static/void.js"`}},
		{http.MethodGet, "/stack", "", http.StatusOK, []string{"<h1>Stack", `src="/static/stack.js"`}},
		{http.MethodGet, "/breakout", "", http.StatusOK, []string{"<h1>Breakout", `src="/static/breakout.js"`}},
		{http.MethodGet, "/core", "", http.StatusOK, []string{"<h1>Core", `src="/static/core.js"`}},
		{http.MethodGet, "/serpent", "", http.StatusOK, []string{"<h1>Serpent", `src="/static/serpent.js"`}},
		{http.MethodGet, "/district", "", http.StatusOK, []string{"<h1>District Map", `src="/static/district.js"`}},
		{http.MethodGet, "/truchet", "", http.StatusOK, []string{"<h1>Truchet Tile", `src="/static/truchet.js"`}},
		{http.MethodGet, "/drainage", "", http.StatusOK, []string{"<h1>Drainage Network", `src="/static/drainage.js"`}},
		{http.MethodGet, "/dendrite", "", http.StatusOK, []string{"<h1>Dendrite", `src="/static/dendrite.js"`}},
		{http.MethodGet, "/vault", "", http.StatusOK, []string{"<h1>Data Vault", `src="/static/vault.js"`}},
		{http.MethodGet, "/sigil", "", http.StatusOK, []string{"<h1>Sigil", `src="/static/sigil.js"`}},
		{http.MethodGet, "/hive", "", http.StatusOK, []string{"<h1>Hive", `src="/static/hive.js"`}},
		{http.MethodGet, "/contour", "", http.StatusOK, []string{"<h1>Contour", `src="/static/contour.js"`}},
		{http.MethodGet, "/landscape", "", http.StatusOK, []string{"<h1>Landscape", `src="/static/landscape.js"`}},
		{http.MethodGet, "/fault", "", http.StatusOK, []string{"<h1>Fault", `src="/static/fault.js"`}},
		{http.MethodGet, "/pulse", "", http.StatusOK, []string{"<h1>Pulse", `src="/static/pulse.js"`}},
		{http.MethodGet, "/virus", "", http.StatusOK, []string{"<h1>Virus", `src="/static/virus.js"`}},
		{http.MethodGet, "/motherboard", "", http.StatusOK, []string{"<h1>Motherboard", `src="/static/motherboard.js"`}},
		{http.MethodGet, "/editor", "", http.StatusOK, []string{"Editor", `src="/static/editor.js"`, `"layers":[{"name":"Base"`}},
		{http.MethodGet, "/static/truchet.js", "", http.StatusOK, []string{"'/api/truchet/generate'"}},
		{http.MethodGet, "/static/editor.js", "", http.StatusOK, []string{"'/api/editor/render'"}},
		{http.MethodGet, "/static/missing.js", "", http.StatusNotFound, nil},
		{http.MethodPost, "/api/pcb/generate", "{}", http.StatusOK, []string{`"svg"`}},
		{http.MethodPost, "/api/city/generate", "{}", http.StatusOK, []string{`"svg"`}},
		{http.MethodPost, "/api/kowloon/generate", "{}", http.StatusOK, []string{`"svg"`}},
		{http.MethodPost, "/api/rupture/generate", "{}", http.StatusOK, []string{`"svg"`}},
		{http.MethodPost, "/api/containment/generate", "{}", http.StatusOK, []string{`"svg"`}},
		{http.MethodPost, "/api/deco/generate", "{}", http.StatusOK, []string{`"svg"`}},
		{http.MethodPost, "/api/void/generate", "{}", http.StatusOK, []string{`"svg"`}},
		{http.MethodPost, "/api/collision/generate", "{}", http.StatusOK, []string{`"svg"`}},
		{http.MethodPost, "/api/console/generate", "{}", http.StatusOK, []string{`"svg"`}},
		{http.MethodPost, "/api/stack/generate", "{}", http.StatusOK, []string{`"svg"`}},
		{http.MethodPost, "/api/breakout/generate", "{}", http.StatusOK, []string{`"svg"`}},
		{http.MethodPost, "/api/core/generate", "{}", http.StatusOK, []string{`"svg"`}},
		{http.MethodPost, "/api/serpent/generate", "{}", http.StatusOK, []string{`"svg"`}},
		{http.MethodPost, "/api/district/generate", "{}", http.StatusOK, []string{`"svg"`}},
		{http.MethodPost, "/api/truchet/generate", "{}", http.StatusOK, []string{`"svg"`}},
		{http.MethodPost, "/api/drainage/generate", "{}", http.StatusOK, []string{`"svg"`}},
		{http.MethodPost, "/api/dendrite/generate", "{}", http.StatusOK, []string{`"svg"`}},
		{http.MethodPost, "/api/vault/generate", "{}", http.StatusOK, []string{`"svg"`}},
		{http.MethodPost, "/api/sigil/generate", "{}", http.StatusOK, []string{`"svg"`}},
		{http.MethodPost, "/api/hive/generate", "{}", http.StatusOK, []string{`"svg"`}},
		{http.MethodPost, "/api/contour/generate", "{}", http.StatusOK, []string{`"svg"`}},
		// The default landscape takes several seconds, so this request is small.
		{http.MethodPost, "/api/landscape/generate", `{"Width":3,"Height":2,"Pitch":0.1,"WorldWidth":12,"WorldHeight":12}`, http.StatusOK, []string{`"svg"`}},
		{http.MethodPost, "/api/fault/generate", "{}", http.StatusOK, []string{`"svg"`}},
		{http.MethodPost, "/api/pulse/generate", "{}", http.StatusOK, []string{`"svg"`}},
		{http.MethodPost, "/api/virus/generate", "{}", http.StatusOK, []string{`"svg"`}},
		{http.MethodPost, "/api/motherboard/generate", "{}", http.StatusOK, []string{`"svg"`}},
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
		if policy := response.Header().Get("Content-Security-Policy"); !strings.Contains(policy, "script-src 'self';") {
			t.Errorf("%s %s: the content security policy %q does not limit scripts to the server's own files", tt.method, tt.path, policy)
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
		// The generator links sit inside dropdown menus, so they have a
		// role attribute before href. The editor link has href first.
		body := response.Body.String()
		hasHref := strings.Contains(body, `href="/`+page.Name+`"`)
		hasCurrent := strings.Contains(body, `aria-current="page"`)
		if !(hasHref && hasCurrent) {
			t.Errorf("/%s: the navigation bar does not mark the page as current", page.Name)
		}
		if got := strings.Count(body, `" aria-current="page"`); got != 1 {
			t.Errorf("/%s: the navigation bar marks %d links as current, want 1", page.Name, got)
		}

		// Every generator page can open its design in the editor.
		if page != editorPage && !strings.Contains(body, `id="openInEditorButton"`) {
			t.Errorf("/%s: the page has no Open in editor button", page.Name)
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
	for _, path := range []string{"/api/circuit/generate", "/api/pcb/generate", "/api/motherboard/generate", "/api/breakout/generate", "/api/district/generate", "/api/city/generate", "/api/kowloon/generate", "/api/console/generate", "/api/stack/generate", "/api/truchet/generate", "/api/drainage/generate", "/api/dendrite/generate", "/api/vault/generate", "/api/sigil/generate", "/api/core/generate", "/api/serpent/generate", "/api/hive/generate", "/api/contour/generate", "/api/landscape/generate", "/api/fault/generate", "/api/rupture/generate", "/api/containment/generate", "/api/void/generate", "/api/deco/generate", "/api/collision/generate", "/api/pulse/generate", "/api/virus/generate", "/api/editor/render", "/api/editor/import"} {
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

// TestGeneratorPagesNameEveryRequestField checks that the options form of each
// generator page has one named input for each field of the page's request,
// apart from the fields that the shared script fills in itself. It also checks
// that the form names no field that the request lacks, because the server
// rejects unknown fields.
func TestGeneratorPagesNameEveryRequestField(t *testing.T) {
	inputName := regexp.MustCompile(`<(?:input|select)[^>]* name="([\w.]+)"`)
	for _, test := range []struct {
		path     string
		defaults any
	}{
		{"/circuit", defaultCircuitRequest()},
		{"/pcb", defaultPCBRequest()},
		{"/city", defaultCityRequest()},
		{"/kowloon", defaultKowloonRequest()},
		{"/rupture", defaultRuptureRequest()},
		{"/containment", defaultContainmentRequest()},
		{"/deco", defaultDecoRequest()},
		{"/void", defaultVoidRequest()},
		{"/collision", defaultCollisionRequest()},
		{"/console", defaultConsoleRequest()},
		{"/stack", defaultStackRequest()},
		{"/breakout", defaultBreakoutRequest()},
		{"/core", defaultCoreRequest()},
		{"/serpent", defaultSerpentRequest()},
		{"/district", defaultDistrictRequest()},
		{"/truchet", defaultTruchetRequest()},
		{"/drainage", defaultDrainageRequest()},
		{"/dendrite", defaultDendriteRequest()},
		{"/vault", defaultVaultRequest()},
		{"/sigil", defaultSigilRequest()},
		{"/hive", defaultHiveRequest()},
		{"/contour", defaultContourRequest()},
		{"/landscape", defaultLandscapeRequest()},
		{"/fault", defaultFaultRequest()},
		{"/pulse", defaultPulseRequest()},
		{"/virus", defaultVirusRequest()},
		{"/motherboard", defaultMotherboardRequest()},
	} {
		t.Run(test.path, func(t *testing.T) {
			response := httptest.NewRecorder()
			newServeMux().ServeHTTP(response, httptest.NewRequest(http.MethodGet, test.path, nil))
			if response.Code != http.StatusOK {
				t.Fatalf("status = %d, want %d", response.Code, http.StatusOK)
			}
			_, form, _ := strings.Cut(response.Body.String(), `<form id="optionsForm"`)
			form, _, _ = strings.Cut(form, "</form>")
			named := map[string]bool{}
			for _, match := range inputName.FindAllStringSubmatch(form, -1) {
				named[match[1]] = true
			}

			encoded, err := json.Marshal(test.defaults)
			if err != nil {
				t.Fatal(err)
			}
			var fields map[string]any
			if err := json.Unmarshal(encoded, &fields); err != nil {
				t.Fatal(err)
			}
			// The shared script sends these fields from the background and seed
			// controls, which have no names.
			for _, field := range []string{"Background", "Seed", "SeedSet"} {
				if _, ok := fields[field]; !ok {
					t.Errorf("the request has no %q field", field)
				}
				delete(fields, field)
			}
			// The circuit request has a word list field that the page leaves out.
			if test.path == "/circuit" {
				delete(fields, "LabelWordList")
			}
			// The view switch and the buttons that save a view set these fields.
			if _, ok := test.defaults.(interface{ hasViews() }); ok {
				delete(fields, "View")
				delete(fields["Screen"].(map[string]any), "DPI")
			}
			// The name of the input of a nested field has a dot.
			for field, value := range maps.Clone(fields) {
				if nested, ok := value.(map[string]any); ok {
					delete(fields, field)
					for name, value := range nested {
						fields[field+"."+name] = value
					}
				}
			}
			// frame.js sends the labels of the frame from rows that it creates.
			delete(fields, "FrameLabels")
			// The PCB, motherboard, and console generators draw only pointy hexagons, and
			// the city, kowloon, stack, and containment generators draw only flat ones, so
			// their pages have no orientation input.
			if test.path == "/pcb" || test.path == "/motherboard" || test.path == "/city" || test.path == "/kowloon" || test.path == "/console" || test.path == "/stack" || test.path == "/containment" {
				delete(fields, "Orientation")
			}
			// Only these generators mark the screens in their designs, as TestScreenAreas checks.
			if test.path != "/console" && test.path != "/deco" {
				delete(fields, "Screen.TubeArea")
				delete(fields, "Screen.GlassArea")
			}

			for field := range fields {
				if slices.Contains(unusedFields[strings.TrimPrefix(test.path, "/")], field) {
					if named[field] {
						t.Errorf("the form has an input named %q, which has no effect", field)
					}
					continue
				}
				if !named[field] {
					t.Errorf("the form has no input named %q", field)
				}
			}
			for name := range named {
				if _, ok := fields[name]; !ok {
					t.Errorf("the form names %q, which is not a field of the request", name)
				}
			}
		})
	}
}

// unusedFields lists the fields of genopts.Lattice that a generator accepts and never
// uses. The pages leave them out.
var unusedFields = map[string][]string{
	"breakout":    {"NodeRadius", "TerminalStyle"},
	"console":     {"NodeRadius", "TerminalStyle"},
	"deco":        {"NodeRadius", "TerminalStyle", "ComponentMiddleHexagonScale", "ComponentInnerHexagonScale"},
	"void":        {"NodeRadius", "TerminalStyle", "ComponentMiddleHexagonScale", "ComponentInnerHexagonScale"},
	"containment": {"NodeRadius", "TerminalStyle", "ComponentMiddleHexagonScale", "ComponentInnerHexagonScale"},
	"collision":   {"NodeRadius", "TerminalStyle", "TraceSpacing", "ComponentMiddleHexagonScale", "ComponentInnerHexagonScale"},
	"rupture":     {"NodeRadius", "TerminalStyle", "TraceSpacing", "ComponentMiddleHexagonScale", "ComponentInnerHexagonScale"},
	"stack":       {"NodeRadius", "TerminalStyle", "TraceSpacing", "ComponentMiddleHexagonScale", "ComponentInnerHexagonScale"},
	"core":        {"NodeRadius", "TerminalStyle", "TraceSpacing"},
	"kowloon":     {"NodeRadius", "TerminalStyle", "TraceSpacing"},
	"serpent":     {"NodeRadius", "TerminalStyle", "TraceSpacing"},
}

// TestUnusedFieldsHaveNoEffect checks that the settings that the pages leave out do not
// change the drawing.
func TestUnusedFieldsHaveNoEffect(t *testing.T) {
	values := map[string]string{"NodeRadius": "0.031", "TerminalStyle": `"solid"`, "TraceSpacing": "0.017", "ComponentMiddleHexagonScale": "0.8", "ComponentInnerHexagonScale": "0.2"}
	metadata := regexp.MustCompile(`(?s)<metadata.*?</metadata>`)
	for name, fields := range unusedFields {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			draw := func(changes string) string {
				body := `{"Width": 9, "Height": 8, "Seed": "7", "SeedSet": true` + changes + `}`
				w := httptest.NewRecorder()
				newServeMux().ServeHTTP(w, httptest.NewRequest(http.MethodPost, "/api/"+name+"/generate", strings.NewReader(body)))
				var response generateResponse
				if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil || response.SVG == "" {
					t.Fatalf("status %d: %s", w.Code, w.Body)
				}
				return metadata.ReplaceAllString(response.SVG, "")
			}
			usual := draw("")
			for _, field := range fields {
				if draw(`, "`+field+`": `+values[field]) != usual {
					t.Errorf("%s changes the drawing", field)
				}
			}
		})
	}
}

// TestStaticScriptsAreJavaScript checks that the server sends each page script
// with a JavaScript content type, because browsers refuse to run an ES module
// with any other type.
func TestStaticScriptsAreJavaScript(t *testing.T) {
	names, err := fs.Glob(staticFiles, "web/static/*.js")
	if err != nil {
		t.Fatal(err)
	}
	if len(names) == 0 {
		t.Fatal("no scripts are embedded")
	}
	for _, name := range names {
		path := "/static/" + strings.TrimPrefix(name, "web/static/")
		response := httptest.NewRecorder()
		newServeMux().ServeHTTP(response, httptest.NewRequest(http.MethodGet, path, nil))
		if response.Code != http.StatusOK {
			t.Errorf("GET %s: status = %d, want %d", path, response.Code, http.StatusOK)
		}
		if got := response.Header().Get("Content-Type"); !strings.HasPrefix(got, "text/javascript") {
			t.Errorf("GET %s: content type = %q, want JavaScript", path, got)
		}
	}
}
