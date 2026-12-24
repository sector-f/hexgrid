package console

import (
	"math/rand"

	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/internal/latticepath"
)

// The sizes of the components are fractions of the pitch, measured from the
// center of the component to a corner.
const (
	// cornerSize is the size of the components at the corners of a panel.
	cornerSize = 0.42
	// plugSize is the size of the plugs at the ends of the ribbons.
	plugSize = 0.36
	// bundleEnd is the size of the smallest component that a bundle of three
	// traces ends at.
	bundleEnd = 0.6
	// looseEnd is the size of the hidden component at the end of a trace that ends
	// at no visible one.
	looseEnd = 0.2
)

// mark is a component of a sketch.
type mark struct {
	at    pos
	style hexgrid.ComponentStyle
	size  float64
	// other draws the component in the color that the panel does not have.
	other bool
}

// line is a bundle of traces of a sketch.
type line struct {
	path  []pos
	lines int
	other bool
}

// sketch collects the parts of one panel. It rejects the parts that would overlap
// others, so that an instrument can try its parts without checking them.
type sketch struct {
	// inside reports whether a part can cover a cell.
	inside func(pos) bool
	marks  []mark
	lines  []line
	// cover holds the cells that the parts cover. The value is the index of the
	// component that covers the cell, or trace.
	cover map[pos]int
}

// trace is the value of sketch.cover for the cells of a trace.
const trace = -1

func newSketch(inside func(pos) bool) *sketch {
	return &sketch{inside: inside, cover: make(map[pos]int)}
}

// footprint returns the number of cells around its center that a component of the
// given size covers in every direction.
func footprint(size float64) int { return int(size*sqrt3/2 + 0.1) }

// mark adds a component, unless it would overlap another part or leave the panel.
func (s *sketch) mark(other bool, p pos, style hexgrid.ComponentStyle, size float64) bool {
	cells := disk(p, footprint(size))
	for _, q := range cells {
		if _, ok := s.cover[q]; ok || !s.inside(q) {
			return false
		}
	}
	for _, q := range cells {
		s.cover[q] = len(s.marks)
	}
	s.marks = append(s.marks, mark{p, style, size, other})
	return true
}

// line adds a bundle of traces along a path of neighboring positions. Each end is
// at the center of a component or at a free cell. The start can lie on the frame of
// the panel. line adds nothing if the path would overlap another part or leave the
// panel, or if it is too short to leave its components.
func (s *sketch) line(other bool, path []pos, lines int) bool {
	last := len(path) - 1
	if last < 1 {
		return false
	}
	ends := [2]int{trace, trace}
	room := 0.5
	for i, end := range []pos{path[0], path[last]} {
		if at, ok := s.cover[end]; ok {
			if at == trace || s.marks[at].at != end {
				return false
			}
			ends[i] = at
			room += s.marks[at].size
		}
	}
	if float64(last) < room {
		return false
	}
	for i, q := range path {
		if i > 0 && !s.inside(q) {
			return false
		}
		if at, ok := s.cover[q]; ok && (at == trace || at != ends[0] && at != ends[1]) {
			return false
		}
	}
	// The trace also takes the cells that it crosses inside its components, so
	// that no other trace enters a component on the same side.
	for i, q := range path {
		if _, ok := s.cover[q]; !ok || i != 0 && i != last {
			s.cover[q] = trace
		}
	}
	s.lines = append(s.lines, line{path, lines, other})
	return true
}

// disk returns the positions within radius steps of p.
func disk(p pos, radius int) []pos {
	var cells []pos
	for q := -radius; q <= radius; q++ {
		for r := max(-radius, -q-radius); r <= min(radius, -q+radius); r++ {
			cells = append(cells, pos{Q: p.Q + q, R: p.R + r})
		}
	}
	return cells
}

// mirrored returns s as a mirror would show it.
func (s *sketch) mirrored() *sketch {
	flip := func(p pos) pos { return pos{Q: -p.Q - p.R, R: p.R} }
	m := newSketch(func(p pos) bool { return s.inside(flip(p)) })
	for _, c := range s.marks {
		c.at = flip(c.at)
		m.marks = append(m.marks, c)
	}
	for _, l := range s.lines {
		path := make([]pos, len(l.path))
		for i, p := range l.path {
			path[i] = flip(p)
		}
		l.path = path
		m.lines = append(m.lines, l)
	}
	return m
}

