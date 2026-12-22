// Package skyline draws a hexgrid scene in three dimensions, as a city.
//
// It takes the scene that a generator makes, lays it on the ground, and looks at
// it from the side. Every hexagon that the flat drawing shows becomes one storey
// of a six-sided tower, so a triple component is a tower with two setbacks. The
// traces and the terminal pads stay on the ground as streets, and package
// geometry draws them exactly as it draws them in the flat drawing. A trace that
// ends at the wall of a tower continues up the wall.
//
// The scene gives the renderer the place, the size, and the color of each tower.
// The heights of the towers, their windows and signs, and everything above the
// horizon do not come from the scene. The renderer derives them from
// Options.Seed. It does not draw the scene's labels.
package skyline

import (
	"cmp"
	"fmt"
	"html"
	"math"
	"math/rand/v2"
	"slices"
	"strings"

	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/geometry"
)

const (
	// unitPitch is the pitch of the grid in the renderer's own units. The
	// renderer scales every scene to this pitch, so that the heights of the
	// towers and the sizes of the windows suit each scene.
	unitPitch = 0.4
	// cellsAcross is the number of grid cells across a square page at a zoom
	// of 1.
	cellsAcross = 22
	// storeyScale is the height of the towers at a TowerHeight of 1.
	storeyScale = 0.7

	cssPixelsPerInch = 96
)

// tier is one storey of a tower: one hexagon of the flat drawing.
type tier struct {
	radius, from, to float64
	color            rgb
	filled, glow     bool
}

type tower struct {
	x, y   float64 // on the ground, turned
	corner []geometry.Point
	tiers  []tier
	height float64
	seed   uint64
	risers []riser
}

// riser is a trace that climbs a tower's wall.
type riser struct {
	at    geometry.Point
	wall  int
	color rgb
	glow  bool
}

type drawing struct {
	o        Options
	pal      palette
	vis      geometry.Scene
	colors   []rgb   // of the layers; see hidden
	hidden   []bool  // whether a layer has no color to draw in
	scale    float64 // units per inch of the scene
	zoom     float64 // inches of the page per unit
	size     float64 // size of the page relative to a 12 by 16 inch page
	focusY   float64 // place of the main tower, as a fraction of the page
	sin, cos float64 // turn
	flat, up float64 // how much ground depth and height show on the page
	fx, fy   float64 // the focus on the ground
	light    geometry.Point
	towers   []*tower
	out      strings.Builder
	focus    *tower
	stroke   float64
	line0    float64 // width of a trace
}

// focusX is the place of the main tower, as a fraction of the page's width.
const focusX = 0.55

// Render draws the scene and returns the SVG. The SVG holds the scene's
// metadata.
func Render(scene hexgrid.Scene, options Options) (string, error) {
	o, err := options.Normalize()
	if err != nil {
		return "", err
	}
	vis, err := hexgrid.BuildGeometry(scene)
	if err != nil {
		return "", err
	}
	d := &drawing{o: o, vis: vis}
	if err := d.readColors(); err != nil {
		return "", err
	}
	d.scale = unitPitch / vis.Grid.Pitch
	page := math.Sqrt(vis.Width * vis.Height)
	d.size = page / math.Sqrt(12*16)
	// A design with few cells fills the page at a zoom of 1, so that the page
	// never shows more than the design by default.
	d.zoom = o.Zoom * max(page/cellsAcross/unitPitch, 1/d.scale)
	d.stroke = max(0.008, vis.ComponentStrokeWidth*d.scale)
	d.line0 = vis.TraceStrokeWidth * d.scale
	d.focusY = o.Horizon + (1-o.Horizon)*0.44
	d.sin, d.cos = math.Sincos(o.CameraAngle * math.Pi / 180)
	d.flat, d.up = math.Sincos(o.CameraHeight * math.Pi / 180)
	sin, cos := math.Sincos(o.LightAngle * math.Pi / 180)
	d.light = geometry.Point{X: sin, Y: -cos}
	d.raise()
	d.climb()
	d.draw()
	return d.out.String(), nil
}

// readColors reads the colors of the layers and derives the palette.
func (d *drawing) readColors() error {
	var distinct []rgb
	for _, l := range d.vis.Layers {
		s := cmp.Or(strings.TrimSpace(l.Color), strings.TrimSpace(d.vis.Color))
		if noPaint(s) {
			d.colors, d.hidden = append(d.colors, rgb{}), append(d.hidden, true)
			continue
		}
		c, err := parseColor(s)
		if err != nil {
			return fmt.Errorf("layer %q: %w", l.Name, err)
		}
		d.colors, d.hidden = append(d.colors, c), append(d.hidden, false)
		if !slices.Contains(distinct, c) && len(l.Components)+len(l.Traces) > 0 {
			distinct = append(distinct, c)
		}
	}
	var err error
	d.pal, err = newPalette(d.o, d.vis.Background, distinct)
	return err
}

func (d *drawing) turn(p geometry.Point) geometry.Point {
	return geometry.Point{X: p.X*d.cos - p.Y*d.sin, Y: p.X*d.sin + p.Y*d.cos}
}

// place returns the place of a point of the scene on the turned ground.
func (d *drawing) place(p geometry.Point) geometry.Point {
	return d.turn(geometry.Point{X: p.X * d.scale, Y: p.Y * d.scale})
}

