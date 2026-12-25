package breakout

import (
	"cmp"
	"math"
	"math/rand"
	"slices"

	"github.com/sector-f/hexgrid/geometry"
	"github.com/sector-f/hexgrid/internal/gridgeom"
	"github.com/sector-f/hexgrid/internal/latticepath"
)

// reach returns how many steps the branches grow from a chip, or 0 if they grow until
// they reach the edges.
func (o Options) reach() int {
	if o.Reach == 0 {
		return 0
	}
	const least = 6
	return max(least, int(o.Reach*min(o.Width, o.Height)/o.Pitch))
}

// limbs returns the positions that can have pads. It is nil if the branches can grow
// everywhere. Each branch gets a winding limb with a few spurs on both sides.
func (b *board) limbs(rng *rand.Rand) map[pos]bool {
	reach := b.o.reach()
	if reach == 0 {
		return nil
	}
	short := min(b.o.Width, b.o.Height) / b.o.Pitch
	near := map[pos]bool{}
	mark := func(p pos, w int) {
		for q := -w; q <= w; q++ {
			for r := max(-w, -q-w); r <= min(w, -q+w); r++ {
				near[p.Add(pos{Q: q, R: r})] = true
			}
		}
	}
	// The strips must be wide enough for a pad on each side of the trace.
	wide := max(2, (b.o.MinPadSpacing+b.o.MaxPadSpacing)/4)
	for _, c := range b.chips {
		for side := range sidesPerChip {
			p := c.center.Add(times(latticepath.Direction(side), c.size+1))
			if b.branch[b.index(p)] == 0 {
				continue
			}
			length := int(float64(reach) * (0.65 + 0.5*rng.Float64()))
			// A limb that is longer than the canvas has no larger gaps between its spurs.
			gap := max(1, min(length, int(1.15*short))/6)
			heading, hand := side, 1+4*rng.Intn(2)
			next := 3 + rng.Intn(gap)
			for i := range length {
				if i%5 == 4 {
					heading = (side + rng.Intn(3) + 5) % 6
				}
				p = p.Add(latticepath.Direction(heading))
				mark(p, wide)
				if i != next {
					continue
				}
				// The spurs become shorter toward the end of the limb.
				spur := p
				for range int(float64(length-i) * (0.3 + 0.35*rng.Float64())) {
					spur = spur.Add(latticepath.Direction((side + hand) % 6))
					mark(spur, wide)
				}
				hand = 6 - hand
				next = i + 3 + rng.Intn(gap)
			}
		}
	}
	return near
}

const (
	// stubLength is the number of steps from the first cell of a branch to its nearest
	// possible pad. placeChips leaves room for a stub on all sides of a chip.
	stubLength = 3
	// stubRoom is the smallest distance between two stubs.
	stubRoom = 2
)

// anchor gives each short branch a first trace, which runs straight ahead to a pad. No
// other trace exists yet, and the stubs of different branches cannot meet, so every
// branch gets one. anchor removes the surroundings of the traces from near, which holds
// the positions for the other pads.
func (b *board) anchor(near map[pos]bool, rng *rand.Rand) {
	// A straight trace that crosses the whole canvas would look out of place.
	reach := min(b.o.reach(), int(min(b.o.Width, b.o.Height)/b.o.Pitch))
	taken := map[pos]bool{}
	for i, c := range b.chips {
		for side := range sidesPerChip {
			d := latticepath.Direction(side)
			first := c.center.Add(times(d, c.size+1))
			ahead := max(stubLength, reach/5+rng.Intn(reach/4+1))
			if b.branch[b.index(first)] == 0 {
				continue
			}
			// A longer trace keeps away from the other ones and from the other chips.
			clear := func(p pos) bool {
				if !b.free(p) {
					return false
				}
				for j, other := range b.chips {
					if j != i && other.center.DistanceTo(p) <= other.size+1+stubLength+stubRoom {
						return false
					}
				}
				return !taken[p]
			}
			path := []pos{first}
			for n := 1; n <= ahead; n++ {
				p := first.Add(times(d, n))
				if n > stubLength && !clear(p) {
					break
				}
				path = append(path, p)
			}
			b.pads[b.index(path[len(path)-1])] = dot
			b.anchors = append(b.anchors, path)
			for _, p := range path {
				for q := -stubRoom; q <= stubRoom; q++ {
					for r := max(-stubRoom, -q-stubRoom); r <= min(stubRoom, -q+stubRoom); r++ {
						around := p.Add(pos{Q: q, R: r})
						taken[around] = true
						delete(near, around)
					}
				}
			}
		}
	}
}

