package core

import (
	"math"
	"math/rand"

	"github.com/sector-f/hexgrid"
)

// noise is a sum of random plane waves, with values around 0 that rarely exceed 1.
type noise struct {
	waves [5][3]float64
	// times is how often the noise repeats around the origin.
	times int
}

// newNoise returns noise whose hills are smaller than an area of the given size.
func newNoise(rng *rand.Rand, size float64, times int) noise {
	n := noise{times: times}
	for i := range n.waves {
		n.waves[i] = [3]float64{rng.NormFloat64() * 4.5 / size, rng.NormFloat64() * 4.5 / size, 2 * math.Pi * rng.Float64()}
	}
	return n
}

func (n noise) at(p pos) float64 {
	sum := 0.0
	for range n.times {
		x, y := float64(p.Q)+float64(p.R)/2, float64(p.R)*sqrt3/2
		for _, w := range n.waves {
			sum += math.Sin(w[0]*x + w[1]*y + w[2])
		}
		for range 6 / n.times {
			p = turnPosition(p)
		}
	}
	// The sum of more waves grows with the root of their number.
	return sum / float64(len(n.waves)) / math.Sqrt(float64(n.times))
}

// The heights of the noise above which a part has the base color and the accent
// color.
const (
	warm = 0
	hot  = 0.4
)

// layerAt returns the layer for a height of the noise.
func layerAt(height float64) int {
	switch {
	case height > hot:
		return accentLayer
	case height > warm:
		return baseLayer
	}
	return dimLayer
}

// The radii of the components in the patterns, as fractions of the pitch.
const (
	// fullDot is the radius of a dot that almost touches its neighbors.
	fullDot  = 0.48
	smallDot = 0.13
	cellSize = 0.45
	// bigPart is the radius of the components of FillParts, which stand on every
	// third position.
	bigPart = 0.84
)

// cell puts a component into the core.
func (d *drawing) cell(layer int, p pos, style hexgrid.ComponentStyle, scale float64) {
	d.component(layer, p, style, scale, d.light.cell(layer))
}

// fill draws a pattern into one part of the core.
func (d *drawing) fill(kind string, r region, n noise, rng *rand.Rand) {
	cells := r.cells()
	deepest := 0
	for _, p := range cells {
		depth, _ := r.depth(p)
		deepest = max(deepest, depth)
	}
	dot := func(layer int, p pos, size float64) {
		d.cell(layer, p, hexgrid.ComponentStyleFilled, max(smallDot, min(fullDot, size)))
	}
	switch kind {
	case FillHalftone:
		for _, p := range cells {
			height := n.at(p)
			dot(layerAt(height), p, 0.28+0.36*height)
		}
	case FillHoneycomb:
		for _, p := range cells {
			if height := n.at(p); height > 0.1 {
				d.cell(layerAt(height), p, hexgrid.ComponentStyleFilled, cellSize)
			} else {
				d.cell(dimLayer, p, hexgrid.ComponentStyleSingle, cellSize)
			}
		}
	case FillParts:
		for _, p := range cells {
			if depth, _ := r.depth(p); depth < 1 || wrap(p.Q-p.R, 3) != 0 {
				continue
			}
			height, style := n.at(p), hexgrid.ComponentStyleSingle
			switch {
			case height > 0.3:
				style = hexgrid.ComponentStyleFilled
			case height > 0:
				style = hexgrid.ComponentStyleDouble
			}
			d.cell(layerAt(height), p, style, bigPart)
		}
	case FillRings:
		step := 2 + rng.Intn(2)
		grows := rng.Intn(2) == 0
		for _, p := range cells {
			depth, _ := r.depth(p)
			if depth%step != 0 {
				continue
			}
			share := float64(depth) / float64(max(1, deepest))
			if !grows {
				share = 1 - share
			}
			height := n.at(p)
			size := 0.16 + 0.3*share
			if height > warm {
				size += 0.08
			}
			dot(layerAt(height), p, size)
		}
	case FillSectors:
		d.fillSectors(r, cells, deepest, rng)
	case FillNested:
		d.fillNested(r, deepest, rng)
	case FillMeters:
		d.fillMeters(r, cells, rng)
	}
}

