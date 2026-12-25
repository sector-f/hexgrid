package breakout

import (
	"cmp"
	"math"
	"math/bits"
	"math/rand"
	"slices"

	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/internal/latticepath"
)

// The radii of the components, as fractions of the pitch.
const (
	dotSize  = 0.36
	partSize = 0.62
	pinSize  = 0.42
	// junctionSize is the radius of the smallest junction, and maxJunctionScale is
	// the largest one that keeps its distance from the traces next to it.
	junctionSize     = 0.28
	maxJunctionScale = 0.8
	// bracketEnd is the radius of the components at the ends of a bracket.
	bracketEnd = 0.2
)

// chipScale returns the radius of a chip as a fraction of the pitch. The sides stay
// inside the ring of cells that the chip covers.
func chipScale(size int) float64 { return float64(size) - 0.4 }

// light chooses the branches that have the accent color, so that they connect to
// about the share of the pads that the options ask for.
func (b *board) light(rng *rand.Rand) {
	b.lit = make([]bool, len(b.chips)*sidesPerChip)
	flows := make([]int, len(b.lit))
	total := 0
	for i, c := range b.chips {
		for side := range sidesPerChip {
			at := b.index(c.center.Add(times(latticepath.Direction(side), c.size+1)))
			flows[i*sidesPerChip+side] = int(b.flow[at])
			total += int(b.flow[at])
		}
	}
	wanted := b.o.AccentShare * float64(total)
	if wanted == 0 {
		return
	}
	// The branches of one chip come one after the other in half of the boards, so
	// that the color covers a larger area.
	var order []int
	if rng.Intn(2) == 0 {
		for _, i := range rng.Perm(len(b.chips)) {
			for _, side := range rng.Perm(sidesPerChip) {
				order = append(order, i*sidesPerChip+side)
			}
		}
	} else {
		order = rng.Perm(len(b.lit))
	}
	got := 0.0
	const tolerance = 1.1
	for _, i := range order {
		if flow := float64(flows[i]); flow > 0 && got+flow <= tolerance*wanted {
			b.lit[i] = true
			got += flow
		}
	}
	if got == 0 {
		// Every branch is larger than the share, so take the one that is closest.
		best := slices.MinFunc(order, func(x, y int) int {
			distance := func(i int) float64 {
				if flows[i] == 0 {
					return math.Inf(1)
				}
				return math.Abs(float64(flows[i]) - wanted)
			}
			return cmp.Compare(distance(x), distance(y))
		})
		b.lit[best] = flows[best] > 0
	}
}

// lines returns the number of parallel traces that lead to a cell. It grows by one
// each time that the number of pads grows four times, or twice on a board with short
// branches, which have fewer pads.
func (b *board) lines(c cell) int {
	if b.o.Reach > 0 {
		return min(b.o.MaxTraceLines, bits.Len32(uint32(b.flow[c])))
	}
	return min(b.o.MaxTraceLines, 1+(bits.Len32(uint32(b.flow[c]))-1)/2)
}

// scale returns the radius of the component that a cell has if the given number of
// traces leads to it, as a fraction of the pitch.
func (b *board) scale(c cell, lines int) float64 {
	size := 0.0
	switch b.pads[c] {
	case dot:
		size = dotSize
	case part:
		size = partSize
	case pin:
		size = pinSize
	}
	return max(size, b.o.junctionScale(lines))
}

// stops reports whether a trace ends at a cell of the tree, which it does at every
// pad and at every junction.
func (b *board) stops(c cell) bool { return b.kids[c] != 1 || b.pads[c] != noPad }

// The layers of the scene, from bottom to top.
const (
	scatterLayer = iota
	// The cells inside the chips have one layer for each shade.
	coolLayer
	warmLayer
	hotLayer
	baseLayer
	accentLayer
	layerCount
)

// layerNames are the names in the SVG of the layers that have a shade of the base
// color.
var layerNames = [layerCount]string{baseLayer: "base", coolLayer: "chips-cool", warmLayer: "chips-warm", hotLayer: "chips-hot"}

// These are the shares of the accent color or the base color in the shades. The rest is
// the background, except that the hottest cells are a mixture with white.
const (
	ringShade    = 0.6
	scatterShade = 0.55
	coolShade    = 0.6
	hotShade     = 0.75
)

// drawing holds the finished layers.
type drawing struct {
	// layers holds one layer for each ring, followed by the layers with the constants
	// above.
	layers []hexgrid.Layer
	// junctions counts the places where the traces branch.
	junctions int
}

func (d *drawing) component(layer int, c hexgrid.GridComponent) {
	l := &d.layers[len(d.layers)-layerCount+layer]
	l.Components = append(l.Components, c)
}

