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
	"github.com/sector-f/hexgrid/generators/console"
	"github.com/sector-f/hexgrid/generators/deco"
	"github.com/sector-f/hexgrid/generators/genopts"
	"github.com/sector-f/hexgrid/generators/landscape"
	"github.com/sector-f/hexgrid/generators/motherboard"
	"github.com/sector-f/hexgrid/generators/void"
	"github.com/sector-f/hexgrid/internal/goldentest"
	"github.com/sector-f/hexgrid/screen"
)

// TestOpenReproducesEveryGenerator checks that the page of each generator can open
// the generator's SVGs, and that the settings that it gets generate the same SVG.
func TestOpenReproducesEveryGenerator(t *testing.T) {
	if goldentest.RaceEnabled {
		t.Skip("comparing the output of every generator gains nothing from the race detector, which makes it very slow")
	}
	scenes := defaultScenes()
	seed := int64(-1<<63 + 1)
	scenes["landscape"] = func() (hexgrid.Scene, error) {
		o := landscape.DefaultOptions()
		// A small world keeps the test short.
		o.Width, o.Height, o.Seed = 5, 4, &seed
		o.WorldWidth, o.WorldHeight = 12, 12
		return landscape.GenerateScene(t.Context(), o)
	}
	scenes["deco"] = func() (hexgrid.Scene, error) {
		o := deco.DefaultOptions()
		o.Seed, o.Image = &seed, deco.ImageProcessor
		return deco.GenerateScene(t.Context(), o)
	}
	scenes["void"] = func() (hexgrid.Scene, error) {
		o := void.DefaultOptions()
		o.Seed, o.Breaches = &seed, 2
		return void.GenerateScene(t.Context(), o)
	}
	if len(scenes) != len(settingsReaders) {
		t.Errorf("the test covers %d generators, and the server opens %d", len(scenes), len(settingsReaders))
	}
	for _, category := range generatorCategories {
		for _, page := range category.Generators {
			if settingsReaders[page.Name] == nil {
				t.Errorf("the %s page cannot open an SVG", page.Name)
			}
		}
	}

	// More designs, with options that JSON leaves out or that no page shows.
	for name, design := range map[string]struct {
		generator string
		build     func() (hexgrid.Scene, error)
	}{
		"brightness, tiles, and frame": {"console", func() (hexgrid.Scene, error) {
			o := console.DefaultOptions()
			o.Seed = &seed
			o.Light.Edges, o.Light.Lamps = 0.35, 0
			o.BackgroundTiles, o.TileOpacity, o.TileDamage = genopts.BackgroundTilesHolo, 0.3, 0
			o.Frame, o.FrameLabels = "hud", []hexgrid.FrameLabel{{Name: "UNIT", Text: "7"}}
			o.Wear, o.Scale, o.LineWeight = 0.2, 1.1, 1.3
			o.Background, o.BaseColor = "black", "Gold"
			o.BaseGlow, o.BaseGlowStyle = true, hexgrid.GlowStyleLaser
			return console.GenerateScene(t.Context(), o)
		}},
		"exact contacts": {"motherboard", func() (hexgrid.Scene, error) {
			o := motherboard.DefaultOptions()
			o.Seed, o.ExactTopPowerSources = &seed, true
			return motherboard.GenerateScene(t.Context(), o)
		}},
	} {
		t.Run(name, func(t *testing.T) { checkOpen(t, design.generator, design.build) })
	}
	for name, build := range scenes {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			checkOpen(t, name, build)
		})
	}
}

// openedSettings is an openResponse whose settings are still JSON.
type openedSettings struct {
	Settings  json.RawMessage
	HasScreen bool
	Warnings  []string
}

