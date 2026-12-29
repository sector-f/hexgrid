package hardware

import (
	"testing"

	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/generators/genopts"
	"github.com/sector-f/hexgrid/internal/gridgeom"
)

// TestRegionTilesDoNotChangeTheDesign checks that the tiles only add regions, in
// both the base color and the accent color, to the scene of a seed.
func TestRegionTilesDoNotChangeTheDesign(t *testing.T) {
	generate := func(tiles string) hexgrid.Scene {
		t.Helper()
		o := smallOptions()
		o.Seed = new(int64(2))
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
		if a, b := plain.Layers[i], holo.Layers[i]; len(a.FreeComponents) != len(b.FreeComponents) || len(a.FreeTraces) != len(b.FreeTraces) {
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

// TestTilesStayInsideTheFrames checks that the tiles leave out the frames of the panels.
func TestTilesStayInsideTheFrames(t *testing.T) {
	for _, orientation := range []string{"pointy", "flat"} {
		p := draw(t, 2, func(o *Options) { o.Orientation = orientation })
		for i, region := range p.regions() {
			panel := p.panels[i]
			size := metalRing
			if panel.lit {
				size = border
			}
			inside := p.wall.panel(p.wall.center(panel.slot), size*p.wall.apothem)
			for _, cell := range region.Cells {
				middle := gridgeom.PositionToPoint(cell.Position.Q, cell.Position.R, 0, 0, p.o.Pitch, orientation)
				turn := p.wall.turn + sixth/2
				for k := range 6 {
					// Each corner of the tile must be in the visible part of its panel.
					corner := add(middle, mul(direction(turn+float64(k)*sixth), p.o.Pitch/2*toRadius))
					if inside.distance(corner) > 1e-9 || p.wall.at(corner) != panel.slot {
						t.Fatalf("%s: a tile at %v is not inside the frame of the panel %v", orientation, middle, panel.slot)
					}
				}
			}
		}
	}
}
