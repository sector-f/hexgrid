package containment

import (
	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/internal/regionmap"
	"github.com/sector-f/hexgrid/internal/sixfold"
)

// regions returns the regions that the background tiles show. The opening is a region in
// the accent color. Around it, the emitters divide each section into regions that have the
// base color and the second color in turn.
func (p *picture) regions() []hexgrid.Region {
	o := p.o
	m := regionmap.New(o.Width, o.Height, o.Pitch, o.Orientation, o.Outline())
	colors := []string{o.AccentColor}
	var first [Sections]int
	for section, k := range p.kinds {
		first[section] = len(colors)
		for i := range len(k.shells) + 1 {
			colors = append(colors, []string{o.BaseColor, o.SecondColor}[i%2])
		}
	}
	for _, cell := range m.Cells {
		at := sixfold.PointAt(cell)
		radius := at.Radius()
		if radius < float64(p.gap) {
			m.Area[cell] = 0
			continue
		}
		section := at.Section()
		band := 0
		for band < len(p.kinds[section].shells) && radius >= float64(p.kinds[section].shells[band].radius) {
			band++
		}
		m.Area[cell] = first[section] + band
	}
	levels := m.Levels(len(colors), []float64{0.6, 0.25, 0.42, 0.8, 0.12})
	regions := m.Regions(colors, func(_ hexgrid.GridPosition, area int) float64 { return levels[area] })
	for i := range regions {
		light := p.light.Tiles
		if i > 0 {
			light *= machineTiles
		}
		regions[i].Dimming = 1 - light
	}
	return regions
}
