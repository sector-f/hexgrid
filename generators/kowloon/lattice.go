package kowloon

import (
	"cmp"
	"maps"
	"slices"

	"github.com/sector-f/hexgrid"
)

// The colors of the marks. Each has its own layer.
const (
	base = iota
	accent
	second
	third
	amber
	colorCount
)

// layerNames holds the names of the layers, in the order of the color constants.
var layerNames = [colorCount]string{"base", "accent", "second", "third", "lamps"}

// pt is a lattice position in the picture. x counts columns to the right, and y
// counts half rows downward, so x+y is even.
type pt struct{ x, y int }

func comparePoints(a, b pt) int { return cmp.Or(cmp.Compare(a.x, b.x), cmp.Compare(a.y, b.y)) }

// edge is a line between two neighboring positions. a comes before b.
type edge struct{ a, b pt }

func edgeBetween(a, b pt) edge {
	if comparePoints(a, b) > 0 {
		a, b = b, a
	}
	return edge{a, b}
}

// mark is how a line or a dot looks.
type mark struct {
	color int
	part  part
	// light is the brightness with the default Light.
	light float64
}

// at returns m with another brightness.
func (m mark) at(light float64) mark { m.light = light; return m }

type dot struct {
	mark
	size  float64
	style hexgrid.ComponentStyle
	// depth is how near the dot is, like facet.depth.
	depth float64
}

const filled = hexgrid.ComponentStyleFilled

// art collects the lines and the dots of the picture. If two lines share an edge, the
// nearer one wins, or the first one if they are equally near. A line removes the dots
// behind it.
type art struct {
	// w and h are the numbers of columns and half rows from the center of the
	// canvas to its edges.
	w, h int
	// inside holds the positions on the canvas and a little beyond it.
	inside map[pt]bool
	// mirrored swaps left and right in the scene.
	mirrored bool

	lines map[edge]mark
	// depths is how near the lines are, like facet.depth.
	depths map[edge]float64
	dots   map[pt]dot
	busy   map[pt]bool
	// heads holds the positions of lamps, which no line may cross.
	heads map[pt]bool
}

func newArt(cells []hexgrid.GridPosition, w, h int, mirrored bool) *art {
	a := &art{w: w, h: h, mirrored: mirrored, inside: make(map[pt]bool, len(cells)),
		lines: map[edge]mark{}, depths: map[edge]float64{}, dots: map[pt]dot{}, busy: map[pt]bool{}, heads: map[pt]bool{}}
	for _, c := range cells {
		p := pt{c.Q, 2*c.R + c.Q}
		if mirrored {
			p.x = -p.x
		}
		a.inside[p] = true
	}
	return a
}

// cell returns the position of p in the scene.
func (a *art) cell(p pt) hexgrid.GridPosition {
	if a.mirrored {
		p.x = -p.x
	}
	return hexgrid.GridPosition{Q: p.x, R: (p.y - p.x) / 2}
}

// line draws a line between two neighboring positions. depth is how near its middle is.
func (a *art) line(m mark, p, q pt, depth float64) bool {
	e := edgeBetween(p, q)
	if _, taken := a.lines[e]; taken && depth <= a.depths[e]+0.01 || a.heads[p] || a.heads[q] || !a.inside[p] || !a.inside[q] {
		return false
	}
	a.lines[e], a.depths[e] = m, depth
	for _, end := range []pt{p, q} {
		a.busy[end] = true
		// The ends of the line are up to 1 nearer or farther than its middle.
		if d, ok := a.dots[end]; ok && depth > d.depth+1.01 {
			delete(a.dots, end)
		}
	}
	return true
}

// dot draws a component at p.
func (a *art) dot(m mark, p pt, size float64, style hexgrid.ComponentStyle, depth float64) bool {
	if a.busy[p] || !a.inside[p] {
		return false
	}
	a.busy[p] = true
	a.dots[p] = dot{m, size, style, depth}
	return true
}

// layers turns the marks into layers. end is the radius scale of the dots at the
// ends of the traces, and brightness returns the light of a mark.
func (a *art) layers(end float64, brightness func(mark) float64) [colorCount]hexgrid.Layer {
	var layers [colorCount]hexgrid.Layer
	for color := range layers {
		layers[color] = a.layer(color, end, brightness)
	}
	return layers
}

func (a *art) layer(color int, end float64, brightness func(mark) float64) hexgrid.Layer {
	var l hexgrid.Layer
	next := map[pt][]pt{}
	for e, m := range a.lines {
		if m.color == color {
			next[e.a], next[e.b] = append(next[e.a], e.b), append(next[e.b], e.a)
		}
	}
	for _, ps := range next {
		slices.SortFunc(ps, comparePoints)
	}
	starts := slices.SortedFunc(maps.Keys(next), comparePoints)
	markOf := func(p, q pt) mark { return a.lines[edgeBetween(p, q)] }
	// A trace stops where lines meet, where the brightness changes, and at a sharp
	// turn, which needs a component.
	stop := func(p pt) bool {
		n := next[p]
		if len(n) != 2 || markOf(p, n[0]) != markOf(p, n[1]) {
			return true
		}
		return max(n[0].x-n[1].x, n[1].x-n[0].x)+max(n[0].y-n[1].y, n[1].y-n[0].y) <= 2
	}
	done, ends := map[edge]bool{}, map[pt]mark{}
	finish := func(p pt, m mark) {
		if old, ok := ends[p]; !ok || m.light > old.light {
			ends[p] = m
		}
	}
	trace := func(first, second pt) {
		m := markOf(first, second)
		var path []hexgrid.GridPosition
		prev, at := first, second
		done[edgeBetween(prev, at)] = true
		for at != first && !stop(at) {
			if _, ok := ends[at]; ok {
				break
			}
			n := next[at][0]
			if n == prev {
				n = next[at][1]
			}
			if n.x-at.x != at.x-prev.x || n.y-at.y != at.y-prev.y {
				path = append(path, a.cell(at))
			}
			prev, at = at, n
			done[edgeBetween(prev, at)] = true
		}
		finish(first, m)
		finish(at, m)
		l.Traces = append(l.Traces, hexgrid.GridTrace{
			Start: a.cell(first), Path: append(path, a.cell(at)), Lines: 1, HideTerminal: true, Dimming: 1 - brightness(m),
		})
	}
	// The traces that start where one must stop come first. Only closed loops are
	// left after them.
	for _, loops := range []bool{false, true} {
		for _, p := range starts {
			for _, q := range next[p] {
				if !done[edgeBetween(p, q)] && (loops || stop(p)) {
					trace(p, q)
				}
			}
		}
	}
	for _, p := range slices.SortedFunc(maps.Keys(ends), comparePoints) {
		l.Components = append(l.Components, hexgrid.GridComponent{
			Position: a.cell(p), Style: filled, RadiusScale: end, Dimming: 1 - brightness(ends[p]),
		})
	}
	for _, p := range slices.SortedFunc(maps.Keys(a.dots), comparePoints) {
		// A line of the same color that was drawn later covers the dot.
		if d := a.dots[p]; d.color == color && len(next[p]) == 0 {
			l.Components = append(l.Components, hexgrid.GridComponent{
				Position: a.cell(p), Style: d.style, RadiusScale: d.size, Dimming: 1 - brightness(d.mark),
			})
		}
	}
	return l
}
