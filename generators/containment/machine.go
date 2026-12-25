package containment

import (
	"context"
	"math"
	"math/rand"

	"github.com/sector-f/hexgrid/generators/genopts"
	"github.com/sector-f/hexgrid/internal/sixfold"
)

const (
	// pieceLength is the length of a piece of a line that has one shade, in pitches.
	pieceLength = 12
	// tickLevels is how many different lengths the lines have, like the marks of a ruler.
	tickLevels = 3
	// tipSize is the size of the brightest dots at the inner ends of the lines.
	tipSize = 1.3
	// cableWidth is the width of the band that the lines leave free for a cable.
	cableWidth = 1.6
	// borderMargin is how far the lines stay away from the borders of their section.
	borderMargin = 1.1
)

// The styles of the emitters of a shell.
const (
	solidEmitter = iota
	hollowEmitter
	coredEmitter
	emitterStyles = coredEmitter + 2 // cored emitters are twice as likely
)

// shell is a row of emitters that has the same distance from the middle everywhere.
type shell struct {
	radius int
	// every is the distance between the emitters, in lines.
	every int
	size  float64
	style int
	color int
}

// The shapes that the inner ends of the lines form together.
const (
	flatEdge = iota
	pointedEdge
	steppedEdge
	raggedEdge
	edgeShapes
)

// kind is the design of a section. Different sections can have the same one.
type kind struct {
	// spacing is the distance between neighboring lines, in lines of the lattice.
	spacing int
	edge    int
	// depth is how far the edge goes back, and jag holds the depths of a ragged edge.
	depth  int
	jag    [32]int
	shells []shell
}

func (p *picture) newKind(rng *rand.Rand) *kind {
	k := &kind{}
	// More narrow distances than wide ones look best.
	spread := p.o.MaxLineSpacing - p.o.MinLineSpacing + 1
	k.spacing = p.o.MinLineSpacing + min(rng.Intn(spread), rng.Intn(spread))
	k.edge, k.depth = rng.Intn(edgeShapes), 3+rng.Intn(4)
	for i := range k.jag {
		k.jag[i] = rng.Intn(9)
	}
	for r := p.gap + 6 + rng.Intn(8); r < p.reach; {
		s := shell{radius: r, every: []int{1, 2, 2, 3, 4}[rng.Intn(5)], style: rng.Intn(emitterStyles), color: baseColor}
		if len(k.shells)%2 == 1 {
			s.color = secondColor
		}
		s.size = min(0.62*float64(s.every*k.spacing), []float64{2.4, 3.6, 5, 7}[rng.Intn(4)])
		switch {
		case s.size < 2.6:
			s.style = solidEmitter
		case s.every == 1 || s.size < 4:
			// Long rows of small rings would be unpleasant to look at.
			s.style %= coredEmitter
		}
		if s.style == solidEmitter {
			s.size = min(s.size, 2.2)
		}
		k.shells = append(k.shells, s)
		r += int(s.size) + 5 + rng.Intn(13)
	}
	return k
}

// newKinds gives each section a kind. Every assignment has the same left and right sides.
func (p *picture) newKinds() {
	rng := stageRand(*p.o.Seed, stageSections)
	a, b := p.newKind(rng), p.newKind(rng)
	p.kinds = [][Sections]*kind{
		{a, a, a, a, a, a},
		{a, b, a, b, a, b},
		{a, b, b, a, b, b},
	}[rng.Intn(3)]
}

// chooseDamage chooses the damaged sections.
func (p *picture) chooseDamage() {
	rng := stageRand(*p.o.Seed, stageDamage)
	count := min(1, rng.Intn(3))
	if p.o.Damaged != DamagedAuto {
		count = p.o.Damaged
	}
	for _, section := range rng.Perm(Sections)[:count] {
		p.damaged[section] = true
	}
}

func (p *picture) damagedCount() (n int) {
	for _, d := range p.damaged {
		if d {
			n++
		}
	}
	return n
}

// tip returns the radius at which a line begins.
func (p *picture) tip(k *kind, channel int) int {
	away := max(channel, -channel)
	r := p.gap
	switch k.edge {
	case pointedEdge:
		r += away * k.depth / 8
	case steppedEdge:
		r += away / k.spacing % 2 * k.depth
	case raggedEdge:
		r += k.jag[away%len(k.jag)]
	}
	return max(r, sixfold.FirstRadius(channel, borderMargin))
}

// strength returns how much of its color the machine has at a radius. It falls with the
// distance from the opening, so that the specimen seems to light the machine.
func (p *picture) strength(radius int) float64 {
	return 0.17 + 0.68*math.Exp(-float64(radius-p.gap)/(24*p.unit))
}

