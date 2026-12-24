package console

import (
	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/internal/regionmap"
)

// regions returns the regions that the background tiles show: the inside of each
// powered panel, in the color of the panel.
func (c *console) regions() []hexgrid.Region {
	o := c.o
	m := regionmap.New(o.Width, o.Height, o.Pitch, o.Orientation, o.Outline())
	areaOf := make(map[int]int)
	var colors []string
	var lights []float64
	for i, p := range c.panels {
		if p.unpowered {
			continue
		}
		color := o.BaseColor
		if p.accent {
			color = o.AccentColor
		}
		areaOf[i+1] = len(colors)
		colors = append(colors, color)
		lights = append(lights, c.drawing.light.of(p, c.drawing.light.Panels))
	}
	for _, q := range m.Cells {
		at := c.board.index(q)
		if at < 0 {
			continue
		}
		owner := c.board.owner[at]
		if area, ok := areaOf[owner]; ok && c.panels[owner-1].inside(q) {
			m.Area[q] = area
		}
	}
	levels := make([]float64, len(colors))
	for i := range levels {
		// Neighboring panels never touch, so the levels only add some variety.
		levels[i] = []float64{0.3, 0.55, 0.42, 0.7}[i%4]
	}
	regions := m.Regions(colors, func(_ hexgrid.GridPosition, area int) float64 { return levels[area] })
	for i := range regions {
		regions[i].Dimming = 1 - lights[i]
	}
	return regions
}

// inside reports whether q lies inside the frame of p, but not on it.
func (p *panel) inside(q pos) bool {
	from, to := p.span(q.R, 1)
	return q.R > p.top && q.R < p.bottom && xOf(q) >= from && xOf(q) <= to
}
