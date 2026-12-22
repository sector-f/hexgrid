package vault

import (
	"math"
	"slices"

	"github.com/sector-f/hexgrid"
)

const (
	// farLevel is the level of the floor that is the longest walk from the
	// core, and coreLevel is the level of the floor around the core.
	farLevel  = 0.12
	coreLevel = 1.0
	// routeLevel is the level of the corridors that an intruder passes through.
	routeLevel = 0.9
)

// regions returns the floor of each vault and, as the last region, the corridors
// that the intrusion routes pass through. The floor is brighter the shorter the
// walk through the maze to the core is.
func regions(l *lattice, vaults []vault, m maze, out outside) []hexgrid.Region {
	routes := m.routeTris(out, l.o.CorridorStep)

	// tile collects the triangles that meet at one lattice position.
	type tile struct {
		vault               int
		level, count, route float64
	}
	tiles := make(map[hexgrid.GridPosition]*tile)
	for v := range vaults {
		distances, farthest := m.walk(vaults[v].center)
		for _, t := range m.tris {
			distance, ok := distances[t]
			if !ok {
				continue
			}
			level := coreLevel - (coreLevel-farLevel)*float64(distance)/float64(max(1, farthest))
			for _, p := range t.positions(l.o.CorridorStep) {
				if tiles[p] == nil {
					tiles[p] = &tile{vault: v}
				}
				tiles[p].level += level
				tiles[p].count++
				if routes[t] {
					tiles[p].route++
				}
			}
		}
	}

	positions := make([]hexgrid.GridPosition, 0, len(tiles))
	for p := range tiles {
		positions = append(positions, p)
	}
	slices.SortFunc(positions, comparePositions)
	result := make([]hexgrid.Region, len(vaults)+1)
	for v := range vaults {
		result[v].Color = l.o.BaseColor
	}
	result[len(vaults)].Color = l.o.AccentColor
	for _, p := range positions {
		t := tiles[p]
		region, level := t.vault, math.Round(100*t.level/t.count)/100
		if t.route/t.count >= 0.5 {
			region, level = len(vaults), routeLevel
		}
		result[region].Cells = append(result[region].Cells, hexgrid.RegionCell{Position: p, Level: level})
	}
	return result
}

// walk returns the number of triangles between each triangle that is reachable
// from the core of a vault and the core, and the largest of those numbers.
func (m maze) walk(core hexgrid.GridPosition) (distances map[tri]int, farthest int) {
	distances = make(map[tri]int)
	var queue []tri
	for _, t := range m.tris {
		if slices.Contains(t[:], core) {
			distances[t] = 0
			queue = append(queue, t)
		}
	}
	for len(queue) > 0 {
		t := queue[0]
		queue = queue[1:]
		farthest = distances[t]
		for i := range 3 {
			next := t.neighbor(i)
			_, inside := m.band[next]
			if _, seen := distances[next]; seen || !inside || !m.open[t.edge(i)] {
				continue
			}
			distances[next] = distances[t] + 1
			queue = append(queue, next)
		}
	}
	return distances, farthest
}

// routeTris returns the triangles that the intrusion routes cross. A route
// crosses a triangle if two consecutive positions of the route lie on it.
func (m maze) routeTris(out outside, step int) map[tri]bool {
	steps := make(map[edge]bool)
	for _, in := range out.intrusions {
		for i := 1; i < len(in.path); i++ {
			steps[makeEdge(in.path[i-1], in.path[i])] = true
		}
	}
	result := make(map[tri]bool)
	for _, t := range m.tris {
		positions := t.positions(step)
		for i, a := range positions {
			for _, b := range positions[:i] {
				if steps[makeEdge(a, b)] {
					result[t] = true
				}
			}
		}
	}
	return result
}

// positions returns the lattice positions on t, including those on its edges.
// The edges of t are step lattice steps long.
func (t tri) positions(step int) []hexgrid.GridPosition {
	var result []hexgrid.GridPosition
	b, c := t[1].Sub(t[0]), t[2].Sub(t[0])
	for i := 0; i <= step; i++ {
		for j := 0; i+j <= step; j++ {
			result = append(result, t[0].Add(hexgrid.GridPosition{Q: (i*b.Q + j*c.Q) / step, R: (i*b.R + j*c.R) / step}))
		}
	}
	return result
}
