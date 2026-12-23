package serpent

import (
	"math"

	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/internal/latticepath"
)

const (
	// unit converts the sizes in this package to fractions of the pitch.
	unit = 0.36
	// maxTraceShare is the largest width of a trace as a share of the pitch.
	maxTraceShare = 0.6
)

const (
	single = hexgrid.ComponentStyleSingle
	double = hexgrid.ComponentStyleDouble
	triple = hexgrid.ComponentStyleTriple
	filled = hexgrid.ComponentStyleFilled
)

// The layers of the scene, from bottom to top.
const (
	// skyLayer has the inner parts of the clouds, and windLayer has their outlines.
	skyLayer = iota
	windLayer
	// dimLayer has a darker shade of the base color.
	dimLayer
	baseLayer
	// brightLayer has a brighter shade of the base color.
	brightLayer
	accentLayer
	layerCount
)

// step is the way from one position to its neighbor.
type step struct{ from, to pos }

// drawing collects the parts of the picture around the origin.
type drawing struct {
	layers [layerCount]hexgrid.Layer
	// visible reports whether a position is on the canvas or next to it.
	visible func(pos) bool
	// placed holds the index of the component at each position of each layer.
	placed [layerCount]map[pos]int
	// steps holds the steps that have a trace. Two traces never share one, because the
	// renderer would move them apart.
	steps map[step]bool
	// used holds the positions that have a trace or a component.
	used map[pos]bool
	// stopSize is the size of the hidden components at which a line stops.
	stopSize float64
}

// newDrawing returns an empty drawing. The lines can become wider by the factor weight.
func newDrawing(o Options, shift pos, weight float64) *drawing {
	d := &drawing{
		visible: func(p pos) bool { return o.inside(p.Add(shift), -o.Pitch) },
		steps:   map[step]bool{},
		used:    map[pos]bool{},
		// The line must fit through the side of the component.
		stopSize: max(0.1, 1.05*max(1, weight)*o.TraceStrokeWidth/math.Sqrt(3)/o.Pitch),
	}
	for i := range d.placed {
		d.placed[i] = map[pos]int{}
	}
	return d
}

// place adds a component. A hidden component gives way to any other component at its
// position, and otherwise the first component stays.
func (d *drawing) place(layer int, c hexgrid.GridComponent) {
	l := &d.layers[layer]
	if i, ok := d.placed[layer][c.Position]; ok {
		if l.Components[i].Hidden && !c.Hidden {
			l.Components[i] = c
			d.used[c.Position] = true
		}
		return
	}
	d.placed[layer][c.Position] = len(l.Components)
	d.used[c.Position] = true
	l.Components = append(l.Components, c)
}

// component adds a component. A size of 1 is small enough for the gap between
// two traces.
func (d *drawing) component(layer int, p pos, style hexgrid.ComponentStyle, size float64) {
	if d.visible(p) {
		d.place(layer, hexgrid.GridComponent{Position: p, Style: style, RadiusScale: unit * size})
	}
}

// has reports whether a layer has a component at a position.
func (d *drawing) has(layer int, p pos) bool {
	_, ok := d.placed[layer][p]
	return ok
}

// line draws a trace along the path. It leaves out the steps that are not visible and
// the steps that have a trace already.
func (d *drawing) line(layer int, path []pos) {
	first := 0
	for i := 1; i <= len(path); i++ {
		if i < len(path) {
			s := step{path[i-1], path[i]}
			if d.visible(s.from) && d.visible(s.to) && !d.steps[s] && !d.steps[step{s.to, s.from}] {
				d.steps[s] = true
				continue
			}
		}
		if i-first > 1 {
			d.trace(layer, path[first:i])
		}
		first = i
	}
}

func (d *drawing) trace(layer int, path []pos) {
	start, end := path[0], path[len(path)-1]
	for _, p := range path {
		d.used[p] = true
	}
	if start != end || d.has(layer, start) {
		for _, p := range []pos{start, end} {
			d.place(layer, hexgrid.GridComponent{Position: p, Style: single, RadiusScale: d.stopSize, Hidden: true})
		}
	}
	l := &d.layers[layer]
	l.Traces = append(l.Traces, hexgrid.GridTrace{Start: start, Path: latticepath.CompressPath(path), Lines: 1, HideTerminal: true})
}
