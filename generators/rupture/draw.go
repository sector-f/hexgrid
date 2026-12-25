package rupture

import (
	"cmp"
	"maps"
	"math"
	"math/rand"
	"slices"

	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/internal/latticepath"
)

// The layers of the picture, from back to front.
const (
	// The calm lines have one layer for each shade, and the lines that a rupture
	// lights up have the plain color.
	calmLayer   = 0
	litLayer    = calmLayer + shadeCount
	secondLayer = litLayer + 1
	brightLayer = secondLayer + 1
	// emberLayer holds the darker hot parts, and hotLayer the others. coreLayer holds
	// the middles of the hexagons of a cluster, whose outlines are on hotLayer.
	emberLayer = brightLayer + 1
	hotLayer   = emberLayer + 1
	coreLayer  = hotLayer + 1
	layerCount = coreLayer + 1
)

const shadeCount = 3

// layerNames are the names of the layers in the SVG.
var layerNames = [layerCount]string{"calm-1", "calm-2", "calm-3", "lit", "second", "second-lit", "embers", "hot", "cores"}

// shades is how much of the base color each shade of the calm lines has. The rest is
// the background. secondShade and emberShade are the same for the calm lines in the
// second color and for the embers.
var shades = [shadeCount]float64{0.42, 0.55, 0.68}

const (
	secondShade = 0.6
	emberShade  = 0.6
)

// The sizes of the dots on the lines, from side to side, in pitches.
const (
	endSize   = 1.7
	jointSize = 1.15
)

// ink is how a line looks.
type ink struct {
	hot, second, bright bool
	shade               int
	light               float64
}

// lit returns the ink of a calm line that a rupture lights up.
func (i ink) lit() ink {
	i.bright = true
	return i
}

func (i ink) layer() int {
	switch {
	case i.hot:
		return hotLayer
	case i.second && i.bright:
		return brightLayer
	case i.second:
		return secondLayer
	case i.bright:
		return litLayer
	}
	return calmLayer + i.shade
}

// drawing collects the components and traces of each layer.
type drawing struct {
	view
	light Light
	// visible reports whether a position can show on the canvas.
	visible func(p hexgrid.GridPosition) bool
	// end is the radius of the hidden components at which the lines end, as a share of
	// the pitch. They leave room for lines that are thicker than usual.
	end        float64
	components [layerCount]map[pt]hexgrid.GridComponent
	traces     [layerCount][]hexgrid.GridTrace
	// taken holds the positions that the splinters avoid.
	taken map[pt]bool
}

func newDrawing(v view, light Light, end float64, visible func(p hexgrid.GridPosition) bool) *drawing {
	d := &drawing{view: v, light: light, visible: visible, end: end, taken: map[pt]bool{}}
	for i := range d.components {
		d.components[i] = map[pt]hexgrid.GridComponent{}
	}
	return d
}

// component draws a hexagon with the given distance between its sides, in pitches.
func (d *drawing) component(layer int, p pt, size, light float64, style hexgrid.ComponentStyle) {
	if at := d.cell(p); d.visible(at) {
		d.components[layer][p] = hexgrid.GridComponent{Position: at, Style: style, RadiusScale: size / sqrt3, Dimming: 1 - light}
	}
}

// dot draws a hot dot on a line.
func (d *drawing) dot(p pt, size, light float64) {
	d.component(hotLayer, p, size, light, hexgrid.ComponentStyleFilled)
	area(p, size/2+0.2, func(q pt) { d.taken[q] = true })
}

// line draws the parts of a line that are visible.
func (d *drawing) line(path []pt, ink ink) {
	layer := ink.layer()
	start := 0
	finish := func(end int) {
		if end-start < 2 {
			return
		}
		run := path[start:end]
		var cells []hexgrid.GridPosition
		for _, p := range run {
			cells = append(cells, d.cell(p))
			d.taken[p] = true
		}
		d.traces[layer] = append(d.traces[layer], hexgrid.GridTrace{Start: cells[0], Path: latticepath.CompressPath(cells), Lines: 1, HideTerminal: true, Dimming: 1 - ink.light})
		for _, i := range []int{0, len(run) - 1} {
			if _, ok := d.components[layer][run[i]]; !ok {
				d.components[layer][run[i]] = hexgrid.GridComponent{Position: d.cell(run[i]), Style: hexgrid.ComponentStyleSingle, RadiusScale: d.end, Hidden: true}
			}
		}
	}
	for i, p := range path {
		if !d.visible(d.cell(p)) {
			finish(i)
			start = i + 1
		}
	}
	finish(len(path))
}

