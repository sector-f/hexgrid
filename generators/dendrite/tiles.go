package dendrite

import (
	"slices"

	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/internal/regionmap"
)

// limbLevels holds the levels of the regions. Limbs that touch get different
// levels.
var limbLevels = []float64{0.3, 0.75, 0.5, 0.95, 0.12}

const (
	// trunkLevel is the level of the region around a trunk.
	trunkLevel = 0.65
	// minLimbShare is the smallest part of a tree's cells that a limb needs to
	// have its own region. A smaller limb belongs to the region of the trunk.
	minLimbShare = 0.04
	// limbReach is how far a region extends from the branches, in growth cells.
	limbReach = 3
)

// regions returns one region for the trunk of each tree, which runs from the
// root to the farthest tip, and one for each large limb that leaves it. The
// regions hold the cells near the branches. The region of a main branch has the
// accent color.
func (n network) regions(l *lattice, t *tree) []hexgrid.Region {
	o := l.o
	size, depth := make([]int, len(l.cells)), make([]int, len(l.cells))
	for _, cell := range slices.Backward(t.order) {
		size[cell]++
		if parent := t.parent[cell]; parent >= 0 {
			size[parent] += size[cell]
		}
	}
	root, deepest := make([]int, len(l.cells)), make(map[int]int)
	for _, cell := range t.order {
		parent := t.parent[cell]
		if parent < 0 {
			root[cell], deepest[cell] = cell, cell
			continue
		}
		root[cell], depth[cell] = root[parent], depth[parent]+1
		if n.kept[cell] && depth[cell] > depth[deepest[root[cell]]] {
			deepest[root[cell]] = cell
		}
	}
	trunk := make([]bool, len(l.cells))
	for _, r := range t.roots {
		for cell := deepest[r]; cell >= 0; cell = t.parent[cell] {
			trunk[cell] = true
		}
	}

	m := regionmap.New(o.Width, o.Height, o.Pitch, o.Orientation, o.Outline())
	var colors []string
	var isTrunk []bool
	for _, cell := range t.order {
		parent := t.parent[cell]
		isLimb := parent >= 0 && trunk[parent] && !trunk[cell] && float64(size[cell]) >= minLimbShare*float64(size[root[cell]])
		if parent >= 0 && !isLimb {
			m.Area[l.cells[cell]] = m.Area[l.cells[parent]]
			continue
		}
		color := o.BaseColor
		if n.main[cell] {
			color = o.AccentColor
		}
		m.Area[l.cells[cell]] = len(colors)
		colors, isTrunk = append(colors, color), append(isTrunk, parent < 0)
	}
	m.Spread(limbReach*o.GrowthStep, nil)
	levels := m.Levels(len(colors), limbLevels)
	return m.Regions(colors, func(_ hexgrid.GridPosition, i int) float64 {
		if isTrunk[i] {
			return trunkLevel
		}
		return levels[i]
	})
}
