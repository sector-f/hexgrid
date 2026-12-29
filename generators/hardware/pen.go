package hardware

import (
	"github.com/sector-f/hexgrid"
)

// look is the color of a part, the light that it gives off, and its width.
type look struct {
	color string
	light float64
	// width is the width of a line in inches. 0 stands for the usual width.
	width float64
}

// wide returns the look with another width. A line is never thinner than usual.
func (k look) wide(width float64) look {
	k.width = width
	return k
}

// pen draws inside one panel. It leaves out what lies outside its window or under the panels that
// cover this one.
type pen struct {
	p      *picture
	layer  *hexgrid.Layer
	window convex
	covers []convex
}

// visible returns the visible parts of the line from a to b.
func (p pen) visible(a, b point) []span {
	s, ok := p.window.inside(a, b)
	if !ok {
		return nil
	}
	parts := []span{s}
	for _, c := range p.covers {
		parts = c.cut(parts, a, b)
	}
	return parts
}

// shows reports whether everything within a distance of a place is visible.
func (p pen) shows(at point, room float64) bool {
	if p.window.distance(at) > -room {
		return false
	}
	for _, c := range p.covers {
		if c.distance(at) < room {
			return false
		}
	}
	return true
}

// path draws the visible parts of a line through the given points.
func (p pen) path(k look, points ...point) {
	var run []point
	finish := func() {
		const shortest = 0.005 // in inches
		if len(run) > 2 || len(run) == 2 && dist(run[0], run[1]) > shortest {
			p.layer.FreeTraces = append(p.layer.FreeTraces, p.p.trace(run, k))
		}
		run = nil
	}
	for i := 1; i < len(points); i++ {
		a, b := points[i-1], points[i]
		parts := p.visible(a, b)
		if len(parts) == 0 {
			finish()
		}
		for _, s := range parts {
			if s.from > 0 || run == nil {
				finish()
				run = append(run, between(a, b, s.from))
			}
			run = append(run, between(a, b, s.to))
			if s.to < 1 {
				finish()
			}
		}
	}
	finish()
}

// dot draws a filled hexagon if it is completely visible. size is the distance from its middle to
// its corners.
func (p pen) dot(k look, at point, size float64) {
	if p.shows(at, size) {
		p.layer.FreeComponents = append(p.layer.FreeComponents, p.p.component(at, size, k))
	}
}

// ring draws a hexagon that is turned like the panels.
func (p pen) ring(k look, middle point, apothem float64) {
	p.path(k, p.p.wall.corners(middle, apothem)...)
}

// band fills the space between two hexagons with lines.
func (p pen) band(k look, middle point, from, to float64) {
	for _, a := range p.p.lanes(from, to) {
		p.ring(k, middle, a)
	}
}
