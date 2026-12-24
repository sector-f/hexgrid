package kowloon

import (
	"testing"

	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/generators/genopts"
)

// TestRegionTilesDoNotChangeTheDesign checks that the tiles only add regions, in the
// colors of the buildings and the signs, to the scene of a seed.
func TestRegionTilesDoNotChangeTheDesign(t *testing.T) {
	t.Parallel()
	generate := func(tiles string) hexgrid.Scene {
		t.Helper()
		o := testOptions(PlaceStreetCorner, 4)
		o.BackgroundTiles = tiles
		scene, err := GenerateScene(t.Context(), o)
		if err != nil {
			t.Fatal(err)
		}
		return scene
	}
	plain := generate(genopts.BackgroundTilesNone)
	if len(plain.Regions) != 0 {
		t.Errorf("without tiles, the scene has %d regions, want none", len(plain.Regions))
	}
	for _, tiles := range []string{genopts.BackgroundTilesRegions, genopts.BackgroundTilesHolo} {
		scene := generate(tiles)
		for i := range plain.Layers {
			if a, b := plain.Layers[i], scene.Layers[i]; len(a.Components) != len(b.Components) || len(a.Traces) != len(b.Traces) {
				t.Errorf("the %s tiles change the layer %q", tiles, a.Name)
			}
		}
		cells := map[string]int{}
		for _, region := range scene.Regions {
			cells[region.Color] += len(region.Cells)
		}
		for i, color := range DefaultOptions().colors() {
			if cells[color] == 0 {
				t.Errorf("the %s tiles have no cells in the color of the layer %q", tiles, layerNames[i])
			}
		}
		// Render also checks that no two regions share a cell.
		if _, err := hexgrid.Render(scene); err != nil {
			t.Error(err)
		}
	}
}
