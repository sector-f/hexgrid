package servecmd

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"regexp"
	"slices"
	"strings"
	"testing"
)

func TestSharedColorPresetsAreValid(t *testing.T) {
	color := regexp.MustCompile(`^#[0-9a-f]{6}$`)
	names := make(map[string]bool)
	for _, preset := range sharedColorPresets {
		if preset.Name == "" || preset.Label == "" {
			t.Errorf("preset %+v has an empty name or label", preset)
		}
		if preset.Name == "default" {
			t.Errorf("preset %+v uses the name that pageColorPresets adds", preset)
		}
		if names[preset.Name] {
			t.Errorf("more than one preset has the name %q", preset.Name)
		}
		names[preset.Name] = true
		for _, value := range []string{preset.Base, preset.Accent, preset.Grid} {
			if !color.MatchString(value) {
				t.Errorf("preset %q has the invalid color %q", preset.Name, value)
			}
		}
		if preset.Background != "" && !color.MatchString(preset.Background) {
			t.Errorf("preset %q has the invalid background %q", preset.Name, preset.Background)
		}
	}
}

func TestPageColorPresetsNormalizeDefaults(t *testing.T) {
	got := pageColorPresets(colorPreset{Name: "x", Label: "y", Base: " #ABCDEF ", Accent: "#123456", Grid: "", Background: "transparent"})
	want := colorPreset{Name: "default", Label: "Default colors", Base: "#abcdef", Accent: "#123456", Grid: "#abcdef", Background: "", TileColor: "#20202a", TileVariation: 0.45}
	if got[0] != want {
		t.Errorf("first preset = %+v, want %+v", got[0], want)
	}
	if !slices.Equal(got[1:], sharedColorPresets) {
		t.Errorf("other presets = %+v, want the shared presets", got[1:])
	}

	if got := pageColorPresets(colorPreset{Background: "#0B0B16"})[0].Background; got != "#0b0b16" {
		t.Errorf("background = %q, want %q", got, "#0b0b16")
	}
	if got := pageColorPresets(colorPreset{Background: "none"})[0].Background; got != "" {
		t.Errorf("background = %q, want an empty string", got)
	}
}

func TestPageColorPresetsStartWithTheGeneratorDefaults(t *testing.T) {
	for _, test := range []struct {
		page    string
		presets []colorPreset
		base    string
		accent  string
		grid    string
	}{
		{page: "circuit", presets: circuitColorPresets, base: "#c7834a", accent: "#c7834a", grid: "#c7834a"},
		{page: "pcb", presets: pcbColorPresets, base: "#396cf8", accent: "#ff6a00", grid: "#396cf8"},
		{page: "city", presets: cityColorPresets, base: "#2bb3c0", accent: "#ff3fb4", grid: "#2bb3c0"},
		{page: "console", presets: consoleColorPresets, base: "#e8961e", accent: "#ff3b30", grid: "#e8961e"},
		{page: "stack", presets: stackColorPresets, base: "#7b5cf0", accent: "#2fd6a3", grid: "#7b5cf0"},
		{page: "breakout", presets: breakoutColorPresets, base: "#d6336c", accent: "#f2c230", grid: "#d6336c"},
		{page: "core", presets: coreColorPresets, base: "#1fa7c9", accent: "#ff6b2c", grid: "#1fa7c9"},
		{page: "serpent", presets: serpentColorPresets, base: "#e8364b", accent: "#f2a922", grid: "#e8364b"},
		{page: "district", presets: districtColorPresets, base: "#396cf8", accent: "#e0399a", grid: "#396cf8"},
		{page: "truchet", presets: truchetColorPresets, base: "#20c4b0", accent: "#f2a541", grid: "#20c4b0"},
		{page: "drainage", presets: drainageColorPresets, base: "#4c9be8", accent: "#e8e04c", grid: "#4c9be8"},
		{page: "dendrite", presets: dendriteColorPresets, base: "#a66cff", accent: "#7df9ff", grid: "#a66cff"},
		{page: "vault", presets: vaultColorPresets, base: "#3ddc97", accent: "#ff2e63", grid: "#3ddc97"},
		{page: "sigil", presets: sigilColorPresets, base: "#f2c14e", accent: "#b15eff", grid: "#f2c14e"},
		{page: "hive", presets: hiveColorPresets, base: "#f2b035", accent: "#3df2ff", grid: "#f2b035"},
		{page: "contour", presets: contourColorPresets, base: "#f2b035", accent: "#3df2ff", grid: "#f2b035"},
		{page: "landscape", presets: landscapeColorPresets, base: "#f2b035", accent: "#3df2ff", grid: "#f2b035"},
		{page: "fault", presets: faultColorPresets, base: "#2b7a8c", accent: "#ff4d6d", grid: "#2b7a8c"},
		{page: "pulse", presets: pulseColorPresets, base: "#2b7a8c", accent: "#ff4d6d", grid: "#2b7a8c"},
		{page: "virus", presets: virusColorPresets, base: "#1c71d8", accent: "#e01b24", grid: "#1c71d8"},
		{page: "motherboard", presets: motherboardColorPresets, base: "#396cf8", accent: "#ff6a00", grid: "#396cf8"},
	} {
		t.Run(test.page, func(t *testing.T) {
			want := colorPreset{Name: "default", Label: "Default colors", Base: test.base, Accent: test.accent, Grid: test.grid, TileColor: "#20202a", TileVariation: 0.45}
			if test.presets[0] != want {
				t.Errorf("first preset = %+v, want %+v", test.presets[0], want)
			}
			if !slices.Equal(test.presets[1:], sharedColorPresets) {
				t.Errorf("other presets = %+v, want the shared presets", test.presets[1:])
			}
		})
	}
}

