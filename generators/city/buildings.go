package city

import (
	"math/rand"
)

// wallStyle selects what covers the walls of a building on one side.
type wallStyle int

const (
	// bareWall has only a band near its top.
	bareWall wallStyle = iota
	// floorWall has horizontal traces.
	floorWall
	// ribWall has vertical traces.
	ribWall
	// windowWall has scattered windows.
	windowWall
	// gridWall has regular rows of windows.
	gridWall
)

// building describes how a building looks. The model holds its shape.
type building struct {
	kind kind
	// height is the height that the building was planned with, in lattice steps.
	height int
	// left and right are the styles of the two visible sides.
	left, right wallStyle
	// gap is the distance between the horizontal or vertical traces on a wall.
	gap int
	// density scales the number of windows, and one window in lit is filled.
	density float64
	lit     int
	// powered buildings have a riser, and the accent color marks their region.
	powered bool
}

// build fills a district with buildings.
func (p *plan) build(d district, rng *rand.Rand) {
	if d.kind == park {
		return
	}
	o := p.o
	lots := p.lots(d, rng)
	span := float64(o.MaxHeight - o.MinHeight)
	// The buildings of a housing or data district have similar heights.
	common := rng.Float64()
	for i, l := range lots {
		b := building{kind: d.kind, gap: 2 + rng.Intn(2), density: 0.6 + 0.7*rng.Float64(), lit: 3 + rng.Intn(4)}
		id := len(p.buildings)
		var part float64
		switch d.kind {
		case downtown:
			part = 0.1 + 0.5*rng.Float64()
			if i == 0 {
				part = 0.8 + 0.2*rng.Float64()
			}
			b.left, b.right = floorWall, windowWall
			switch rng.Intn(4) {
			case 0:
				b.left = ribWall
			case 1:
				b.left, b.right = windowWall, floorWall
			}
			b.powered = i == 0 || rng.Intn(4) == 0
		case housing:
			part = 0.1 + 0.3*common + 0.05*rng.Float64()
			b.left, b.right = gridWall, gridWall
			b.density = 1.1 + 0.3*rng.Float64()
		case industrial:
			part = 0.15 * rng.Float64()
			b.left, b.right = bareWall, bareWall
			b.gap = 3
		case data:
			part = 0.05 + 0.1*common
			b.left, b.right, b.gap = ribWall, ribWall, 2
			b.powered = true
		}
		b.height = o.MinHeight + int(part*span+0.5)
		if d.kind == downtown {
			b.height = min(b.height, max(o.MinHeight, 5*min(l.dx, l.dy)))
		}
		b.height = max(1, min(b.height, p.room+(l.x+l.y)/2-groundLevel-3))
		p.buildings = append(p.buildings, b)
		switch d.kind {
		case downtown:
			p.raiseTower(l, b.height, id, rng)
		case housing:
			p.raiseHousing(l, b.height, id, rng)
		case industrial:
			p.raiseHall(l, b.height, id, rng)
		case data:
			p.raiseRacks(l, b.height, id)
		}
	}
}

func (p *plan) raiseTower(l rect, h, id int, rng *rand.Rand) {
	m, z := p.model, groundLevel
	large := min(l.dx, l.dy) >= 7 && h > 12
	switch shape := rng.Intn(6); {
	case shape == 0 && large: // two towers with bridges
		m.fill(l, z, 3, id)
		half := l.dx/2 - 1
		m.fill(rect{l.x, l.y, half, l.dy}, z, h, id)
		m.fill(rect{l.x + l.dx - half, l.y, half, l.dy}, z, h-between(rng, 2, 6), id)
		for k := z + between(rng, 6, 9); k < h-5; k += between(rng, 7, 10) {
			m.fill(rect{l.x, l.y + 1, l.dx, l.dy - 2}, k, 3, id)
		}
	case shape == 1 && large: // a gate
		m.fill(l, z, h, id)
		opening := rect{l.x + 2, l.y, l.dx - 4, l.dy}
		if rng.Intn(2) == 0 {
			opening = rect{l.x, l.y + 2, l.dx, l.dy - 4}
		}
		m.fill(opening, z, h*between(rng, 4, 6)/10, -1)
	case shape == 2: // a slab with a penthouse
		m.fill(l, z, h, id)
		if inner := l.inset(1); min(inner.dx, inner.dy) > 2 {
			m.fill(rect{inner.x, inner.y, between(rng, 2, inner.dx), between(rng, 2, inner.dy)}, z+h, 2, id)
		}
	default: // setbacks
		for h > 0 && min(l.dx, l.dy) > 2 {
			step := min(h, max(3, between(rng, h/3, h*3/4)))
			m.fill(l, z, step, id)
			z, h = z+step, h-step
			switch rng.Intn(4) {
			case 0:
				k := between(rng, 1, 2)
				l = rect{l.x + k, l.y, l.dx - k, l.dy}
			case 1:
				k := between(rng, 1, 2)
				l = rect{l.x, l.y + k, l.dx, l.dy - k}
			case 2:
				l = l.inset(1)
			default:
				l.dx, l.dy = l.dx-1, l.dy-1
			}
		}
	}
}

func (p *plan) raiseHousing(l rect, h, id int, rng *rand.Rand) {
	m, z := p.model, groundLevel
	m.fill(l, z, h, id)
	if min(l.dx, l.dy) < 7 {
		return
	}
	switch rng.Intn(3) {
	case 0: // around a courtyard
		m.fill(l.inset(2), z+max(1, h/3), h, -1)
	case 1: // open to the front
		m.fill(rect{l.x + 3, l.y + 3, l.dx - 3, l.dy - 3}, z+min(h, 2), h, -1)
	default: // rows
		if l.dx > l.dy {
			for x := l.x + 3; x+3 < l.x+l.dx; x += 5 {
				m.fill(rect{x, l.y, 2, l.dy}, z+min(h, 2), h, -1)
			}
		} else {
			for y := l.y + 3; y+3 < l.y+l.dy; y += 5 {
				m.fill(rect{l.x, y, l.dx, 2}, z+min(h, 2), h, -1)
			}
		}
	}
}

func (p *plan) raiseHall(l rect, h, id int, rng *rand.Rand) {
	m, z := p.model, groundLevel
	// Part of the lot is a yard for tanks.
	if l.dx > 11 {
		l.dx -= 6
	} else if l.dy > 11 {
		l.dy -= 6
	}
	m.fill(l, z, h, id)
	switch rng.Intn(3) {
	case 0: // ridges on the roof
		if l.dx > l.dy {
			for x := l.x + 1; x+1 < l.x+l.dx; x += 3 {
				m.fill(rect{x, l.y, 1, l.dy}, z+h, 1, id)
			}
		} else {
			for y := l.y + 1; y+1 < l.y+l.dy; y += 3 {
				m.fill(rect{l.x, y, l.dx, 1}, z+h, 1, id)
			}
		}
	case 1: // chimneys in a corner
		room := p.room + (l.x+l.y)/2 - groundLevel - h - 3
		top := min(room, 3+int(0.45*float64(p.o.MaxHeight)*(0.5+0.5*rng.Float64())))
		if top > 0 {
			m.fill(rect{l.x + 1, l.y + 1, 2, 2}, z+h, top, id)
			if l.dx > 7 {
				m.fill(rect{l.x + 5, l.y + 1, 2, 2}, z+h, max(1, top-3), id)
			}
		}
	}
}

func (p *plan) raiseRacks(l rect, h, id int) {
	for x := l.x; x+3 <= l.x+l.dx; x += 5 {
		p.model.fill(rect{x, l.y, 3, l.dy}, groundLevel, h, id)
	}
}
