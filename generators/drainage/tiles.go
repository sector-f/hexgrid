package drainage

import (
	"math"

	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/internal/coloring"
	"github.com/sector-f/hexgrid/internal/gridgeom"
)

// landLevels holds the levels of the regions in the base color. Regions that
// touch get different levels.
var landLevels = []float64{0.25, 0.7, 0.45, 0.95, 0.1}

// mainLandLevel is the level of the land that drains straight into a main stem
// in the accent color.
const mainLandLevel = 0.62

// regions divides the canvas into the land that drains into each tributary of a
// main stem. The land that drains straight into a main stem is a region in the
// accent color, and so is a basin without a main stem in the base color.
func (n network) regions(t terrain) []hexgrid.Region {
	isChannel := make(map[hexgrid.GridPosition]bool, len(n.channels))
	for _, c := range n.channels {
		isChannel[c] = true
	}
	// The flood order visits each cell after the cell that it drains into.
	regionOf := make(map[hexgrid.GridPosition]int, len(t.cells))
	var regions []hexgrid.Region
	for _, c := range t.order {
		down, ok := t.downstream[c]
		if ok && !(isChannel[c] && n.mainStem[down] && !n.mainStem[c]) {
			regionOf[c] = regionOf[down]
			continue
		}
		color := t.o.BaseColor
		if n.mainStem[c] {
			color = t.o.AccentColor
		}
		regionOf[c] = len(regions)
		regions = append(regions, hexgrid.Region{Color: color})
	}

	touching := make(map[[2]int]bool)
	for _, c := range t.cells {
		for _, neighbor := range t.neighbors(c) {
			touching[[2]int{regionOf[c], regionOf[neighbor]}] = true
		}
	}
	tones := coloring.Greedy(len(regions), len(landLevels), func(a, b int) bool { return touching[[2]int{a, b}] })

	step := t.o.ChannelStep
	for _, c := range gridgeom.Cells(t.o.Width, t.o.Height, t.o.Pitch, t.o.Orientation, -t.o.Pitch, t.o.Outline()) {
		// A position belongs to the region of the nearest drainage cell.
		p := hexgrid.GridPosition{Q: c.Q, R: c.R}
		nearest, region := math.MaxInt, 0
		for q := -2; q <= 2; q++ {
			for r := -2; r <= 2; r++ {
				cell := hexgrid.GridPosition{Q: (p.Q/step + q) * step, R: (p.R/step + r) * step}
				if distance := p.DistanceTo(cell); t.inDomain[cell] && distance < nearest {
					nearest, region = distance, regionOf[cell]
				}
			}
		}
		if nearest == math.MaxInt {
			continue
		}
		level := landLevels[tones[region]]
		if regions[region].Color == t.o.AccentColor {
			level = mainLandLevel
		}
		regions[region].Cells = append(regions[region].Cells, hexgrid.RegionCell{Position: p, Level: level})
	}
	return regions
}
