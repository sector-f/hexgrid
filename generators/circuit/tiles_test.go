package circuit

import (
	"testing"

	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/generators/genopts"
)

// TestRegionTilesDoNotChangeTheDesign checks that the tiles only add regions to
// the scene of a seed.
func TestRegionTilesDoNotChangeTheDesign(t *testing.T) {
	generate := func(tiles string) hexgrid.Scene {
		t.Helper()
		o := DefaultOptions()
		o.Seed = new(int64(4))
		o.BackgroundTiles = tiles
		scene, _, _, err := GenerateScene(t.Context(), o)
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
	if len(holo.Regions) < 2 {
		t.Errorf("the scene has %d regions, want one for each of several clusters", len(holo.Regions))
	}
	// Render also checks that no two regions share a cell.
	if _, err := hexgrid.Render(holo); err != nil {
		t.Error(err)
	}
}
