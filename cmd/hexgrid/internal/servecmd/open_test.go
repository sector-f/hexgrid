package servecmd

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"

	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/generators/console"
	"github.com/sector-f/hexgrid/generators/genopts"
	"github.com/sector-f/hexgrid/generators/landscape"
	"github.com/sector-f/hexgrid/generators/motherboard"
)

// TestOpenReproducesEveryGenerator checks that the page of each generator can open
// the generator's SVGs, and that the settings that it gets generate the same SVG.
func TestOpenReproducesEveryGenerator(t *testing.T) {
	scenes := defaultScenes()
	seed := int64(-1<<63 + 1)
	scenes["landscape"] = func() (hexgrid.Scene, error) {
		o := landscape.DefaultOptions()
		// A small world keeps the test below the server's time limit when
		// the race detector slows it down.
		o.Width, o.Height, o.Seed = 5, 4, &seed
		o.WorldWidth, o.WorldHeight = 12, 12
		return landscape.GenerateScene(t.Context(), o)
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

func checkOpen(t *testing.T, generator string, build func() (hexgrid.Scene, error)) {
	t.Helper()
	scene, err := build()
	if err != nil {
		t.Fatal(err)
	}
	want, err := hexgrid.Render(scene)
	if err != nil {
		t.Fatal(err)
	}
	opened := postJSON[struct {
		Settings json.RawMessage
		Warnings []string
	}](t, "/api/"+generator+"/open", scene.Metadata)
	if len(opened.Warnings) > 0 {
		t.Errorf("warnings = %q, want none", opened.Warnings)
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
