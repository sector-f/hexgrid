package vault

import (
	"math/rand"
	"slices"

	"github.com/sector-f/hexgrid"
)

// maze holds the corridors inside the vaults as a graph of corridor cells.
type maze struct {
	// links maps each corridor cell to the cells that corridors connect it
	// to, in the order in which the corridors were added.
	links map[hexgrid.GridPosition][]hexgrid.GridPosition
}

// link adds a corridor between the neighboring cells a and b.
func (m *maze) link(a, b hexgrid.GridPosition) {
	m.links[a] = append(m.links[a], b)
	m.links[b] = append(m.links[b], a)
}

// buildMaze fills each band of each vault with a random spanning tree of
// corridors, and it connects the bands through the gates. The corridor of a
// gate in the outer wall ends at the gate. The paths outside the vaults
// continue from there.
func buildMaze(l *lattice, vaults []vault, rng *rand.Rand) maze {
	m := maze{links: make(map[hexgrid.GridPosition][]hexgrid.GridPosition)}
	for _, v := range vaults {
		bands := make([][]hexgrid.GridPosition, len(v.walls))
		for _, cell := range l.cells {
			if b := v.band(l, cell); b >= 0 && b < len(v.walls) {
				bands[b] = append(bands[b], cell)
			}
		}
		for b, cells := range bands {
			start := cells[rng.Intn(len(cells))]
			// The core band's tree grows from the core.
			if b == 0 {
				start = v.center
			}
			m.growTree(l, rng, start, func(cell hexgrid.GridPosition) bool { return v.band(l, cell) == b })
		}
		for k, gates := range v.gates {
			for _, g := range gates {
				m.link(g.cell, l.neighbor(g.cell, g.outward+3))
				if k < len(v.walls)-1 {
					m.link(g.cell, l.neighbor(g.cell, g.outward))
				}
			}
		}
	}
	return m
}

// growTree adds a random spanning tree of the cells that inBand accepts, with
// the randomized depth-first search that maze generators call the recursive
// backtracker. The search walks to an unvisited neighbor while it can and backs
// up when it cannot, so the tree has long, winding corridors and few branches.
// With probability o.Straightness, the search continues in the direction of
// the corridor that reached the cell, if that neighbor is unvisited. Otherwise,
// it picks a random unvisited neighbor.
func (m *maze) growTree(l *lattice, rng *rand.Rand, start hexgrid.GridPosition, inBand func(hexgrid.GridPosition) bool) {
	visited := map[hexgrid.GridPosition]bool{start: true}
	// arrival maps each visited cell except start to the direction of the
	// step that reached it.
	arrival := make(map[hexgrid.GridPosition]int)
	stack := []hexgrid.GridPosition{start}
	for len(stack) > 0 {
		cell := stack[len(stack)-1]
		var unvisited []int
		for d := range 6 {
			if next := l.neighbor(cell, d); l.inDomain[next] && inBand(next) && !visited[next] {
				unvisited = append(unvisited, d)
			}
		}
		if len(unvisited) == 0 {
			stack = stack[:len(stack)-1]
			continue
		}
		d := unvisited[rng.Intn(len(unvisited))]
		straight, reached := arrival[cell]
		// The random number is drawn for every step, so that the rest of the
		// maze does not depend on whether the straight neighbor is free.
		if rng.Float64() < l.o.Straightness && reached && slices.Contains(unvisited, straight) {
			d = straight
		}
		next := l.neighbor(cell, d)
		m.link(cell, next)
		visited[next] = true
		arrival[next] = d
		stack = append(stack, next)
	}
}

// path returns the corridor cells on the shortest path from one cell to
// another, which a breadth-first search finds. It returns nil if no path
// exists.
func (m *maze) path(from, to hexgrid.GridPosition) []hexgrid.GridPosition {
	previous := map[hexgrid.GridPosition]hexgrid.GridPosition{from: from}
	queue := []hexgrid.GridPosition{from}
	for len(queue) > 0 {
		cell := queue[0]
		queue = queue[1:]
		if cell == to {
			path := []hexgrid.GridPosition{to}
			for path[len(path)-1] != from {
				path = append(path, previous[path[len(path)-1]])
			}
			slices.Reverse(path)
			return path
		}
		for _, next := range m.links[cell] {
			if _, seen := previous[next]; !seen {
				previous[next] = cell
				queue = append(queue, next)
			}
		}
	}
	return nil
}
