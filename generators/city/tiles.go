package city

import (
	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/generators/genopts"
	"github.com/sector-f/hexgrid/internal/regionmap"
)

// The levels of the sides of a building. Light seems to fall from above and from
// the left.
var sideLevels = [3]float64{roof: 1, rightWall: 0.2, leftWall: 0.55}

// waterLevel is the level of the ponds next to the shaded buildings.
const waterLevel = 0.5

// regions returns the regions that the background tiles show. The ground belongs
// to no region. Each pond is a region. Each building is a region, or with plain tiles, each of its sides
// is, which shades it. The powered buildings have the accent color.
func (d *drawing) regions() []hexgrid.Region {
	o := d.o
	m := regionmap.New(o.Width, o.Height, o.Pitch, o.Orientation, o.Outline())
	type key struct {
		building int32
		side     side
		pond     int
	}
	bySide := o.BackgroundTiles == genopts.BackgroundTilesRegions
	keys := map[key]int{}
	var areas []key
	add := func(p hexgrid.GridPosition, k key) {
		if _, ok := keys[k]; !ok {
			keys[k] = len(areas)
			areas = append(areas, k)
		}
		m.Area[p] = keys[k]
	}
	for _, p := range m.Cells {
		if pond, ok := d.water[p.Sub(d.shift)]; ok {
			add(p, key{building: groundID, pond: pond})
			continue
		}
		// A cell on an edge belongs to the surface that covers most of it, and to
		// the nearest one if there is a tie.
		var best facet
		count := 0
		around := d.v.around(p.Sub(d.shift))
		for _, f := range around {
			n := 0
			for _, other := range around {
				if other.surface == f.surface && other.depth != 0 {
					n++
				}
			}
			if f.depth != 0 && (n > count || n == count && f.depth > best.depth) {
				best, count = f, n
			}
		}
		if count == 0 || best.building == groundID {
			continue
		}
		k := key{building: best.building}
		if bySide {
			k.side = best.side
		}
		add(p, k)
	}
	colors := make([]string, len(areas))
	for i, k := range areas {
		colors[i] = o.BaseColor
		if k.pond == 0 && d.buildings[k.building].powered {
			colors[i] = o.AccentColor
		}
	}
	var levels []float64
	if !bySide {
		levels = m.Levels(len(areas), []float64{0.3, 0.75, 0.5, 0.95, 0.12})
	}
	regions := m.Regions(colors, func(_ hexgrid.GridPosition, area int) float64 {
		if bySide && areas[area].pond > 0 {
			return waterLevel
		}
		if bySide {
			return sideLevels[areas[area].side]
		}
		return levels[area]
	})
	for i, k := range areas {
		// A pond belongs to the ground, which is fully lit.
		regions[i].Dimming = 1 - d.light.Tiles*d.lights[k.building]
	}
	return regions
}
