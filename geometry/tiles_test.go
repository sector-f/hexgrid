package geometry

import (
	"fmt"
	"regexp"
	"strings"
	"testing"
)

func mosaicTestScene(width float64) Scene {
	return Scene{
		Width: width, Height: 3, Orientation: "pointy", Color: "#ffffff",
		Grid:  Grid{Pitch: 0.4, Radius: 0.2, StrokeWidth: 0.01},
		Tiles: Tiles{Style: TileStyleMosaic, Color: "#404040", Variation: 0.5, Radius: 0.2, Seed: 1},
	}
}

var (
	tilePathPattern = regexp.MustCompile(`<path d="([^"]*)"\s+fill="(#[0-9a-f]{6})"`)
	tileGroup       = regexp.MustCompile(`(?s)<g id="background-tiles".*?</g>`)
)

// tileColors returns the color of each tile of an SVG by the outline of the
// tile.
func tileColors(svg string) map[string]string {
	tiles := map[string]string{}
	for _, path := range tilePathPattern.FindAllStringSubmatch(tileGroup.FindString(svg), -1) {
		for tile := range strings.SplitSeq(strings.TrimSuffix(path[1], "Z"), "Z") {
			tiles[tile] = path[2]
		}
	}
	return tiles
}

func TestMosaicDrawsATileInEveryCellBelowTheGrid(t *testing.T) {
	scene := mosaicTestScene(4)
	svg := Render(scene)
	cells := gridCells(scene.Width, scene.Height, scene.Grid.Pitch, scene.Orientation, -scene.Tiles.Radius)
	if got := len(tileColors(svg)); got != len(cells) {
		t.Errorf("the mosaic has %d tiles, want one for each of the %d cells", got, len(cells))
	}
	tiles, grid := strings.Index(svg, `id="background-tiles"`), strings.Index(svg, `id="background-grid"`)
	if tiles < 0 || grid < tiles {
		t.Errorf("the tiles are at %d and the grid is at %d, want the tiles first", tiles, grid)
	}
}

func TestNoMosaicWithoutAStyle(t *testing.T) {
	scene := mosaicTestScene(4)
	scene.Tiles = Tiles{}
	if strings.Contains(Render(scene), "background-tiles") {
		t.Error("a scene without a mosaic draws tiles")
	}
}

// TestMosaicKeepsItsShadesOnALargerCanvas checks that a tile at the same
// distance from the center of the canvas keeps its shade.
func TestMosaicKeepsItsShadesOnALargerCanvas(t *testing.T) {
	shades := func(width float64) map[string]int {
		scene := mosaicTestScene(width)
		result := map[string]int{}
		for _, cell := range gridCells(scene.Width, scene.Height, scene.Grid.Pitch, scene.Orientation, 0) {
			key := fmt.Sprintf("%.3f %.3f", cell.center.X-width/2, cell.center.Y)
			result[key] = scene.Tiles.shadeOf(cell.q, cell.r)
		}
		return result
	}
	small, large := shades(4), shades(8)
	for position, shade := range small {
		if got, ok := large[position]; !ok || got != shade {
			t.Fatalf("the tile at %s has shade %d on the larger canvas (drawn: %t), want %d", position, got, ok, shade)
		}
	}
}

// TestMosaicSeedsAreUnrelated checks that the pattern of one seed is not the
// pattern of the next seed moved by a cell, and that every shade occurs.
func TestMosaicSeedsAreUnrelated(t *testing.T) {
	const size = 40
	a, b := Tiles{Seed: 7}, Tiles{Seed: 8}
	used := map[int]bool{}
	for dq := -2; dq <= 2; dq++ {
		for dr := -2; dr <= 2; dr++ {
			same := 0
			for q := range size {
				for r := range size {
					used[a.shadeOf(q, r)] = true
					if a.shadeOf(q+dq, r+dr) == b.shadeOf(q, r) {
						same++
					}
				}
			}
			// Unrelated patterns agree on about one tile in 16.
			if share := float64(same) / (size * size); share > 0.12 {
				t.Errorf("with an offset of (%d, %d), %.0f%% of the tiles agree", dq, dr, share*100)
			}
		}
	}
	if len(used) != mosaicShades {
		t.Errorf("%d shades occur, want %d", len(used), mosaicShades)
	}
}