// section draws the lines and the emitters of a section.
func (p *picture) section(section int) {
	k := p.kinds[section]
	rng := stageRand(*p.o.Seed, stageLines+100*(section+1))
	last := sixfold.LastChannel(float64(p.reach), 0) / k.spacing
	for i := -last; i <= last; i++ {
		channel := i * k.spacing
		tip := p.tip(k, channel)
		level := tickLevels
		for level > 0 && i%(1<<level) != 0 {
			level--
		}
		end := p.reach
		if level < 2 && level+1 < len(k.shells) {
			end = k.shells[level+1].radius
		}
		dead, burning := rng.Float64() < 0.05, false
		if state := rng.Float64(); p.damaged[section] {
			dead, burning = state < 0.62, state > 0.8
		}
		// ink returns the look of the line at a radius.
		ink := func(color int, radius int, gain float64) sixfold.Ink {
			switch {
			case dead:
				return sixfold.Ink{Color: baseColor, Shade: sixfold.Dead}
			case burning:
				color = accentColor
			}
			return sixfold.Ink{Color: color, Shade: sixfold.ShadeFor(min(0.85, gain*p.strength(radius)))}
		}

		from := tip
		for _, s := range k.shells {
			if s.radius <= tip+2 || i%s.every != 0 {
				continue
			}
			if s.radius > end {
				break
			}
			at := sixfold.Channel(section, channel, s.radius)
			// The hexagon must stay in its section.
			if float64(sixfold.FirstRadius(channel, s.size/2+0.4)) <= float64(s.radius) && !p.covered(at, s.size) {
				p.run(ink, section, channel, from, s.radius)
				from = s.radius
				p.emitter(s, at, ink(s.color, s.radius, 1.25), dead)
			}
		}
		p.run(ink, section, channel, from, end)
		if at := sixfold.Channel(section, channel, tip); !dead && !p.covered(at, tipSize) {
			near := math.Exp(-float64(tip-p.gap) / 9)
			look := ink(baseColor, tip, 1)
			if near > 0.6 {
				look.Shade = sixfold.Bright
			}
			p.Solid(coreDepth, look, at, 0.85+(tipSize-0.85)*near, p.light.Tips)
		}
	}
}

// run draws a part of a line, which becomes darker toward the edge of the canvas. It
// leaves out what a magnet or a cable covers.
func (p *picture) run(ink func(color, radius int, gain float64) sixfold.Ink, section, channel, from, to int) {
	for from < to {
		next := min(to, (from/pieceLength+1)*pieceLength)
		var path []sixfold.Point
		for r := from; r <= next; r++ {
			at := sixfold.Channel(section, channel, r)
			if p.covered(at, 0) {
				p.Line(lineDepth, ink(baseColor, from, 1), path, 1, p.light.Lines)
				path = nil
				continue
			}
			path = append(path, at)
		}
		p.Line(lineDepth, ink(baseColor, from, 1), path, 1, p.light.Lines)
		from = next
	}
}

func (p *picture) emitter(s shell, at sixfold.Point, ink sixfold.Ink, dead bool) {
	if !p.Visible(at) {
		return
	}
	p.emitters++
	if dead {
		p.Outline(lineDepth, ink, at, s.size, p.light.Emitters)
		return
	}
	if s.style == solidEmitter {
		p.Solid(coreDepth, ink, at, s.size, p.light.Emitters)
		return
	}
	p.Outline(lineDepth, ink, at, s.size, p.light.Emitters)
	if s.style != hollowEmitter {
		p.Solid(coreDepth, ink, at, 0.42*s.size, p.light.Emitters)
	}
}

// magnet is one of the largest hexagons of the machine.
type magnet struct {
	at   sixfold.Point
	size float64
	// section is the section that holds the magnet, or the first one of the two
	// sections beside it.
	section int
}

// covered reports whether a hexagon of the given size around at would touch a magnet or a
// cable.
func (p *picture) covered(at sixfold.Point, size float64) bool {
	for _, m := range p.magnets {
		if sixfold.Apart(at, m.at) < (m.size+size)/2+0.3 {
			return true
		}
	}
	// Only the lattice points this close to at can be near enough.
	reach := (cableWidth+size)/2 + 0.3
	columns, rows := int(reach/0.75)+1, int(reach/0.43)+1
	for column := -columns; column <= columns && len(p.cableCells) > 0; column++ {
		for row := -rows; row <= rows; row++ {
			q := at.Add(sixfold.Point{Column: column, Row: row})
			if p.cableCells[q] && sixfold.Apart(at, q) < reach {
				return true
			}
		}
	}
	return false
}

