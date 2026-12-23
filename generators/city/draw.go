package city

import (
	"math/rand"

	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/internal/latticepath"
)

// The radii of the components, as fractions of the pitch.
const (
	cornerScale   = 0.34
	windowScale   = 0.30
	fixtureScale  = 0.20
	terminalScale = 0.42
	junctionScale = 0.55
)

// drawing collects the parts of the picture in the model's coordinates.
type drawing struct {
	*plan
	v   *view
	rng *rand.Rand

	base, accent hexgrid.Layer
	// used marks the positions that a part covers.
	used map[hexgrid.GridPosition]bool
	// windows counts the windows.
	windows int
}

func (p *plan) draw(v *view) *drawing {
	d := &drawing{
		plan: p, v: v, rng: stageRand(*p.o.Seed, stageDetails),
		used: make(map[hexgrid.GridPosition]bool),
	}
	d.drawEdges(findEdges(v, p.o.OutlineLines, p.o.Layout == LayoutBlock))
	if p.o.HighwayLines > 0 {
		d.drawHighways()
	}
	for _, district := range p.districts {
		switch district.kind {
		case park:
			d.drawPark(district)
		case industrial:
			d.drawYard(district)
		}
	}
	d.drawRoofs()
	d.drawRisers()
	d.drawCables()
	d.drawWalls()
	return d
}

// stopScale returns the radius scale of the hidden component at which a bundle
// stops just before a line that passes in front of it.
func (d *drawing) stopScale(lines int) float64 {
	widest := float64(max(lines, d.o.OutlineLines)-1) / 2
	return (widest + 0.6) * d.o.TraceSpacing / d.o.Pitch / (sqrt3 / 2)
}

func (d *drawing) component(l *hexgrid.Layer, p hexgrid.GridPosition, style hexgrid.ComponentStyle, scale float64) {
	l.Components = append(l.Components, hexgrid.GridComponent{Position: p, Style: style, RadiusScale: scale})
	d.used[p] = true
}

// trace adds a bundle along a path of neighboring positions.
func (d *drawing) trace(l *hexgrid.Layer, path []hexgrid.GridPosition, lines int, hideTerminal bool) {
	for _, p := range path {
		d.used[p] = true
	}
	l.Traces = append(l.Traces, hexgrid.GridTrace{Start: path[0], Path: latticepath.CompressPath(path), Lines: lines, HideTerminal: hideTerminal})
}

// free returns the surface around p if no edge and no other part is there.
func (d *drawing) free(p hexgrid.GridPosition) (surface, bool) {
	if d.used[p] {
		return surface{}, false
	}
	return d.v.plain(p)
}

// freeOn reports whether p is free and lies on s.
func (d *drawing) freeOn(p hexgrid.GridPosition, s surface) bool {
	got, ok := d.free(p)
	return ok && got == s
}

// disc returns the positions at most radius steps from p.
func disc(p hexgrid.GridPosition, radius int) []hexgrid.GridPosition {
	var cells []hexgrid.GridPosition
	for q := -radius; q <= radius; q++ {
		for r := max(-radius, -q-radius); r <= min(radius, -q+radius); r++ {
			cells = append(cells, p.Add(hexgrid.GridPosition{Q: q, R: r}))
		}
	}
	return cells
}

// roomy reports whether every position at most radius steps from p is free and
// lies on s.
func (d *drawing) roomy(p hexgrid.GridPosition, s surface, radius int) bool {
	for _, c := range disc(p, radius) {
		if !d.freeOn(c, s) {
			return false
		}
	}
	return true
}

// large draws a component that covers more than one position.
func (d *drawing) large(l *hexgrid.Layer, p hexgrid.GridPosition, scale float64, radius int) {
	d.component(l, p, hexgrid.ComponentStyleTriple, scale)
	for _, c := range disc(p, radius) {
		d.used[c] = true
	}
}

// run returns p and the free positions on s that follow it in a direction.
func (d *drawing) run(p hexgrid.GridPosition, s surface, direction int) []hexgrid.GridPosition {
	cells := []hexgrid.GridPosition{p}
	for c := p.Add(latticepath.Direction(direction)); d.freeOn(c, s); c = c.Add(latticepath.Direction(direction)) {
		cells = append(cells, c)
	}
	return cells
}

// ground is the surface of the streets and parks.
var ground = surface{building: groundID, side: roof, plane: groundLevel}

// The directions of the axes of the ground and of the vertical axis.
const (
	directionX = 0
	directionY = 2
	directionZ = 4
)

