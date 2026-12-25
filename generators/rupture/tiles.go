package rupture

import (
	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/internal/regionmap"
)

// regions returns the regions that the background tiles show. The ruptures of a group
// are a region in the accent color, and each bundle of lines is a region in its own
// color.
func (p *picture) regions() []hexgrid.Region {
	o := p.o
	m := regionmap.New(o.Width, o.Height, o.Pitch, o.Orientation, o.Outline())
	var colors []string
	for range p.groups {
		colors = append(colors, o.AccentColor)
	}
	first := map[*flank]int{} // the area of the first band of each flank
	for _, s := range p.flanks {
		first[s] = len(colors)
		for _, b := range s.bands {
			if b.second {
				colors = append(colors, o.SecondColor)
			} else {
				colors = append(colors, o.BaseColor)
			}
		}
	}
	for _, cell := range m.Cells {
		at := p.point(cell)
		i := 0
		for i < len(p.groups)-1 && 2*at.x > p.groups[i].col+p.groups[i+1].col {
			i++
		}
		s := p.flanks[2*i]
		if at.x < p.groups[i].col {
			s = p.flanks[2*i+1]
		}
		if y := at.y + p.rows; y >= 0 && y < len(s.open) {
			if x := s.sign * (at.x - s.group.col); float64(x) <= s.open[y] {
				m.Area[cell] = i
			} else if len(s.bands) > 0 {
				m.Area[cell] = first[s] + s.bandAt(x, at.y)
			}
		}
	}
	levels := m.Levels(len(colors), []float64{0.6, 0.25, 0.42, 0.8, 0.12})
	regions := m.Regions(colors, func(_ hexgrid.GridPosition, area int) float64 { return levels[area] })
	for i := range regions {
		light := p.light.Tiles
		if i >= len(p.groups) {
			light *= calmTiles
		}
		regions[i].Dimming = 1 - light
	}
	return regions
}

// bandAt returns the index of the band at column x of row y.
func (s *flank) bandAt(x, y int) int {
	for i := len(s.bands) - 1; i > 0; i-- {
		start := s.bands[i].x + s.aside(y)
		if columns := s.bands[i].columns; columns != nil {
			start = columns[y+s.f.rows]
		}
		if x >= start-s.f.spacing/2 {
			return i
		}
	}
	return 0
}
