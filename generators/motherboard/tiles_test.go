package motherboard

import (
	"testing"

	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/generators/genopts"
)

// TestRegionTilesDoNotChangeTheDesign checks that the tiles only add regions, in
// the colors of the clusters and the accent color, to the scene of a seed.
func TestRegionTilesDoNotChangeTheDesign(t *testing.T) {
	generate := func(tiles string) hexgrid.Scene {
		t.Helper()
		o := DefaultOptions()
		o.Seed = new(int64(4))
		o.BackgroundTiles = tiles
		scene, err := GenerateScene(t.Context(), o)
		if err != nil {
			t.Fatal(err)
		}
		return scene
	}
	plain, holo := generate(genopts.BackgroundTilesNone), generate(genopts.BackgroundTilesHolo)
	if len(plain.Regions) != 0 {
		t.Errorf("without tiles, the scene has %d regions, want none", len(plain.Regions))
	}
	if len(plain.Layers) != len(holo.Layers) {
		t.Fatalf("the tiles change the number of layers from %d to %d", len(plain.Layers), len(holo.Layers))
	}
	for i := range plain.Layers {
		if a, b := plain.Layers[i], holo.Layers[i]; len(a.Components) != len(b.Components) || len(a.Traces) != len(b.Traces) {
			t.Errorf("the tiles change the layer %q", a.Name)
		}
	}
	cells := map[string]int{}
	for _, region := range holo.Regions {
		cells[region.Color] += len(region.Cells)
	}
	// Each cluster has its own shade of the base color.
	if cells[DefaultOptions().AccentColor] == 0 || len(cells) < 3 {
		t.Errorf("the regions have %v cells by color, want some in the accent color and in the colors of several clusters", cells)
	}
	// Render also checks that no two regions share a cell.
	if _, err := hexgrid.Render(holo); err != nil {
		t.Error(err)
	}
}
