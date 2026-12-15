package terrain

import (
	"math"
	"math/rand"
)

// Perlin is Ken Perlin's improved gradient noise in two dimensions. It assigns
// a pseudo-random gradient to every integer lattice point and blends the four
// gradients around a point with a smooth curve, so the noise is continuous and
// has no visible grid.
type Perlin struct {
	// perm holds a random permutation of 0..255, stored twice so that
	// perm[i+1] never needs a wrap-around check.
	perm [512]int
}

// NewPerlin returns noise with a random permutation that rng chooses.
func NewPerlin(rng *rand.Rand) *Perlin {
	p := &Perlin{}
	for i, v := range rng.Perm(256) {
		p.perm[i] = v
		p.perm[i+256] = v
	}
	return p
}

// gradients holds eight unit vectors, 45 degrees apart.
var gradients = [8][2]float64{
	{1, 0}, {math.Sqrt2 / 2, math.Sqrt2 / 2}, {0, 1}, {-math.Sqrt2 / 2, math.Sqrt2 / 2},
	{-1, 0}, {-math.Sqrt2 / 2, -math.Sqrt2 / 2}, {0, -1}, {math.Sqrt2 / 2, -math.Sqrt2 / 2},
}

// fade is Perlin's smootherstep curve 6t^5 - 15t^4 + 10t^3.
func fade(t float64) float64 { return t * t * t * (t*(t*6-15) + 10) }

func lerp(a, b, t float64) float64 { return a + t*(b-a) }

// gradient returns the dot product of the offset (x, y) with the gradient
// that hash selects.
func gradient(hash int, x, y float64) float64 {
	g := gradients[hash%8]
	return x*g[0] + y*g[1]
}

// at returns the noise at (x, y), roughly in the range -1 to 1.
func (p *Perlin) at(x, y float64) float64 {
	xf, yf := math.Floor(x), math.Floor(y)
	xi, yi := int(xf)&255, int(yf)&255
	x, y = x-xf, y-yf
	u, v := fade(x), fade(y)
	aa := p.perm[p.perm[xi]+yi]
	ab := p.perm[p.perm[xi]+yi+1]
	ba := p.perm[p.perm[xi+1]+yi]
	bb := p.perm[p.perm[xi+1]+yi+1]
	return lerp(
		lerp(gradient(aa, x, y), gradient(ba, x-1, y), u),
		lerp(gradient(ab, x, y-1), gradient(bb, x-1, y-1), u),
		v,
	)
}

// Fbm sums octaves of noise. Each octave has twice the frequency and half the
// amplitude of the one before it, which gives the noise detail at every scale.
// The result is normalized to roughly -1 to 1.
func (p *Perlin) Fbm(x, y float64, octaves int) float64 {
	sum, amplitude, norm := 0.0, 1.0, 0.0
	for range octaves {
		sum += amplitude * p.at(x, y)
		norm += amplitude
		amplitude *= 0.5
		x, y = x*2, y*2
	}
	return sum / norm
}

// ridged sums octaves of 1 - |noise|, which turns the zero crossings of the
// noise into sharp crests. Each octave is weighted by the octave before it, so
// the detail gathers along the crests, as it does on real mountain ridges.
// The result is roughly 0 to 1.
func (p *Perlin) ridged(x, y float64, octaves int) float64 {
	sum, amplitude, norm, weight := 0.0, 1.0, 0.0, 1.0
	for range octaves {
		crest := 1 - math.Abs(p.at(x, y))
		crest *= crest
		sum += amplitude * crest * weight
		norm += amplitude
		weight = crest
		amplitude *= 0.5
		x, y = x*2, y*2
	}
	return sum / norm
}