// The indices of drawing.layers. The layers with the two colors of the palette
// come first, because the color presets of the editor apply to the two lowest
// layers.
const (
	baseLayer = iota
	accentLayer
	unpoweredLayer
	// The plugs have their own layers, because they are solid even if the lines
	// of their panel have a glow with a white core.
	basePlugLayer
	accentPlugLayer
	layerCount
)

// drawing collects the parts of the whole console.
type drawing struct {
	layers [layerCount]hexgrid.Layer
	// sizes holds the sizes of the components of all layers.
	sizes map[pos]float64
	// light is how bright the parts are.
	light Light
}

// layerFor returns the index of the layer for a part of p.
func layerFor(p *panel, other bool) int {
	switch {
	case p.unpowered:
		return unpoweredLayer
	case p.accent != other:
		return accentLayer
	}
	return baseLayer
}

// mark adds a component. light is how bright it is, from 0 to 1.
func (d *drawing) mark(layer int, at pos, style hexgrid.ComponentStyle, size, light float64) {
	l := &d.layers[layer]
	l.Components = append(l.Components, hexgrid.GridComponent{Position: at, Style: style, RadiusScale: size, Dimming: 1 - light})
	d.sizes[at] = size
}

// trace adds a bundle of traces along a path of neighboring positions. light is how
// bright they are, from 0 to 1.
func (d *drawing) trace(layer int, path []pos, lines int, light float64) {
	l := &d.layers[layer]
	l.Traces = append(l.Traces, hexgrid.GridTrace{Start: path[0], Path: latticepath.CompressPath(path), Lines: lines, HideTerminal: true, Dimming: 1 - light})
}

// add draws the parts of s in the colors of p. rng varies the light of the lamps.
func (d *drawing) add(p *panel, s *sketch, rng *rand.Rand) {
	for _, c := range s.marks {
		d.mark(layerFor(p, c.other), c.at, c.style, c.size, d.light.mark(p, c, rng))
	}
	for _, l := range s.lines {
		d.trace(layerFor(p, l.other), l.path, l.lines, d.light.of(p, d.light.Lines))
	}
}

// frame draws the outline of p, with a plug at the end of each trace that is wired
// to it.
func (d *drawing) frame(p *panel) {
	plugs := make(map[pos]bool)
	for _, feed := range p.feeds {
		for _, q := range feed {
			plugs[q] = true
		}
	}
	edges := d.light.of(p, d.light.Edges)
	corners := p.corners()
	for i, from := range corners {
		d.mark(layerFor(p, false), from, hexgrid.ComponentStyleSingle, cornerSize, edges)
		if len(corners) == 4 && (i == 1 && p.right.rim != 0 || i == 3 && p.left.rim != 0) {
			continue
		}
		side := straight(from, corners[(i+1)%len(corners)])
		start := 0
		for j := 1; j < len(side); j++ {
			if plugs[side[j]] {
				layer := basePlugLayer
				if p.accent {
					layer = accentPlugLayer
				}
				d.mark(layer, side[j], hexgrid.ComponentStyleFilled, plugSize, d.light.of(p, d.light.Connectors))
			}
			if plugs[side[j]] || j == len(side)-1 {
				d.trace(layerFor(p, false), side[start:j+1], 1, edges)
				start = j
			}
		}
	}
}

// finish adds the hidden components that the traces end at. A trace needs a
// component of its own layer at each end.
func (d *drawing) finish() {
	for i := range d.layers {
		l := &d.layers[i]
		has := make(map[pos]bool)
		for _, c := range l.Components {
			has[c.Position] = true
		}
		for _, t := range l.Traces {
			for _, end := range []pos{t.Start, t.Path[len(t.Path)-1]} {
				if has[end] {
					continue
				}
				has[end] = true
				size, ok := d.sizes[end]
				if !ok {
					size = looseEnd
				}
				l.Components = append(l.Components, hexgrid.GridComponent{Position: end, Style: hexgrid.ComponentStyleSingle, RadiusScale: size, Hidden: true})
			}
		}
	}
}
