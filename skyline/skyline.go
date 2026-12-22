// Package skyline is a prototype that draws a hexgrid scene as a city.
//
// It takes the scene that a generator makes, lays it on the ground, and looks at
// it from the side. Every hexagon that the flat drawing shows becomes one storey
// of a six-sided tower, so a triple component is a tower with three setbacks.
// The background grid, the traces, and the terminal pads stay on the ground, and
// package geometry draws them, exactly as it draws them in the flat drawing.
package skyline

import (
	"cmp"
	"fmt"
	"math"
	"math/rand/v2"
	"slices"
	"strings"

	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/geometry"
)

// Options configures the view.
type Options struct {
	Width, Height float64 // size of the page, in inches
	Turn          float64 // rotation of the scene, in degrees
	Tilt          float64 // height of the viewer above the ground, in degrees
	Zoom          float64
	// The largest tower stands at FocusX and FocusY, as fractions of the page.
	FocusX, FocusY float64
	Horizon        float64 // back edge of the ground, as a fraction of the page
	Rise           float64 // multiplies the height of every tower
	SunX, SunY     float64
	SunSize        float64
	Seed           uint64
	Palette        Palette
}

// Palette holds the colors that do not come from the scene.
type Palette struct {
	Sky    []string // from the edge of the page to the sun
	Sun    []string // from top to bottom
	Fog    string
	Ground string
	Dark   string // walls that face away from the light
	Tint   float64
	// Walls replaces the tinted walls with a fixed dark side, light side, and
	// roof. It suits a print without glow.
	Walls []string
	Lamps []string
	Signs []string
	Glow  float64
}

// DefaultOptions returns the settings of a poster.
func DefaultOptions() Options {
	return Options{Width: 12, Height: 16, Turn: 14, Tilt: 38, Zoom: 1, FocusX: 0.55, FocusY: 0.72, Horizon: 0.5,
		Rise: 1, SunX: 0.45, SunY: 0.34, SunSize: 0.33, Seed: 1}
}

type tier struct {
	radius, from, to float64
	color            rgb
	filled           bool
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
}

type drawing struct {
	o        Options
	pal      Palette
	vis      geometry.Scene
	rng      *rand.Rand
	sin, cos float64 // turn
	flat, up float64 // how much ground depth and height show on the page
	fx, fy   float64 // the focus on the ground
	towers   []*tower
	out      strings.Builder
	fog      rgb
	focus    *tower
	stroke   float64
}

// Render draws the scene as a city.
func Render(scene hexgrid.Scene, o Options) (string, error) {
	vis, err := hexgrid.BuildGeometry(scene)
	if err != nil {
		return "", err
	}
	d := &drawing{o: o, pal: o.Palette, vis: vis, rng: rand.New(rand.NewPCG(o.Seed, 9)), fog: hex(o.Palette.Fog), stroke: vis.ComponentStrokeWidth}
	d.sin, d.cos = math.Sincos(o.Turn * math.Pi / 180)
	d.flat, d.up = math.Sincos(o.Tilt * math.Pi / 180)
	d.raise()
	d.climb()
	d.draw()
	return d.out.String(), nil
}

func (d *drawing) turn(p geometry.Point) geometry.Point {
	return geometry.Point{X: p.X*d.cos - p.Y*d.sin, Y: p.X*d.sin + p.Y*d.cos}
}

// page projects a point of the turned ground, at a height, to the page.
func (d *drawing) page(x, y, z float64) (float64, float64) {
	return 1000 * (d.o.FocusX*d.o.Width + (x-d.fx)*d.o.Zoom), 1000 * (d.o.FocusY*d.o.Height + ((y-d.fy)*d.flat-z*d.up)*d.o.Zoom)
}

func (d *drawing) layerColor(l geometry.Layer) rgb {
	if l.Color == "" {
		return hex(d.vis.Color)
	}
	return hex(l.Color)
}

