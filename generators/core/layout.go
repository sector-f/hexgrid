package core

import (
	"cmp"
	"math"
	"math/rand"

	"github.com/sector-f/hexgrid/internal/gridgeom"
)

// pinOffset is the distance from the hull of the core to its pins. The border of
// the core fits between them.
const pinOffset = 3

// rimOffset is the distance from the outer pads to the rim.
const rimOffset = 2

// layout is the size and the place of a core.
type layout struct {
	parts []region
	hull  region
	// shift is the position on the canvas of the origin of the parts.
	shift pos
	// reach is the distance from the hull to the outermost pads of an emblem, or to
	// the farthest corner of a page.
	reach int
}

func (o Options) center(p pos) (x, y float64) {
	c := gridgeom.PositionToPoint(p.Q, p.R, o.Width, o.Height, o.Pitch, o.Orientation)
	return c.X, c.Y
}

// inside reports whether a position is at least margin inches from every edge of
// the canvas.
func (o Options) inside(p pos, margin float64) bool {
	c := gridgeom.PositionToPoint(p.Q, p.R, o.Width, o.Height, o.Pitch, o.Orientation)
	return o.Outline().Contains(c, o.Width, o.Height, margin)
}

// contains reports whether every corner of a region is on the canvas.
func (o Options) contains(r region, margin float64) bool {
	for i := range 6 {
		if !o.inside(r.corner(i), margin) {
			return false
		}
	}
	return true
}

// smallestCore is the smallest size of any core, in lattice steps.
const smallestCore = 4

// emblem returns the largest layout that fits on the canvas for a shape in any of
// its rotations. The share is the size of the core as a share of the whole emblem.
// The function returns nil if no layout fits.
func (o Options) emblem(s shape, share float64, rimmed bool) *layout {
	margin := 1.2 * o.Pitch
	extra := 0
	if rimmed {
		extra = rimOffset + 1
	}
	// The shape in the middle of the canvas can be too wide for an outline that
	// becomes narrower, so the search also moves it up and down.
	rows := int(o.Height / o.Pitch / 5)
	most := int(max(o.Width, o.Height) / o.Pitch)
	smallest := s.smallest()
	for radius := most; ; radius-- {
		size := max(smallest, int(math.Round(share*float64(radius))))
		reach := radius - size
		if reach < pinOffset+4 {
			return nil
		}
		for turn := range 6 {
			turned := s
			turned.turns = s.turns + turn
			parts := turned.parts(size)
			l := &layout{parts: parts, hull: hull(parts), reach: reach}
			outer := l.hull.grow(reach + extra)
			x, y := o.middle(outer)
			for step := range 2*rows + 1 {
				dy := float64((step+1)/2*(1-2*(step%2))) * o.Pitch
				l.shift = o.nearest(o.Width/2-x, o.Height/2-y+dy)
				if o.contains(outer.add(l.shift), margin) {
					return l
				}
			}
		}
	}
}

// middle returns the middle of the box around a region, measured from the origin.
func (o Options) middle(r region) (x, y float64) {
	x0, y0 := o.center(pos{})
	minX, minY, maxX, maxY := math.Inf(1), math.Inf(1), math.Inf(-1), math.Inf(-1)
	for i := range 6 {
		cx, cy := o.center(r.corner(i))
		minX, maxX, minY, maxY = min(minX, cx), max(maxX, cx), min(minY, cy), max(maxY, cy)
	}
	return (minX+maxX)/2 - x0, (minY+maxY)/2 - y0
}

// nearest returns the position closest to a point on the canvas.
func (o Options) nearest(x, y float64) pos {
	x0, y0 := o.center(pos{})
	ax, ay := o.center(pos{Q: 1})
	bx, by := o.center(pos{R: 1})
	ax, ay, bx, by = ax-x0, ay-y0, bx-x0, by-y0
	dx, dy := x-x0, y-y0
	det := ax*by - ay*bx
	guess := pos{Q: int(math.Round((dx*by - dy*bx) / det)), R: int(math.Round((ax*dy - ay*dx) / det))}
	best, bestDistance := guess, math.Inf(1)
	for q := -1; q <= 1; q++ {
		for r := -1; r <= 1; r++ {
			p := guess.Add(pos{Q: q, R: r})
			px, py := o.center(p)
			if distance := math.Hypot(px-x, py-y); distance < bestDistance {
				best, bestDistance = p, distance
			}
		}
	}
	return best
}

// page returns a layout with the core at a random place on the canvas. It returns
// nil if the canvas is too small.
func (o Options) page(s shape, share float64, rng *rand.Rand) *layout {
	short := min(o.Width, o.Height, cmp.Or(o.TopWidth, o.Width), cmp.Or(o.BottomWidth, o.Width))
	smallest := s.smallest()
	for size := max(smallest, int(math.Round(share*short/o.Pitch/2*1.15))); size >= smallest; size-- {
		parts := s.parts(size)
		l := &layout{parts: parts, hull: hull(parts)}
		x, y := o.middle(l.hull)
		best := -1.0
		// Most cores lie away from the middle.
		const tries = 40
		enough := 0.1 + 0.25*rng.Float64()
		for range tries {
			cx, cy := rng.Float64(), rng.Float64()
			shift := o.nearest(cx*o.Width-x, cy*o.Height-y)
			if !o.contains(l.hull.grow(pinOffset+3).add(shift), 0) {
				continue
			}
			if distance := math.Hypot(cx-0.5, cy-0.5); distance > best {
				best, l.shift = distance, shift
			}
			if best > enough {
				break
			}
		}
		if best < 0 {
			continue
		}
		for _, c := range gridgeom.Cells(o.Width, o.Height, o.Pitch, o.Orientation, 0, o.Outline()) {
			depth, _ := l.hull.depth(pos{Q: c.Q, R: c.R}.Sub(l.shift))
			l.reach = max(l.reach, -depth)
		}
		return l
	}
	return nil
}
