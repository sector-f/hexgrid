package screen

import (
	"image"
	"math"
	"math/bits"
	"math/cmplx"
	"math/rand/v2"
)

// Each use of random numbers has a stream of its own, so that a change to one
// does not change the others.
const (
	driftStream = iota + 1
	grimeStream
	markStream
	grainStream
	roundingStream
)

// clouds returns random clouds with values from 0 to 1, which are 0.5 on average.
// A higher roughness exponent gives smoother clouds.
func (s workspace) clouds(w, h int, exponent float64, rng *rand.Rand) *plane {
	// The clouds are a sum of waves with random phases, whose size falls with
	// their frequency. The waves cover a square of n by n samples.
	side := max(w, h)
	n := 1 << bits.Len(uint(max(side, 64)-1)/2)
	lowest := float64(side) / float64(min(w, h))
	waves := make([]complex128, n*n)
	for i := range waves {
		waves[i] = complex(rng.NormFloat64(), rng.NormFloat64())
	}
	s.rows(n, func() func(int) {
		return func(y int) {
			for x := range n {
				frequency := math.Hypot(float64(min(x, n-x)), float64(min(y, n-y)))
				waves[y*n+x] *= complex(math.Pow(max(frequency, lowest), -exponent), 0)
			}
		}
	})
	for range 2 {
		s.rows(n, func() func(int) {
			return func(y int) { transform(waves[y*n : (y+1)*n]) }
		})
		for y := range n {
			for x := range y {
				waves[y*n+x], waves[x*n+y] = waves[x*n+y], waves[y*n+x]
			}
		}
	}

	p := newPlane(w, h)
	scale := float64(n) / float64(side)
	s.rows(h, func() func(int) {
		return func(y int) {
			at := (float64(y) + 0.5) * scale
			top, v := int(at), at-math.Floor(at)
			dst := p.row(y)
			for x := range dst {
				at := (float64(x) + 0.5) * scale
				left, u := int(at), at-math.Floor(at)
				value := func(x, y int) float64 { return real(waves[y%n*n+x%n]) }
				dst[x] = float32((1-v)*((1-u)*value(left, top)+u*value(left+1, top)) +
					v*((1-u)*value(left, top+1)+u*value(left+1, top+1)))
			}
		}
	})
	var sum, squares float64
	for _, v := range p.pix {
		sum += float64(v)
	}
	mean := sum / float64(len(p.pix))
	for _, v := range p.pix {
		squares += (float64(v) - mean) * (float64(v) - mean)
	}
	deviation := math.Sqrt(squares / float64(len(p.pix)))
	s.rows(h, func() func(int) {
		return func(y int) {
			for x, v := range p.row(y) {
				p.row(y)[x] = float32(1 / (1 + math.Exp(-1.7*(float64(v)-mean)/max(deviation, 1e-300))))
			}
		}
	})
	return p
}

// transform replaces a with its discrete Fourier transform. The length of a must
// be a power of two.
func transform(a []complex128) {
	n := len(a)
	shift := bits.UintSize - bits.Len(uint(n-1))
	for i := range a {
		if j := int(bits.Reverse(uint(i)) >> shift); i < j {
			a[i], a[j] = a[j], a[i]
		}
	}
	for size := 2; size <= n; size *= 2 {
		step := cmplx.Rect(1, -2*math.Pi/float64(size))
		for low := 0; low < n; low += size {
			turn := complex(1, 0)
			for i := low; i < low+size/2; i++ {
				even, odd := a[i], turn*a[i+size/2]
				a[i], a[i+size/2] = even+odd, even-odd
				turn *= step
			}
		}
	}
}

// marks draws the hairlines and the specks on the glass. The values are from 0 to
// 255. scale is the size of a pixel at 300 DPI, in pixels. The glass has the size whole,
// and the result holds only an area of it.
func marks(whole image.Point, area image.Rectangle, scale float64, rng *rand.Rand) []uint8 {
	pix := make([]uint8, area.Dx()*area.Dy())
	w, h := whole.X, whole.Y
	between := func(low, high float64) float64 { return low + (high-low)*rng.Float64() }
	for range 16 {
		x, y := between(0, float64(w)), between(0, float64(h))
		angle, bend := 0.6+0.5*rng.NormFloat64(), 0.0006/scale*rng.NormFloat64()
		length, shade := between(120, 520)*scale, between(70, 190)
		const steps = 24
		at := func(i int) (float64, float64) {
			t := length * float64(i) / steps
			sin, cos := math.Sincos(angle + bend*t)
			return x + cos*t, y + sin*t
		}
		for i := range steps {
			x1, y1 := at(i)
			x2, y2 := at(i + 1)
			stroke(pix, area, x1, y1, x2, y2, scale, shade)
		}
	}
	for range 420 {
		x, y := between(0, float64(w)), between(0, float64(h))
		stroke(pix, area, x, y, x, y, between(0.8, 2.8)*scale, between(60, 220))
	}
	return pix
}

// stroke draws a line with round ends and smooth edges. pix holds the pixels of area.
func stroke(pix []uint8, area image.Rectangle, x1, y1, x2, y2, radius, shade float64) {
	dx, dy := x2-x1, y2-y1
	length := dx*dx + dy*dy
	for y := max(int(min(y1, y2)-radius-1), area.Min.Y); y <= min(int(max(y1, y2)+radius+1), area.Max.Y-1); y++ {
		for x := max(int(min(x1, x2)-radius-1), area.Min.X); x <= min(int(max(x1, x2)+radius+1), area.Max.X-1); x++ {
			px, py := float64(x)+0.5-x1, float64(y)+0.5-y1
			t := 0.0
			if length > 0 {
				t = min(max((px*dx+py*dy)/length, 0), 1)
			}
			cover := min(max(radius+0.5-math.Hypot(px-t*dx, py-t*dy), 0), 1, 2*radius)
			i := (y-area.Min.Y)*area.Dx() + x - area.Min.X
			pix[i] = max(pix[i], uint8(cover*shade))
		}
	}
}
