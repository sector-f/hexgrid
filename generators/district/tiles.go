package district

import (
	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/internal/regionmap"
)

// districtLevels holds the levels of the regions. Districts that touch get
// different levels.
var districtLevels = []float64{0.3, 0.75, 0.5, 0.95, 0.12}

// regions returns one region for each district. The districts with a hub have
// the accent color. The cells on the borders belong to no region.
func (p *partition) regions(l lattice, styles []style) []hexgrid.Region {
	o := l.o
	m := regionmap.New(o.Width, o.Height, o.Pitch, o.Orientation, o.Outline())
	onBorder := make(map[hexgrid.GridPosition]bool)
	for _, border := range p.borders {
		for _, cell := range border {
			onBorder[cell] = true
		}
	}
	colors := make([]string, len(p.seeds))
	for district, cells := range p.interior {
		for _, cell := range cells {
			m.Area[cell] = district
		}
		colors[district] = o.BaseColor
		if styles[district] == styleHub {
			colors[district] = o.AccentColor
		}
	}
	m.Spread(-1, func(cell hexgrid.GridPosition) bool { return onBorder[cell] })
	levels := m.Levels(len(colors), districtLevels)
	regions := m.Regions(colors, func(_ hexgrid.GridPosition, district int) float64 { return levels[district] })
	for i := range regions {
		regions[i].Dimming = 1 - o.Light.orDefault().Tiles
	}
	return regions
}
