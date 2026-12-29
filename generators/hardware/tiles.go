package hardware

import (
	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/internal/gridgeom"
	"github.com/sector-f/hexgrid/internal/regionmap"
)

// regions returns the regions that the background tiles show. The visible part of each panel is a
// region. Those of the displays have the colors of the displays.
func (p *picture) regions() []hexgrid.Region {
	o := p.o
	m := regionmap.New(o.Width, o.Height, o.Pitch, o.Orientation, o.Outline())
	areas := map[slot]int{}
	var colors []string
	for i, panel := range p.panels {
		areas[panel.slot] = i
		color := o.BaseColor
		if panel.lit {
			color = panel.color
		}
		colors = append(colors, color)
	}
	for _, cell := range m.Cells {
		at := gridgeom.PositionToPoint(cell.Q, cell.R, 0, 0, o.Pitch, o.Orientation)
		if area, ok := areas[p.wall.at(at)]; ok {
			m.Area[cell] = area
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
