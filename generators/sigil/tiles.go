package sigil

import (
	"math"

	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/internal/latticepath"
	"github.com/sector-f/hexgrid/internal/regionmap"
)

// The level of a region falls from innerLevel at the center of the sigil to
// outerLevel at its edge. The images of a region under the symmetry lie at the
// same distance from the center, so they have the same level.
const (
	innerLevel = 0.95
	outerLevel = 0.15
)

// regions returns one region for each area that the traces enclose. An area
// has the color that most of the traces around it have. The space outside the
// sigil belongs to no region.
func (b *builder) regions() []hexgrid.Region {
	o := b.o
	m := regionmap.New(o.Width, o.Height, o.Pitch, o.Orientation, o.Outline())
	levelAt := make(map[hexgrid.GridPosition]int)
	reach := 0
	for _, c := range b.connections {
		for _, p := range c.path {
			levelAt[p] = max(levelAt[p], c.level())
			reach = max(reach, p.DistanceTo(hexgrid.GridPosition{}))
		}
	}
	onTrace := func(p hexgrid.GridPosition) bool {
		_, ok := levelAt[p]
		return ok
	}
	palette := [...]string{baseLevel: o.BaseColor, accentLevel: o.AccentColor, breachLevel: o.BreachColor}
	var colors []string
	var levels []float64
	for i, group := range m.Fill(0, onTrace) {
		nearest, farthest := math.MaxInt, 0
		var around [len(palette)]int
		for _, p := range group {
			distance := p.DistanceTo(hexgrid.GridPosition{})
			nearest, farthest = min(nearest, distance), max(farthest, distance)
			for _, d := range latticepath.Directions {
				if level, ok := levelAt[p.Add(d)]; ok {
					around[level]++
				}
			}
		}
		most := baseLevel
		for level, count := range around {
			if count > around[most] {
				most = level
			}
		}
		colors = append(colors, palette[most])
		levels = append(levels, innerLevel-(innerLevel-outerLevel)*min(1, float64(nearest)/float64(max(1, reach))))
		if farthest > reach {
			for _, p := range group {
				delete(m.Area, p)
			}
			colors[i] = o.BaseColor
		}
	}
	return m.Regions(colors, func(_ hexgrid.GridPosition, i int) float64 { return levels[i] })
}
