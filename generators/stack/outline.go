package stack

import (
	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/internal/latticepath"
)

// edge is a visible edge of a box between two neighboring positions.
type edge struct {
	exists, accent bool
	// box is the index of the box that the edge belongs to.
	box int
	// near holds how near the edge is at its two ends.
	near [2]int
}

// edges holds the visible edges of a view. Each position owns the edges that
// leave it in the first three directions.
type edges struct {
	v      *view
	at     map[pos]*[3]edge
	walked map[pos]*[3]bool
	joints map[pos]joint
}

func findEdges(v *view) *edges {
	e := &edges{v: v, at: make(map[pos]*[3]edge), walked: make(map[pos]*[3]bool), joints: make(map[pos]joint)}
	for _, p := range v.positions() {
		around := v.around(p)
		for i := range 3 {
			a, b := around[(i+5)%6], around[i]
			if a == b {
				continue
			}
			q := p.Add(latticepath.Direction(i))
			// The edge belongs to the nearer of the two surfaces. A block and its plate
			// meet in a line, which belongs to the block, because the blocks come after
			// the plates.
			near := func(s surface) [2]int {
				if s.box == 0 {
					return [2]int{}
				}
				return [2]int{v.at(s, p).near(), v.at(s, q).near()}
			}
			owner, depth, other := a, near(a), near(b)
			if a.box == 0 || b.box != 0 && (other[0]+other[1] > depth[0]+depth[1] || other == depth && b.box > a.box) {
				owner, depth = b, other
			}
			if e.at[p] == nil {
				e.at[p], e.walked[p] = new([3]edge), new([3]bool)
			}
			e.at[p][i] = edge{true, v.boxes[owner.box-1].accent, int(owner.box) - 1, depth}
		}
	}
	return e
}

// from returns the edge that leaves p in direction i, and how near it is at p.
func (e *edges) from(p pos, i int) (edge, int) {
	end := 0
	if i >= 3 {
		p, i, end = p.Add(latticepath.Direction(i)), i-3, 1
	}
	if own := e.at[p]; own != nil {
		return own[i], own[i].near[end]
	}
	return edge{}, 0
}

// walk marks the edge that leaves p in direction i. It reports false if the edge
// was already marked.
func (e *edges) walk(p pos, i int) bool {
	if i >= 3 {
		p, i = p.Add(latticepath.Direction(i)), i-3
	}
	if e.walked[p][i] {
		return false
	}
	e.walked[p][i] = true
	return true
}

// joint describes how the edges meet at a position.
type joint struct {
	// passes reports whether a straight line runs through the position in front of
	// everything else, along direction through and the direction opposite to it.
	passes  bool
	through int
	// corner reports whether the position shows a corner of a box, and accent
	// reports whether that corner has the accent color.
	corner, accent bool
	// box is the index of a box that the corner belongs to.
	box int
}

// joint returns how the edges meet at p.
func (e *edges) joint(p pos) joint {
	if j, ok := e.joints[p]; ok {
		return j
	}
	var front []int
	nearest := 0
	for i := range 6 {
		found, near := e.from(p, i)
		if !found.exists {
			continue
		}
		if len(front) == 0 || near > nearest {
			front, nearest = front[:0], near
		}
		if near == nearest {
			front = append(front, i)
		}
	}
	var j joint
	if len(front) >= 2 {
		first, _ := e.from(p, front[0])
		second, _ := e.from(p, front[1])
		if len(front) == 2 && front[1] == front[0]+3 {
			j.passes, j.through = first.accent == second.accent, front[0]
		} else {
			j.corner, j.box = true, first.box
			for _, i := range front {
				found, _ := e.from(p, i)
				j.accent = j.accent || found.accent
			}
		}
	}
	e.joints[p] = j
	return j
}

// drawEdges draws the edges as traces, and it puts a dot on each corner. An edge
// that disappears behind another one stops just before it.
func (d *drawing) drawEdges() {
	e := d.edges
	cells := d.v.positions()
	for _, start := range cells {
		if j := e.joint(start); j.corner {
			layer := baseLayer
			if j.accent {
				layer = accentLayer
			}
			d.component(layer, start, hexgrid.ComponentStyleFilled, cornerScale, d.light.Edges*d.lights[j.box])
		}
	}
	for _, start := range cells {
		for i := range 6 {
			first, _ := e.from(start, i)
			if j := e.joint(start); !first.exists || j.passes && i%3 == j.through || !e.walk(start, i) {
				continue
			}
			path := []pos{start}
			for {
				p := path[len(path)-1].Add(latticepath.Direction(i))
				path = append(path, p)
				j := e.joint(p)
				if !j.passes || j.through != i%3 {
					break
				}
				if !e.walk(p, i) {
					break
				}
			}
			layer := baseLayer
			if first.accent {
				layer = accentLayer
			}
			for _, p := range []pos{path[0], path[len(path)-1]} {
				scale := gapScale
				if e.joint(p).corner {
					scale = cornerScale
				}
				d.stop(layer, p, scale)
			}
			d.trace(layer, path, d.light.Edges*d.lights[first.box])
			if i%3 == directionZ%3 {
				for _, p := range path {
					d.upright[p] = true
				}
			}
		}
	}
}