// fillSectors divides a region into the areas next to each side. Each area has
// stripes of dots that grow and shrink again.
func (d *drawing) fillSectors(r region, cells []pos, deepest int, rng *rand.Rand) {
	stripe := 3 + rng.Intn(max(1, min(6, deepest-2)))
	pattern := rng.Intn(3)
	for _, p := range cells {
		depth, side := r.depth(p)
		lit := side%2 == 0
		switch pattern {
		case 1:
			lit = side%3 == 0
		case 2:
			// The rings of stripes change their color from one area to the next.
			lit = (side+depth/stripe)%2 == 0
		}
		size := float64(depth%stripe) / float64(stripe-1)
		if lit {
			size = 1 - size
		}
		layer := dimLayer
		if lit {
			layer = baseLayer
			if depth >= deepest-1 || depth/stripe == 1 && pattern != 2 {
				layer = accentLayer
			}
		}
		d.cell(layer, p, hexgrid.ComponentStyleFilled, 0.17+0.3*size)
	}
}

// fillNested draws lines and rows of dots that follow the outline of a region, and
// dots that grow toward its center.
func (d *drawing) fillNested(r region, deepest int, rng *rand.Rand) {
	depth := 0
	for depth < deepest*3/5 {
		inner := r.grow(-depth)
		if inner.empty() {
			break
		}
		g := inner.ring()
		if rng.Intn(3) == 0 && depth > 0 {
			for i := range g.length() {
				if p := g.at(i); i%2 == 0 {
					d.cell(baseLayer, p, hexgrid.ComponentStyleFilled, 0.34)
				}
			}
		} else {
			layer := []int{baseLayer, baseLayer, dimLayer, accentLayer}[rng.Intn(4)]
			d.loop(layer, g, d.light.core(layer))
		}
		depth += 1 + rng.Intn(max(2, deepest/4))
	}
	inner := r.grow(-depth - 1)
	if inner.empty() {
		return
	}
	left := max(1, deepest-depth-1)
	for _, p := range inner.cells() {
		at, _ := inner.depth(p)
		share := float64(at) / float64(left)
		layer := baseLayer
		if share > 0.35 {
			layer = accentLayer
		}
		d.cell(layer, p, hexgrid.ComponentStyleFilled, 0.16+0.32*min(1, share))
	}
}

// fillMeters draws rows of dots. Each row is filled to its own level.
func (d *drawing) fillMeters(r region, cells []pos, rng *rand.Rand) {
	axis := rng.Intn(3)
	along := (axis + 1) % 3
	step := 1 + rng.Intn(2)
	level := map[int]float64{}
	current := rng.Float64()
	for i := r.low[axis]; i <= r.high[axis]; i++ {
		// Neighboring rows have similar levels, so that they form a curve.
		current = min(0.95, max(0.05, current+0.22*rng.NormFloat64()))
		level[i] = current
	}
	for _, p := range cells {
		c := coordinates(p)
		if (c[axis]-r.low[axis])%step != 0 {
			continue
		}
		// The ends of the row.
		third := (axis + 2) % 3
		low := max(r.low[along], -c[axis]-r.high[third])
		high := min(r.high[along], -c[axis]-r.low[third])
		share := (float64(c[along]-low) + 0.5) / float64(high-low+1)
		full := level[c[axis]]
		switch {
		case share > full:
			d.cell(dimLayer, p, hexgrid.ComponentStyleFilled, 0.17)
		case share > full-0.18:
			d.cell(accentLayer, p, hexgrid.ComponentStyleFilled, 0.45)
		default:
			d.cell(baseLayer, p, hexgrid.ComponentStyleFilled, 0.4)
		}
	}
}
