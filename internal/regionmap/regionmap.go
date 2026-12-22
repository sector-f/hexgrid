// Package regionmap helps the generators divide a canvas into the regions that
// the background tiles show.
package regionmap

import (
	"cmp"
	"slices"

	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/geometry"
	"github.com/sector-f/hexgrid/internal/coloring"
	"github.com/sector-f/hexgrid/internal/gridgeom"
	"github.com/sector-f/hexgrid/internal/latticepath"
)

// Map assigns the cells of a canvas to numbered areas.
type Map struct {
	// Cells lists every cell whose tile can show on the canvas, which includes
	// cells whose centers lie just outside it. They are ordered by R and then by
	// Q, so that every loop over them is deterministic.
	Cells []hexgrid.GridPosition
	// Area maps each cell to its area. A cell without an entry belongs to no
	// area. Positions that are not in Cells have no effect.
	Area map[hexgrid.GridPosition]int

	inside map[hexgrid.GridPosition]bool
}

// New returns a map of the given canvas on which no cell belongs to an area.
func New(width, height, pitch float64, orientation string, outline geometry.Outline) *Map {
	m := &Map{Area: make(map[hexgrid.GridPosition]int), inside: make(map[hexgrid.GridPosition]bool)}
	for _, c := range gridgeom.Cells(width, height, pitch, orientation, -pitch, outline) {
		p := hexgrid.GridPosition{Q: c.Q, R: c.R}
		m.Cells = append(m.Cells, p)
		m.inside[p] = true
	}
	slices.SortFunc(m.Cells, func(a, b hexgrid.GridPosition) int {
		return cmp.Or(cmp.Compare(a.R, b.R), cmp.Compare(a.Q, b.Q))
	})
	return m
}

// Spread extends the areas step by step into the neighboring cells that belong
// to no area, for up to the given number of steps. A negative number has no
// limit. Spread skips the cells for which closed returns true, and a nil closed
// skips none. It returns the number of steps from each cell to the area that
// the cell belonged to or joined.
func (m *Map) Spread(steps int, closed func(hexgrid.GridPosition) bool) map[hexgrid.GridPosition]int {
	distance := make(map[hexgrid.GridPosition]int)
	var queue []hexgrid.GridPosition
	for _, p := range m.Cells {
		if _, ok := m.Area[p]; ok {
			distance[p] = 0
			queue = append(queue, p)
		}
	}
	for len(queue) > 0 {
		p := queue[0]
		queue = queue[1:]
		if distance[p] == steps {
			continue
		}
		for _, d := range latticepath.Directions {
			next := p.Add(d)
			if _, taken := m.Area[next]; taken || !m.inside[next] || closed != nil && closed(next) {
				continue
			}
			m.Area[next] = m.Area[p]
			distance[next] = distance[p] + 1
			queue = append(queue, next)
		}
	}
	return distance
}

// Fill makes an area of each connected group of cells that belong to no area
// and for which closed returns false. It numbers the new areas from first, and
// it returns the cells of each of them.
func (m *Map) Fill(first int, closed func(hexgrid.GridPosition) bool) [][]hexgrid.GridPosition {
	var groups [][]hexgrid.GridPosition
	open := func(p hexgrid.GridPosition) bool {
		_, taken := m.Area[p]
		return m.inside[p] && !taken && !closed(p)
	}
	for _, start := range m.Cells {
		if !open(start) {
			continue
		}
		area := first + len(groups)
		m.Area[start] = area
		group := []hexgrid.GridPosition{start}
		for i := 0; i < len(group); i++ {
			for _, d := range latticepath.Directions {
				if next := group[i].Add(d); open(next) {
					m.Area[next] = area
					group = append(group, next)
				}
			}
		}
		groups = append(groups, group)
	}
	return groups
}

// Levels returns one of the given levels for each of count areas. Areas that
// touch get different levels if there are enough of them.
func (m *Map) Levels(count int, levels []float64) []float64 {
	touching := make(map[[2]int]bool)
	for _, p := range m.Cells {
		a, ok := m.Area[p]
		if !ok {
			continue
		}
		for _, d := range latticepath.Directions {
			if b, ok := m.Area[p.Add(d)]; ok && a != b {
				touching[[2]int{a, b}] = true
			}
		}
	}
	result := make([]float64, count)
	for a, i := range coloring.Greedy(count, len(levels), func(a, b int) bool { return touching[[2]int{a, b}] }) {
		result[a] = levels[i]
	}
	return result
}

// Regions returns one region for each color. The color at index i is the color
// of area i, and level returns the level of a cell of that area.
func (m *Map) Regions(colors []string, level func(p hexgrid.GridPosition, area int) float64) []hexgrid.Region {
	regions := make([]hexgrid.Region, len(colors))
	for i, color := range colors {
		regions[i].Color = color
	}
	for _, p := range m.Cells {
		if a, ok := m.Area[p]; ok {
			regions[a].Cells = append(regions[a].Cells, hexgrid.RegionCell{Position: p, Level: level(p, a)})
		}
	}
	return regions
}
