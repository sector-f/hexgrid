package stack

import (
	"math"
	"math/rand"

	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/internal/latticepath"
)

// The radii of the components, as fractions of the pitch.
const (
	// cornerScale is also the radius of the hidden component at which a line on a
	// plate ends.
	cornerScale = 0.12
	// gapScale is the same for a line that disappears behind something. It leaves
	// a small gap, which makes the thing in front look nearer.
	gapScale = 0.25
	dotScale = 0.4
	linkDot  = 0.5
	nodeSize = 0.9
	// fullDot is the radius of the largest dot of a halftone. Neighboring dots
	// almost touch.
	fullDot = 0.49
)

// The lattice directions of the three axes.
const (
	directionX = 0
	directionY = 2
	directionZ = 4
)

// The layers of the scene, from bottom to top.
const (
	baseLayer = iota
	accentLayer
	// detailLayer has a darker shade of the base color.
	detailLayer
	// linkLayer has the accent color. It lies above the details that the links
	// cross.
	linkLayer
	layerCount
)

// drawing collects the parts of the picture in the coordinates of the boxes.
type drawing struct {
	o      Options
	plates []plate
	v      *view
	edges  *edges
	rng    *rand.Rand

	light Light
	// lights holds how bright each box is.
	lights    []float64
	lightRand *rand.Rand

	layers [layerCount]hexgrid.Layer
	// placed maps the position of each component to its index in the layer.
	placed [layerCount]map[pos]int
	// used marks the positions that a part covers, and solid marks those that a
	// component covers, which can be hidden.
	used, solid map[pos]bool
	// upright marks the positions on vertical lines.
	upright map[pos]bool
	links   int
}

// boxesOf returns the boxes of the plates and of their blocks. The box of plate i
// has index i, and first[i] is the index of its first block.
func boxesOf(plates []plate) (boxes []box, first []int) {
	for _, p := range plates {
		boxes = append(boxes, p.box)
	}
	for _, p := range plates {
		first = append(first, len(boxes))
		for _, b := range p.blocks {
			boxes = append(boxes, b.box)
		}
	}
	return boxes, first
}

// newDrawing draws everything that is visible of the plates. lightRand chooses only
// how bright the parts are.
func newDrawing(o Options, plates []plate, rng, lightRand *rand.Rand) *drawing {
	boxes, first := boxesOf(plates)
	d := &drawing{
		light: o.Light.orDefault(), lights: lightBoxes(len(boxes), lightRand), lightRand: lightRand,
		o: o, plates: plates, v: look(boxes), rng: rng,
		used: make(map[pos]bool), solid: make(map[pos]bool), upright: make(map[pos]bool),
	}
	for i := range d.placed {
		d.placed[i] = make(map[pos]int)
	}
	d.edges = findEdges(d.v)
	d.drawEdges()
	for i, p := range plates {
		for j, b := range p.blocks {
			d.drawRoof(d.field(first[i]+j, b.box), b.roof)
		}
		d.drawPlate(d.field(i, p.box), p)
	}
	for i := range plates {
		d.drawLinks(i)
	}
	return d
}

// component puts a component at p. light is how bright it is, from 0 to 1.
func (d *drawing) component(layer int, p pos, style hexgrid.ComponentStyle, scale, light float64) {
	l := &d.layers[layer]
	d.used[p], d.solid[p] = true, true
	c := hexgrid.GridComponent{Position: p, Style: style, RadiusScale: scale, Dimming: 1 - light}
	if i, ok := d.placed[layer][p]; ok {
		l.Components[i] = c
		return
	}
	d.placed[layer][p] = len(l.Components)
	l.Components = append(l.Components, c)
}

// stop puts a hidden component at p, so that a trace ends there without a
// terminal pad. A component that is already there stays.
func (d *drawing) stop(layer int, p pos, scale float64) {
	d.solid[p] = true
	l := &d.layers[layer]
	if i, ok := d.placed[layer][p]; ok {
		if c := &l.Components[i]; c.Hidden {
			c.RadiusScale = max(c.RadiusScale, scale)
		}
		return
	}
	d.placed[layer][p] = len(l.Components)
	l.Components = append(l.Components, hexgrid.GridComponent{Position: p, Style: hexgrid.ComponentStyleSingle, RadiusScale: scale, Hidden: true})
}

// trace adds a line along a path of neighboring positions. Its layer must have a
// component at both ends. light is how bright it is, from 0 to 1.
func (d *drawing) trace(layer int, path []pos, light float64) {
	for _, p := range path {
		d.used[p] = true
	}
	l := &d.layers[layer]
	l.Traces = append(l.Traces, hexgrid.GridTrace{Start: path[0], Path: latticepath.CompressPath(path), Lines: 1, HideTerminal: true, Dimming: 1 - light})
}

