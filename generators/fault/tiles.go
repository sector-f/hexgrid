package fault

import (
	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/internal/regionmap"
)

// shardLevels holds the levels of the intact pieces of the substrate. The
// cracks between them keep them from touching.
var shardLevels = []float64{0.3, 0.7, 0.15, 0.5}

const (
	// stressReach is how far the stress around a crack extends, in steps.
	stressReach = 2
	// The level of the stress falls from crackLevel on a crack to stressLevel
	// at the end of its reach.
	crackLevel  = 0.9
	stressLevel = 0.3
)

// regions returns one region in the accent color for the stress around the
// cracks of each impact, and one in the base color for each piece of the
// substrate between them.
func (f *fractures) regions(o Options) []hexgrid.Region {
	m := regionmap.New(o.Width, o.Height, o.Pitch, o.Orientation, o.Outline())
	for i, impact := range f.impacts {
		m.Area[impact] = i
	}
	// The cracks of an impact connect to it.
	intact := func(p hexgrid.GridPosition) bool { return !f.isCracked[p] && !f.inCrater(p) }
	m.Spread(-1, intact)
	stress := m.Spread(stressReach, nil)

	shards := m.Fill(len(f.impacts), func(hexgrid.GridPosition) bool { return false })
	colors := make([]string, len(f.impacts)+len(shards))
	for i := range colors {
		colors[i] = o.BaseColor
		if i < len(f.impacts) {
			colors[i] = o.AccentColor
		}
	}
	return m.Regions(colors, func(p hexgrid.GridPosition, i int) float64 {
		if i >= len(f.impacts) {
			return shardLevels[i%len(shardLevels)]
		}
		return crackLevel - (crackLevel-stressLevel)*float64(stress[p])/stressReach
	})
}