// TestOpenRestoresLight checks that an SVG of each page with a screen view brings
// back every setting of the light and of the screen.
func TestOpenRestoresLight(t *testing.T) {
	// change gives every number of a struct a new value that is valid for all of the
	// settings, and it turns every other setting on or off. The texts are areas of the effect.
	change := func(fields map[string]any) {
		i := 0
		for name, value := range fields {
			if on, ok := value.(bool); ok {
				fields[name] = !on
			} else if _, ok := value.(string); ok {
				fields[name] = screen.AreaScreens
			} else if name != "DPI" {
				i++
				fields[name] = value.(float64)/2 + 0.001*float64(i)
			}
		}
		if _, ok := fields["DPI"]; ok {
			fields["Seed"], fields["ScanLinePitch"] = 17.0, 0.05
		}
	}
	tested := 0
	for name := range settingsReaders {
		w := httptest.NewRecorder()
		newServeMux().ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/"+name, nil))
		if !strings.Contains(w.Body.String(), `"Screen":`) {
			continue
		}
		tested++
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			first := postJSON[openedSettings](t, "/api/"+name+"/open", `{"generator": "`+name+`", "options": {}}`)
			var settings map[string]any
			if err := json.Unmarshal(first.Settings, &settings); err != nil {
				t.Fatal(err)
			}
			change(settings["Light"].(map[string]any))
			change(settings["Screen"].(map[string]any))
			settings["Seed"], settings["SeedSet"] = "5", true
			body, err := json.Marshal(settings)
			if err != nil {
				t.Fatal(err)
			}

			saved := postJSON[generateResponse](t, "/api/"+name+"/generate", string(body))
			metadata, err := hexgrid.ReadGenerationMetadata([]byte(saved.SVG))
			if err != nil {
				t.Fatal(err)
			}
			encoded, err := json.Marshal(metadata)
			if err != nil {
				t.Fatal(err)
			}
			opened := postJSON[openedSettings](t, "/api/"+name+"/open", string(encoded))
			if !opened.HasScreen {
				t.Error("the page does not learn that the SVG records the screen settings")
			}
			var got map[string]any
			if err := json.Unmarshal(opened.Settings, &got); err != nil {
				t.Fatal(err)
			}
			for _, part := range []string{"Light", "Screen"} {
				if !reflect.DeepEqual(got[part], settings[part]) {
					t.Errorf("%s = %v, want %v", part, got[part], settings[part])
				}
			}
			if again := postJSON[generateResponse](t, "/api/"+name+"/generate", string(opened.Settings)); again.SVG != saved.SVG {
				t.Error("the opened settings generate a different SVG")
			}
			if name != "void" && name != "deco" {
				// The editor accepts the same metadata.
				postJSON[editorImportResponse](t, "/api/editor/import", string(encoded))
			}
		})
	}
	if tested < 7 {
		t.Errorf("the test covers %d pages, want at least 7", tested)
	}
}

// TestOpenScreenSettings checks how the server reads screen settings that another
// version of the program recorded.
func TestOpenScreenSettings(t *testing.T) {
	open := func(recorded string) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		body := `{"generator": "console", "algorithmVersion": 1, "seed": 7, "options": {}, "screen": ` + recorded + `}`
		newServeMux().ServeHTTP(w, httptest.NewRequest(http.MethodPost, "/api/console/open", strings.NewReader(body)))
		return w
	}
	w := open(`{"DPI": 600, "Glow": 2, "Later": 1}`)
	var opened struct {
		Settings struct{ Screen screen.Options }
	}
	if err := json.Unmarshal(w.Body.Bytes(), &opened); err != nil {
		t.Fatal(err)
	}
	want := defaultViewOptions().Screen
	want.Glow = 2
	if opened.Settings.Screen != want {
		t.Errorf("status %d and screen settings %+v, want %+v", w.Code, opened.Settings.Screen, want)
	}
	for _, recorded := range []string{`{"Glow": -1}`, `{"Glow": "high"}`, `3`} {
		if w := open(recorded); w.Code != http.StatusUnprocessableEntity || !strings.Contains(w.Body.String(), "screen settings") {
			t.Errorf("%s: status %d and body %s", recorded, w.Code, w.Body)
		}
	}
}

