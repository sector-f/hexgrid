package motherboard

import (
	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/internal/regionmap"
)

// clusterLevels holds the levels of the regions. Clusters that touch get
// different levels.
var clusterLevels = []float64{0.35, 0.8, 0.55, 0.15}

// contactLevel is the level of the regions around the contacts.
const contactLevel = 0.7

// regions returns one region for the part of the board that belongs to each
// cluster, in the cluster's color, and one in the accent color for the contacts
// that supply power.
func (b *board) regions() []hexgrid.Region {
	o := b.o
	m := regionmap.New(o.Width, o.Height, o.Pitch, "pointy", o.Outline())
	colors := make([]string, 0, len(b.clusters)+1)
	for _, c := range b.clusters {
		colors = append(colors, c.color)
	}
	contacts := len(colors)
	colors = append(colors, o.AccentColor)
	for _, p := range b.contacts() {
		if b.powered[p] {
			m.Area[p] = contacts
		}
	}
	m.Spread(1, nil)
	for _, p := range b.cells {
		_, taken := m.Area[p]
		if c, ok := b.owner[p]; ok && !taken {
			m.Area[p] = c
		}
	}
	m.Spread(-1, nil)
	levels := m.Levels(len(colors), clusterLevels)
	levels[contacts] = contactLevel
	return m.Regions(colors, func(_ hexgrid.GridPosition, area int) float64 { return levels[area] })
}
