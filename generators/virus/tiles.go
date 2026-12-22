package virus

import (
	"math"

	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/internal/coloring"
	"github.com/sector-f/hexgrid/internal/gridgeom"
)

// cleanLevels holds the levels of the subnets that the virus has not reached.
// Subnets that touch get different levels.
var cleanLevels = []float64{0.25, 0.65, 0.45, 0.85, 0.1}

const (
	// burntLevel is the level of an infected subnet whose infection is the
	// oldest, and freshLevel is the level where it is the newest. The oldest
	// links are drawn in a dark color, which only shows on dark tiles.
	burntLevel = 0.08
	freshLevel = 0.95
	// regionReach is how many cells past the canvas margin a subnet extends.
	regionReach = 3
)

// regions returns one region for each subnet. An infected subnet has the
// accent color, and it is brighter the more recently its devices fell. The
// strips between the subnets belong to no region.
func (d *drawing) regions() []hexgrid.Region {
	n := d.n
	regions := make([]hexgrid.Region, len(n.subnets))
	levels := make([]float64, len(n.subnets))

	// age is the average infection time of the infected devices of a subnet.
	age, sick := make([]float64, len(n.subnets)), make([]float64, len(n.subnets))
	for i, dev := range n.devices {
		if dev.subnet >= 0 && d.infected[i] {
			age[dev.subnet] += float64(d.ob.time[i])
			sick[dev.subnet]++
		}
	}
	oldest, newest := math.Inf(1), math.Inf(-1)
	for s := range age {
		if sick[s] > 0 {
			age[s] /= sick[s]
			oldest, newest = min(oldest, age[s]), max(newest, age[s])
		}
	}

	touching := make(map[[2]int]bool)
	for p, s := range n.interior {
		n.visitNear(p, func(_ cell, other int) { touching[[2]int{s, other}] = true })
	}
	tones := coloring.Greedy(len(n.subnets), len(cleanLevels), func(a, b int) bool { return touching[[2]int{a, b}] })
	for s := range regions {
		regions[s].Color, levels[s] = d.o.BaseColor, cleanLevels[tones[s]]
		if sick[s] > 0 {
			freshness := 1.0
			if newest > oldest {
				freshness = (age[s] - oldest) / (newest - oldest)
			}
			regions[s].Color = d.o.AccentColor
			levels[s] = math.Round(100*(burntLevel+(freshLevel-burntLevel)*freshness)) / 100
		}
	}

	for _, c := range gridgeom.Cells(d.o.Width, d.o.Height, d.o.Pitch, d.o.Orientation, -d.o.Pitch, d.o.Outline()) {
		p := cell{Q: c.Q, R: c.R}
		s, ok := n.interior[p]
		if !ok && !n.onCanvas[p] {
			// The subnets end at the margin of the canvas, but their tiles
			// continue to its edge.
			nearest := math.MaxInt
			n.visitNear(p, func(other cell, subnet int) {
				if distance := p.DistanceTo(other); distance < nearest {
					nearest, s, ok = distance, subnet, true
				}
			})
		}
		if ok {
			regions[s].Cells = append(regions[s].Cells, hexgrid.RegionCell{Position: p, Level: levels[s]})
		}
	}
	return regions
}

// visitNear calls visit for each cell inside a subnet that is at most
// regionReach steps from p along each axis.
func (n *network) visitNear(p cell, visit func(other cell, subnet int)) {
	for q := -regionReach; q <= regionReach; q++ {
		for r := -regionReach; r <= regionReach; r++ {
			other := p.Add(cell{Q: q, R: r})
			if s, ok := n.interior[other]; ok {
				visit(other, s)
			}
		}
	}
}
