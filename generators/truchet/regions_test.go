package truchet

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

func TestCurveEncloses(t *testing.T) {
	// A hexagon of radius 2 around the origin, and a dent that puts (2, 0)
	// outside it.
	c := curve{closed: true, points: []hexgrid.GridPosition{
		{Q: 1, R: 0}, {Q: 1, R: 1}, {Q: 0, R: 2}, {Q: -1, R: 2}, {Q: -2, R: 2}, {Q: -2, R: 1},
		{Q: -2, R: 0}, {Q: -1, R: -1}, {Q: 0, R: -2}, {Q: 1, R: -2}, {Q: 2, R: -2}, {Q: 2, R: -1},
	}}
	for p, want := range map[hexgrid.GridPosition]bool{
		{Q: 0, R: 0}:   true,
		{Q: -1, R: 0}:  true,
		{Q: 0, R: 1}:   true,
		{Q: 1, R: -1}:  true,
		{Q: 2, R: 0}:   false,
		{Q: 3, R: 0}:   false,
		{Q: -3, R: 0}:  false,
		{Q: -3, R: 2}:  false,
		{Q: -4, R: -2}: false,
		{Q: 0, R: 3}:   false,
	} {
		if got := c.encloses(p); got != want {
			t.Errorf("encloses(%+v) = %t, want %t", p, got, want)
		}
	}
}