// cluster draws the hexagons that push through the lines.
func (d *drawing) cluster(bodies []body) {
	for _, b := range bodies {
		size := 2 * b.r
		d.component(hotLayer, b.p, size, d.light.Bodies, hexgrid.ComponentStyleSingle)
		if b.bright {
			d.component(emberLayer, b.p, 0.66*size, d.light.Cores, hexgrid.ComponentStyleFilled)
			d.component(coreLayer, b.p, 0.36*size, d.light.Cores, hexgrid.ComponentStyleFilled)
			continue
		}
		d.component(emberLayer, b.p, 0.66*size, d.light.Bodies, hexgrid.ComponentStyleSingle)
		d.component(coreLayer, b.p, 0.3*size, d.light.Cores, hexgrid.ComponentStyleFilled)
	}
}

// splinters scatters small hexagons in and around the ruptures.
func (d *drawing) splinters(rng *rand.Rand, groups []*group, amount, unit float64, tear bool) {
	if !tear {
		for _, g := range groups {
			for _, b := range g.bodies {
				area(b.p, b.r+0.6, func(q pt) { d.taken[q] = true })
			}
		}
	}
	want := int(180 * amount * min(max(unit, 0.25), 1.5))
	for try, n := 0, 0; try < 60*want && n < want; try++ {
		g := groups[rng.Intn(len(groups))]
		b := g.bodies[rng.Intn(len(g.bodies))]
		away := math.Abs(rng.NormFloat64()) * (4 + 26*unit)
		angle, far := 2*math.Pi*rng.Float64(), b.r+away
		size, light := within(rng, 0.9, 2.4), between(rng, minSplinterLight)
		if tear && rng.Intn(3) > 0 { // a tear is empty, so most splinters are in it
			far = b.r * rng.Float64()
		}
		p := b.p.add(at(far*math.Cos(angle), far*math.Sin(angle)))
		free := d.visible(d.cell(p))
		area(p, size/2+0.6, func(q pt) { free = free && !d.taken[q] })
		if !free {
			continue
		}
		n++
		layer := hotLayer
		if light < 0.6 {
			layer = emberLayer
		}
		d.component(layer, p, size, d.light.Splinters*light, hexgrid.ComponentStyleFilled)
		area(p, size/2+0.6, func(q pt) { d.taken[q] = true })
	}
}

// drawn returns the topmost visible component at p.
func (d *drawing) drawn(p pt) (hexgrid.GridComponent, bool) {
	for _, layer := range slices.Backward(d.components[:]) {
		if c, ok := layer[p]; ok && !c.Hidden {
			return c, true
		}
	}
	return hexgrid.GridComponent{}, false
}

// layer returns the contents of a layer in a fixed order.
func (d *drawing) layer(i int) hexgrid.Layer {
	l := hexgrid.Layer{Name: layerNames[i]}
	reach := map[hexgrid.GridPosition]float64{} // from the middles to the sides, in pitches
	for _, p := range slices.SortedFunc(maps.Keys(d.components[i]), func(a, b pt) int {
		return cmp.Or(cmp.Compare(a.x, b.x), cmp.Compare(a.y, b.y))
	}) {
		c := d.components[i][p]
		if c.Hidden {
			// If another layer draws a dot at the end of a line, the line stops at the
			// outline of the dot.
			if dot, ok := d.drawn(p); ok {
				c = dot
				c.Hidden = true
			}
		}
		reach[c.Position] = c.RadiusScale * sqrt3 / 2
		l.Components = append(l.Components, c)
	}
	for _, t := range d.traces[i] {
		// The components at the ends of a line can cover it if it has only one step.
		first, last := t.Start, t.Path[len(t.Path)-1]
		if first.DistanceTo(last) > 1 || reach[first]+reach[last] < 0.8 {
			l.Traces = append(l.Traces, t)
		}
	}
	return l
}