func TestMosaicShades(t *testing.T) {
	for _, test := range []struct {
		color             string
		variation         float64
		darkest, lightest string
	}{
		{"#404040", 0.5, "#202020", "#606060"},
		{"#844", 0.25, "#663333", "#aa5555"},
		{"Teal", 1, "#000000", "#00ffff"},
		// White cannot get lighter, and a light color keeps its hue.
		{"#ffffff", 0.2, "#cccccc", "#ffffff"},
		{"#cc6600", 0.5, "#663300", "#ff8000"},
		{"#000", 1, "#000000", "#000000"},
	} {
		shades, err := Tiles{Color: test.color, Variation: test.variation}.shades()
		if err != nil {
			t.Errorf("%s: %v", test.color, err)
			continue
		}
		if shades[0] != test.darkest || shades[mosaicShades-1] != test.lightest {
			t.Errorf("%s: shades run from %s to %s, want %s to %s", test.color, shades[0], shades[mosaicShades-1], test.darkest, test.lightest)
		}
	}
}

func TestMosaicFollowsTheGridAtTheEdges(t *testing.T) {
	scene := mosaicTestScene(4)
	all := len(tileColors(Render(scene)))
	scene.Grid.OmitPartial = true
	whole := len(tileColors(Render(scene)))
	if whole == 0 || whole >= all {
		t.Errorf("without partial hexagons, the mosaic has %d of %d tiles, want fewer but some", whole, all)
	}
	if grid := strings.Count(Render(scene), "<polygon"); whole != grid {
		t.Errorf("the mosaic has %d tiles and the grid has %d hexagons, want the same", whole, grid)
	}
}

func TestMosaicValidate(t *testing.T) {
	if err := (Tiles{}).Validate(); err != nil {
		t.Errorf("the empty mosaic is invalid: %v", err)
	}
	valid := Tiles{Style: TileStyleMosaic, Color: "#123", Variation: 0.5, Radius: 1}
	if err := valid.Validate(); err != nil {
		t.Errorf("a valid mosaic is invalid: %v", err)
	}
	for _, m := range []Tiles{
		{Color: "none", Variation: 0.5, Radius: 1},
		{Color: "#12345", Variation: 0.5, Radius: 1},
		{Color: "#+12345", Variation: 0.5, Radius: 1},
		{Color: "#123", Variation: -0.1, Radius: 1},
		{Color: "#123", Variation: 1.1, Radius: 1},
		{Color: "#123", Variation: 0.5},
	} {
		m.Style = TileStyleMosaic
		if err := m.Validate(); err == nil {
			t.Errorf("%+v is valid, want an error", m)
		}
	}
}

func TestMixColors(t *testing.T) {
	for _, test := range []struct {
		a, b  string
		share float64
		want  string
	}{
		{"#000000", "#ffffff", 0, "#000000"},
		{"#000000", "white", 1, "#ffffff"},
		{"#204060", "#406080", 0.5, "#305070"},
	} {
		got, err := MixColors(test.a, test.b, test.share)
		if err != nil || got != test.want {
			t.Errorf("MixColors(%q, %q, %g) = %q, %v, want %q", test.a, test.b, test.share, got, err, test.want)
		}
	}
	for _, colors := range [][2]string{{"no color", "#ffffff"}, {"#ffffff", "no color"}} {
		if _, err := MixColors(colors[0], colors[1], 0.5); err == nil {
			t.Errorf("MixColors(%q, %q) succeeds, want an error", colors[0], colors[1])
		}
	}
}
