package servecmd

import (
	"encoding/json"
	"html"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/sector-f/hexgrid/internal/goldentest"
)

// TestEveryPageOffersTheTiles checks that the page and the API of each generator
// with background tiles know every tile option, and that the editor opens the
// result.
func TestEveryPageOffersTheTiles(t *testing.T) {
	if goldentest.RaceEnabled {
		t.Skip("comparing the output of every generator gains nothing from the race detector, which makes it very slow")
	}
	for _, generator := range []string{
		"breakout", "circuit", "city", "console", "collision", "containment", "contour", "core", "dendrite", "district", "drainage", "fault", "hardware", "hive", "kowloon",
		"motherboard", "pcb", "pulse", "rupture", "serpent", "sigil", "stack", "truchet", "vault", "virus", "void",
	} {
		t.Run(generator, func(t *testing.T) {
			t.Parallel()
			call := func(method, path, body string) string {
				t.Helper()
				w := httptest.NewRecorder()
				newServeMux().ServeHTTP(w, httptest.NewRequest(method, path, strings.NewReader(body)))
				if w.Code != http.StatusOK {
					t.Fatalf("%s %s: status %d: %.300s", method, path, w.Code, w.Body)
				}
				return w.Body.String()
			}

			page := call("GET", "/"+generator, "")
			for _, want := range []string{
				`name="BackgroundTiles"`, `value="holo"`, `name="TileColor"`, `name="TileVariation"`,
				`name="TileScale"`, `name="TileOpacity"`, `name="TileDamage"`, `"TileOpacity":0.6`, `"TileDamage":0`,
			} {
				if !strings.Contains(page, want) {
					t.Errorf("the page lacks %s", want)
				}
			}

			response := call("POST", "/api/"+generator+"/generate",
				`{"BackgroundTiles": "holo", "TileOpacity": 0.3, "TileDamage": 0.4, "Seed": "4", "SeedSet": true}`)
			var result struct{ SVG string }
			if err := json.Unmarshal([]byte(response), &result); err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(result.SVG, `<g id="background-tiles" opacity="0.3"`) {
				t.Error("the SVG lacks the tiles")
			}
			if generator == "void" || generator == "hardware" {
				return // The editor cannot open these designs.
			}
			_, metadata, _ := strings.Cut(result.SVG, `<metadata id="hexgrid-generation">`)
			metadata, _, _ = strings.Cut(metadata, "</metadata>")
			response = call("POST", "/api/editor/import", html.UnescapeString(metadata))
			var imported editorImportResponse
			if err := json.Unmarshal([]byte(response), &imported); err != nil {
				t.Fatal(err)
			}
			if l := imported.Layout; l.BackgroundTiles != "holo" || l.TileOpacity != 0.3 || l.TileDamage != 0.4 || len(l.Regions) == 0 {
				t.Errorf("the editor has %q tiles with opacity %g, damage %g, and %d regions", l.BackgroundTiles, l.TileOpacity, l.TileDamage, len(l.Regions))
			}
		})
	}
}
