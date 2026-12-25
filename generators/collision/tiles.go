package collision

import (
	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/internal/regionmap"
	"github.com/sector-f/hexgrid/internal/sixfold"
)

// regions returns the regions that the background tiles show. The rings divide the inside
// of the wall into regions in the base color. Outside of it, each section is a region,
// which has the accent color if a jet aims at it and the second color otherwise.
func (p *picture) regions() []hexgrid.Region {
	o := p.o
	m := regionmap.New(o.Width, o.Height, o.Pitch, o.Orientation, o.Outline())
	var colors []string
	for range len(p.rings) + 1 {
		colors = append(colors, o.BaseColor)
	}
	outside := len(colors)
	for _, hot := range p.hot {
		if hot {
			colors = append(colors, o.AccentColor)
		} else {
			colors = append(colors, o.SecondColor)
		}
	}
	for _, cell := range m.Cells {
		at := sixfold.PointAt(cell)
		radius := at.Radius()
		if radius > float64(p.wall)+1.2 {
			m.Area[cell] = outside + at.Section()
			continue
		}
		ring := 0
		for ring < len(p.rings) && radius >= float64(p.rings[ring]) {
			ring++
		}
		m.Area[cell] = ring
	}
	levels := m.Levels(len(colors), []float64{0.6, 0.25, 0.42, 0.8, 0.12})
	regions := m.Regions(colors, func(_ hexgrid.GridPosition, area int) float64 { return levels[area] })
	for i := range regions {
		light := p.light.Tiles
		if i >= outside {
			light *= outerTiles
		}
		regions[i].Dimming = 1 - light
	}
	return regions
}
