package serpent

import (
	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/internal/regionmap"
)

// regions returns the regions that the background tiles show. The head, the pearl, each
// piece of the body, and each cloud is a region.
func (d *design) regions() []hexgrid.Region {
	o := d.o
	m := regionmap.New(o.Width, o.Height, o.Pitch, o.Orientation, o.Outline())
	const (
		headArea = iota
		pearlArea
		firstPiece
	)
	pieces := (len(d.dirs) + 1) / 2
	for i, cloud := range d.clouds {
		for _, p := range cloud {
			m.Area[p.Add(d.shift)] = firstPiece + pieces + i
		}
	}
	for p, cells := range d.cellsAt {
		for _, c := range cells {
			if w := d.width(c.along); c.row >= -w && c.row <= w && !d.hidden(c) {
				m.Area[p.Add(d.shift)] = firstPiece + min(pieces-1, int(c.along/(2*stride)))
			}
		}
	}
	for _, positions := range [][]pos{d.head.inner, d.head.outline} {
		for _, p := range positions {
			m.Area[p.Add(d.shift)] = headArea
		}
	}
	if d.hasPearl {
		for _, p := range disc(d.pearl, pearlRadius) {
			m.Area[p.Add(d.shift)] = pearlArea
		}
	}
	colors := make([]string, firstPiece+pieces+len(d.clouds))
	for i := range colors {
		colors[i] = o.BaseColor
		if i == pearlArea || i >= firstPiece+pieces {
			colors[i] = o.AccentColor
		}
	}
	levels := m.Levels(len(colors), []float64{0.6, 0.35, 0.8, 0.5})
	for i := firstPiece + pieces; i < len(levels); i++ {
		levels[i] *= 0.4
	}
	return m.Regions(colors, func(_ hexgrid.GridPosition, area int) float64 { return levels[area] })
}
