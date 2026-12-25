package collision

import (
	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/internal/regionmap"
	"github.com/sector-f/hexgrid/internal/sixfold"
)

// outerLevel is the level of the tiles outside of the wall.
const outerLevel = 0.2

// regions returns the regions that the background tiles show. The rings divide the inside
// of the wall into regions in the base color. Outside of it, the sections at which the
// jets aim are regions in the accent color, and the others have no tiles.
func (p *picture) regions() []hexgrid.Region {
	o := p.o
	m := regionmap.New(o.Width, o.Height, o.Pitch, o.Orientation, o.Outline())
	var colors []string
	for range len(p.rings) + 1 {
		colors = append(colors, o.BaseColor)
	}
	inside := len(colors)
	// outside holds the region of each section, or -1.
	var outside []int
	for _, sides := range p.hot {
		if sides != nil {
			outside = append(outside, len(colors))
			colors = append(colors, o.AccentColor)
		} else {
			outside = append(outside, -1)
		}
	}
	for _, cell := range m.Cells {
		at := sixfold.PointAt(cell)
		radius := at.Radius()
		if radius > float64(p.wall)+1.2 {
			if region := outside[at.Section()]; region >= 0 {
				m.Area[cell] = region
			}
			continue
		}
		ring := 0
		for ring < len(p.rings) && radius >= float64(p.rings[ring]) {
			ring++
		}
		m.Area[cell] = ring
	}
	levels := m.Levels(len(colors), []float64{0.6, 0.25, 0.42, 0.8, 0.12})
	regions := m.Regions(colors, func(_ hexgrid.GridPosition, area int) float64 {
		if area >= inside {
			return outerLevel
		}
		return levels[area]
	})
	for i := range regions {
		light := p.light.Tiles
		if i >= inside {
			light *= outerTiles
		}
		regions[i].Dimming = 1 - light
	}
	return regions
}