// page projects a point of the turned ground, at a height, to the page. The
// result is in thousandths of an inch.
func (d *drawing) page(x, y, z float64) (float64, float64) {
	return 1000 * (focusX*d.vis.Width + (x-d.fx)*d.zoom), 1000 * (d.focusY*d.vis.Height + ((y-d.fy)*d.flat-z*d.up)*d.zoom)
}

// unproject returns the point of the scene that lies at a point of the page, which
// is in inches.
func (d *drawing) unproject(x, y float64) geometry.Point {
	gx := d.fx + (x-focusX*d.vis.Width)/d.zoom
	gy := d.fy + (y-d.focusY*d.vis.Height)/d.zoom/d.flat
	return geometry.Point{X: (gx*d.cos + gy*d.sin) / d.scale, Y: (gy*d.cos - gx*d.sin) / d.scale}
}

// raise turns the components into towers. Components of different layers at the
// same place form one tower.
func (d *drawing) raise() {
	at := map[[2]int]*tower{}
	largest := 0.0
	var corner []geometry.Point
	for _, v := range geometry.HexVertices(0, 0, 1, d.vis.Orientation) {
		corner = append(corner, d.turn(v))
	}
	for i, l := range d.vis.Layers {
		if d.hidden[i] {
			continue
		}
		for _, c := range l.Components {
			key := [2]int{int(math.Round((c.X - d.vis.Width/2) * d.scale * 100)), int(math.Round((c.Y - d.vis.Height/2) * d.scale * 100))}
			t := at[key]
			if t == nil {
				p := d.place(geometry.Point{X: c.X, Y: c.Y})
				t = &tower{x: p.X, y: p.Y, corner: corner, seed: hash(uint64(d.o.Seed), uint64(key[0]), uint64(key[1]))}
				at[key] = t
				d.towers = append(d.towers, t)
			}
			scales := []float64{1}
			if n := c.Style.HexagonCount(); n >= 2 {
				scales = append(scales, d.vis.ComponentMiddleHexagonScale)
				if n == 3 {
					scales = append(scales, d.vis.ComponentInnerHexagonScale)
				}
			}
			for _, s := range scales {
				t.tiers = append(t.tiers, tier{
					radius: c.Radius * d.scale * s, color: d.colors[i],
					filled: c.Style == geometry.ComponentStyleFilled, glow: l.GlowEnabled && !d.pal.print,
				})
			}
			largest = max(largest, c.Radius*d.scale)
		}
	}
	middle := d.place(geometry.Point{X: d.vis.Width / 2, Y: d.vis.Height / 2})
	d.fx, d.fy = middle.X, middle.Y
	// The focus is the largest tower that stands closest to the middle.
	score := func(t *tower) float64 {
		return t.tiers[0].radius*3/largest + 0.25*float64(min(len(t.tiers), 4)) - math.Hypot(t.x-middle.X, t.y-middle.Y)/(d.vis.Width*d.scale)*2
	}
	best := math.Inf(-1)
	for _, t := range d.towers {
		slices.SortStableFunc(t.tiers, func(a, b tier) int { return cmp.Compare(b.radius, a.radius) })
		if s := score(t); s > best {
			best, d.focus = s, t
		}
	}
	if d.focus != nil {
		d.fx, d.fy = d.focus.x, d.focus.y
	}
	rise := d.o.TowerHeight * storeyScale
	highest := 0.0
	if d.focus != nil {
		highest = max(5.6, 6*d.focus.tiers[0].radius)
		// At the default zoom and tower height, the main tower fits on the page.
		room := (d.focusY - 0.2) * d.vis.Height / d.up / (d.zoom / d.o.Zoom) / storeyScale
		highest = min(highest, max(2, room))
	}
	for _, t := range d.towers {
		r := t.tiers[0].radius
		random := chance(hash(t.seed, 1))
		h := (0.2 + r*(1.7+8.5*random*random*random)) * (0.75 + 0.25*float64(len(t.tiers)))
		h = min(h, 0.8*highest)
		if t == d.focus {
			h = highest
		} else if t.y > d.fy && math.Abs(t.x-d.fx) < 1.6 {
			// Towers in front of the focus stay low, so that they do not hide it.
			h = min(h, 0.8+r)
		}
		t.height = h * rise
		z := 0.0
		for i := range t.tiers {
			share := 1.0
			if left := len(t.tiers) - i; left > 1 {
				share = max(0.2, 0.62-0.05*float64(left))
			}
			t.tiers[i].from = z
			z += (t.height - z) * share
			t.tiers[i].to = z
		}
	}
	slices.SortStableFunc(d.towers, func(a, b *tower) int { return cmp.Compare(a.y, b.y) })
}

// climb continues every trace that ends at a wall up that wall.
func (d *drawing) climb() {
	// The buckets list the towers that cover each square of the ground.
	const side = 1.0
	buckets := map[[2]int][]*tower{}
	bucket := func(v float64) int { return int(math.Floor(v / side)) }
	for _, t := range d.towers {
		r := t.tiers[0].radius * 1.02
		for x := bucket(t.x - r); x <= bucket(t.x+r); x++ {
			for y := bucket(t.y - r); y <= bucket(t.y+r); y++ {
				buckets[[2]int{x, y}] = append(buckets[[2]int{x, y}], t)
			}
		}
	}
	for i, l := range d.vis.Layers {
		if d.hidden[i] {
			continue
		}
		for _, tr := range l.Traces {
			if tr.Closed || len(tr.Points) < 2 {
				continue
			}
			for _, p := range []geometry.Point{tr.Points[0], tr.Points[len(tr.Points)-1]} {
				q := d.place(p)
				for _, t := range buckets[[2]int{bucket(q.X), bucket(q.Y)}] {
					if w := t.wallAt(q); w >= 0 {
						t.risers = append(t.risers, riser{at: q, wall: w, color: d.colors[i], glow: l.GlowEnabled && !d.pal.print})
					}
				}
			}
		}
	}
}