func checkOpen(t *testing.T, generator string, build func() (hexgrid.Scene, error)) {
	t.Helper()
	scene, err := build()
	if err != nil {
		t.Fatal(err)
	}
	opened := postJSON[openedSettings](t, "/api/"+generator+"/open", scene.Metadata)
	if len(opened.Warnings) > 0 || opened.HasScreen {
		t.Errorf("warnings = %q and hasScreen = %t, want neither", opened.Warnings, opened.HasScreen)
	}
	// The page also records the settings of the screen view.
	if strings.Contains(string(opened.Settings), `"Screen":`) {
		if scene.Metadata, err = recordScreen(scene.Metadata, defaultViewOptions().Screen); err != nil {
			t.Fatal(err)
		}
	}
	want, err := hexgrid.Render(scene)
	if err != nil {
		t.Fatal(err)
	}
	if got := postJSON[generateResponse](t, "/api/"+generator+"/generate", string(opened.Settings)); got.SVG != want {
		t.Error("the settings generate a different SVG")
	}
}

func TestOpenErrors(t *testing.T) {
	metadata := func(change func(m *hexgrid.GenerationMetadata)) string {
		m := hexgrid.GenerationMetadata{Generator: "console", AlgorithmVersion: console.AlgorithmVersion, Options: json.RawMessage(`{"Seed": 7}`)}
		change(&m)
		data, err := json.Marshal(m)
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
	}
	from := func(generator string) string {
		return metadata(func(m *hexgrid.GenerationMetadata) { m.Generator = generator })
	}
	options := func(text string) string {
		return metadata(func(m *hexgrid.GenerationMetadata) { m.Options = json.RawMessage(text) })
	}
	for name, test := range map[string]struct {
		path, body string
		status     int
		want       string
	}{
		"another generator": {"console", from("city"), http.StatusBadRequest, "Open it on the City page or in the editor instead."},
		"landscape":         {"console", from("landscape"), http.StatusBadRequest, "Open it on the Landscape page instead."},
		"editor":            {"console", from("editor"), http.StatusBadRequest, "comes from the editor"},
		"unknown generator": {"console", from("mosaic"), http.StatusBadRequest, `mosaic`},
		"unknown page":      {"mosaic", from("mosaic"), http.StatusNotFound, "there is no"},
		"not metadata":      {"console", `{"Width": 4}`, http.StatusBadRequest, "invalid request"},
		"web limit":         {"console", options(`{"Width": 101}`), http.StatusUnprocessableEntity, "cannot exceed 100 inches"},
		"invalid option":    {"console", options(`{"Light": {"Edges": 2}}`), http.StatusUnprocessableEntity, "edge light"},
		"word list":         {"circuit", strings.Replace(options(`{"LabelWordList": ["X"]}`), "console", "circuit", 1), http.StatusUnprocessableEntity, "word list"},
	} {
		w := httptest.NewRecorder()
		newServeMux().ServeHTTP(w, httptest.NewRequest(http.MethodPost, "/api/"+test.path+"/open", strings.NewReader(test.body)))
		if w.Code != test.status || !strings.Contains(w.Body.String(), test.want) {
			t.Errorf("%s: status %d and body %s, want status %d and %q", name, w.Code, w.Body, test.status, test.want)
		}
	}

	old := postJSON[openResponse](t, "/api/console/open", metadata(func(m *hexgrid.GenerationMetadata) { m.AlgorithmVersion = 99 }))
	if len(old.Warnings) != 1 || !strings.Contains(old.Warnings[0], "different version of the console generator") {
		t.Errorf("warnings = %q, want one about the version", old.Warnings)
	}
}

// TestPagesHaveOpenButton checks that each page has one button and one file input to
// open an SVG.
func TestPagesHaveOpenButton(t *testing.T) {
	ids := regexp.MustCompile(` id="open(Button|File)"`)
	for path := range settingsReaders {
		w := httptest.NewRecorder()
		newServeMux().ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/"+path, nil))
		if n := len(ids.FindAllString(w.Body.String(), -1)); n != 2 {
			t.Errorf("the %s page has %d of the 2 elements", path, n)
		}
	}
}
