package sixfold

import (
	"cmp"
	"fmt"
	"maps"
	"math"
	"slices"

	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/geometry"
	"github.com/sector-f/hexgrid/internal/genutil"
	"github.com/sector-f/hexgrid/internal/latticepath"
)

// Shade is how strong a color looks.
type Shade int

// The shades, from the weakest to the strongest one. All of them except Bright are
// mixtures of a color and the background. Bright is lighter than the color itself, unless
// the background is light.
const (
	Dead Shade = iota
	Faint
	Dim
	Lit
	Bright
)

// shares is how much of its color each shade has. The part above 1 is white.
var shares = [...]float64{Dead: 0.15, Faint: 0.32, Dim: 0.55, Lit: 0.85, Bright: 1.35}

// ShadeFor returns the shade that has about the given share of its color.
func ShadeFor(share float64) Shade {
	best := Dead
	for s := range Bright {
		if math.Abs(shares[s]-share) < math.Abs(shares[best]-share) {
			best = s
		}
	}
	return best
}

// Ink is the look of a part of a picture. Color is an index into the colors that
// Drawing.Layers receives.
type Ink struct {
	Color int
	Shade Shade
}

// layerKey identifies a layer. The renderer draws the layers in the order of their
// depths. A layer cannot hold two components at the same position, so the second one goes
// to the next copy of the layer.
type layerKey struct {
	depth int
	ink   Ink
	copy  int
}

func (a layerKey) compare(b layerKey) int {
	return cmp.Or(cmp.Compare(a.depth, b.depth), cmp.Compare(a.copy, b.copy), cmp.Compare(a.ink.Color, b.ink.Color), cmp.Compare(a.ink.Shade, b.ink.Shade))
}

type line struct {
	key    layerKey
	path   []Point
	tracks int
	light  float64
}

// Drawing collects the parts of a picture.
type Drawing struct {
	// Visible reports whether a position can show on the canvas. The drawing leaves out
	// all others.
	Visible    func(p Point) bool
	components map[layerKey]map[Point]hexgrid.GridComponent
	lines      []line
	// size is the size of the largest hexagon at a point at which lines stop.
	size map[Point]float64
}

// NewDrawing returns an empty drawing.
func NewDrawing(visible func(p Point) bool) *Drawing {
	return &Drawing{Visible: visible, components: map[layerKey]map[Point]hexgrid.GridComponent{}, size: map[Point]float64{}}
}

func (d *Drawing) add(depth int, ink Ink, p Point, size, light float64, style hexgrid.ComponentStyle) {
	k := layerKey{depth: depth, ink: ink}
	for {
		if _, taken := d.components[k][p]; !taken {
			break
		}
		k.copy++
	}
	if d.components[k] == nil {
		d.components[k] = map[Point]hexgrid.GridComponent{}
	}
	d.components[k][p] = hexgrid.GridComponent{Position: p.Position(), Style: style, RadiusScale: size * slope, Dimming: 1 - light}
}

// Outline draws a hexagon with the given distance between its opposite sides, in pitches.
// Lines that start or end in its middle stop at its outline.
func (d *Drawing) Outline(depth int, ink Ink, p Point, size, light float64) {
	if d.Visible(p) {
		d.add(depth, ink, p, size, light, hexgrid.ComponentStyleSingle)
		d.size[p] = max(d.size[p], size)
	}
}

// Solid is like Outline, but it draws a filled hexagon.
func (d *Drawing) Solid(depth int, ink Ink, p Point, size, light float64) {
	if d.Visible(p) {
		d.add(depth, ink, p, size, light, hexgrid.ComponentStyleFilled)
		d.size[p] = max(d.size[p], size)
	}
}

// Ring draws a large hexagon around the middle of the canvas. Lines can cross it.
func (d *Drawing) Ring(depth int, ink Ink, radius, light float64) {
	d.add(depth, ink, Point{}, 2*radius, light, hexgrid.ComponentStyleSingle)
}

// Line draws a bundle of parallel tracks along a path that contains every position. Two
// lines can run along the same steps of the lattice. Then the drawing shows only the one
// with the greater depth there, or the earlier one if their depths are equal.
func (d *Drawing) Line(depth int, ink Ink, path []Point, tracks int, light float64) {
	start := 0
	for i := range len(path) + 1 {
		if i < len(path) && d.Visible(path[i]) {
			continue
		}
		if i-start > 1 {
			d.lines = append(d.lines, line{layerKey{depth: depth, ink: ink}, path[start:i], tracks, light})
		}
		start = i + 1
	}
}

// step is a step of the lattice in either direction.
type step [2]Point

func stepOf(a, b Point) step {
	if Compare(a, b) > 0 {
		a, b = b, a
	}
	return step{a, b}
}

