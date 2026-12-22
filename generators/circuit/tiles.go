package circuit

import (
	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/internal/regionmap"
)

// clusterLevels holds the levels of the regions. Clusters whose surroundings
// touch get different levels.
var clusterLevels = []float64{0.2, 0.9, 0.55, 0.05}

// regions returns one region for each cluster of components, which holds the
// cells that are closer to it than to any other cluster.
func regions(o Options, components []placedComponent) []hexgrid.Region {
	m := regionmap.New(o.Width, o.Height, o.RoutingPitch, o.Orientation, o.Outline())
	var colors []string
	for _, c := range components {
		m.Area[c.Coord()] = c.Cluster
		for len(colors) <= c.Cluster {
			colors = append(colors, o.Color)
		}
	}
	m.Spread(-1, nil)
	levels := m.Levels(len(colors), clusterLevels)
	return m.Regions(colors, func(_ hexgrid.GridPosition, cluster int) float64 { return levels[cluster] })
}