// wallAt returns the wall of the ground floor that holds the point, or -1.
func (t *tower) wallAt(q geometry.Point) int {
	r := t.tiers[0].radius
	if math.Hypot(q.X-t.x, q.Y-t.y) > r*1.02 {
		return -1
	}
	for i := range 6 {
		a, b := t.point(i, r), t.point(i+1, r)
		nx, ny := b.Y-a.Y, a.X-b.X
		if math.Abs(((q.X-a.X)*nx+(q.Y-a.Y)*ny)/math.Hypot(nx, ny)) < 0.03 {
			return i
		}
	}
	return -1
}

func (t *tower) point(i int, r float64) geometry.Point {
	c := t.corner[i%6]
	return geometry.Point{X: t.x + c.X*r, Y: t.y + c.Y*r}
}

// facing returns the direction in which a wall faces, and whether it is visible.
func (t *tower) facing(i int) (geometry.Point, bool) {
	a, b := t.corner[i%6], t.corner[(i+1)%6]
	n := geometry.Point{X: a.X + b.X, Y: a.Y + b.Y}
	l := math.Hypot(n.X, n.Y)
	n = geometry.Point{X: n.X / l, Y: n.Y / l}
	return n, n.Y > 0.02
}

// far returns how far away a place is, from 0 at the bottom of the page to 1 at
// the horizon.
func (d *drawing) far(y float64) float64 {
	h := d.vis.Height / d.flat / d.zoom
	back, front := d.fy-(d.focusY-d.o.Horizon)*h, d.fy+(1-d.focusY)*h
	return max(0, min(1, 1-(y-back)/(front-back)))
}

// smog mixes fog into a color. Distant and low places get more of it.
func (d *drawing) smog(c rgb, y, z float64) rgb {
	if d.o.Fog == 0 {
		return c
	}
	far := d.far(y)
	t := 1 - (1-min(0.97, 1.2*d.o.Fog)*far*far)*(1-0.68*d.o.Fog*math.Exp(-z/0.4))
	return c.mix(d.pal.fog, math.Round(t*24)/24)
}

func (d *drawing) path(b *strings.Builder, points ...[3]float64) {
	for i, p := range points {
		x, y := d.page(p[0], p[1], p[2])
		op := "L"
		if i == 0 {
			op = "M"
		}
		fmt.Fprintf(b, "%s%.0f %.0f", op, x, y)
	}
	b.WriteString("Z")
}

// fill draws a polygon. Its thin outline closes the hairline gaps that
// antialiasing leaves between neighboring polygons.
func (d *drawing) fill(b *strings.Builder, c rgb, points ...[3]float64) {
	fmt.Fprintf(b, `<path fill="%[1]s" stroke="%[1]s" d="`, c)
	d.path(b, points...)
	b.WriteString(`"/>`)
}

func (d *drawing) line(b *strings.Builder, c rgb, width float64, a, e [3]float64) {
	x1, y1 := d.page(a[0], a[1], a[2])
	x2, y2 := d.page(e[0], e[1], e[2])
	fmt.Fprintf(b, `<path stroke="%s" stroke-width="%.0f" d="M%.0f %.0fL%.0f %.0f"/>`, c, width*1000*d.zoom, x1, y1, x2, y2)
}

func (d *drawing) draw() {
	w, h := d.vis.Width*1000, d.vis.Height*1000
	out := &d.out
	fmt.Fprintf(out, `<?xml version="1.0"?>`+"\n"+`<svg xmlns="http://www.w3.org/2000/svg" xmlns:xlink="http://www.w3.org/1999/xlink" width="%.3f" height="%.3f" viewBox="0 0 %.3f %.3f">`+"\n",
		d.vis.Width*cssPixelsPerInch, d.vis.Height*cssPixelsPerInch, w, h)
	if d.vis.Metadata != "" {
		fmt.Fprintf(out, "<metadata id=\"%s\">%s</metadata>\n", geometry.MetadataElementID, html.EscapeString(d.vis.Metadata))
	}
	fmt.Fprintf(out, `<defs><filter id="city-glow" x="-20%%" y="-20%%" width="140%%" height="140%%"><feGaussianBlur stdDeviation="%.0f"/></filter><clipPath id="city-page"><rect width="%.0f" height="%.0f"/></clipPath><clipPath id="city-land"><rect y="%.0f" width="%.0f" height="%.0f"/></clipPath></defs>`+"\n",
		32*d.zoom, w, h, d.o.Horizon*h, w, h)
	fmt.Fprintf(out, `<g clip-path="url(#city-page)" stroke-linecap="round" stroke-linejoin="round">`+"\n")
	d.sky()
	d.ground()
	d.city()
	out.WriteString("</g>\n</svg>\n")
}