// split divides the lines so that no two of them share a step, and so that no line passes
// the end of another one. The renderer would move such lines aside.
func (d *Drawing) split() []line {
	lines := slices.Clone(d.lines)
	slices.SortStableFunc(lines, func(a, b line) int { return cmp.Compare(b.key.depth, a.key.depth) })
	var runs []line
	taken, ends := map[step]bool{}, map[Point]bool{}
	for _, l := range lines {
		start := 0
		finish := func(end int) {
			if end > start {
				run := l
				run.path = l.path[start : end+1]
				runs = append(runs, run)
				ends[l.path[start]], ends[l.path[end]] = true, true
			}
		}
		for i := 1; i < len(l.path); i++ {
			s := stepOf(l.path[i-1], l.path[i])
			if taken[s] {
				finish(i - 1)
				start = i
			}
			taken[s] = true
		}
		finish(len(l.path) - 1)
	}
	var parts []line
	for _, r := range runs {
		start := 0
		for i := 1; i < len(r.path); i++ {
			if i == len(r.path)-1 || ends[r.path[i]] {
				part := r
				part.path = r.path[start : i+1]
				parts = append(parts, part)
				start = i
			}
		}
	}
	return parts
}

// Layers returns the layers of the picture. colors holds the color of each Ink.Color, and
// finish sets the glow of a layer whose ink has the given color.
func (d *Drawing) Layers(colors []string, background string, finish func(layer *hexgrid.Layer, color int)) []hexgrid.Layer {
	traces := map[layerKey][]hexgrid.GridTrace{}
	stops := map[layerKey]map[Point]bool{}
	for _, l := range d.split() {
		first, last := l.path[0], l.path[len(l.path)-1]
		// A line between two hexagons that touch each other would have no length.
		if (d.size[first]+d.size[last])/2 > Apart(first, last)-0.1 {
			continue
		}
		// A layer cannot hold a hexagon that stops the line next to a smaller one at the
		// same position.
		small := func(p Point) bool {
			c, ok := d.components[l.key][p]
			return ok && c.RadiusScale < d.size[p]*slope-1e-9
		}
		for small(first) || small(last) {
			l.key.copy++
		}
		var cells []hexgrid.GridPosition
		for _, p := range l.path {
			cells = append(cells, p.Position())
		}
		traces[l.key] = append(traces[l.key], hexgrid.GridTrace{Start: cells[0], Path: latticepath.CompressPath(cells), Lines: l.tracks, Dimming: 1 - l.light})
		if stops[l.key] == nil {
			stops[l.key] = map[Point]bool{}
		}
		for _, p := range []Point{first, last} {
			if d.size[p] > 0 {
				stops[l.key][p] = true
			}
		}
	}
	keys := map[layerKey]bool{}
	for k := range d.components {
		keys[k] = true
	}
	for k := range traces {
		keys[k] = true
	}
	var layers []hexgrid.Layer
	for _, k := range slices.SortedFunc(maps.Keys(keys), layerKey.compare) {
		layer := hexgrid.Layer{Name: fmt.Sprintf("part-%d", len(layers)+1), Color: shaded(colors[k.ink.Color], background, k.ink.Shade), Traces: traces[k]}
		components := maps.Clone(d.components[k])
		if components == nil {
			components = map[Point]hexgrid.GridComponent{}
		}
		for p := range stops[k] {
			// A hidden hexagon stops the lines at the outline of one in another layer.
			if _, ok := components[p]; !ok {
				components[p] = hexgrid.GridComponent{Position: p.Position(), Style: hexgrid.ComponentStyleSingle, RadiusScale: d.size[p] * slope, Hidden: true}
			}
		}
		for _, p := range slices.SortedFunc(maps.Keys(components), Compare) {
			layer.Components = append(layer.Components, components[p])
		}
		finish(&layer, k.ink.Color)
		layers = append(layers, layer)
	}
	return layers
}

// shaded returns a color in a shade.
func shaded(color, background string, shade Shade) string {
	share := shares[shade]
	if share <= 1 {
		return genutil.Shade(color, background, share)
	}
	if !dark(background) {
		return color
	}
	mixed, err := geometry.MixColors(color, "#ffffff", share-1)
	if err != nil {
		return color
	}
	return mixed
}

// dark reports whether a background is dark. A picture without a background is meant for a
// dark one.
func dark(background string) bool {
	if background == "none" || background == "transparent" {
		return true
	}
	mixed, err := geometry.MixColors(background, background, 0)
	if err != nil {
		return true
	}
	var r, g, b int
	if _, err := fmt.Sscanf(mixed, "#%02x%02x%02x", &r, &g, &b); err != nil {
		return true
	}
	return 0.299*float64(r)+0.587*float64(g)+0.114*float64(b) < 128
}