func (d *drawing) trace(layer int, path []pos, lines int, light float64) {
	l := &d.layers[len(d.layers)-layerCount+layer]
	l.Traces = append(l.Traces, hexgrid.GridTrace{
		Start: path[0], Path: latticepath.CompressPath(path), Lines: lines, HideTerminal: true, Dimming: 1 - light,
	})
}

// draw turns the board into components and traces. The random numbers of glow choose the
// brightness of the parts and the hottest place of each chip.
func (b *board) draw(glow, scatter *rand.Rand) *drawing {
	d := &drawing{}
	light := b.o.Light.orDefault()
	for _, side := range b.rings() {
		d.layers = append(d.layers, hexgrid.Layer{Components: []hexgrid.GridComponent{{
			Position: b.chips[0].center, Style: hexgrid.ComponentStyleSingle, RadiusScale: side * 2 / math.Sqrt(3), Dimming: 1 - light.Rings,
		}}})
	}
	d.layers = append(d.layers, make([]hexgrid.Layer, layerCount)...)
	for _, s := range b.specks(scatter) {
		d.component(scatterLayer, hexgrid.GridComponent{Position: s.at, Style: hexgrid.ComponentStyleFilled, RadiusScale: s.scale, Dimming: 1 - light.Scatter*s.light})
	}
	branchLight := make([]float64, len(b.lit))
	for i := range branchLight {
		branchLight[i] = between(glow, minBranchLight)
	}
	for i, c := range b.chips {
		shape := hexgrid.GridComponent{Position: c.center, Style: hexgrid.ComponentStyleTriple, RadiusScale: chipScale(c.size), Dimming: 1 - light.Chips}
		if b.o.FilledChips {
			shape.Style = hexgrid.ComponentStyleSingle
			for _, cell := range b.chipCells(c, glow) {
				layer := coolLayer
				if cell.heat > 0.68 {
					layer = hotLayer
				} else if cell.heat > 0.34 {
					layer = warmLayer
				}
				d.component(layer, hexgrid.GridComponent{Position: cell.at, Style: hexgrid.ComponentStyleFilled, RadiusScale: cell.scale, Dimming: 1 - light.Cores*cell.light})
			}
		}
		d.component(baseLayer, shape)
		if slices.Contains(b.lit[i*sidesPerChip:(i+1)*sidesPerChip], true) {
			// A trace ends at a component of its own layer.
			shape.Hidden = true
			d.component(accentLayer, shape)
		}
	}
	for _, c := range b.connectors {
		for _, p := range []pos{c.bracket[0], c.bracket[len(c.bracket)-1]} {
			d.component(baseLayer, hexgrid.GridComponent{Position: p, Style: hexgrid.ComponentStyleFilled, RadiusScale: bracketEnd, Dimming: 1 - light.Traces})
		}
		d.trace(baseLayer, c.bracket, 1, light.Traces)
	}

	for _, gc := range b.cells {
		p := pos{Q: gc.Q, R: gc.R}
		c := b.index(p)
		if b.flow[c] == 0 || !b.stops(c) {
			continue
		}
		layer, traceLight := baseLayer, light.Traces
		if b.lit[b.branch[c]-1] {
			layer, traceLight = accentLayer, light.Signals
		}
		own := branchLight[b.branch[c]-1]
		lines := b.lines(c)
		shape := hexgrid.GridComponent{Position: p, Style: hexgrid.ComponentStyleSingle, RadiusScale: b.scale(c, lines), Dimming: 1 - light.Pads*own}
		switch b.pads[c] {
		case dot:
			shape.Style = hexgrid.ComponentStyleFilled
		case part:
			shape.Style = hexgrid.ComponentStyleDouble
		case pin:
		default:
			if b.o.FilledChips {
				shape.Style = hexgrid.ComponentStyleFilled
			}
			d.junctions++
		}
		d.component(layer, shape)

		path := []pos{p}
		at := c
		for {
			at = b.parent[at]
			if b.branch[at] == 0 {
				// The parent is the center of a chip, which is some steps away.
				center := b.position(at)
				for path[len(path)-1] != center {
					last := path[len(path)-1]
					path = append(path, last.Sub(b.outward(last, center)))
				}
				break
			}
			path = append(path, b.position(at))
			if b.stops(at) {
				break
			}
		}
		slices.Reverse(path)
		d.trace(layer, path, lines, traceLight*own)
	}
	return d
}

// outward returns the direction from the center of a chip to p, which must lie on
// one of its axes.
func (b *board) outward(p, center pos) pos {
	n := p.DistanceTo(center)
	delta := p.Sub(center)
	return pos{Q: delta.Q / n, R: delta.R / n}
}