// drawHighways draws the visible parts of the highways, and it puts a component
// where two of them meet.
func (d *drawing) drawHighways() {
	visible := func(p hexgrid.GridPosition) bool {
		s, ok := d.v.plain(p)
		return ok && s == ground
	}
	junctions := make(map[hexgrid.GridPosition]bool)
	for i, a := range d.highways {
		for _, b := range d.highways[i+1:] {
			if a.alongX == b.alongX {
				continue
			}
			x, y := a, b
			if b.alongX {
				x, y = b, a
			}
			if x.from <= y.at && y.at <= x.to && y.from <= x.at && x.at <= y.to {
				junctions[point{y.at, x.at, groundLevel}.project()] = true
			}
		}
	}
	placed := make(map[hexgrid.GridPosition]bool)
	place := func(p hexgrid.GridPosition) {
		if !placed[p] {
			placed[p] = true
			d.component(&d.accent, p, hexgrid.ComponentStyleDouble, junctionScale)
		}
	}
	stops := make(map[hexgrid.GridPosition]bool)
	for _, h := range d.highways {
		points := h.points()
		cells := make([]hexgrid.GridPosition, len(points))
		for i, p := range points {
			cells[i] = p.project()
		}
		for i := 0; i < len(cells); i++ {
			if !visible(cells[i]) {
				continue
			}
			first := i
			for i+1 < len(cells) && visible(cells[i+1]) && !junctions[cells[i+1]] {
				i++
			}
			last := i
			if last+1 < len(cells) && visible(cells[last+1]) {
				// The next part starts at this junction.
				last++
			}
			if last-first < 3 {
				continue
			}
			// A part that disappears behind a building reaches up to its edge.
			startHidden := first > 0 && !junctions[cells[first]]
			endHidden := last < len(cells)-1 && !junctions[cells[last]]
			if startHidden && d.v.inside[cells[first-1]] {
				first--
			}
			if endHidden && d.v.inside[cells[last+1]] {
				last++
			}
			d.trace(&d.accent, cells[first:last+1], d.o.HighwayLines, true)
			for _, end := range []struct {
				p      hexgrid.GridPosition
				hidden bool
			}{{cells[first], startHidden}, {cells[last], endHidden}} {
				if !end.hidden {
					place(end.p)
				} else if !stops[end.p] {
					stops[end.p] = true
					d.accent.Components = append(d.accent.Components, hexgrid.GridComponent{
						Position: end.p, Style: hexgrid.ComponentStyleSingle, RadiusScale: d.stopScale(d.o.HighwayLines), Hidden: true,
					})
				}
			}
		}
	}
}

// groundIn returns the free positions of the ground inside r.
func (d *drawing) groundIn(r rect) []hexgrid.GridPosition {
	var cells []hexgrid.GridPosition
	for x := r.x; x <= r.x+r.dx; x++ {
		for y := r.y; y <= r.y+r.dy; y++ {
			if p := (point{x, y, groundLevel}).project(); d.v.inside[p] && d.freeOn(p, ground) {
				cells = append(cells, p)
			}
		}
	}
	return cells
}

// drawPark fills a district with ponds and trees.
func (d *drawing) drawPark(area district) {
	cells := d.groundIn(area.rect)
	if len(cells) == 0 {
		return
	}
	for range 1 + len(cells)/150 {
		// The pond goes where there is the most room among a few candidates.
		var center hexgrid.GridPosition
		size := 0
		for range 12 {
			p := cells[d.rng.Intn(len(cells))]
			for size < 6 && d.roomy(p, ground, size+2) {
				center, size = p, size+1
			}
		}
		if size < 3 {
			continue
		}
		d.component(&d.base, center, hexgrid.ComponentStyleFilled, 0.4)
		for radius := 1; radius < size; radius++ {
			var ring []hexgrid.GridPosition
			p := center.Add(hexgrid.GridPosition{R: -radius})
			for i := range 6 {
				for range radius {
					ring = append(ring, p)
					p = p.Add(latticepath.Direction(i))
				}
			}
			d.trace(&d.base, append(ring, ring[0]), 1, true)
		}
		// The shore stays free of trees.
		for _, c := range disc(center, size) {
			d.used[c] = true
		}
	}
	// The trees stand in groups.
	groups := make([]hexgrid.GridPosition, 2+len(cells)/40)
	for i := range groups {
		groups[i] = cells[d.rng.Intn(len(cells))]
	}
	for _, i := range d.rng.Perm(len(cells)) {
		p := cells[i]
		if !d.freeOn(p, ground) {
			continue
		}
		near := 1 << 30
		for _, g := range groups {
			near = min(near, p.DistanceTo(g))
		}
		if d.rng.Float64() > 1.15-0.2*float64(near) {
			continue
		}
		if near < 3 && d.rng.Intn(4) == 0 && d.roomy(p, ground, 1) {
			d.component(&d.base, p, hexgrid.ComponentStyleDouble, 0.75)
			for _, c := range disc(p, 1) {
				d.used[c] = true
			}
			continue
		}
		style := hexgrid.ComponentStyleSingle
		if d.rng.Intn(3) == 0 {
			style = hexgrid.ComponentStyleFilled
		}
		d.component(&d.base, p, style, 0.25+0.2*d.rng.Float64())
	}
}