// spread returns the cell for the next chip of a board with short branches. The first
// chip lies near the middle, and the others keep their distance from each other.
func (b *board) spread(rng *rand.Rand, fits func(c gridgeom.Cell) bool) (gridgeom.Cell, bool) {
	const (
		tries      = 400
		candidates = 8
		middle     = 0.22 // of the canvas, on each side of its center
	)
	best, farthest, found := gridgeom.Cell{}, -1, 0
	for range tries {
		c := b.cells[rng.Intn(len(b.cells))]
		if len(b.chips) == 0 {
			if math.Abs(c.Center.X-b.o.Width/2) < middle*b.o.Width && math.Abs(c.Center.Y-b.o.Height/2) < middle*b.o.Height && fits(c) {
				return c, true
			}
			continue
		}
		if !fits(c) {
			continue
		}
		nearest := math.MaxInt
		for _, other := range b.chips {
			nearest = min(nearest, other.center.DistanceTo(pos{Q: c.Q, R: c.R})-other.size)
		}
		if nearest > farthest {
			best, farthest = c, nearest
		}
		if found++; found == candidates {
			break
		}
	}
	return best, found > 0
}

// speck is a small hexagon in an empty part of the board.
type speck struct {
	at pos
	// scale is its radius as a fraction of the pitch.
	scale, light float64
}

// specks returns the scattered hexagons.
func (b *board) specks(rng *rand.Rand) []speck {
	const (
		most  = 0.007 // the share of the cells
		clear = 2
	)
	var specks []speck
	taken := map[pos]bool{}
	for range int(most * b.o.Scatter * float64(len(b.cells))) {
		c := b.cells[rng.Intn(len(b.cells))]
		// The square makes most of them small.
		size := rng.Float64()
		s := speck{pos{Q: c.Q, R: c.R}, 0.32 + 0.5*size*size, between(rng, minScatterLight)}
		free := !slices.ContainsFunc(b.chips, func(c chip) bool { return c.center.DistanceTo(s.at) <= c.size+clear })
		for q := -clear; q <= clear && free; q++ {
			for r := max(-clear, -q-clear); r <= min(clear, -q+clear); r++ {
				p := s.at.Add(pos{Q: q, R: r})
				if taken[p] || b.contains(p) && (b.flow[b.index(p)] > 0 || b.pads[b.index(p)] != noPad) || b.onBracket(p) {
					free = false
				}
			}
		}
		if free {
			taken[s.at] = true
			specks = append(specks, s)
		}
	}
	slices.SortFunc(specks, func(x, y speck) int { return cmp.Or(cmp.Compare(x.at.R, y.at.R), cmp.Compare(x.at.Q, y.at.Q)) })
	return specks
}

// rings returns the distances from the center of the first chip to the sides of the
// rings, as fractions of the pitch.
func (b *board) rings() []float64 {
	o, c := b.o, b.chips[0]
	middle := gridgeom.PositionToPoint(c.center.Q, c.center.R, o.Width, o.Height, o.Pitch, o.Orientation)
	// The rings cover the canvas, so the last one lies just inside the farthest corner.
	far := 0.0
	for _, corner := range []geometry.Point{{}, {X: o.Width}, {Y: o.Height}, {X: o.Width, Y: o.Height}} {
		x, y := math.Abs(corner.X-middle.X)/o.Pitch, math.Abs(corner.Y-middle.Y)/o.Pitch
		if o.Orientation == "flat" {
			x, y = y, x
		}
		// This is the distance to the farthest side of a hexagon with vertical sides.
		far = max(far, x, x/2+y*math.Sqrt(3)/2)
	}
	var rings []float64
	inner := float64(c.size)
	for i := range o.RingCount {
		rings = append(rings, inner+(far-inner)*float64(i+1)/(float64(o.RingCount)+0.5))
	}
	return rings
}

// chipCell is a lit cell inside a chip.
type chipCell struct {
	at pos
	// scale is its radius as a fraction of the pitch.
	scale float64
	// heat is from 0 at the sides of the chip to 1 at its hottest place.
	heat, light float64
}

// chipCells returns the cells that fill a chip. The hottest place is near its center.
func (b *board) chipCells(c chip, rng *rand.Rand) []chipCell {
	step := 2
	if c.size < 5 {
		step = 1
	}
	hot := pos{Q: rng.Intn(c.size/3+1) - c.size/6, R: rng.Intn(c.size/3+1) - c.size/6}
	var cells []chipCell
	n := c.size / step
	// inside is how far the centers of the cells can be from the center of the chip.
	inside := chipScale(c.size)*math.Sqrt(3)/2 - 0.38*float64(step)
	for q := -n; q <= n; q++ {
		for r := max(-n, -q-n); r <= min(n, -q+n); r++ {
			off := pos{Q: q * step, R: r * step}
			light := between(rng, minCellLight)
			// The cells form a hexagon whose corners would touch the outline, whose sides
			// lie between the directions of the lattice.
			if sideDistance(off) > inside {
				continue
			}
			away := math.Hypot(float64(off.Q-hot.Q)+float64(off.R-hot.R)/2, float64(off.R-hot.R)*math.Sqrt(3)/2) / float64(c.size)
			heat := max(0, 1-away/0.95)
			cells = append(cells, chipCell{c.center.Add(off), float64(step) * (0.26 + 0.22*min(1, 1.5*heat)), heat, light})
		}
	}
	return cells
}

// sideDistance returns the distance from the center of a component to the side that
// passes p, in steps, if p is the offset from the center.
func sideDistance(p pos) float64 {
	q, r := float64(p.Q), float64(p.R)
	return max(math.Abs(q+r/2), math.Abs(r+q/2), math.Abs((q-r)/2))
}