// placeMagnets chooses the places of the magnets and of their cables.
func (p *picture) placeMagnets(ctx context.Context) {
	rng := stageRand(*p.o.Seed, stageMagnets)
	place := []string{MagnetsSides, MagnetsCorners, MagnetsNone}[rng.Intn(3)]
	size, distance := within(rng, 12, 21)*p.unit, float64(p.gap)+within(rng, 16, 32)*p.unit
	if p.o.Magnets != MagnetsAuto {
		place = p.o.Magnets
	}
	if place == MagnetsNone {
		return
	}
	at := func(section int, distance float64) sixfold.Point {
		if place == MagnetsCorners {
			// Two steps between the directions of two sections lead 1.5 pitches outward.
			step := sixfold.Directions[section].Add(sixfold.Directions[(section+1)%Sections])
			return step.Times(int(distance / 1.5))
		}
		return sixfold.Directions[section].Times(int(distance))
	}
	// The magnets move toward the middle until they are on the canvas, and they become
	// smaller if they would then reach into the opening.
	onCanvas := func(distance float64) bool {
		for section := range Sections {
			if !p.o.inside(at(section, distance), (size*0.58+1)*p.o.Pitch) {
				return false
			}
		}
		return true
	}
	for distance > float64(p.gap) && !onCanvas(distance) {
		distance--
	}
	size = min(size, 2*(at(0, distance).Radius()-float64(p.gap)-1.5))
	if size < 5 {
		if p.o.Magnets != MagnetsAuto {
			genopts.Notify(ctx, "There was no room for magnets beside the opening.")
		}
		return
	}
	for section := range Sections {
		p.magnets = append(p.magnets, magnet{at(section, distance), size, section})
	}
	if p.o.Cables {
		for _, m := range p.magnets {
			if cable := p.cable(m, place == MagnetsCorners); cable != nil {
				p.cables = append(p.cables, cable)
				for _, q := range cable {
					p.cableCells[q] = true
				}
			}
		}
	}
}

// cable returns the path of a cable from a magnet to the edge of the canvas, or nil if the
// magnet has none. The cables of a picture are mirror images of each other, so that they
// never turn around the middle.
func (p *picture) cable(m magnet, corner bool) []sixfold.Point {
	if m.at.Row == 0 {
		return nil
	}
	// The path is that of the magnet at the top right.
	first, far := int(m.size/2)+int(14*p.unit), 2*p.reach
	legs := []sixfold.Leg{{Direction: 0, Steps: first}, {Direction: 1, Steps: far}}
	if m.at.Column == 0 {
		legs = []sixfold.Leg{{Direction: 0, Steps: far}}
	} else if !corner {
		legs = []sixfold.Leg{{Direction: 1, Steps: first}, {Direction: 0, Steps: far}}
	}
	path := sixfold.Walk(sixfold.Point{Column: max(m.at.Column, -m.at.Column), Row: min(m.at.Row, -m.at.Row)}, legs...)
	for i, q := range path {
		if m.at.Column < 0 {
			q.Column = -q.Column
		}
		if m.at.Row > 0 {
			q.Row = -q.Row
		}
		path[i] = q
		if !p.Visible(q) {
			path = path[:i]
			break
		}
	}
	if len(path) < int(m.size/2)+5 {
		return nil
	}
	return path
}

func (p *picture) drawMagnets() {
	for _, cable := range p.cables {
		p.Line(lineDepth, sixfold.Ink{Color: secondColor, Shade: sixfold.Dim}, cable, 3, p.light.Cables)
	}
	for _, m := range p.magnets {
		p.Outline(lineDepth, sixfold.Ink{Color: secondColor, Shade: sixfold.Lit}, m.at, m.size, p.light.Magnets)
		p.Outline(coreDepth, sixfold.Ink{Color: secondColor, Shade: sixfold.Dim}, m.at, 0.72*m.size, p.light.Magnets)
		if !p.damaged[m.section] {
			p.Solid(coreDepth, sixfold.Ink{Color: secondColor, Shade: sixfold.Lit}, m.at, 0.3*m.size, p.light.Magnets)
		}
	}
}

// rings draws large, faint hexagons around the opening.
func (p *picture) rings() {
	rng := stageRand(*p.o.Seed, stageRings)
	p.Ring(ringDepth, sixfold.Ink{Color: baseColor, Shade: sixfold.Faint}, float64(p.gap)-2, p.light.Lines)
	r := float64(p.gap) + within(rng, 4, 12)*p.unit
	for range 3 {
		if r < float64(p.reach) {
			p.Ring(ringDepth, sixfold.Ink{Color: baseColor, Shade: sixfold.ShadeFor(0.12 + 0.4*p.strength(int(r)))}, r, p.light.Lines)
		}
		r += within(rng, 12, 34) * p.unit
	}
}
