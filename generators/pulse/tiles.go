package pulse

import (
	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/internal/regionmap"
)

// The level of a region falls from nearLevel at its emitter to farLevel at the
// emitter's last ring.
const (
	nearLevel = 1
	farLevel  = 0.1
)

// regions returns one region for each emitter, which holds the cells that its
// waves reach before those of any other emitter. The cells that no wave reaches
// belong to no region.
func (w *wavefronts) regions() []hexgrid.Region {
	o := w.o
	m := regionmap.New(o.Width, o.Height, o.Pitch, o.Orientation, o.Outline())
	colors := make([]string, len(w.emitters))
	for i, e := range w.emitters {
		colors[i] = o.BaseColor
		if e.accent {
			colors[i] = o.AccentColor
		}
	}
	for _, p := range m.Cells {
		nearest := 0
		for i, e := range w.emitters {
			distance := p.DistanceTo(e.position)
			if distance > e.rings*o.RingSpacing {
				continue
			}
			if _, ok := m.Area[p]; !ok || distance < nearest {
				m.Area[p], nearest = i, distance
			}
		}
	}
	return m.Regions(colors, func(p hexgrid.GridPosition, i int) float64 {
		e := w.emitters[i]
		return nearLevel - (nearLevel-farLevel)*float64(p.DistanceTo(e.position))/float64(e.rings*o.RingSpacing)
	})
}
