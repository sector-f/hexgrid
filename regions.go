package hexgrid

import (
	"fmt"
	"math"

	"github.com/sector-f/hexgrid/geometry"
	"github.com/sector-f/hexgrid/internal/gridgeom"
)

// Region is a set of cells that belong to one part of a design, such as the
// land around a river. Options.Tiles selects how the renderer draws it.
type Region struct {
	// Color is a hex color or a CSS color name.
	Color string
	// Cells lists the cells of the region. A cell belongs to one region at most.
	// Cells outside the canvas are allowed, and the tiles at the edge of the
	// canvas need the cells whose centers lie just outside it.
	Cells []RegionCell
	// Dimming is how much of their light the tiles of the region lack, from 0
	// for a fully lit region to 1 for a dark one. Only RenderLight uses it.
	Dimming float64
}

// RegionCell is one cell of a Region.
type RegionCell struct {
	Position GridPosition
	// Level is how strongly the cell shows the color of the region, from 0 to 1.
	Level float64
}

// buildRegions checks the regions of a scene and converts them for the
// renderer. It returns nil if the tiles of the scene do not show regions.
func buildRegions(layout Scene) ([]geometry.Region, error) {
	switch layout.Options.Tiles.Style {
	case "", geometry.TileStyleMosaic:
		return nil, nil
	}
	owner := make(map[GridPosition]int)
	result := make([]geometry.Region, len(layout.Regions))
	for i, region := range layout.Regions {
		if err := geometry.ValidateTileColor(region.Color); err != nil {
			return nil, fmt.Errorf("region %d color: %w", i, err)
		}
		if err := validateDimming(region.Dimming); err != nil {
			return nil, fmt.Errorf("region %d %w", i, err)
		}
		result[i] = geometry.Region{Color: region.Color, Cells: make([]geometry.RegionCell, len(region.Cells)), Dimming: region.Dimming}
		for j, cell := range region.Cells {
			p := cell.Position
			if math.IsNaN(cell.Level) || cell.Level < 0 || cell.Level > 1 {
				return nil, fmt.Errorf("region %d level at grid position (%d, %d) must be between 0 and 1", i, p.Q, p.R)
			}
			if other, taken := owner[p]; taken {
				return nil, fmt.Errorf("regions %d and %d share grid position (%d, %d)", other, i, p.Q, p.R)
			}
			owner[p] = i
			q, r := gridgeom.GridAxes(p.Q, p.R, layout.Options.Orientation)
			result[i].Cells[j] = geometry.RegionCell{Q: q, R: r, Level: cell.Level}
		}
	}
	return result, nil
}
