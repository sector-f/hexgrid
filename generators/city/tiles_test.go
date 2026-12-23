package city

import (
	"testing"

	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/generators/genopts"
)

// TestRegionTilesDoNotChangeTheDesign checks that the tiles only add regions, in
// both the base color and the accent color, to the scene of a seed.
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
	if o := DefaultOptions(); cells[o.BaseColor] == 0 || cells[o.AccentColor] == 0 {
		t.Errorf("the regions have %v cells by color, want some in both colors", cells)
	}
	// Render also checks that no two regions share a cell.
	if _, err := hexgrid.Render(holo); err != nil {
		t.Error(err)
	}
}

// TestPondsHaveTheirOwnRegions checks that the tiles show the water of a park,
// which has no buildings.
func TestPondsHaveTheirOwnRegions(t *testing.T) {
	for _, tiles := range []string{genopts.BackgroundTilesRegions, genopts.BackgroundTilesHolo} {
		o := DefaultOptions()
		o.Seed = new(int64(4))
		o.BackgroundTiles = tiles
		o.DowntownWeight, o.HousingWeight, o.IndustrialWeight, o.DataWeight = 0, 0, 0, 0
		scene, err := GenerateScene(t.Context(), o)
		if err != nil {
			t.Fatal(err)
		}
		if len(scene.Regions) == 0 {
			t.Errorf("with %s tiles, a park has no regions, want one for each pond", tiles)
		}
	}
}