// field is the top of a box, on which positions have the coordinates (x, y) from
// (0, 0) to (dx, dy).
type field struct {
	d *drawing
	s surface
	box
	// light is how bright the box is.
	light float64
}

// field returns the top of the box with the given index.
func (d *drawing) field(i int, b box) field {
	return field{d, surface{int32(i + 1), roof}, b, d.lights[i]}
}

func (f field) pos(x, y int) pos { return point{f.x + x, f.y + y, f.top()}.project() }

// open reports whether p is visible on f, away from every edge.
func (f field) open(p pos) bool {
	s, ok := f.d.v.plain(p)
	return ok && s == f.s
}

func (f field) free(p pos) bool { return !f.d.used[p] && f.open(p) }

// dot puts a component at p if the position is free. light is how bright it is,
// relative to the box.
func (f field) dot(layer int, p pos, style hexgrid.ComponentStyle, scale, light float64) bool {
	if !f.free(p) {
		return false
	}
	f.d.component(layer, p, style, scale, light*f.light)
	return true
}

// line draws the visible parts of a path through free positions. light is how bright
// it is, relative to the box.
func (f field) line(layer int, path []pos, light float64) {
	const shortest = 3
	for i := 0; i < len(path); i++ {
		first := i
		for i < len(path) && f.free(path[i]) {
			i++
		}
		if i-first < shortest {
			continue
		}
		f.d.stop(layer, path[first], cornerScale)
		f.d.stop(layer, path[i-1], cornerScale)
		f.d.trace(layer, path[first:i], light*f.light)
	}
}

// path returns the positions on the line through the given corners, which must
// differ in only one coordinate from one to the next.
func (f field) path(corners ...[2]int) []pos {
	at := corners[0]
	cells := []pos{f.pos(at[0], at[1])}
	for _, c := range corners[1:] {
		for at != c {
			at[0] += max(-1, min(1, c[0]-at[0]))
			at[1] += max(-1, min(1, c[1]-at[1]))
			cells = append(cells, f.pos(at[0], at[1]))
		}
	}
	return cells
}

// drawRoof draws the top of a block.
func (d *drawing) drawRoof(f field, kind roofKind) {
	switch kind {
	case hotRoof:
		for x := 1; x < f.dx; x++ {
			for y := 1; y < f.dy; y++ {
				distance := math.Hypot(float64(2*x-f.dx)/float64(f.dx), float64(2*y-f.dy)/float64(f.dy))
				f.dot(accentLayer, f.pos(x, y), hexgrid.ComponentStyleFilled, max(0.12, fullDot*(1-0.7*distance)), d.light.Hot*(1-0.3*distance))
			}
		}
	case cellRoof:
		// The dots are filled up to a level along the longer side.
		full := d.rng.Float64()
		for x := 1; x < f.dx; x++ {
			for y := 1; y < f.dy; y++ {
				along := float64(x) / float64(f.dx)
				if f.dy > f.dx {
					along = float64(y) / float64(f.dy)
				}
				if along < full {
					f.dot(baseLayer, f.pos(x, y), hexgrid.ComponentStyleFilled, dotScale, d.light.Lamps)
				} else {
					f.dot(detailLayer, f.pos(x, y), hexgrid.ComponentStyleFilled, 0.18, d.light.Details)
				}
			}
		}
	case ventRoof:
		for x := 2 - f.dx%2; x < f.dx; x += 2 {
			for y := 2 - f.dy%2; y < f.dy; y += 2 {
				f.dot(baseLayer, f.pos(x, y), hexgrid.ComponentStyleSingle, 0.45, d.light.Details)
			}
		}
	}
}

// drawPlate draws what lies flat on a plate.
func (d *drawing) drawPlate(f field, p plate) {
	switch p.kind {
	case processor:
		d.drawFan(f, p.blocks[0].box)
	case blocks, routing:
		d.drawRouting(f)
	case heat:
		d.drawHeat(f)
	case ribbons:
		d.drawRibbons(f)
	case mesh:
		d.drawMesh(f)
	}
}