// drawYard puts tanks on the ground of an industrial district and connects some
// of them with pipes.
func (d *drawing) drawYard(area district) {
	cells := d.groundIn(area.rect)
	var tanks []hexgrid.GridPosition
	for _, i := range d.rng.Perm(len(cells)) {
		p := cells[i]
		if !d.roomy(p, ground, 2) || d.rng.Intn(3) == 0 {
			continue
		}
		scale := 1.0 + 0.5*d.rng.Float64()
		d.component(&d.base, p, hexgrid.ComponentStyleTriple, scale)
		for _, c := range disc(p, 2) {
			d.used[c] = true
		}
		tanks = append(tanks, p)
	}
	for i, a := range tanks {
		for _, b := range tanks[i+1:] {
			if a.DistanceTo(b) <= 14 && d.connect(a, b) {
				break
			}
		}
	}
}

// connect draws a pipe from one tank to another, with at most one turn. It
// reports false if something is in the way.
func (d *drawing) connect(a, b hexgrid.GridPosition) bool {
	from, to := ground.at(a), ground.at(b)
	for _, turn := range []point{{to.x, from.y, groundLevel}, {from.x, to.y, groundLevel}} {
		path := append(straight(from, turn), straight(turn, to)[1:]...)
		clear := len(path) > 5
		for i, p := range path {
			// The first and the last steps lie inside the room around a tank.
			if i < 3 || i >= len(path)-3 {
				if s, ok := d.v.plain(p); !ok || s != ground {
					clear = false
				}
				continue
			}
			clear = clear && d.freeOn(p, ground)
		}
		// A pipe that turns inside the room around a tank would touch it.
		corner := turn.project()
		if corner != a && corner != b && (corner.DistanceTo(a) < 3 || corner.DistanceTo(b) < 3) {
			clear = false
		}
		if clear {
			d.trace(&d.base, path, 3, true)
			return true
		}
	}
	return false
}

// straight returns the positions from a to b, which must differ in at most one
// coordinate.
func straight(a, b point) []hexgrid.GridPosition {
	step := func(from, to int) int { return max(-1, min(1, to-from)) }
	cells := []hexgrid.GridPosition{a.project()}
	for a != b {
		a = point{a.x + step(a.x, b.x), a.y + step(a.y, b.y), a.z + step(a.z, b.z)}
		cells = append(cells, a.project())
	}
	return cells
}

// drawRoofs puts equipment on the roofs.
func (d *drawing) drawRoofs() {
	for _, p := range d.v.positions {
		s, ok := d.free(p)
		if !ok || s.side != roof || s.building == groundID {
			continue
		}
		b := d.buildings[s.building]
		at := s.at(p)
		switch b.kind {
		case data:
			if at.y%2 == 0 {
				d.component(&d.base, p, hexgrid.ComponentStyleSingle, windowScale)
			}
		case industrial:
			if at.x%4 == 0 && at.y%4 == 0 && d.roomy(p, s, 1) {
				d.component(&d.base, p, hexgrid.ComponentStyleDouble, 0.7)
			}
		case housing:
			if d.rng.Intn(14) == 0 {
				d.component(&d.base, p, hexgrid.ComponentStyleSingle, 0.4)
			}
		default:
			layer := &d.base
			if b.powered {
				layer = &d.accent
			}
			if d.roomy(p, s, 2) {
				d.large(layer, p, 1.25, 2)
			} else if d.rng.Intn(4) == 0 && d.roomy(p, s, 1) {
				d.large(&d.base, p, 0.7, 1)
			}
		}
	}
}

// drawRisers draws an accent-colored line up the left wall of each powered tower.
func (d *drawing) drawRisers() {
	done := make([]bool, len(d.buildings))
	for _, i := range d.rng.Perm(len(d.v.positions)) {
		p := d.v.positions[i]
		s, ok := d.free(p)
		if !ok || s.side != leftWall || done[s.building] {
			continue
		}
		if b := d.buildings[s.building]; !b.powered || b.kind != downtown {
			continue
		}
		down := d.run(p, s, directionZ+3)
		up := d.run(down[len(down)-1], s, directionZ)
		if len(up) < 6 {
			continue
		}
		done[s.building] = true
		d.trace(&d.accent, up, 2, true)
		d.component(&d.accent, up[0], hexgrid.ComponentStyleDouble, terminalScale)
		d.component(&d.accent, up[len(up)-1], hexgrid.ComponentStyleDouble, terminalScale)
	}
}

