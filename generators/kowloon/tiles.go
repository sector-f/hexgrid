package kowloon

import (
	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/generators/genopts"
	"github.com/sector-f/hexgrid/internal/regionmap"
)

// The levels of the faces of the boxes. Light seems to fall from above and from the
// left.
var faceLevels = [3]float64{top: 1, faceX: 0.2, faceY: 0.55}

// signLight is how much brighter the tiles of the signs are than the others.
const signLight = 2

// regions returns the regions that the background tiles show. Each house, sign, and
// thing in the street is a region, or with plain tiles, each of its sides is, which
// shades it. The ground belongs to no region.
func (t *town) regions() []hexgrid.Region {
	o := t.o
	m := regionmap.New(o.Width, o.Height, o.Pitch, o.Orientation, o.Outline())
	type area struct{ object, color, face int }
	bySide := o.BackgroundTiles == genopts.BackgroundTilesRegions
	numbers := map[area]int{}
	var areas []area
	for _, cell := range m.Cells {
		p := pt{cell.Q, 2*cell.R + cell.Q}
		if t.mirrored {
			p.x = -p.x
		}
		// A cell on an edge belongs to the thing that covers most of it, and to the
		// first one around it if there is a tie.
		counts := map[area]int{}
		best, most := area{}, 0
		for _, triangle := range around(p) {
			f := t.facetAt(triangle)
			if f == nothing || t.boxes[f.box].wet {
				continue
			}
			b := t.boxes[f.box]
			a := area{object: b.object, color: b.mark.color}
			if bySide {
				a.face = f.face
			}
			counts[a]++
			if counts[a] > most {
				best, most = a, counts[a]
			}
		}
		if most < 2 {
			continue
		}
		if _, ok := numbers[best]; !ok {
			numbers[best] = len(areas)
			areas = append(areas, best)
		}
		m.Area[cell] = numbers[best]
	}
	palette := o.colors()
	colors := make([]string, len(areas))
	for i, a := range areas {
		colors[i] = palette[a.color]
	}
	var levels []float64
	if !bySide {
		levels = m.Levels(len(areas), []float64{0.3, 0.75, 0.5, 0.95, 0.12})
	}
	regions := m.Regions(colors, func(_ hexgrid.GridPosition, i int) float64 {
		if bySide {
			return faceLevels[areas[i].face]
		}
		return levels[i]
	})
	light := o.Light.orDefault().Tiles
	for i, a := range areas {
		regions[i].Dimming = 1 - light
		if a.color == base {
			regions[i].Dimming = 1 - light/signLight
		}
	}
	return regions
}
