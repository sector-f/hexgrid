package vault

import (
	"math/rand"
	"slices"

	"github.com/sector-f/hexgrid"
)

// tri is a triangle of the corridor lattice. Its corners are three corridor
// cells that are neighbors of each other, sorted by comparePositions so that
// every triangle has one representation. The triangles are the cells of the
// maze, and the walls of the maze run along their edges.
type tri [3]hexgrid.GridPosition

// makeTri returns the triangle with the corners a, b, and c.
func makeTri(a, b, c hexgrid.GridPosition) tri {
	t := tri{a, b, c}
	slices.SortFunc(t[:], comparePositions)
	return t
}

// edge returns the edge of t opposite corner i.
func (t tri) edge(i int) edge {
	return makeEdge(t[(i+1)%3], t[(i+2)%3])
}

// neighbor returns the triangle that shares the edge opposite corner i with t.
// The corner of that triangle opposite the shared edge is the reflection of
// corner i across the edge.
func (t tri) neighbor(i int) tri {
	a, b := t[(i+1)%3], t[(i+2)%3]
	return makeTri(a, b, a.Add(b).Sub(t[i]))
}

// centroid3 returns three times the centroid of t, which is a whole lattice
// offset.
func (t tri) centroid3() hexgrid.GridPosition {
	return t[0].Add(t[1]).Add(t[2])
}

// edge is the edge between two neighboring corridor cells, sorted by
// comparePositions.
type edge [2]hexgrid.GridPosition

// makeEdge returns the edge between a and b.
func makeEdge(a, b hexgrid.GridPosition) edge {
	if comparePositions(a, b) > 0 {
		a, b = b, a
	}
	return edge{a, b}
}

// maze holds the triangles inside the vaults and the edges between them that
// the maze leaves open. Every other edge between two triangles of the same
// band is a wall of the maze.
type maze struct {
	// tris lists the triangles inside the vaults in a fixed order, so that
	// every loop over them is deterministic.
	tris []tri
	// band maps each triangle in tris to the index of its band.
	band map[tri]int
	// open records the open edges, including the openings in the walls.
	open map[edge]bool
}

// buildMaze fills each band of each vault with a random spanning tree of
// triangles, and it opens the gates in the walls. The six triangles around a
// core form an open chamber.
func buildMaze(l *lattice, vaults []vault, rng *rand.Rand) maze {
	m := maze{band: make(map[tri]int), open: make(map[edge]bool)}
	step := l.o.CorridorStep
	right, down := scaled(0, step), scaled(1, step)
	for _, v := range vaults {
		bands := make([][]tri, len(v.walls))
		for _, cell := range l.cells {
			if l.distance(v.center, cell) > v.radius() {
				continue
			}
			for _, t := range []tri{
				makeTri(cell, cell.Add(right), cell.Add(down)),
				makeTri(cell.Add(right), cell.Add(down), cell.Add(right).Add(down)),
			} {
				if b := v.band(l, t); b >= 0 {
					m.tris = append(m.tris, t)
					m.band[t] = b
					bands[b] = append(bands[b], t)
				}
			}
		}

		var chamber []tri
		for d := range 6 {
			chamber = append(chamber, makeTri(v.center, v.center.Add(scaled(d, step)), v.center.Add(scaled(d+1, step))))
			m.open[makeEdge(v.center, v.center.Add(scaled(d, step)))] = true
		}
		for b, cells := range bands {
			starts := []tri{cells[rng.Intn(len(cells))]}
			if b == 0 {
				starts = chamber
			}
			m.growTree(l, rng, starts, b)
		}
		for _, gates := range v.gates {
			for _, g := range gates {
				m.open[makeEdge(g.a, g.b)] = true
			}
		}
	}
	return m
}

// growTree opens a random spanning tree of the triangles in band, starting
// from the triangles in starts, with the randomized depth-first search that
// maze generators call the recursive backtracker. The search walks to an
// unvisited neighbor while it can and backs up when it cannot, so the tree has
// long, winding corridors and few branches. With probability o.Straightness,
// the search repeats the step that reached the previous triangle, if that
// neighbor is unvisited, which continues a straight strip of triangles.
// Otherwise, it picks a random unvisited neighbor.
func (m *maze) growTree(l *lattice, rng *rand.Rand, starts []tri, band int) {
	visited := make(map[tri]bool)
	for _, t := range starts {
		visited[t] = true
	}
	parent := make(map[tri]tri)
	stack := slices.Clone(starts)
	for len(stack) > 0 {
		t := stack[len(stack)-1]
		var unvisited []int
		for i := range 3 {
			next := t.neighbor(i)
			if b, ok := m.band[next]; ok && b == band && !visited[next] {
				unvisited = append(unvisited, i)
			}
		}
		if len(unvisited) == 0 {
			stack = stack[:len(stack)-1]
			continue
		}
		i := unvisited[rng.Intn(len(unvisited))]
		// The random number is drawn for every step, so that the rest of the
		// maze does not depend on whether the straight neighbor is free.
		if rng.Float64() < l.o.Straightness {
			if p, ok := parent[t]; ok {
				if g, ok := parent[p]; ok {
					straight := t.centroid3().Add(p.centroid3()).Sub(g.centroid3())
					for _, j := range unvisited {
						if t.neighbor(j).centroid3() == straight {
							i = j
						}
					}
				}
			}
		}
		next := t.neighbor(i)
		m.open[t.edge(i)] = true
		visited[next] = true
		parent[next] = t
		stack = append(stack, next)
	}
}

// walls returns the edges between two triangles of the same band that the
// maze leaves closed, in a fixed order.
func (m *maze) walls() []edge {
	seen := make(map[edge]bool)
	var result []edge
	for _, t := range m.tris {
		for i := range 3 {
			e := t.edge(i)
			if b, ok := m.band[t.neighbor(i)]; !ok || b != m.band[t] || m.open[e] || seen[e] {
				continue
			}
			seen[e] = true
			result = append(result, e)
		}
	}
	return result
}