// drawFan draws traces from a chip to the edges of its plate.
func (d *drawing) drawFan(f field, chip box) {
	left, right := chip.x-f.x, chip.x-f.x+chip.dx
	back, front := chip.y-f.y, chip.y-f.y+chip.dy
	lane := func(from, to [2]int, room int) {
		if room < 5 {
			return
		}
		path := f.path(from, to)
		path = path[:len(path)-2-d.rng.Intn(max(1, room/3))]
		if end := path[len(path)-1]; f.dot(baseLayer, end, hexgrid.ComponentStyleFilled, dotScale, d.light.Lamps) {
			d.stop(detailLayer, end, dotScale)
			// The dot covers the end of the line, so the line has to start again from
			// there.
			path = path[:len(path)-1]
			for i := len(path) - 1; i >= 0; i-- {
				if !f.free(path[i]) {
					path = path[i+1:]
					break
				}
			}
			if len(path) >= 2 {
				d.stop(detailLayer, path[0], cornerScale)
				d.trace(detailLayer, append(path, end), d.light.Details*f.light)
			}
		}
	}
	for y := back + 1; y < front; y += 2 {
		lane([2]int{right, y}, [2]int{f.dx, y}, f.dx-right)
		lane([2]int{left, y}, [2]int{0, y}, left)
	}
	for x := left + 1; x < right; x += 2 {
		lane([2]int{x, front}, [2]int{x, f.dy}, f.dy-front)
		lane([2]int{x, back}, [2]int{x, 0}, back)
	}
}

// drawHeat draws a halftone with hot spots.
func (d *drawing) drawHeat(f field) {
	type spot struct{ x, y, size float64 }
	spots := make([]spot, 2+d.rng.Intn(3))
	short := float64(min(f.dx, f.dy))
	for i := range spots {
		spots[i] = spot{d.rng.Float64() * float64(f.dx), d.rng.Float64() * float64(f.dy), short * (0.1 + 0.12*d.rng.Float64())}
	}
	for x := 1; x < f.dx; x++ {
		for y := 1; y < f.dy; y++ {
			heat := 0.0
			for _, s := range spots {
				distance := math.Hypot(float64(x)-s.x, float64(y)-s.y) / s.size
				heat += math.Exp(-distance * distance / 2)
			}
			heat = min(heat, 1)
			layer, light := detailLayer, d.light.Details
			switch {
			case heat > 0.8:
				layer, light = accentLayer, d.light.Hot*heat
			case heat > 0.35:
				layer, light = baseLayer, d.light.Lamps*heat
			}
			f.dot(layer, f.pos(x, y), hexgrid.ComponentStyleFilled, 0.13+(fullDot-0.13)*heat, light)
		}
	}
}

// drawRibbons draws groups of parallel traces that turn at the same diagonal.
func (d *drawing) drawRibbons(f field) {
	flipX, flipY := d.rng.Intn(2) == 0, d.rng.Intn(2) == 0
	at := func(x, y int) [2]int {
		if flipX {
			x = f.dx - x
		}
		if flipY {
			y = f.dy - y
		}
		return [2]int{x, y}
	}
	const inner = 4
	for k := 2; k < min(f.dx, f.dy)-inner; k++ {
		if k%5 > 2 {
			continue
		}
		layer, light := detailLayer, d.light.Details
		if k%10 == 6 || k%20 == 12 {
			layer, light = accentLayer, d.light.Signals
		}
		f.line(layer, f.path(at(k, f.dy-2), at(k, k), at(f.dx-2, k)), light)
	}
}

// drawMesh draws a grid of components and connects most of the neighbors.
func (d *drawing) drawMesh(f field) {
	const step = 5
	countX, countY := (f.dx-4)/step, (f.dy-4)/step
	startX, startY := (f.dx-countX*step)/2, (f.dy-countY*step)/2
	placed := make(map[[2]int]bool)
	for i := range countX + 1 {
		for j := range countY + 1 {
			x, y := startX+i*step, startY+j*step
			p := f.pos(x, y)
			room := f.free(p)
			for n := range 6 {
				room = room && f.free(p.Add(latticepath.Direction(n)))
			}
			layer, style, light := baseLayer, hexgrid.ComponentStyleSingle, d.light.Details
			switch n := d.rng.Intn(10); {
			case n == 0:
				layer, style, light = accentLayer, hexgrid.ComponentStyleFilled, d.light.Signals
			case n < 4:
				style, light = hexgrid.ComponentStyleFilled, d.light.Lamps
			}
			if !room {
				continue
			}
			d.component(layer, p, style, nodeSize, light*f.light)
			for n := range 6 {
				d.solid[p.Add(latticepath.Direction(n))] = true
			}
			placed[[2]int{i, j}] = true
			// The node also ends the traces of the detail layer.
			d.stop(detailLayer, p, nodeSize)
		}
	}
	for i := range countX + 1 {
		for j := range countY + 1 {
			for _, next := range [][2]int{{i + 1, j}, {i, j + 1}} {
				if d.rng.Intn(5) == 0 || !placed[[2]int{i, j}] || !placed[next] {
					continue
				}
				path := f.path([2]int{startX + i*step, startY + j*step}, [2]int{startX + next[0]*step, startY + next[1]*step})
				clear := true
				for _, p := range path[1 : len(path)-1] {
					clear = clear && f.free(p)
				}
				if clear {
					d.trace(detailLayer, path, d.light.Details*f.light)
				}
			}
		}
	}
}

