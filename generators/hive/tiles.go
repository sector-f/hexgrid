package hive

import (
	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/internal/regionmap"
)

// clusterLevels holds the levels of the regions. Clusters whose surroundings
// touch get different levels.
var clusterLevels = []float64{0.3, 0.75, 0.5, 0.95, 0.12}

// regions returns one region for each cluster, which holds the cells that are
// closer to it than to any other cluster. The surroundings of an infected
// cluster have the accent color.
func (h *hive) regions() []hexgrid.Region {
	o := h.o
	m := regionmap.New(o.Width, o.Height, o.Pitch, o.Orientation, o.Outline())
	colors := make([]string, len(h.clusters))
	for i, c := range h.clusters {
		colors[i] = o.BaseColor
		for _, p := range c.cells {
			m.Area[p] = i
			if h.infected[p] {
				colors[i] = o.AccentColor
			}
		}
	}
	m.Spread(-1, nil)
	levels := m.Levels(len(colors), clusterLevels)
	return m.Regions(colors, func(_ hexgrid.GridPosition, cluster int) float64 { return levels[cluster] })
}
