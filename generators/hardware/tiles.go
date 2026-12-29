package hardware

import (
	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/internal/gridgeom"
	"github.com/sector-f/hexgrid/internal/regionmap"
)

// regions returns the regions that the background tiles show. The area inside the frame of each
// panel is a region. Those of the displays have the colors of the displays. The frames have no tiles.
func (p *picture) regions() []hexgrid.Region {
	o := p.o
	m := regionmap.New(o.Width, o.Height, o.Pitch, o.Orientation, o.Outline())
	type area struct {
		index  int
		inside pen
	}
	areas := map[slot]area{}
	var colors []string
	for i, panel := range p.panels {
		color, size := o.BaseColor, metalRing
		if panel.lit {
			color, size = panel.color, border
		}
		window := p.wall.panel(p.wall.center(panel.slot), size*p.wall.apothem)
		areas[panel.slot] = area{i, pen{window: window, covers: p.wall.covers(panel.slot)}}
		colors = append(colors, color)
	}
	for _, cell := range m.Cells {
		at := gridgeom.PositionToPoint(cell.Q, cell.R, 0, 0, o.Pitch, o.Orientation)
		// The sides of the cells are parallel to those of the panels, so this is the whole cell.
		if a, ok := areas[p.wall.at(at)]; ok && a.inside.shows(at, o.Pitch/2) {
			m.Area[cell] = a.index
		}
	}
	regions := m.Regions(colors, func(_ hexgrid.GridPosition, area int) float64 {
		if p.panels[area].lit {
			return 0.7
		}
		return 0.15
	})
	for i := range regions {
		light := p.light.Tiles
		if !p.panels[i].lit {
			light *= 0.3
		}
		regions[i].Dimming = 1 - light
	}
	return regions
}