// ground lays the flat drawing on the ground.
func (d *drawing) ground() {
	w, h := d.vis.Width*1000, d.vis.Height*1000
	top := d.o.Horizon * h
	out := &d.out
	if !d.pal.bare {
		fmt.Fprintf(out, `<linearGradient id="city-earth" x1="0" x2="0" y1="0" y2="1"><stop offset="0" stop-color="%s"/><stop offset="0.35" stop-color="%s"/><stop offset="1" stop-color="%s"/></linearGradient><rect y="%.0f" width="%.0f" height="%.0f" fill="url(#city-earth)"/>`+"\n",
			d.pal.ground.mix(d.pal.fog, 2*d.o.Fog), d.pal.ground.mix(d.pal.fog, 0.56*d.o.Fog), d.pal.ground, top, w, h-top)
	}
	out.WriteString(`<g clip-path="url(#city-land)">`)
	if d.o.Shadows {
		d.shadows()
	}
	ox, oy := d.page(0, 0, 0)
	z := d.zoom * d.scale
	fmt.Fprintf(out, `<g transform="matrix(%.5f %.5f %.5f %.5f %.1f %.1f)">`, d.cos*z, d.sin*d.flat*z, -d.sin*z, d.cos*d.flat*z, ox, oy)
	d.grid()

	flat := d.vis
	flat.Background, flat.Metadata, flat.Grid.StrokeWidth = "none", "", 0
	flat.Layers = slices.Clone(flat.Layers)
	for i := range flat.Layers {
		flat.Layers[i].Components, flat.Layers[i].Labels = nil, nil
		if d.pal.print {
			flat.Layers[i].GlowEnabled = false
		}
	}
	// The flat drawing is a complete SVG document. Its content keeps its
	// units, which are thousandths of an inch, as on this page.
	svg := geometry.Render(flat)
	svg = svg[strings.Index(svg, "<svg"):]
	out.WriteString(svg[strings.Index(svg, ">")+1 : strings.LastIndex(svg, "</svg>")])
	d.traffic()
	out.WriteString("</g></g>\n")
	if !d.pal.bare && d.o.Fog > 0 {
		fmt.Fprintf(out, `<linearGradient id="city-haze" x1="0" x2="0" y1="0" y2="1"><stop offset="0" stop-color="%[1]s" stop-opacity="%.2[2]f"/><stop offset="1" stop-color="%[1]s" stop-opacity="0"/></linearGradient><rect y="%.0[3]f" width="%.0[4]f" height="%.0[5]f" fill="url(#city-haze)"/>`+"\n",
			d.pal.fog, min(1, 1.9*d.o.Fog), top, w, (h-top)*(0.22+0.28*d.o.Fog))
	}
}

// shadows draws the shadow of every tower as one shape, so that shadows that
// overlap do not get darker.
func (d *drawing) shadows() {
	reach := 1 / math.Tan(d.o.LightHeight*math.Pi/180)
	var b strings.Builder
	for _, t := range d.towers {
		var hull []geometry.Point
		for _, s := range t.tiers {
			for i := range 6 {
				p := t.point(i, s.radius)
				hull = append(hull, p, geometry.Point{X: p.X - d.light.X*s.to*reach, Y: p.Y - d.light.Y*s.to*reach})
			}
		}
		hull = convex(hull)
		if !d.visible(hull) {
			continue
		}
		var points [][3]float64
		for _, p := range hull {
			points = append(points, [3]float64{p.X, p.Y, 0})
		}
		d.path(&b, points...)
	}
	if b.Len() > 0 {
		fmt.Fprintf(&d.out, `<path fill="#000" opacity="%.2f" d="%s"/>`+"\n", 0.42-0.24*d.o.Fog, b.String())
	}
}

// visible reports whether any part of a polygon on the ground can show on the
// page.
func (d *drawing) visible(polygon []geometry.Point) bool {
	left, top, right, bottom := math.Inf(1), math.Inf(1), math.Inf(-1), math.Inf(-1)
	for _, p := range polygon {
		x, y := d.page(p.X, p.Y, 0)
		left, right, top, bottom = min(left, x), max(right, x), min(top, y), max(bottom, y)
	}
	return right > 0 && left < d.vis.Width*1000 && bottom > d.o.Horizon*d.vis.Height*1000 && top < d.vis.Height*1000
}