// raise turns the components into towers.
func (d *drawing) raise() {
	at := map[[2]int]*tower{}
	largest := 0.0
	for _, l := range d.vis.Layers {
		for _, c := range l.Components {
			key := [2]int{int(math.Round(c.X * 200)), int(math.Round(c.Y * 200))}
			t := at[key]
			if t == nil {
				p := d.turn(geometry.Point{X: c.X, Y: c.Y})
				t = &tower{x: p.X, y: p.Y, seed: d.rng.Uint64()}
				for _, v := range geometry.HexVertices(0, 0, 1, d.vis.Orientation) {
					t.corner = append(t.corner, d.turn(v))
				}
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
				t.tiers = append(t.tiers, tier{radius: c.Radius * s, color: d.layerColor(l), filled: c.Style == geometry.ComponentStyleFilled})
			}
			largest = max(largest, c.Radius)
		}
	}
	// The focus is the largest tower that stands closest to the middle.
	middle := d.turn(geometry.Point{X: d.vis.Width / 2, Y: d.vis.Height / 2})
	score := func(t *tower) float64 {
		return t.tiers[0].radius*3/largest + 0.25*float64(min(len(t.tiers), 4)) - math.Hypot(t.x-middle.X, t.y-middle.Y)/d.vis.Width*2
	}
	for _, t := range d.towers {
		slices.SortStableFunc(t.tiers, func(a, b tier) int { return cmp.Compare(b.radius, a.radius) })
		if d.focus == nil || score(t) > score(d.focus) {
			d.focus = t
		}
	}
	if d.focus != nil {
		d.fx, d.fy = d.focus.x, d.focus.y
	}
	for _, t := range d.towers {
		r := t.tiers[0].radius
		random := chance(hash(t.seed, 1))
		h := d.o.Rise * (0.2 + r*(1.7+8.5*random*random*random)) * (0.75 + 0.25*float64(len(t.tiers)))
		if t == d.focus {
			h = d.o.Rise * 5.6
		} else if t.y > d.fy && math.Abs(t.x-d.fx) < 1.6 {
			h = min(h, 0.8)
		}
		t.height = h
		z := 0.0
		for i := range t.tiers {
			share := 1.0
			if left := len(t.tiers) - i; left > 1 {
				share = 0.62 - 0.05*float64(left)
			}
			t.tiers[i].from = z
			z += (h - z) * share
			t.tiers[i].to = z
		}
	}
	slices.SortFunc(d.towers, func(a, b *tower) int { return cmp.Compare(a.y, b.y) })
}

