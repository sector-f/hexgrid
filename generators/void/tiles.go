package void

import (
	"math"

	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/internal/regionmap"
)

// regions returns the regions that the background tiles show. The ring around the void is a region
// in the accent color, and the area around each bundle is a region too. The void itself has no
// tiles.
func (p *picture) regions() []hexgrid.Region {
	o := p.o
	m := regionmap.New(o.Width, o.Height, o.Pitch, o.Orientation, o.Outline())
	around := max(3, p.thing.moat)
	areas := map[int]int{}
	colors := []string{o.AccentColor}
	areaOf := func(bundle int) int {
		area, ok := areas[bundle]
		if !ok {
			area = len(colors)
			areas[bundle] = area
			color := o.BaseColor
			if p.breached[bundle] {
				color = o.AccentColor
			}
			colors = append(colors, color)
		}
		return area
	}
	void := func(at hexgrid.GridPosition) bool {
		i, ok := p.board.index[at]
		return ok && p.board.steps[i] == 0
	}
	for _, w := range p.wires {
		at := w.Start
		for _, corner := range w.Path {
			steps, off := at.DistanceTo(corner), corner.Sub(at)
			for k := range steps + 1 {
				cell := at.Add(hexgrid.GridPosition{Q: off.Q * k / steps, R: off.R * k / steps})
				if !void(cell) {
					m.Area[cell] = areaOf(w.bundle)
				}
			}
			at = corner
		}
	}
	for _, cell := range m.Cells {
		if i, ok := p.board.index[cell]; ok && p.board.steps[i] > 0 && p.board.steps[i] <= around {
			m.Area[cell] = 0
		}
	}
	m.Spread(-1, void)
	levels := m.Levels(len(colors), []float64{0.6, 0.25, 0.42, 0.8, 0.12})
	regions := m.Regions(colors, func(cell hexgrid.GridPosition, area int) float64 {
		if area > 0 {
			return levels[area]
		}
		// The ring is brightest beside the void.
		return math.Max(0.15, 1-float64(p.board.steps[p.board.index[cell]]-1)/float64(around))
	})
	for i := range regions {
		light := p.light.Tiles
		if i > 0 {
			light *= boardTiles
		}
		regions[i].Dimming = 1 - light
	}
	return regions
}