// grid draws the background grid. Unlike the flat drawing's grid, it continues
// to the edges of the page when they lie beyond the edges of the canvas. In a
// scene with an outline, and in one that leaves out partial hexagons, it stays
// inside the design.
func (d *drawing) grid() {
	g := d.vis.Grid
	color := cmp.Or(strings.TrimSpace(d.vis.GridColor), strings.TrimSpace(d.vis.Color))
	if g.StrokeWidth == 0 || noPaint(color) {
		return
	}
	bounded := g.OmitPartial || !d.vis.Outline.IsRectangle(d.vis.Width)
	// The visible ground is a parallelogram of the scene. Its corners bound
	// the axial positions of the cells that can show.
	base := geometry.OrientationBaseAngle(d.vis.Orientation)
	s0, c0 := math.Sincos(base)
	s1, c1 := math.Sincos(base + math.Pi/3)
	det := c0*s1 - s0*c1
	minQ, maxQ, minR, maxR := math.Inf(1), math.Inf(-1), math.Inf(1), math.Inf(-1)
	for _, corner := range [][2]float64{{0, d.o.Horizon}, {1, d.o.Horizon}, {0, 1}, {1, 1}} {
		p := d.unproject(corner[0]*d.vis.Width, corner[1]*d.vis.Height)
		x, y := (p.X-d.vis.Width/2)/g.Pitch, (p.Y-d.vis.Height/2)/g.Pitch
		q, r := (x*s1-y*c1)/det, (y*c0-x*s0)/det
		minQ, maxQ, minR, maxR = min(minQ, q), max(maxQ, q), min(minR, r), max(maxR, r)
	}
	var b strings.Builder
	margin := g.Radius * d.scale * d.zoom * 1000
	for q := math.Floor(minQ) - 1; q <= maxQ+1; q++ {
		for r := math.Floor(minR) - 1; r <= maxR+1; r++ {
			c := geometry.Point{X: d.vis.Width/2 + g.Pitch*(q*c0+r*c1), Y: d.vis.Height/2 + g.Pitch*(q*s0+r*s1)}
			p := d.place(c)
			x, y := d.page(p.X, p.Y, 0)
			if x < -margin || x > d.vis.Width*1000+margin || y < d.o.Horizon*d.vis.Height*1000-margin || y > d.vis.Height*1000+margin {
				continue
			}
			if bounded && !d.vis.Outline.Contains(c, d.vis.Width, d.vis.Height, g.Radius) {
				continue
			}
			for i, v := range geometry.HexVertices(c.X, c.Y, g.Radius, d.vis.Orientation) {
				fmt.Fprintf(&b, "%c%.0f %.0f", "ML"[min(i, 1)], v.X*1000, v.Y*1000)
			}
			b.WriteString("Z")
		}
	}
	fmt.Fprintf(&d.out, `<path fill="none" stroke="%s" stroke-width="%.1f" d="%s"/>`+"\n", html.EscapeString(color), g.StrokeWidth*1000, b.String())
}

// traffic draws short bright dashes along the traces.
func (d *drawing) traffic() {
	unit := 1000 / d.scale
	for i, l := range d.vis.Layers {
		if d.hidden[i] || len(l.Traces) == 0 {
			continue
		}
		fmt.Fprintf(&d.out, `<g fill="none" stroke="%s" stroke-width="%.1f">`, d.colors[i].mix(white, 0.75), d.vis.TraceStrokeWidth*380)
		for j, tr := range l.Traces {
			var line []geometry.Point
			for _, p := range tr.Points {
				line = append(line, d.place(p))
			}
			if !d.visible(line) {
				continue
			}
			v := hash(uint64(d.o.Seed), uint64(i), uint64(j))
			fmt.Fprintf(&d.out, `<path stroke-dasharray="%.0f %.0f" stroke-dashoffset="%.0f" d="`,
				(0.09+0.2*chance(v))*unit, (0.5+0.9*chance(hash(v, 1)))*unit, 1.4*chance(hash(v, 2))*unit)
			for k, p := range tr.Points {
				fmt.Fprintf(&d.out, "%c%.0f %.0f", "ML"[min(k, 1)], p.X*1000, p.Y*1000)
			}
			d.out.WriteString(`"/>`)
		}
		d.out.WriteString("</g>\n")
	}
}

// onPage reports whether any part of a tower can show on the page.
func (d *drawing) onPage(t *tower) bool {
	x, y := d.page(t.x, t.y, 0)
	_, roof := d.page(t.x, t.y, t.height)
	r := t.tiers[0].radius * 1000 * d.zoom
	return y >= d.o.Horizon*d.vis.Height*1000 && roof < d.vis.Height*1000+r && x > -r && x < d.vis.Width*1000+r
}

// city draws the towers from back to front, in rows that share one glow.
func (d *drawing) city() {
	const row = 0.9
	var faces, neon strings.Builder
	last := math.Inf(-1)
	flush := func() {
		if faces.Len() == 0 {
			return
		}
		fmt.Fprintf(&d.out, `<g fill="none" stroke-width="3">%s</g>`+"\n", faces.String())
		if neon.Len() > 0 {
			fmt.Fprintf(&d.out, `<g fill="none" filter="url(#city-glow)" opacity="0.8">%s</g>`+"\n", neon.String())
		}
		faces.Reset()
		neon.Reset()
	}
	for _, t := range d.towers {
		if !d.onPage(t) {
			continue
		}
		if t.y-last > row {
			flush()
			last = t.y
		}
		d.tower(&faces, &neon, t)
	}
	flush()
}

