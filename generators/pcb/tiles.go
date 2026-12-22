package pcb

import (
	"math"

	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/internal/regionmap"
)

// clusterLevels holds the levels of the regions around the clusters. Clusters
// that touch get different levels.
var clusterLevels = []float64{0.35, 0.8, 0.55, 0.15}

const (
	// powerLevel is the level of the regions of the power feeds.
	powerLevel = 0.6
	// clusterReach is how far the region of a cluster extends from its
	// components, as a multiple of the component radius.
	clusterReach = 3
)

// regions returns one region in the base color for the surroundings of each
// cluster, and one in the accent color for the cells of its power feeds.
func (plan boardPlan) regions(o Options) []hexgrid.Region {
	m := regionmap.New(o.Width, o.Height, o.Pitch, "pointy", o.Outline())
	clusters := len(plan.Clusters)
	colors := make([]string, 2*clusters)
	for i, cluster := range plan.Clusters {
		colors[i], colors[clusters+i] = o.BaseColor, o.AccentColor
		for _, component := range cluster.Components {
			m.Area[component.Position] = i
		}
	}
	m.Spread(int(math.Ceil(clusterReach*o.ComponentRadius/o.Pitch)), nil)
	for i, cluster := range plan.Clusters {
		for _, path := range cluster.PowerPaths {
			// The last cell holds the component that the feed supplies.
			for _, p := range path[:len(path)-1] {
				m.Area[p] = clusters + i
			}
		}
	}
	levels := m.Levels(len(colors), clusterLevels)
	return m.Regions(colors, func(_ hexgrid.GridPosition, i int) float64 {
		if i >= clusters {
			return powerLevel
		}
		return levels[i]
	})
}
