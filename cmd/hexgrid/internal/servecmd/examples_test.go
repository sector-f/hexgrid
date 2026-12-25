package servecmd

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/sector-f/hexgrid"
)

// TestExamplesOpen checks that every page except for that of the circuit generator has examples, that the page can show the
// settings of each one, and that each one has a picture.
func TestExamplesOpen(t *testing.T) {
	get := func(path string) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		newServeMux().ServeHTTP(w, httptest.NewRequest(http.MethodGet, path, nil))
		return w
	}
	for _, page := range generatorPages {
		var examples []struct {
			Name, Title, Metadata string
		}
		response := get("/api/" + page.Name + "/examples")
		if err := json.Unmarshal(response.Body.Bytes(), &examples); err != nil || len(examples) == 0 && page.Name != "circuit" {
			t.Errorf("%s has %d examples (error %v)", page.Name, len(examples), err)
		}
		if got := response.Header().Get("Content-Type"); !strings.HasPrefix(got, "application/json") {
			t.Errorf("%s: the content type of the examples is %q", page.Name, got)
		}
		for _, example := range examples {
			if example.Title == "" {
				t.Errorf("%s: the example %s has no title", page.Name, example.Name)
			}
			if picture := get("/examples/" + page.Name + "/" + example.Name + ".jpg"); picture.Code != http.StatusOK || picture.Header().Get("Content-Type") != "image/jpeg" {
				t.Errorf("%s: the example %s has no picture", page.Name, example.Name)
			}
			var metadata hexgrid.GenerationMetadata
			if err := json.Unmarshal([]byte(example.Metadata), &metadata); err != nil {
				t.Fatal(err)
			}
			_, warnings, err := settingsReaders[page.Name](metadata)
			if err != nil || len(warnings) > 0 {
				t.Errorf("%s: the example %s opens with error %v and warnings %v; run web/examples/generate.go after the examples change", page.Name, example.Name, err, warnings)
			}
		}
	}
}

func TestScreenLooksAreValid(t *testing.T) {
	names := map[string]bool{}
	for _, look := range screenLooks {
		if names[look.Name] || look.Name == "" || look.Label == "" {
			t.Errorf("the look %q has no unique name, or no label", look.Name)
		}
		names[look.Name] = true
		view := defaultViewOptions()
		view.Screen = look.Screen
		if err := view.validate(); err != nil {
			t.Errorf("%s: %v", look.Name, err)
		}
	}
}