// tower draws one tower. It adds the shapes to faces, and the lines that glow to
// neon as well.
func (d *drawing) tower(faces, neon *strings.Builder, t *tower) {
	if t.height <= 0 {
		d.roof(faces, neon, t, t.tiers[0])
		return
	}
	dark := d.pal.dark
	light := func(c rgb, glow bool, width float64, a, b [3]float64) {
		d.line(faces, c, width, a, b)
		if glow {
			d.line(neon, c, width*1.6, a, b)
		}
	}
	for n, s := range t.tiers {
		// The colors of a wall that faces the light and of one that faces away.
		sunny, shaded := dark.mix(s.color, 0.64), dark.mix(s.color, 0.02)
		if d.pal.print {
			sunny, shaded = d.pal.sunset.mix(d.pal.ground, 0.3), s.color.mix(black, 0.2)
			if d.o.Sky == SkyNone {
				sunny = s.color.mix(d.pal.ground, 0.5)
			}
		}
		for i := range 6 {
			normal, visible := t.facing(i)
			if !visible {
				continue
			}
			a, b := t.point(i, s.radius), t.point(i+1, s.radius)
			if a.X > b.X {
				a, b = b, a
			}
			bright := 0.5 + 0.49*(normal.X*d.light.X+normal.Y*d.light.Y)
			wall := shaded.mix(sunny, bright*bright)
			if d.pal.print {
				wall = shaded.mix(sunny, 1.6*bright-0.4)
			}
			// Flat bands of smog rise from the ground.
			for z := s.from; z < s.to-1e-6; {
				e := s.to
				if z < 1.6 && d.o.Fog > 0 {
					e = min(e, z+0.16)
				}
				d.fill(faces, d.smog(wall, t.y, (z+e)/2), [3]float64{a.X, a.Y, z}, [3]float64{b.X, b.Y, z}, [3]float64{b.X, b.Y, e}, [3]float64{a.X, a.Y, e})
				z = e
			}
			d.windows(faces, neon, t, s, n, i, a, b, wall)
			for _, r := range t.risers {
				if n == 0 && r.wall == i {
					light(d.smog(r.color, t.y, 1), r.glow, d.line0*0.9, [3]float64{r.at.X, r.at.Y, s.from}, [3]float64{r.at.X, r.at.Y, s.to})
				}
			}
		}
		// The edges between the walls.
		for i := range 6 {
			_, before := t.facing(i + 5)
			_, after := t.facing(i)
			if before || after {
				p := t.point(i, s.radius)
				c := d.smog(dark.mix(s.color, 0.75), t.y, (s.from+s.to)/2)
				d.line(faces, c, d.stroke*0.3, [3]float64{p.X, p.Y, s.from}, [3]float64{p.X, p.Y, s.to})
			}
		}
		d.roof(faces, neon, t, s)
	}
	d.crown(faces, neon, t)
}

// roof draws the top of a storey, which is a hexagon of the flat drawing.
func (d *drawing) roof(faces, neon *strings.Builder, t *tower, s tier) {
	var roof [][3]float64
	for i := range 6 {
		p := t.point(i, s.radius)
		roof = append(roof, [3]float64{p.X, p.Y, s.to})
	}
	top := d.pal.dark.mix(s.color, 0.43)
	if d.pal.print {
		top = d.pal.ground.mix(white, 0.15)
	}
	if s.filled {
		top = s.color
	}
	d.fill(faces, d.smog(top, t.y, s.to), roof...)
	outline := func(b *strings.Builder) {
		fmt.Fprintf(b, `<path fill="none" stroke="%s" stroke-width="%.0f" d="`, d.smog(s.color, t.y, s.to+0.6), min(d.stroke, 0.012+0.085*s.radius)*1000*d.zoom)
		d.path(b, roof...)
		b.WriteString(`"/>`)
	}
	outline(faces)
	if s.glow {
		outline(neon)
	}
}

// windows covers a wall with small lights, and sometimes with a sign.
func (d *drawing) windows(faces, neon *strings.Builder, t *tower, s tier, n, i int, a, b geometry.Point, wall rgb) {
	width := math.Hypot(b.X-a.X, b.Y-a.Y)
	cell := max(0.042, min(0.07, width*0.17))
	// Windows that are too small to see would only make the file larger.
	if math.Abs(b.X-a.X) < 0.05 || s.to-s.from < 0.2 || cell*d.zoom < 0.024*d.size {
		return
	}
	at := func(u, z float64) [3]float64 {
		return [3]float64{a.X + (b.X-a.X)*u/width, a.Y + (b.Y-a.Y)*u/width, z}
	}
	quad := func(u, z, du, dz float64) [][3]float64 {
		return [][3]float64{at(u, z), at(u+du, z), at(u+du, z+dz), at(u, z+dz)}
	}
	columns := int((width - 0.05) / cell)
	margin := (width - float64(columns)*cell) / 2
	// A sign takes the place of the windows behind it.
	signFrom, signTo, signLeft, signRight := 0.0, 0.0, 0.0, 0.0
	climbed := n == 0 && slices.ContainsFunc(t.risers, func(r riser) bool { return r.wall == i })
	if v := hash(t.seed, uint64(n), uint64(i), 77); !climbed && width > 0.3 && s.to-s.from > 1.1 && math.Abs(b.X-a.X) > 0.24 && (chance(v) < 0.4 || t == d.focus) {
		size := min(0.34, width*0.55)
		count := min(5, int((s.to-s.from-0.4)/size))
		signTo = s.to - 0.15
		signFrom = signTo - float64(count)*size
		signLeft, signRight = (width-size)/2, (width+size)/2
		if t == d.focus || count >= 3 {
			color := d.pal.signs[v%uint64(len(d.pal.signs))]
			d.fill(faces, d.pal.dark.mix(black, 0.45), quad(signLeft, signFrom, size, signTo-signFrom)...)
			for g := range count {
				for _, q := range glyph(hash(v, uint64(g))) {
					p := at(signLeft+size*q[0], signFrom+size*(float64(g)+q[1]))
					e := at(signLeft+size*q[2], signFrom+size*(float64(g)+q[3]))
					d.line(faces, color, size*0.1, p, e)
					if !d.pal.print {
						d.line(neon, color, size*0.15, p, e)
					}
				}
			}
		} else {
			signFrom, signTo = 0, 0
		}
	}
	var unlit strings.Builder
	style := hash(t.seed, 5) % 3
	density := 0.16 + 0.4*chance(hash(t.seed, 6))
	for k := 0; ; k++ {
		z := s.from + 0.08 + float64(k)*cell*1.15
		if z+cell > s.to-0.04 {
			break
		}
		for c := range columns {
			u := margin + float64(c)*cell
			if z+cell > signFrom && z < signTo && u+cell > signLeft-0.02 && u < signRight+0.02 {
				continue
			}
			group := hash(t.seed, uint64(i), uint64(n), uint64(c/2), uint64(k/3))
			q := quad(u+cell*0.2, z, cell*0.6, cell*0.62)
			switch style {
			case 1:
				q = quad(u, z, cell*1.02, cell*0.5)
				group = hash(t.seed, uint64(i), uint64(n), uint64(c/4), uint64(k))
			case 2:
				if c%2 == 1 {
					continue
				}
				q = quad(u+cell*0.2, z, cell*0.55, cell*1.16)
				group = hash(t.seed, uint64(i), uint64(n), uint64(c), uint64(k/6))
			}
			if chance(group) < density && chance(hash(group, uint64(c), uint64(k))) < 0.85 {
				lamp := d.pal.lamps[group%uint64(len(d.pal.lamps))]
				d.fill(faces, d.smog(lamp, t.y, z+0.5), q...)
			} else {
				d.path(&unlit, q...)
			}
		}
	}
	if unlit.Len() > 0 {
		fmt.Fprintf(faces, `<path fill="%s" opacity="0.3" d="%s"/>`, d.pal.dark, unlit.String())
	}
}

