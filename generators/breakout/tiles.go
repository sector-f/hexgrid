package breakout

import (
	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/internal/regionmap"
)

// regions returns the regions that the background tiles show. The area around each
// branch is a region, and so is each chip. The regions of the accent-colored
// branches have the accent color.
func (d *design) regions() []hexgrid.Region {
	o := d.o
	m := regionmap.New(o.Width, o.Height, o.Pitch, o.Orientation, o.Outline())
	branches := len(d.lit)
	for _, p := range m.Cells {
		if d.contains(p) && d.flow[d.index(p)] > 0 {
			m.Area[p] = int(d.branch[d.index(p)]) - 1
		}
		for i, c := range d.chips {
			if c.center.DistanceTo(p) < c.size {
				m.Area[p] = branches + i
			}
		}
	}
	m.Spread(-1, nil)
	colors := make([]string, branches+len(d.chips))
	for i := range colors {
		colors[i] = o.BaseColor
		if i < branches && d.lit[i] {
			colors[i] = o.AccentColor
		}
	}
	levels := m.Levels(len(colors), []float64{0.25, 0.6, 0.4, 0.8, 0.12})
	regions := m.Regions(colors, func(_ hexgrid.GridPosition, area int) float64 {
		if area >= branches {
			return 1
		}
		return levels[area]
	})
	for i := range regions {
		light := o.Light.orDefault().Tiles
		if i < branches {
			light *= branchTiles
		}
		regions[i].Dimming = 1 - light
	}
	return regions
}