// drawRouting draws winding traces with a dot at each end.
func (d *drawing) drawRouting(f field) {
	directions := [4][2]int{{1, 0}, {0, 1}, {-1, 0}, {0, -1}}
	for range f.dx * f.dy {
		at := [2]int{2 + d.rng.Intn(f.dx-3), 2 + d.rng.Intn(f.dy-3)}
		path := []pos{f.pos(at[0], at[1])}
		if !f.free(path[0]) {
			continue
		}
		covered := map[pos]bool{path[0]: true}
		heading := d.rng.Intn(4)
		blocked := false
		for range 2 + d.rng.Intn(3) {
			for range 3 + d.rng.Intn(max(4, min(f.dx, f.dy)/4)) {
				at[0] += directions[heading][0]
				at[1] += directions[heading][1]
				p := f.pos(at[0], at[1])
				if blocked = !f.free(p) || covered[p]; blocked {
					break
				}
				covered[p] = true
				path = append(path, p)
			}
			if blocked {
				break
			}
			heading = (heading + 1 + 2*d.rng.Intn(2)) % 4
		}
		if blocked || len(path) < 5 {
			continue
		}
		line, dots := detailLayer, baseLayer
		lineLight, dotLight := d.light.Details*f.light, d.light.Lamps*f.light
		if d.rng.Intn(8) == 0 {
			line, dots = accentLayer, accentLayer
			lineLight, dotLight = d.light.Signals*f.light, d.light.Signals*f.light
		}
		for _, p := range []pos{path[0], path[len(path)-1]} {
			d.component(dots, p, hexgrid.ComponentStyleFilled, dotScale, dotLight)
			d.stop(line, p, dotScale)
		}
		d.trace(line, path, lineLight)
	}
}

// drawLinks draws vertical lines from plate i to the plates above it. Each one
// rises in front of whatever is behind it, until it disappears behind the plate
// that it leads to.
func (d *drawing) drawLinks(i int) {
	p := d.plates[i]
	f := d.field(i, p.box)
	rest := above(d.plates, i, i+1)
	for try, made := 0, 0; try < 60*d.o.LinkCount && made < d.o.LinkCount; try++ {
		x, y := 2+d.rng.Intn(p.dx-3), 2+d.rng.Intn(p.dy-3)
		if start := f.pos(x, y); !f.free(start) || d.solid[start] {
			continue
		}
		for _, q := range rest {
			if path := d.climb(point{p.x + x, p.y + y, p.top()}, q); path != nil {
				light := d.light.Links * (minLinkLight + (1-minLinkLight)*d.lightRand.Float64())
				d.component(linkLayer, path[0], hexgrid.ComponentStyleFilled, linkDot, light)
				d.stop(linkLayer, path[len(path)-1], gapScale)
				d.trace(linkLayer, path, light)
				for _, c := range path {
					d.upright[c] = true
				}
				made++
				d.links++
				break
			}
		}
	}
}

// climb returns the positions of a link from start to the lower side of q, or nil
// if something else is in the way.
func (d *drawing) climb(start point, q plate) []pos {
	const shortest = 5
	if start.x <= q.x || start.x >= q.x+q.dx || start.y <= q.y || start.y >= q.y+q.dy {
		return nil
	}
	path := []pos{start.project()}
	for at := start; at.z < q.z; {
		at.z++
		p := at.project()
		path = append(path, p)
		hidden, byPlate := false, true
		for _, s := range d.v.around(p) {
			if s.box != 0 && d.v.at(s, p).near() > at.near() {
				hidden = true
				byPlate = byPlate && d.v.boxes[s.box-1] == q.box
			}
		}
		if d.solid[p] || d.upright[p] || hidden && !byPlate {
			return nil
		}
		// Two vertical lines side by side would look like one thick line.
		for _, i := range []int{0, 2, 3, 5} {
			if d.upright[p.Add(latticepath.Direction(i))] {
				return nil
			}
		}
		if hidden {
			if len(path) < shortest {
				return nil
			}
			return path
		}
	}
	return nil
}
