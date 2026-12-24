package core

import (
	"math/rand"

	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/internal/latticepath"
)

// The radii of the components, as fractions of the pitch.
const (
	pinSize = 0.4
	// endSize is the radius of the hidden components at which a line stops.
	endSize = 0.12
	rimDot  = 0.4
)

// The layers of the scene, from bottom to top.
const (
	// dimLayer has a darker shade of the base color.
	dimLayer = iota
	baseLayer
	accentLayer
	layerCount
)

// drawing collects the parts of the picture around the origin.
type drawing struct {
	layers [layerCount]hexgrid.Layer
	// visible reports whether a position is on the canvas or next to it.
	visible func(pos) bool
	light   *lights
	pads    int
	// placed holds the index of the component at each position of each layer.
	placed [layerCount]map[pos]int
}

// place adds a component. Wires can cross where they leave the canvas, so a hidden
// component gives way to any other component at its position.
func (d *drawing) place(layer int, c hexgrid.GridComponent) {
	if d.placed[layer] == nil {
		d.placed[layer] = map[pos]int{}
	}
	l := &d.layers[layer]
	if i, ok := d.placed[layer][c.Position]; ok && (c.Hidden || l.Components[i].Hidden) {
		if !c.Hidden {
			l.Components[i] = c
		}
		return
	}
	d.placed[layer][c.Position] = len(l.Components)
	l.Components = append(l.Components, c)
}

// component puts a component at p. light is how bright it is, from 0 to 1.
func (d *drawing) component(layer int, p pos, style hexgrid.ComponentStyle, scale, light float64) {
	if d.visible(p) {
		d.place(layer, hexgrid.GridComponent{Position: p, Style: style, RadiusScale: scale, Dimming: 1 - light})
	}
}

// loop draws a line around a ring. light is how bright it is, from 0 to 1.
func (d *drawing) loop(layer int, g ring, light float64) {
	if g.length() < 3 {
		return
	}
	path := g.loop()
	l := &d.layers[layer]
	l.Traces = append(l.Traces, hexgrid.GridTrace{Start: path[0], Path: latticepath.CompressPath(path), Lines: 1, HideTerminal: true, Dimming: 1 - light})
}

// terminal is what stands at the outer end of a wire.
type terminal struct {
	style hexgrid.ComponentStyle
	size  float64
}

var terminals = []terminal{
	{hexgrid.ComponentStyleFilled, 0.6},
	{hexgrid.ComponentStyleSingle, 0.6},
	{hexgrid.ComponentStyleDouble, 0.75},
}

// drawWires draws the wires. If pins is true, a small component marks each place at
// which a wire crosses a stage.
func (d *drawing) drawWires(wires []wire, pins bool, end terminal) {
	for _, w := range wires {
		if len(w.path) < 2 {
			continue
		}
		layer := baseLayer
		if w.lit {
			layer = accentLayer
		}
		light, padLight := d.light.wire(w.lit)
		stops := w.stops
		if !pins {
			stops = []int{0, len(w.path) - 1}
		}
		for i, at := range stops {
			p := w.path[at]
			if !d.visible(p) {
				continue
			}
			if i == len(stops)-1 {
				d.component(layer, p, end.style, end.size, padLight)
				d.pads++
			} else {
				d.component(layer, p, hexgrid.ComponentStyleFilled, pinSize, padLight)
			}
		}
		for i := range stops[1:] {
			d.line(layer, w.path[stops[i]:stops[i+1]+1], light)
		}
	}
}

// line draws the visible parts of a path that has a component at both ends.
func (d *drawing) line(layer int, path []pos, light float64) {
	l := &d.layers[layer]
	for i := 0; i < len(path); i++ {
		first := i
		for i < len(path) && d.visible(path[i]) {
			i++
		}
		if i-first < 2 {
			continue
		}
		part := path[first:i]
		// A line that leaves the canvas stops at a hidden component.
		if first > 0 {
			d.stop(layer, part[0])
		}
		if i < len(path) {
			d.stop(layer, part[len(part)-1])
		}
		l.Traces = append(l.Traces, hexgrid.GridTrace{Start: part[0], Path: latticepath.CompressPath(part), Lines: 1, HideTerminal: true, Dimming: 1 - light})
	}
}

func (d *drawing) stop(layer int, p pos) {
	d.place(layer, hexgrid.GridComponent{Position: p, Style: hexgrid.ComponentStyleSingle, RadiusScale: endSize, Hidden: true})
}

// drawCore draws the parts of the core.
func (d *drawing) drawCore(o Options, parts []region, times int, rng *rand.Rand) {
	all := hull(parts)
	size := float64(all.high[0]-all.low[0]+all.high[1]-all.low[1]+all.high[2]-all.low[2]) / 6
	n := newNoise(rng, size, times)
	kind := fills[rng.Intn(len(fills))]
	mixed := rng.Intn(3) == 0
	// The parts look the same if the design repeats around the core.
	seed := rng.Int63()
	for i, p := range parts {
		partKind := kind
		if mixed && times == 1 {
			partKind = fills[rng.Intn(len(fills))]
		}
		if o.Fill != Auto {
			partKind = o.Fill
		}
		partSeed := seed
		if times == 1 {
			partSeed += int64(i)
		}
		if len(parts) > 1 {
			d.light.part = d.light.between(minPartLight)
		}
		d.fill(partKind, p, n, rand.New(rand.NewSource(partSeed)))
	}
}
