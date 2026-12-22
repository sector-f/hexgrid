package servecmd

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"regexp"
	"strings"
	"testing"

	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/internal/svgtest"
	"github.com/sector-f/hexgrid/view"
)

// TestPagesOfferEveryViewOption checks that the editor and every generator page
// except the landscape page have one input for each option of the views.
func TestPagesOfferEveryViewOption(t *testing.T) {
	inputName := regexp.MustCompile(`<(?:input|select)[^>]* data-view="(\w+)"`)
	want := map[string]bool{"Name": true}
	for _, field := range reflect.VisibleFields(reflect.TypeFor[view.Options]()) {
		if !field.Anonymous && field.Name != "Seed" {
			want[field.Name] = true
		}
	}
	for _, page := range append([]generatorPage{editorPage}, generatorPages...) {
		response := httptest.NewRecorder()
		newServeMux().ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/"+page.Name, nil))
		got := map[string]bool{}
		for _, match := range inputName.FindAllStringSubmatch(response.Body.String(), -1) {
			got[match[1]] = true
		}
		if page.Name == "landscape" {
			if len(got) > 0 {
				t.Errorf("the landscape page offers views")
			}
			continue
		}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("%s: view inputs = %v, want %v", page.Name, got, want)
		}
	}
}

func postGenerate(t *testing.T, generator, body string) *httptest.ResponseRecorder {
	t.Helper()
	response := httptest.NewRecorder()
	newServeMux().ServeHTTP(response, httptest.NewRequest(http.MethodPost, "/api/"+generator+"/generate", strings.NewReader(body)))
	return response
}

// TestEveryGeneratorDrawsEveryView checks the SVG and that the editor can open
// it, because the import API reads the same metadata.
func TestEveryGeneratorDrawsEveryView(t *testing.T) {
	for _, page := range generatorPages {
		if page.Name == "landscape" {
			continue
		}
		t.Run(page.Name, func(t *testing.T) {
			t.Parallel()
			for _, name := range []string{view.Tilted, view.City} {
				response := postGenerate(t, page.Name, `{"Seed": "7", "SeedSet": true, "View": {"Name": "`+name+`"}}`)
				if response.Code != http.StatusOK {
					t.Fatalf("%s: status = %d: %s", name, response.Code, response.Body)
				}
				var got generateResponse
				if err := json.NewDecoder(response.Body).Decode(&got); err != nil {
					t.Fatal(err)
				}
				svgtest.CheckWellFormed(t, got.SVG)
				metadata, err := hexgrid.ReadGenerationMetadata([]byte(got.SVG))
				if err != nil {
					t.Fatal(err)
				}
				recorded, err := view.FromMetadata(metadata)
				if err != nil {
					t.Fatal(err)
				}
				want, err := view.DefaultOptions(name).Normalize()
				if err != nil {
					t.Fatal(err)
				}
				if recorded != want {
					t.Errorf("%s: the metadata records %+v, want the defaults of the view", name, recorded)
				}
				body, err := json.Marshal(metadata)
				if err != nil {
					t.Fatal(err)
				}
				if response := postImport(t, string(body)); response.Code != http.StatusOK {
					t.Errorf("%s: import status = %d: %s", name, response.Code, response.Body)
				}
			}
		})
	}
}

func TestInvalidViewsAreRejected(t *testing.T) {
	for _, body := range []string{
		`{"View": {"Name": "sideways"}}`,
		`{"View": {"Name": "city", "Fog": 2}}`,
		`{"View": {"Name": "city", "Mist": 1}}`,
		`{"View": {"Name": "city", "SkyColor": "url(#x)"}}`,
		`{"View": 3}`,
	} {
		if response := postGenerate(t, "vault", body); response.Code != http.StatusBadRequest {
			t.Errorf("%s: status = %d, want %d", body, response.Code, http.StatusBadRequest)
		}
	}
	if response := postGenerate(t, "landscape", `{"View": {"Name": "city"}}`); response.Code != http.StatusBadRequest {
		t.Errorf("landscape: status = %d, want %d", response.Code, http.StatusBadRequest)
	}
}

func TestEditorDrawsTheView(t *testing.T) {
	request := twoLayerRequest()
	request.View = json.RawMessage(`{"Name": "city", "Fog": 0.2}`)
	status, got := postEditorRender(t, request)
	if status != http.StatusOK {
		t.Fatalf("status = %d: %s", status, got["error"])
	}
	if string(got["centerlines"]) != "null" || string(got["labels"]) != "null" {
		t.Errorf("centerlines and labels = %s, %s, want null", got["centerlines"], got["labels"])
	}
	var svg string
	if err := json.Unmarshal(got["svg"], &svg); err != nil {
		t.Fatal(err)
	}
	svgtest.CheckWellFormed(t, svg)
	metadata, err := hexgrid.ReadGenerationMetadata([]byte(svg))
	if err != nil {
		t.Fatal(err)
	}
	if recorded, err := view.FromMetadata(metadata); err != nil || recorded.Name != view.City || recorded.Fog != 0.2 {
		t.Errorf("the metadata records the view %+v (error %v)", recorded, err)
	}
	if strings.Contains(string(metadata.Options), `"view"`) {
		t.Error("the layout in the metadata repeats the view")
	}

	request.View = json.RawMessage(`{"Name": "city", "Zoom": 0}`)
	if status, _ := postEditorRender(t, request); status != http.StatusBadRequest {
		t.Errorf("status of an invalid view = %d, want %d", status, http.StatusBadRequest)
	}
}
