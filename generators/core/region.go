package core

import (
	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/internal/latticepath"
)

const sqrt3 = 1.7320508075688772935

type pos = hexgrid.GridPosition

func times(p pos, n int) pos { return pos{Q: p.Q * n, R: p.R * n} }

// region is a convex shape whose sides follow the lattice, so all its corners have
// 120 degrees, except where a side has the length 0. A position belongs to the
// region if each of its three coordinates Q, R, and -Q-R lies within the bounds.
type region struct{ low, high [3]int }

func coordinates(p pos) [3]int { return [3]int{p.Q, p.R, -p.Q - p.R} }

// tight moves the bounds that no position of the region reaches, so that each
// bound touches the region.
func (r region) tight() region {
	for range 2 {
		for i := range 3 {
			a, b := (i+1)%3, (i+2)%3
			r.high[i] = min(r.high[i], -r.low[a]-r.low[b])
			r.low[i] = max(r.low[i], -r.high[a]-r.high[b])
		}
	}
	return r
}

func (r region) empty() bool {
	for i := range 3 {
		if r.low[i] > r.high[i] {
			return true
		}
	}
	return false
}

// union returns the smallest region that contains both regions.
func (r region) union(other region) region {
	for i := range 3 {
		r.low[i] = min(r.low[i], other.low[i])
		r.high[i] = max(r.high[i], other.high[i])
	}
	return r.tight()
}

func (r region) add(p pos) region {
	for i, d := range coordinates(p) {
		r.low[i] += d
		r.high[i] += d
	}
	return r
}

// grow moves each side outward by n steps, or inward if n is negative.
func (r region) grow(n int) region {
	for i := range 3 {
		r.low[i] -= n
		r.high[i] += n
	}
	if n < 0 && !r.empty() {
		return r.tight()
	}
	return r
}

// turnPosition turns p around the origin by 60 degrees.
func turnPosition(p pos) pos { return pos{Q: -p.R, R: p.Q + p.R} }

// turn turns the region around the origin by 60 degrees, as turnPosition does.
func (r region) turn() region {
	return region{
		low:  [3]int{-r.high[1], -r.high[2], -r.high[0]},
		high: [3]int{-r.low[1], -r.low[2], -r.low[0]},
	}
}

// corner returns corner i, which is the farthest position in the direction
// latticepath.Direction(i).
func (r region) corner(i int) pos {
	q0, q1, r0, r1, s0, s1 := r.low[0], r.high[0], r.low[1], r.high[1], r.low[2], r.high[2]
	switch i % 6 {
	case 0:
		return pos{Q: q1, R: -q1 - s0}
	case 1:
		return pos{Q: -r1 - s0, R: r1}
	case 2:
		return pos{Q: q0, R: r1}
	case 3:
		return pos{Q: q0, R: -q0 - s1}
	case 4:
		return pos{Q: -r0 - s1, R: r0}
	default:
		return pos{Q: q1, R: r0}
	}
}

// depth returns the distance from p to the nearest side, and the number of that
// side. Side i runs from corner i to corner i+1. The distance is negative if p lies
// outside the region.
func (r region) depth(p pos) (distance, side int) {
	c := coordinates(p)
	for i, d := range [6]int{
		c[2] - r.low[2], r.high[1] - c[1], c[0] - r.low[0],
		r.high[2] - c[2], c[1] - r.low[1], r.high[0] - c[0],
	} {
		if i == 0 || d < distance {
			distance, side = d, i
		}
	}
	return distance, side
}

// cells returns the positions in the region in a fixed order.
func (r region) cells() []pos {
	var cells []pos
	for y := r.low[1]; y <= r.high[1]; y++ {
		for x := max(r.low[0], -y-r.high[2]); x <= min(r.high[0], -y-r.low[2]); x++ {
			cells = append(cells, pos{Q: x, R: y})
		}
	}
	return cells
}

// ring is the outline of a region. Its positions have the numbers from 0 to
// length-1, starting at corner 0.
type ring struct {
	corners [6]pos
	// start holds the number of each corner, and the last entry is the length.
	start [7]int
}

func (r region) ring() ring {
	var g ring
	for i := range 6 {
		g.corners[i] = r.corner(i)
		g.start[i+1] = g.start[i] + g.corners[i].DistanceTo(r.corner(i+1))
	}
	return g
}

func (g *ring) length() int { return g.start[6] }

// side returns the length of side i.
func (g *ring) side(i int) int { return g.start[i+1] - g.start[i] }

// at returns the position with the number n. Numbers outside the range count
// around the ring.
func (g *ring) at(n int) pos {
	n = wrap(n, g.length())
	i := 0
	for n >= g.start[i+1] {
		i++
	}
	return g.on(i, n-g.start[i])
}

// on returns the position on side i that is n steps from corner i.
func (g *ring) on(i, n int) pos {
	return g.corners[i].Add(times(latticepath.Direction((i+2)%6), n))
}

// loop returns the positions of the whole ring, and the first one again at the end.
func (g *ring) loop() []pos {
	path := make([]pos, 0, g.length()+1)
	for n := range g.length() + 1 {
		path = append(path, g.at(n))
	}
	return path
}

// wrap returns the remainder of a division that rounds down.
func wrap(a, n int) int { return (a%n + n) % n }

// floorDiv returns the quotient of a division that rounds down.
func floorDiv(a, n int) int { return (a - wrap(a, n)) / n }
