package hexgrid

import (
	"math"
	"strings"
	"testing"

	"github.com/sector-f/hexgrid/geometry"
	"github.com/sector-f/hexgrid/internal/gridgeom"
)

func regionScene(orientation string, regions ...Region) Scene {
	o := DefaultOptions()
	o.Orientation = orientation
	o.Tiles = geometry.Tiles{Style: geometry.TileStyleHolo, Opacity: 1}
	return Scene{Options: o, Regions: regions, Layers: []Layer{{Name: "base"}}}
}

// TestRegionsLieUnderTheirGridPositions checks that a region cell and a
// component with the same grid position have the same center.
func TestRegionsLieUnderTheirGridPositions(t *testing.T) {
	for _, orientation := range []string{"pointy", "flat"} {
		for _, p := range []GridPosition{{}, {Q: 2}, {R: 3}, {Q: -1, R: 2}} {
			scene := regionScene(orientation, Region{Color: "#123456", Cells: []RegionCell{{Position: p, Level: 1}}})
			built, err := BuildGeometry(scene)
			if err != nil {
				t.Fatal(err)
			}
			cell := built.Regions[0].Cells[0]
			o := scene.Options
			base := geometry.OrientationBaseAngle(orientation)
			x := o.Width/2 + o.Grid.Pitch*(float64(cell.Q)*math.Cos(base)+float64(cell.R)*math.Cos(base+math.Pi/3))
			y := o.Height/2 + o.Grid.Pitch*(float64(cell.Q)*math.Sin(base)+float64(cell.R)*math.Sin(base+math.Pi/3))
			want := gridgeom.PositionToPoint(p.Q, p.R, o.Width, o.Height, o.Grid.Pitch, orientation)
			if math.Hypot(x-want.X, y-want.Y) > 1e-9 {
				t.Errorf("%s: the tile of %+v is at %g, %g, want %g, %g", orientation, p, x, y, want.X, want.Y)
			}
		}
	}
}

func TestInvalidRegions(t *testing.T) {
	cell := func(level float64) []RegionCell { return []RegionCell{{Level: level}} }
	for want, regions := range map[string][]Region{
		"color": {{Color: "url(#x)"}},
		"level": {{Color: "red", Cells: cell(1.5)}},
		"share": {{Color: "red", Cells: cell(1)}, {Color: "blue", Cells: cell(1)}},
	} {
		scene := regionScene("pointy", regions...)
		if _, err := Render(scene); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("error = %v, want one about the %s", err, want)
		}
		// Other tiles ignore the regions.
		scene.Options.Tiles = geometry.Tiles{}
		if _, err := Render(scene); err != nil {
			t.Errorf("without tiles: %v", err)
		}
	}
}