// climb continues every trace that ends at a wall up that wall.
func (d *drawing) climb() {
	for _, l := range d.vis.Layers {
		for _, tr := range l.Traces {
			if tr.Closed || len(tr.Points) < 2 {
				continue
			}
			for _, p := range []geometry.Point{tr.Points[0], tr.Points[len(tr.Points)-1]} {
				q := d.turn(p)
				for _, t := range d.towers {
					r := t.tiers[0].radius
					if math.Hypot(q.X-t.x, q.Y-t.y) > r*1.02 {
						continue
					}
					for i := range 6 {
						a, b := t.point(i, r), t.point(i+1, r)
						nx, ny := b.Y-a.Y, a.X-b.X
						n := math.Hypot(nx, ny)
						if math.Abs(((q.X-a.X)*nx+(q.Y-a.Y)*ny)/n) < 0.03 {
							t.risers = append(t.risers, riser{at: q, wall: i, color: d.layerColor(l)})
							break
						}
					}
				}
			}
		}
	}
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

func (d *drawing) far(y float64) float64 {
	back := d.fy - (d.o.FocusY-d.o.Horizon)*d.o.Height/d.flat/d.o.Zoom
	front := d.fy + (1-d.o.FocusY)*d.o.Height/d.flat/d.o.Zoom
	return math.Max(0, math.Min(1, 1-(y-back)/(front-back)))
}

func (d *drawing) smog(c rgb, y, z float64) rgb {
	far := d.far(y)
	t := 1 - (1-0.6*math.Pow(far, 2))*(1-0.34*math.Exp(-z/0.4))
	return c.mix(d.fog, math.Round(t*24)/24)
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

func (d *drawing) fill(b *strings.Builder, c rgb, points ...[3]float64) {
	fmt.Fprintf(b, `<path fill="%[1]s" stroke="%[1]s" stroke-width="3" d="`, c)
	d.path(b, points...)
	b.WriteString(`"/>`)
}

func (d *drawing) line(b *strings.Builder, c rgb, width float64, a, e [3]float64) {
	x1, y1 := d.page(a[0], a[1], a[2])
	x2, y2 := d.page(e[0], e[1], e[2])
	fmt.Fprintf(b, `<path stroke="%s" stroke-width="%.0f" d="M%.0f %.0fL%.0f %.0f"/>`, c, width*1000*d.o.Zoom, x1, y1, x2, y2)
}

func (d *drawing) draw() {
	w, h := d.o.Width*1000, d.o.Height*1000
	out := &d.out
	fmt.Fprintf(out, `<svg xmlns="http://www.w3.org/2000/svg" xmlns:xlink="http://www.w3.org/1999/xlink" width="%gin" height="%gin" viewBox="0 0 %g %g">`+"\n", d.o.Width, d.o.Height, w, h)
	fmt.Fprintf(out, `<defs><filter id="soft" x="-20%%" y="-20%%" width="140%%" height="140%%"><feGaussianBlur stdDeviation="55"/></filter><filter id="wide" x="-20%%" y="-20%%" width="140%%" height="140%%"><feGaussianBlur stdDeviation="150"/></filter><clipPath id="paper"><rect width="%g" height="%g"/></clipPath><clipPath id="land"><rect y="%g" width="%g" height="%g"/></clipPath></defs><g clip-path="url(#paper)" stroke-linecap="round" stroke-linejoin="round">`+"\n",
		w, h, d.o.Horizon*h, w, h)
	d.sky()
	d.ground()
	d.city()
	out.WriteString("</g></svg>\n")
}

// ground lays the flat drawing on the ground.
func (d *drawing) ground() {
	w, h := d.o.Width*1000, d.o.Height*1000
	top := d.o.Horizon * h
	fmt.Fprintf(&d.out, `<linearGradient id="earth" x1="0" x2="0" y1="0" y2="1"><stop offset="0" stop-color="%s"/><stop offset="0.35" stop-color="%s"/><stop offset="1" stop-color="%s"/></linearGradient><rect y="%.0f" width="%g" height="%.0f" fill="url(#earth)"/>`+"\n",
		d.fog, d.fog.mix(hex(d.pal.Ground), 0.72), d.pal.Ground, top, w, h-top)
	// The towers' shadows fall to the right and away from the viewer.
	fmt.Fprintf(&d.out, `<g clip-path="url(#land)"><path fill="#000" opacity="0.3" d="`)
	for _, t := range d.towers {
		if !d.onPage(t) {
			continue
		}
		r, sx, sy := t.tiers[0].radius, 0.55*min(t.height, 2.4), -0.16*min(t.height, 2.4)
		var hull []geometry.Point
		for i := range 6 {
			p := t.point(i, r)
			hull = append(hull, p, geometry.Point{X: p.X + sx, Y: p.Y + sy})
		}
		var points [][3]float64
		for _, p := range convex(hull) {
			points = append(points, [3]float64{p.X, p.Y, 0})
		}
		d.path(&d.out, points...)
	}
	d.out.WriteString("\"/>\n")

	flat := d.vis
	flat.Background = "none"
	flat.Metadata = ""
	flat.Layers = slices.Clone(flat.Layers)
	for i := range flat.Layers {
		flat.Layers[i].Components, flat.Layers[i].Labels = nil, nil
	}
	svg := geometry.Render(flat)
	// The flat drawing is a complete SVG document. A page of the same size as
	// its view box keeps its units.
	svg = svg[strings.Index(svg, "<svg"):]
	body := svg[strings.Index(svg, ">")+1 : strings.LastIndex(svg, "</svg>")]
	ox, oy := d.page(0, 0, 0)
	z := d.o.Zoom
	fmt.Fprintf(&d.out, `<g transform="matrix(%.5f %.5f %.5f %.5f %.1f %.1f)">%s`, d.cos*z, d.sin*d.flat*z, -d.sin*z, d.cos*d.flat*z, ox, oy, body)
	// Traffic runs along the traces.
	for i, l := range d.vis.Layers {
		fmt.Fprintf(&d.out, `<g fill="none" stroke="%s" stroke-width="%.0f">`, d.layerColor(l).mix(rgb{255, 255, 255}, 0.75), d.vis.TraceStrokeWidth*380)
		for j, tr := range l.Traces {
			v := hash(d.o.Seed, uint64(i), uint64(j))
			fmt.Fprintf(&d.out, `<path stroke-dasharray="%d %d" stroke-dashoffset="%d" d="`, 90+v%200, 500+v>>9%900, v>>20%1400)
			for k, p := range tr.Points {
				fmt.Fprintf(&d.out, "%c%.0f %.0f", "ML"[min(k, 1)], p.X*1000, p.Y*1000)
			}
			d.out.WriteString(`"/>`)
		}
		d.out.WriteString("</g>")
	}
	d.out.WriteString("</g></g>\n")
	fmt.Fprintf(&d.out, `<linearGradient id="haze" x1="0" x2="0" y1="0" y2="1"><stop offset="0" stop-color="%[1]s" stop-opacity="0.95"/><stop offset="1" stop-color="%[1]s" stop-opacity="0"/></linearGradient><rect y="%.0f" width="%g" height="%.0f" fill="url(#haze)"/>`+"\n", d.fog, top, w, (h-top)*0.36)
}

func (d *drawing) onPage(t *tower) bool {
	x, y := d.page(t.x, t.y, 0)
	_, roof := d.page(t.x, t.y, t.height)
	r := t.tiers[0].radius * 1000 * d.o.Zoom
	return y >= d.o.Horizon*d.o.Height*1000 && roof < d.o.Height*1000+r && x > -r-2500 && x < d.o.Width*1000+r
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
		fmt.Fprintf(&d.out, "<g>%s</g>\n", faces.String())
		if d.pal.Glow > 0 {
			fmt.Fprintf(&d.out, `<g fill="none" filter="url(#soft)" opacity="%.2f">%s</g>`+"\n", d.pal.Glow, neon.String())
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

func (d *drawing) tower(faces, neon *strings.Builder, t *tower) {
	dark := hex(d.pal.Dark)
	light := func(c rgb, width float64, a, b [3]float64) {
		d.line(faces, c, width, a, b)
		d.line(neon, c, width*1.6, a, b)
	}
	for n, s := range t.tiers {
		lit := dark.mix(s.color, d.pal.Tint)
		for i := range 6 {
			normal, visible := t.facing(i)
			if !visible {
				continue
			}
			a, b := t.point(i, s.radius), t.point(i+1, s.radius)
			if a.X > b.X {
				a, b = b, a
			}
			// The light comes from the left.
			bright := 0.5 - 0.5*normal.X*0.94 + 0.1*normal.Y
			wall := dark.mix(lit, 0.04+1.25*bright*bright)
			if d.pal.Walls != nil {
				wall = hex(d.pal.Walls[0]).mix(hex(d.pal.Walls[1]), 1.6*bright-0.4)
			}
			// Flat bands of smog rise from the ground.
			for z := s.from; z < s.to-1e-6; {
				e := s.to
				if z < 1.6 {
					e = min(e, z+0.16)
				}
				d.fill(faces, d.smog(wall, t.y, (z+e)/2), [3]float64{a.X, a.Y, z}, [3]float64{b.X, b.Y, z}, [3]float64{b.X, b.Y, e}, [3]float64{a.X, a.Y, e})
				z = e
			}
			d.windows(faces, neon, t, s, n, i, a, b, wall)
			for _, r := range t.risers {
				if n == 0 && r.wall == i {
					light(d.smog(r.color, t.y, 1), d.vis.TraceStrokeWidth*0.9, [3]float64{r.at.X, r.at.Y, s.from}, [3]float64{r.at.X, r.at.Y, s.to})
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
		// The roof is the hexagon of the flat drawing.
		var roof [][3]float64
		for i := range 6 {
			p := t.point(i, s.radius)
			roof = append(roof, [3]float64{p.X, p.Y, s.to})
		}
		top := dark.mix(s.color, d.pal.Tint*0.75+0.06)
		if d.pal.Walls != nil {
			top = hex(d.pal.Walls[2])
		}
		if s.filled {
			top = s.color
		}
		d.fill(faces, d.smog(top, t.y, s.to), roof...)
		c := d.smog(s.color, t.y, s.to+0.6)
		for _, b := range []*strings.Builder{faces, neon} {
			fmt.Fprintf(b, `<path fill="none" stroke="%s" stroke-width="%.0f" d="`, c, min(d.stroke, 0.012+0.085*s.radius)*1000*d.o.Zoom)
			d.path(b, roof...)
			b.WriteString(`"/>`)
		}
	}
	d.crown(faces, neon, t)
}

// windows covers a wall with small lights, and sometimes with a sign.
func (d *drawing) windows(faces, neon *strings.Builder, t *tower, s tier, n, i int, a, b geometry.Point, wall rgb) {
	width := math.Hypot(b.X-a.X, b.Y-a.Y)
	if math.Abs(b.X-a.X) < 0.05 || s.to-s.from < 0.2 {
		return
	}
	cell := max(0.042, min(0.07, width*0.17))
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
			color := hex(d.pal.Signs[v%uint64(len(d.pal.Signs))])
			d.fill(faces, hex(d.pal.Dark).mix(rgb{}, 0.45), quad(signLeft, signFrom, size, signTo-signFrom)...)
			for g := range count {
				for _, q := range glyph(hash(v, uint64(g))) {
					p := at(signLeft+size*q[0], signFrom+size*(float64(g)+q[1]))
					e := at(signLeft+size*q[2], signFrom+size*(float64(g)+q[3]))
					d.line(faces, color, size*0.1, p, e)
					d.line(neon, color, size*0.15, p, e)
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
				lamp := hex(d.pal.Lamps[group%uint64(len(d.pal.Lamps))])
				d.fill(faces, d.smog(lamp, t.y, z+0.5), q...)
			} else {
				d.path(&unlit, q...)
			}
		}
	}
	if unlit.Len() > 0 {
		fmt.Fprintf(faces, `<path fill="%s" opacity="0.3" d="%s"/>`, d.pal.Dark, unlit.String())
	}
}

// crown puts a mast on a tower, and rings of light above the largest one.
func (d *drawing) crown(faces, neon *strings.Builder, t *tower) {
	last := t.tiers[len(t.tiers)-1]
	if t != d.focus {
		if chance(hash(t.seed, 8)) < 0.3 {
			tip := t.height + 0.25 + 0.6*chance(hash(t.seed, 9))
			d.line(faces, d.smog(last.color, t.y, 2), 0.014, [3]float64{t.x, t.y, t.height}, [3]float64{t.x, t.y, tip})
			for _, b := range []*strings.Builder{faces, neon} {
				d.line(b, hex(d.pal.Signs[0]), 0.05, [3]float64{t.x, t.y, tip}, [3]float64{t.x, t.y, tip + 0.001})
			}
		}
		return
	}
	for _, b := range []*strings.Builder{faces, neon} {
		d.line(b, last.color, 0.025, [3]float64{t.x, t.y, t.height}, [3]float64{t.x, t.y, t.height + 2.1})
		for k, r := range []float64{0.5, 0.75, 0.36} {
			fmt.Fprintf(b, `<path fill="none" stroke="%s" stroke-width="%.0f" d="`, hex(d.pal.Signs[k%2]), d.stroke*600*d.o.Zoom)
			var ring [][3]float64
			for i := range 6 {
				p := t.point(i, t.tiers[0].radius*r*1.3)
				ring = append(ring, [3]float64{p.X, p.Y, t.height + 0.6 + 0.45*float64(k)})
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

// sky draws the sun and its rings as nested hexagons, like a component.
func (d *drawing) sky() {
	w, h := d.o.Width*1000, d.o.Height*1000
	sx, sy, r := d.o.SunX*w, d.o.SunY*h, d.o.SunSize*w
	shape := func(r float64) string {
		var b strings.Builder
		for i, p := range geometry.HexVertices(sx, sy, r, "flat") {
			fmt.Fprintf(&b, "%c%.0f %.0f", "ML"[min(i, 1)], p.X, p.Y)
		}
		return b.String() + "Z"
	}
	n := len(d.pal.Sky)
	fmt.Fprintf(&d.out, `<rect width="%g" height="%g" fill="%s"/>`, w, h, d.pal.Sky[0])
	for i := 1; i < n; i++ {
		fmt.Fprintf(&d.out, `<path fill="%s" d="%s"/>`, d.pal.Sky[i], shape(r*(1.1+0.3*math.Pow(float64(n-1-i), 1.1))))
	}
	if d.pal.Glow > 0 {
		for range 150 {
			x, y := d.rng.Float64()*w, d.rng.Float64()*h*d.o.Horizon*0.9
			if math.Hypot(x-sx, y-sy) > r*1.8 {
				fmt.Fprintf(&d.out, `<circle cx="%.0f" cy="%.0f" r="%.0f" fill="#fff" opacity="%.2f"/>`, x, y, 5+12*d.rng.Float64(), 0.2+0.6*d.rng.Float64())
			}
		}
	}
	fmt.Fprintf(&d.out, `<clipPath id="sun"><path d="%s"/></clipPath><g clip-path="url(#sun)">`, shape(r))
	for i, c := range d.pal.Sun {
		step := 2 * r / float64(len(d.pal.Sun))
		fmt.Fprintf(&d.out, `<rect x="%.0f" y="%.0f" width="%.0f" height="%.0f" fill="%s"/>`, sx-r, sy-r+float64(i)*step, 2*r, step+30, c)
	}
	for i := range 9 {
		t := float64(i) / 9
		fmt.Fprintf(&d.out, `<rect x="%.0f" y="%.0f" width="%.0f" height="%.0f" fill="%s"/>`, sx-r, sy-0.1*r+t*r, 2*r, r*(0.012+0.05*t), d.pal.Sky[n-1])
	}
	d.out.WriteString("</g>\n")
	// Far towers are six-sided too.
	base := d.o.Horizon * h
	for layer := range 3 {
		mix := 0.12 + 0.2*float64(layer)
		sky := hex(d.pal.Sky[n-1]).mix(d.fog, 0.5)
		for x := -300.0; x < w; x += 260 + 620*d.rng.Float64() {
			r := 90 + 130*d.rng.Float64()
			height := h * (0.03 + 0.12*math.Pow(d.rng.Float64(), 2.2) + 0.012*float64(2-layer))
			t := &tower{}
			for _, v := range geometry.HexVertices(0, 0, 1, d.vis.Orientation) {
				t.corner = append(t.corner, d.turn(v))
			}
			var roof strings.Builder
			for i := range 6 {
				normal, visible := t.facing(i)
				a, b := t.point(i, r), t.point(i+1, r)
				fmt.Fprintf(&roof, "%c%.0f %.0f", "ML"[min(i, 1)], x+a.X, base-height+a.Y*d.flat)
				if visible {
					c := sky.mix(hex(d.pal.Dark), mix*(1+0.5*normal.X))
					fmt.Fprintf(&d.out, `<path fill="%s" d="M%.0f %.0fL%.0f %.0fV%.0fH%.0fZ"/>`, c, x+a.X, base-height+a.Y*d.flat, x+b.X, base-height+b.Y*d.flat, base+400, x+a.X)
				}
			}
			fmt.Fprintf(&d.out, `<path fill="%s" d="%sZ"/>`, sky.mix(hex(d.pal.Dark), mix*0.35), roof.String())
		}
	}
	fmt.Fprintf(&d.out, `<linearGradient id="smog" x1="0" x2="0" y1="0" y2="1"><stop offset="0" stop-color="%[1]s" stop-opacity="0"/><stop offset="1" stop-color="%[1]s"/></linearGradient><rect y="%.0f" width="%g" height="%.0f" fill="url(#smog)"/>`+"\n", d.fog, base-0.11*h, w, 0.11*h+5)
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
