package stack

import (
	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/generators/genopts"
	"github.com/sector-f/hexgrid/internal/regionmap"
)

// The levels of the sides of a box. Light seems to fall from above and from the
// left.
var sideLevels = [3]float64{roof: 0.85, rightWall: 0.2, leftWall: 0.5}

// regions returns the regions that the background tiles show. Each plate and each
// block is a region, or with plain tiles, each of their sides is, which shades it.
// The blocks with accent-colored edges have the accent color.
func (s *stack) regions() []hexgrid.Region {
	o := s.o
	m := regionmap.New(o.Width, o.Height, o.Pitch, o.Orientation, o.Outline())
	bySide := o.BackgroundTiles == genopts.BackgroundTilesRegions
	keys := map[surface]int{}
	var areas []surface
	for _, p := range m.Cells {
		// A cell on an edge belongs to the surface that covers most of it, and to the
		// nearest one if there is a tie.
		at := p.Sub(s.shift)
		around := s.v.around(at)
		var best surface
		most, nearest := 0, 0
		for _, a := range around {
			if a.box == 0 {
				continue
			}
			n := 0
			for _, b := range around {
				if a == b {
					n++
				}
			}
			if near := s.v.at(a, at).near(); n > most || n == most && near > nearest {
				best, most, nearest = a, n, near
			}
		}
		if most == 0 {
			continue
		}
		if !bySide {
			best.side = roof
		}
		if _, ok := keys[best]; !ok {
			keys[best] = len(areas)
			areas = append(areas, best)
		}
		m.Area[p] = keys[best]
	}
	colors := make([]string, len(areas))
	for i, a := range areas {
		colors[i] = o.BaseColor
		if s.v.boxes[a.box-1].accent {
			colors[i] = o.AccentColor
		}
	}
	var levels []float64
	if !bySide {
		levels = m.Levels(len(areas), []float64{0.3, 0.75, 0.5, 0.95, 0.12})
	}
	regions := m.Regions(colors, func(_ hexgrid.GridPosition, area int) float64 {
		if bySide {
			return sideLevels[areas[area].side]
		}
		return levels[area]
	})
	for i, a := range areas {
		regions[i].Dimming = 1 - s.light.Tiles*s.lights[a.box-1]
	}
	return regions
}
