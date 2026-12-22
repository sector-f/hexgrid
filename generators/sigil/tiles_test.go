package sigil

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

// TestRegionTilesAreSymmetric checks that the regions of a sigil with six
// mirrored sixths have the same symmetry as the sigil.
func TestRegionTilesAreSymmetric(t *testing.T) {
	for seed := range int64(20) {
		o := DefaultOptions()
		o.Width, o.Height = 8, 8
		o.Seed = &seed
		o.BackgroundTiles = genopts.BackgroundTilesHolo
		scene, err := GenerateScene(t.Context(), o)
		if err != nil {
			t.Fatal(err)
		}
		type look struct {
			color string
			level float64
		}
		at := make(map[hexgrid.GridPosition]look)
		for _, region := range scene.Regions {
			for _, c := range region.Cells {
				at[c.Position] = look{region.Color, c.Level}
			}
		}
		for p, want := range at {
			// This turns p by 60 degrees around the center.
			if turned := (hexgrid.GridPosition{Q: -p.R, R: p.Q + p.R}); at[turned] != want {
				t.Fatalf("seed %d: %+v looks like %+v, but %+v looks like %+v", seed, p, want, turned, at[turned])
			}
		}
	}
}