// crown puts a mast on some towers, and rings of light above the main one.
func (d *drawing) crown(faces, neon *strings.Builder, t *tower) {
	last := t.tiers[len(t.tiers)-1]
	layers := []*strings.Builder{faces, neon}
	if d.pal.print {
		layers = layers[:1]
	}
	rise := d.o.TowerHeight
	if t != d.focus {
		if chance(hash(t.seed, 8)) < 0.3 {
			tip := t.height + (0.25+0.6*chance(hash(t.seed, 9)))*rise
			d.line(faces, d.smog(last.color, t.y, 2), 0.014, [3]float64{t.x, t.y, t.height}, [3]float64{t.x, t.y, tip})
			for _, b := range layers {
				d.line(b, d.pal.signs[0], 0.05, [3]float64{t.x, t.y, tip}, [3]float64{t.x, t.y, tip + 0.001})
			}
		}
		return
	}
	for _, b := range layers {
		d.line(b, last.color, 0.025, [3]float64{t.x, t.y, t.height}, [3]float64{t.x, t.y, t.height + 2.1*rise})
		for k, r := range []float64{0.5, 0.75, 0.36} {
			fmt.Fprintf(b, `<path fill="none" stroke="%s" stroke-width="%.0f" d="`, d.pal.signs[k%2], min(d.stroke, 0.04)*600*d.zoom)
			var ring [][3]float64
			for i := range 6 {
				p := t.point(i, t.tiers[0].radius*r*1.3)
				ring = append(ring, [3]float64{p.X, p.Y, t.height + (0.6+0.45*float64(k))*rise})
			}
			d.path(b, ring...)
			b.WriteString(`"/>`)
		}
	}
}

// glyph returns the strokes of an invented character in a unit square.
func glyph(v uint64) [][4]float64 {
	strokes := [][4]float64{{0, 2, 2, 2}, {0, 1, 2, 1}, {0, 0, 2, 0}, {0, 0, 0, 2}, {1, 0, 1, 2}, {2, 0, 2, 2}, {1, 1, 0, 0}, {1, 1, 2, 0}, {0, 2, 1, 1}}
	rng := rand.New(rand.NewPCG(v, 1))
	rng.Shuffle(len(strokes), func(i, j int) { strokes[i], strokes[j] = strokes[j], strokes[i] })
	out := strokes[:4]
	for i := range out {
		for j := range out[i] {
			out[i][j] = 0.2 + 0.3*out[i][j]
		}
	}
	return out
}

// sky draws everything above the horizon.
func (d *drawing) sky() {
	w, h := d.vis.Width*1000, d.vis.Height*1000
	base := d.o.Horizon * h
	if d.o.Sky == SkyNone {
		if !d.pal.bare {
			fmt.Fprintf(&d.out, `<rect width="%.0f" height="%.0f" fill="%s"/>`+"\n", w, h, d.pal.ground)
		}
		return
	}
	if d.o.Horizon == 0 {
		return
	}
	rng := rand.New(rand.NewPCG(uint64(d.o.Seed), 9))
	sx, sy := d.o.SunX*w, base*(1-d.o.SunHeight)
	r := d.o.SunSize * min(w, h)
	if d.o.ShowSun {
		fmt.Fprintf(&d.out, `<rect width="%.0f" height="%.0f" fill="%s"/>`, w, h, d.pal.sky)
		d.sunRings(sx, sy, r)
	} else {
		fmt.Fprintf(&d.out, `<linearGradient id="city-sky" x1="0" x2="0" y1="0" y2="1"><stop offset="0" stop-color="%s"/><stop offset="1" stop-color="%s"/></linearGradient><rect width="%.0f" height="%.0f" fill="url(#city-sky)"/>`, d.pal.sky, d.pal.horizon, w, base+5)
	}
	if d.o.ShowStars && !d.pal.sky.light() {
		for range 150 {
			x, y := rng.Float64()*w, rng.Float64()*base*0.9
			size, opacity := (5+12*rng.Float64())*d.size, 0.2+0.6*rng.Float64()
			if !d.o.ShowSun || math.Hypot(x-sx, y-sy) > r*1.8 {
				fmt.Fprintf(&d.out, `<circle cx="%.0f" cy="%.0f" r="%.1f" fill="#fff" opacity="%.2f"/>`, x, y, size, opacity)
			}
		}
	}
	if d.o.ShowSun {
		d.sun(sx, sy, r)
	}
	if d.o.ShowSkyline {
		d.distance(rng, w, h, base)
	}
	if d.o.Fog > 0 {
		fmt.Fprintf(&d.out, `<linearGradient id="city-smog" x1="0" x2="0" y1="0" y2="1"><stop offset="0" stop-color="%[1]s" stop-opacity="0"/><stop offset="1" stop-color="%[1]s" stop-opacity="%.2[2]f"/></linearGradient><rect y="%.0[3]f" width="%.0[4]f" height="%.0[5]f" fill="url(#city-smog)"/>`,
			d.pal.fog, min(1, 2*d.o.Fog), base-0.11*h, w, 0.11*h+5)
	}
	d.out.WriteString("\n")
}

