package screen

import (
	"image"
	"math"
	"math/cmplx"
	"math/rand/v2"
	"testing"
)

// noisePlane returns a plane of random values from 0 to 1.
func noisePlane(w, h int) *plane {
	rng := rand.New(rand.NewPCG(1, 2))
	p := newPlane(w, h)
	for i := range p.pix {
		p.pix[i] = rng.Float32()
	}
	return p
}

// largestDifference compares the inner parts of two planes.
func largestDifference(a, b *plane, margin int) float64 {
	worst := 0.0
	for y := margin; y < a.h-margin; y++ {
		for x := margin; x < a.w-margin; x++ {
			worst = max(worst, math.Abs(float64(a.row(y)[x]-b.row(y)[x])))
		}
	}
	return worst
}

// TestGauss compares the blur of one bright pixel with the formula.
func TestGauss(t *testing.T) {
	s := workspace{ctx: t.Context()}
	const size, sigma = 41, 2.5
	p := newPlane(size, size)
	p.row(size / 2)[size/2] = 1
	s.gauss(p, newPlane(size, size), sigma)
	for y := range size {
		for x := range size {
			dx, dy := float64(x-size/2), float64(y-size/2)
			want := math.Exp(-(dx*dx+dy*dy)/(2*sigma*sigma)) / (2 * math.Pi * sigma * sigma)
			if got := float64(p.row(y)[x]); math.Abs(got-want) > 2e-4 {
				t.Fatalf("pixel (%d, %d) = %g, want %g", x, y, got, want)
			}
		}
	}
}

// TestBlursKeepEvenPictures checks that neither the edges of a picture nor sizes
// that are not a multiple of the block size change its brightness.
func TestBlursKeepEvenPictures(t *testing.T) {
	s := workspace{ctx: t.Context()}
	even := newPlane(67, 45)
	for i := range even.pix {
		even.pix[i] = 0.5
	}
	for _, sigma := range []float64{0.1, 1, 7, 30, 200} {
		got := s.shrink(even.w, even.h, s.blur(even.w, even.h, enlarge(even, 1), sigma), 1)
		if d := largestDifference(got, even, 0); d > 1e-4 {
			t.Errorf("a blur of %g changes an even picture by %g", sigma, d)
		}
	}
}

// TestWideBlur checks that the blur at a smaller size matches the exact one, even
// for noise, which is the hardest picture to shrink.
func TestWideBlur(t *testing.T) {
	s := workspace{ctx: t.Context()}
	for _, sigma := range []float64{6, 8, 13, 27} {
		p := noisePlane(256, 192)
		got := s.shrink(p.w, p.h, s.blur(p.w, p.h, enlarge(p, 1), sigma), 1)
		s.gauss(p, newPlane(p.w, p.h), sigma)
		if d := largestDifference(got, p, 0); d > 0.006 {
			t.Errorf("a blur of %g differs from the exact blur by %g", sigma, d)
		}
	}
}

func TestZoom(t *testing.T) {
	s := workspace{ctx: t.Context()}
	p := newPlane(201, 101)
	// A straight ramp stays straight, so the result is easy to predict.
	for y := range p.h {
		for x := range p.w {
			p.row(y)[x] = float32(x + 2*y)
		}
	}
	s.zoom(p, newPlane(p.w, p.h), 0.9, image.Pt(p.w, p.h), image.Point{})
	for _, at := range [][2]int{{100, 50}, {20, 50}, {180, 50}, {100, 10}} {
		want := 200 + 0.9*float64(at[0]-100+2*(at[1]-50))
		if got := float64(p.row(at[1])[at[0]]); math.Abs(got-want) > 0.01 {
			t.Errorf("pixel %v = %g, want %g", at, got, want)
		}
	}
}

func TestTransform(t *testing.T) {
	rng := rand.New(rand.NewPCG(1, 2))
	a := make([]complex128, 16)
	for i := range a {
		a[i] = complex(rng.Float64(), rng.Float64())
	}
	want := make([]complex128, len(a))
	for k := range want {
		for i, v := range a {
			want[k] += v * cmplx.Rect(1, -2*math.Pi*float64(i*k)/float64(len(a)))
		}
	}
	transform(a)
	for k := range a {
		if cmplx.Abs(a[k]-want[k]) > 1e-9 {
			t.Errorf("frequency %d = %v, want %v", k, a[k], want[k])
		}
	}
}

func TestClouds(t *testing.T) {
	s := workspace{ctx: t.Context()}
	p := s.clouds(120, 90, 2, rand.New(rand.NewPCG(1, 2)))
	var sum, step float64
	low, high := float32(1), float32(0)
	for y := range p.h {
		for x, v := range p.row(y) {
			sum += float64(v)
			low, high = min(low, v), max(high, v)
			if x > 0 {
				step = max(step, math.Abs(float64(v-p.row(y)[x-1])))
			}
		}
	}
	if mean := sum / float64(len(p.pix)); mean < 0.4 || mean > 0.6 {
		t.Errorf("the clouds have a mean of %g, want about 0.5", mean)
	}
	if low < 0 || low > 0.2 || high > 1 || high < 0.8 {
		t.Errorf("the clouds range from %g to %g, want most of the range from 0 to 1", low, high)
	}
	if step > 0.2 {
		t.Errorf("neighboring pixels of the clouds differ by %g, want smooth clouds", step)
	}
}