func TestPagesOfferEveryColorPreset(t *testing.T) {
	for _, test := range []struct {
		path    string
		presets []colorPreset
		literal string
	}{
		{
			path:    "/city",
			presets: cityColorPresets,
			literal: "{ base: 'baseColor', accent: 'accentColor', grid: 'gridColor' }",
		},
		{
			path:    "/kowloon",
			presets: kowloonColorPresets,
			literal: "{ base: 'baseColor', accent: 'accentColor', second: 'secondColor', third: 'thirdColor', lamp: 'lampColor', grid: 'gridColor' }",
		},
		{
			path:    "/rupture",
			presets: ruptureColorPresets,
			literal: "{ base: 'baseColor', accent: 'accentColor', second: 'secondColor', grid: 'gridColor' }",
		},
		{
			path:    "/containment",
			presets: containmentColorPresets,
			literal: "{ base: 'baseColor', accent: 'accentColor', second: 'secondColor', grid: 'gridColor' }",
		},
		{
			path:    "/hardware",
			presets: hardwareColorPresets,
			literal: "{ base: 'baseColor', accent: 'accentColor', second: 'secondColor', third: 'thirdColor', fourth: 'fourthColor', grid: 'gridColor' }",
		},
		{
			path:    "/void",
			presets: voidColorPresets,
			literal: "{ base: ['baseColor', 'deadColor'], accent: 'accentColor', grid: 'gridColor' }",
		},
		{
			path:    "/collision",
			presets: collisionColorPresets,
			literal: "{ base: 'baseColor', accent: 'accentColor', second: 'secondColor', grid: 'gridColor' }",
		},
		{
			path:    "/console",
			presets: consoleColorPresets,
			literal: "{ base: 'baseColor', accent: 'accentColor', grid: 'gridColor' }",
		},
		{
			path:    "/serpent",
			presets: serpentColorPresets,
			literal: "{ base: 'baseColor', accent: 'accentColor', grid: 'gridColor' }",
		},
		{
			path:    "/core",
			presets: coreColorPresets,
			literal: "{ base: 'baseColor', accent: 'accentColor', grid: 'gridColor' }",
		},
		{
			path:    "/breakout",
			presets: breakoutColorPresets,
			literal: "{ base: 'baseColor', accent: 'accentColor', grid: 'gridColor' }",
		},
		{
			path:    "/stack",
			presets: stackColorPresets,
			literal: "{ base: 'baseColor', accent: 'accentColor', grid: 'gridColor' }",
		},
		{
			path:    "/district",
			presets: districtColorPresets,
			literal: "{ base: 'baseColor', accent: 'accentColor', grid: 'gridColor' }",
		},
		{
			path:    "/truchet",
			presets: truchetColorPresets,
			literal: "{ base: 'baseColor', accent: 'accentColor', grid: 'gridColor' }",
		},
		{
			path:    "/drainage",
			presets: drainageColorPresets,
			literal: "{ base: 'baseColor', accent: 'accentColor', grid: 'gridColor' }",
		},
		{
			path:    "/dendrite",
			presets: dendriteColorPresets,
			literal: "{ base: 'baseColor', accent: 'accentColor', grid: 'gridColor' }",
		},
		{
			path:    "/vault",
			presets: vaultColorPresets,
			literal: "{ base: 'baseColor', accent: 'accentColor', grid: 'gridColor' }",
		},
		{
			path:    "/sigil",
			presets: sigilColorPresets,
			literal: "{ base: 'baseColor', accent: 'accentColor', grid: 'gridColor' }",
		},
		{
			path:    "/pcb",
			presets: pcbColorPresets,
			literal: "{ base: 'baseColor', accent: 'accentColor', grid: 'gridColor' }",
		},
		{
			path:    "/hive",
			presets: hiveColorPresets,
			literal: "{ base: 'baseColor', accent: 'accentColor' }",
		},
		{
			path:    "/contour",
			presets: contourColorPresets,
			literal: "{ base: 'baseColor', accent: 'accentColor' }",
		},
		{
			path:    "/landscape",
			presets: landscapeColorPresets,
			literal: "{ base: 'landColor', accent: 'waterColor' }",
		},
		{
			path:    "/fault",
			presets: faultColorPresets,
			literal: "{ base: 'baseColor', accent: 'accentColor', grid: 'gridColor' }",
		},
		{
			path:    "/pulse",
			presets: pulseColorPresets,
			literal: "{ base: 'baseColor', accent: 'accentColor', grid: 'gridColor' }",
		},
		{
			path:    "/virus",
			presets: virusColorPresets,
			literal: "{ base: 'baseColor', accent: 'accentColor', grid: 'gridColor' }",
		},
		{
			path:    "/motherboard",
			presets: motherboardColorPresets,
			literal: "{ base: ['baseColor', 'fillerColor'], accent: 'accentColor', grid: 'gridColor' }",
		},
		{
			path:    "/circuit",
			presets: circuitColorPresets,
			literal: "{ base: 'color', accent: 'fontColor', grid: 'gridColor' }",
		},
	} {
		t.Run(test.path, func(t *testing.T) {
			response := httptest.NewRecorder()
			newServeMux().ServeHTTP(response, httptest.NewRequest(http.MethodGet, test.path, nil))
			if response.Code != http.StatusOK {
				t.Fatalf("status = %d, want %d", response.Code, http.StatusOK)
			}
			body := response.Body.String()
			script, err := staticFiles.ReadFile("web/static" + test.path + ".js")
			if err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(string(script), "presetInputs: "+test.literal) {
				t.Errorf("the page script does not contain %q", "presetInputs: "+test.literal)
			}

			want := []string{
				`<script type="application/json" id="colorPresets">[{"name":"default","label":"Default colors",`,
			}
			for _, preset := range test.presets {
				want = append(want, fmt.Sprintf(`<option value="%s">%s</option>`, preset.Name, preset.Label))
			}
			for _, s := range want {
				if !strings.Contains(body, s) {
					t.Errorf("page does not contain %q", s)
				}
			}
			if strings.Contains(body, "{{") {
				t.Error("page contains an unexecuted template action")
			}
		})
	}
}

// TestPresetTilesSuitTheBackground checks that every preset with a light
// background sets its own tiles, because the usual tiles are dark, and that the
// tiles of a preset are about as bright as its background.
func TestPresetTilesSuitTheBackground(t *testing.T) {
	brightness := func(color string) int {
		var r, g, b int
		if _, err := fmt.Sscanf(color, "#%02x%02x%02x", &r, &g, &b); err != nil {
			t.Fatalf("invalid color %q: %v", color, err)
		}
		return (r + g + b) / 3
	}
	for _, preset := range sharedColorPresets {
		if (preset.TileColor != "") != (preset.TileVariation > 0) {
			t.Errorf("preset %q has the tile color %q and the tile variation %g, want both or neither", preset.Name, preset.TileColor, preset.TileVariation)
		}
		background := brightness(preset.Background)
		if preset.TileColor == "" {
			if background > 0x80 {
				t.Errorf("preset %q has a light background and no tiles of its own", preset.Name)
			}
			continue
		}
		if tiles := brightness(preset.TileColor); max(tiles-background, background-tiles) > 40 {
			t.Errorf("preset %q has the background %q and the tile color %q, which differ too much in brightness", preset.Name, preset.Background, preset.TileColor)
		}
	}
}
