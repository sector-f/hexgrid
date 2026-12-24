package core

import (
	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/internal/regionmap"
)

// regions returns the regions that the background tiles show. Each part of the core
// is a region in the accent color. Around the core, each stage of the wiring has one
// region for each side of the core.
func (d *design) regions() []hexgrid.Region {
	o := d.o
	m := regionmap.New(o.Width, o.Height, o.Pitch, o.Orientation, o.Outline())
	const sides = 6
	parts := len(d.parts)
	for _, p := range m.Cells {
		at := p.Sub(d.shift)
		for i, part := range d.parts {
			if depth, _ := part.depth(at); depth >= 0 {
				m.Area[p] = i
			}
		}
		depth, side := d.layout.hull.depth(at)
		if depth >= 0 {
			continue
		}
		for i := range d.stages[1:] {
			if offset := -depth; offset >= d.stages[i].offset && offset <= d.stages[i+1].offset {
				m.Area[p] = parts + i*sides + side
				break
			}
		}
	}
	colors := make([]string, parts+(len(d.stages)-1)*sides)
	for i := range colors {
		colors[i] = o.BaseColor
		if i < parts {
			colors[i] = o.AccentColor
		}
	}
	levels := m.Levels(len(colors), []float64{0.6, 0.25, 0.42, 0.8, 0.12})
	regions := m.Regions(colors, func(_ hexgrid.GridPosition, area int) float64 { return levels[area] })
	for i := range regions {
		light := d.drawing.light.Tiles
		if i >= parts {
			light *= wiringTiles
		}
		regions[i].Dimming = 1 - light
	}
	return regions
}
