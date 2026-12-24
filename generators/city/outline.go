package city

import (
	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/internal/latticepath"
)

// edges holds the visible edges of the surfaces. Each edge is a line between
// neighboring positions.
type edges struct {
	v *view
	// lines holds the number of traces of the edge from a position in each of the
	// first three directions.
	lines map[hexgrid.GridPosition][3]int
	// behind marks the positions where an edge can end behind another surface.
	behind map[hexgrid.GridPosition]bool
	walked map[hexgrid.GridPosition][3]bool
}

// findEdges finds the edges between the surfaces of v. The edges where a
// building hides something else have the given number of traces, and the others
// have one. If border is true, the edges of the whole model also count.
func findEdges(v *view, lines int, border bool) *edges {
	e := &edges{
		v:      v,
		lines:  make(map[hexgrid.GridPosition][3]int),
		behind: make(map[hexgrid.GridPosition]bool),
		walked: make(map[hexgrid.GridPosition][3]bool),
	}
	for _, p := range v.positions {
		around := v.around(p)
		for i := range 3 {
			a, b := around[(i+5)%6], around[i]
			q := p.Add(latticepath.Direction(i))
			n := 0
			switch {
			case a.depth == 0 && b.depth == 0 || a.surface == b.surface && a.depth != 0 && b.depth != 0:
			case a.depth == 0 || b.depth == 0:
				if border {
					n = lines
				}
			case a.surface.at(p) == b.surface.at(p) && a.surface.at(q) == b.surface.at(q):
				n = 1
			default:
				n = 1
				if a.building != b.building {
					n = lines
				}
				e.behind[p], e.behind[q] = true, true
			}
			if n > 0 {
				l := e.lines[p]
				l[i] = n
				e.lines[p] = l
			}
		}
	}
	return e
}

// from returns the number of traces of the edge that leaves p in direction i.
func (e *edges) from(p hexgrid.GridPosition, i int) int {
	if i >= 3 {
		return e.lines[p.Add(latticepath.Direction(i))][i-3]
	}
	return e.lines[p][i]
}

// walk marks the edge that leaves p in direction i. It reports false if the edge
// was already marked.
func (e *edges) walk(p hexgrid.GridPosition, i int) bool {
	if i >= 3 {
		p, i = p.Add(latticepath.Direction(i)), i-3
	}
	w := e.walked[p]
	if w[i] {
		return false
	}
	w[i] = true
	e.walked[p] = w
	return true
}

// corner describes how the edges meet at a position.
type corner struct {
	// ends reports whether edges end at the position. Otherwise, a single line
	// passes it, or there is none.
	ends bool
	// passes reports whether a line passes in front of the other edges, along
	// direction through and the direction opposite to it.
	passes  bool
	through int
	// hidden reports whether the position gets no component.
	hidden bool
}

func (e *edges) corner(p hexgrid.GridPosition) corner {
	var lines [6]int
	count, mixed, last := 0, false, 0
	for i := range lines {
		if lines[i] = e.from(p, i); lines[i] > 0 {
			mixed = mixed || count > 0 && lines[i] != last
			count, last = count+1, lines[i]
		}
	}
	c := corner{ends: count == 1 || count > 2 || mixed, hidden: count == 1}
	if count == 3 && e.behind[p] {
		for i := range 3 {
			if lines[i] > 0 && lines[i] == lines[i+3] {
				c.passes, c.through, c.hidden = true, i, true
			}
		}
	}
	return c
}

// drawEdges draws the edges as traces, and it puts a component on each corner. An
// edge that disappears behind another one stops just before it.
func (d *drawing) drawEdges(e *edges) {
	corners := make(map[hexgrid.GridPosition]corner, len(e.lines))
	at := func(p hexgrid.GridPosition) corner {
		c, ok := corners[p]
		if !ok {
			c = e.corner(p)
			corners[p] = c
		}
		return c
	}
	// stops holds the radius scales of the hidden components at which edges stop.
	stops := make(map[hexgrid.GridPosition]float64)
	follow := func(start hexgrid.GridPosition) {
		for i := range 6 {
			lines := e.from(start, i)
			if c := at(start); lines == 0 || c.passes && i%3 == c.through || !e.walk(start, i) {
				continue
			}
			path := []hexgrid.GridPosition{start, start.Add(latticepath.Direction(i))}
			for heading := i; ; {
				p := path[len(path)-1]
				c := at(p)
				passing := c.passes && heading%3 == c.through
				if c.ends && !passing {
					break
				}
				moved := false
				for next := range 6 {
					if passing && next != heading || e.from(p, next) == 0 || !e.walk(p, next) {
						continue
					}
					path, heading, moved = append(path, p.Add(latticepath.Direction(next))), next, true
					break
				}
				if !moved {
					break
				}
			}
			d.trace(&d.base, path, lines, true, d.edgeLight(path))
			for _, p := range []hexgrid.GridPosition{path[0], path[len(path)-1]} {
				if at(p).hidden {
					stops[p] = max(stops[p], d.stopScale(lines))
				}
			}
		}
	}
	for _, p := range e.v.positions {
		if at(p).ends {
			follow(p)
		}
	}
	// What remains are closed lines without a corner.
	for _, p := range e.v.positions {
		for i := range 3 {
			if e.from(p, i) > 0 && !e.walked[p][i] {
				corners[p] = corner{ends: true}
				follow(p)
			}
		}
	}
	for _, p := range e.v.positions {
		if scale, ok := stops[p]; ok {
			d.base.Components = append(d.base.Components, hexgrid.GridComponent{
				Position: p, Style: hexgrid.ComponentStyleSingle, RadiusScale: scale, Hidden: true,
			})
		}
		if c := at(p); c.ends && !c.hidden {
			d.component(&d.base, p, hexgrid.ComponentStyleSingle, cornerScale, d.cornerLight(p))
		}
	}
}
