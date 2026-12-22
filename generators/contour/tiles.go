package contour

import (
	"math"

	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/internal/regionmap"
)

const (
	// landBands is the number of regions that divide the land by height.
	landBands = 5
	// The level of a region on land rises from lowLevel at the shore to
	// highLevel at the peaks.
	lowLevel  = 0.1
	highLevel = 1.0
	// The level of the water rises from shoreLevel at the shore to deepLevel
	// where it is waterBands steps deep.
	shoreLevel = 0.35
	deepLevel  = 0.9
	waterBands = 4
)

// regions returns one region in the accent color for the water and one in the
// base color for each band of height on land.
func (l *landscape) regions() []hexgrid.Region {
	o := l.o
	m := regionmap.New(o.Width, o.Height, o.Pitch, o.Orientation, o.Outline())
	top := l.seaLevel
	for _, p := range l.cells {
		top = max(top, l.height[p])
	}
	colors := []string{o.AccentColor}
	for range landBands {
		colors = append(colors, o.BaseColor)
	}
	depth := make(map[hexgrid.GridPosition]float64)
	for _, p := range l.cells {
		if l.wet(p) {
			m.Area[p] = 0
			depth[p] = l.depth(p)
			continue
		}
		band := 0
		if top > l.seaLevel {
			band = int(landBands * (l.height[p] - l.seaLevel) / (top - l.seaLevel))
		}
		m.Area[p] = 1 + max(0, min(landBands-1, band))
	}
	m.Spread(-1, nil)
	step := l.waterStep()
	return m.Regions(colors, func(p hexgrid.GridPosition, i int) float64 {
		if i > 0 {
			return lowLevel + (highLevel-lowLevel)*float64(i-1)/(landBands-1)
		}
		share := 0.0
		if step > 0 {
			share = min(1, math.Floor(depth[p]/step)/waterBands)
		}
		return shoreLevel + (deepLevel-shoreLevel)*share
	})
}