// drawCables draws traces along the streets. A cable turns only at the end of a
// straight run, and it has no short runs, so that it does not zigzag through a
// narrow gap.
func (d *drawing) drawCables() {
	const shortest = 4
	cells := []hexgrid.GridPosition{}
	for _, p := range d.v.positions {
		if d.freeOn(p, ground) {
			cells = append(cells, p)
		}
	}
	for range len(cells) / 12 {
		p := cells[d.rng.Intn(len(cells))]
		if !d.freeOn(p, ground) {
			continue
		}
		var path []hexgrid.GridPosition
		heading := []int{directionX, directionX + 3, directionY, directionY + 3}[d.rng.Intn(4)]
		covered := map[hexgrid.GridPosition]bool{}
		for range 1 + d.rng.Intn(4) {
			run := d.run(p, ground, heading)
			for i, c := range run {
				if i > 0 && covered[c] {
					run = run[:i]
					break
				}
			}
			if len(run) <= shortest {
				break
			}
			if len(run) > shortest+2 && d.rng.Intn(2) == 0 {
				run = run[:between(d.rng, shortest+1, len(run))]
			}
			for _, c := range run {
				covered[c] = true
			}
			if len(path) > 0 {
				run = run[1:]
			}
			path = append(path, run...)
			p = path[len(path)-1]
			// The two ground axes are 120 degrees apart.
			if heading%3 == directionX {
				heading = directionY
			} else {
				heading = directionX
			}
			if d.rng.Intn(2) == 0 {
				heading += 3
			}
		}
		if len(path) <= shortest {
			continue
		}
		d.trace(&d.base, path, 1+d.rng.Intn(2), false)
		d.component(&d.base, path[0], hexgrid.ComponentStyleFilled, windowScale)
	}
}

// drawWalls covers the walls of the buildings.
func (d *drawing) drawWalls() {
	for _, p := range d.v.positions {
		s, ok := d.free(p)
		if !ok || s.side == roof || s.building == groundID {
			continue
		}
		b := d.buildings[s.building]
		style, along := b.right, directionY+3
		at := s.at(p)
		across := at.y
		if s.side == leftWall {
			style, along, across = b.left, directionX, at.x
		}
		switch style {
		case bareWall:
			if (b.height+groundLevel-at.z)%5 == 2 {
				if run := d.run(p, s, along); len(run) > 3 {
					d.trace(&d.base, run, 2, false)
				}
			} else if at.z == groundLevel+1 && across%3 == 0 {
				d.window(p, b)
			}
		case floorWall:
			if at.z%b.gap == 0 {
				d.stripes(d.run(p, s, along))
			}
		case ribWall:
			if across%b.gap == 0 {
				run := d.run(p, s, directionZ+3)
				if len(run) < 2 {
					continue
				}
				d.trace(&d.base, run, 1, false)
				layer := &d.base
				if b.kind == data && d.rng.Intn(3) == 0 {
					layer = &d.accent
					d.base.Components = append(d.base.Components, hexgrid.GridComponent{Position: run[0], Style: hexgrid.ComponentStyleSingle, RadiusScale: fixtureScale, Hidden: true})
				}
				d.component(layer, run[0], hexgrid.ComponentStyleFilled, fixtureScale)
			}
		case windowWall:
			d.window(p, b)
		case gridWall:
			if at.z%2 == 0 && across%3 != 0 {
				d.window(p, b)
			}
		}
	}
}

// window draws a window at p, or leaves it out.
func (d *drawing) window(p hexgrid.GridPosition, b building) {
	exists := d.rng.Float64() < d.o.WindowDensity*b.density
	lit, accent := d.rng.Intn(b.lit) == 0, d.rng.Intn(16) == 0
	if !exists {
		return
	}
	d.windows++
	layer, style := &d.base, hexgrid.ComponentStyleSingle
	if accent && b.kind != industrial {
		layer = &d.accent
	}
	if lit {
		style = hexgrid.ComponentStyleFilled
	}
	d.component(layer, p, style, windowScale)
}

// stripes divides a run of positions into traces of different lengths.
func (d *drawing) stripes(cells []hexgrid.GridPosition) {
	for len(cells) >= 2 {
		n := min(len(cells), 2+d.rng.Intn(7))
		if len(cells)-n < 2 {
			n = len(cells)
		}
		d.trace(&d.base, cells[:n], 1, false)
		d.component(&d.base, cells[0], hexgrid.ComponentStyleFilled, fixtureScale)
		cells = cells[n:]
	}
}