// sunHexagon returns the path of a hexagon around the sun.
func sunHexagon(x, y, r float64) string {
	var b strings.Builder
	for i, p := range geometry.HexVertices(x, y, r, "flat") {
		fmt.Fprintf(&b, "%c%.0f %.0f", "ML"[min(i, 1)], p.X, p.Y)
	}
	return b.String() + "Z"
}

// sunRings draws the rings around the sun as nested hexagons, like a component.
func (d *drawing) sunRings(x, y, r float64) {
	const rings = 6
	for i := 1; i <= rings; i++ {
		c := d.pal.sky.mix(d.pal.horizon, math.Pow(float64(i)/rings, 1.7))
		fmt.Fprintf(&d.out, `<path fill="%s" d="%s"/>`, c, sunHexagon(x, y, r*(1.1+0.3*math.Pow(float64(rings-i), 1.1))))
	}
}

// sun draws the sun in bands, with stripes across its lower half.
func (d *drawing) sun(x, y, r float64) {
	const bands, stripes = 5, 9
	fmt.Fprintf(&d.out, `<clipPath id="city-sun"><path d="%s"/></clipPath><g clip-path="url(#city-sun)">`, sunHexagon(x, y, r))
	for i := range bands {
		step := 2 * r / bands
		fmt.Fprintf(&d.out, `<rect x="%.0f" y="%.0f" width="%.0f" height="%.0f" fill="%s"/>`, x-r, y-r+float64(i)*step, 2*r, step+30, d.pal.sun.mix(d.pal.sunset, float64(i)/(bands-1)))
	}
	for i := range stripes {
		t := float64(i) / stripes
		fmt.Fprintf(&d.out, `<rect x="%.0f" y="%.0f" width="%.0f" height="%.0f" fill="%s"/>`, x-r, y-0.1*r+t*r, 2*r, r*(0.012+0.05*t), d.pal.horizon)
	}
	d.out.WriteString("</g>\n")
}

// distance draws three rows of distant towers along the horizon.
func (d *drawing) distance(rng *rand.Rand, w, h, base float64) {
	air := d.pal.horizon.mix(d.pal.fog, d.o.Fog)
	t := &tower{}
	for _, v := range geometry.HexVertices(0, 0, 1, d.vis.Orientation) {
		t.corner = append(t.corner, d.turn(v))
	}
	for row := range 3 {
		mix := 0.12 + 0.2*float64(row)
		for x := -300 * d.size; x < w; x += (260 + 620*rng.Float64()) * d.size {
			r := (90 + 130*rng.Float64()) * d.size
			height := h * (0.03 + 0.12*math.Pow(rng.Float64(), 2.2) + 0.012*float64(2-row))
			var roof strings.Builder
			for i := range 6 {
				normal, visible := t.facing(i)
				a, b := t.point(i, r), t.point(i+1, r)
				fmt.Fprintf(&roof, "%c%.0f %.0f", "ML"[min(i, 1)], x+a.X, base-height+a.Y*d.flat)
				if visible {
					c := air.mix(d.pal.dark, mix*(1-0.5*(normal.X*d.light.X+normal.Y*d.light.Y)))
					fmt.Fprintf(&d.out, `<path fill="%s" d="M%.0f %.0fL%.0f %.0fV%.0fH%.0fZ"/>`, c, x+a.X, base-height+a.Y*d.flat, x+b.X, base-height+b.Y*d.flat, base+400*d.size, x+a.X)
				}
			}
			fmt.Fprintf(&d.out, `<path fill="%s" d="%sZ"/>`, air.mix(d.pal.dark, mix*0.35), roof.String())
		}
	}
}

// convex returns the convex hull of the points.
func convex(points []geometry.Point) []geometry.Point {
	slices.SortFunc(points, func(a, b geometry.Point) int {
		return cmp.Or(cmp.Compare(a.X, b.X), cmp.Compare(a.Y, b.Y))
	})
	half := func(points []geometry.Point) []geometry.Point {
		var out []geometry.Point
		for _, p := range points {
			for len(out) > 1 {
				a, b := out[len(out)-2], out[len(out)-1]
				if (b.X-a.X)*(p.Y-a.Y)-(b.Y-a.Y)*(p.X-a.X) > 0 {
					break
				}
				out = out[:len(out)-1]
			}
			out = append(out, p)
		}
		return out[:len(out)-1]
	}
	lower := half(points)
	slices.Reverse(points)
	return append(lower, half(points)...)
}
