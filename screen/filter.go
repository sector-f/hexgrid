package screen

import (
	"context"
	"image"
	"math"
	"runtime"
	"sync"
	"sync/atomic"
)

// plane is one channel of a picture.
type plane struct {
	w, h int
	pix  []float32
}

func newPlane(w, h int) *plane {
	return &plane{w: w, h: h, pix: make([]float32, w*h)}
}

func (p *plane) row(y int) []float32 {
	return p.pix[y*p.w : (y+1)*p.w]
}

// at returns the value at a position between the pixels, whose centers are at whole numbers. Past
// the edges of p, the pixels repeat.
func (p *plane) at(x, y float64) float32 {
	left, top := math.Floor(x), math.Floor(y)
	across, down := cubic(float32(x-left)), cubic(float32(y-top))
	var sum float32
	for j, k := range down {
		row := p.row(min(max(int(top)-1+j, 0), p.h-1))
		for i, l := range across {
			sum += k * l * row[min(max(int(left)-1+i, 0), p.w-1)]
		}
	}
	return max(sum, 0)
}

// source writes row y of a picture to dst. Several goroutines can call it at the
// same time.
type source func(y int, dst []float32)

// workspace runs the filters. Once its context is done, the filters return early
// and leave wrong values, so the caller must check the context at the end.
type workspace struct {
	ctx context.Context
}

// rows calls a function for each y from 0 to h-1, on all processors. Each
// goroutine calls start once and passes its share of the rows to the function
// that start returns, which can therefore keep buffers of its own.
func (s workspace) rows(h int, start func() func(y int)) {
	const chunk = 16
	var next atomic.Int64
	var group sync.WaitGroup
	for range min(runtime.GOMAXPROCS(0), (h+chunk-1)/chunk) {
		group.Go(func() {
			do := start()
			for s.ctx.Err() == nil {
				low := int(next.Add(chunk)) - chunk
				if low >= h {
					return
				}
				for y := low; y < min(low+chunk, h); y++ {
					do(y)
				}
			}
		})
	}
	group.Wait()
}

// shrink returns the averages of the blocks of f by f pixels of a picture. The
// blocks at the right and bottom edges can be smaller.
func (s workspace) shrink(w, h int, src source, f int) *plane {
	p := newPlane((w+f-1)/f, (h+f-1)/f)
	s.rows(p.h, func() func(int) {
		row := make([]float32, w)
		return func(y int) {
			dst := p.row(y)
			if f == 1 {
				src(y, dst)
				return
			}
			low, high := y*f, min((y+1)*f, h)
			for i := low; i < high; i++ {
				src(i, row)
				for x := range dst {
					var sum float32
					for _, v := range row[x*f : min((x+1)*f, w)] {
						sum += v
					}
					dst[x] += sum
				}
			}
			for x := range dst {
				dst[x] /= float32((high - low) * (min((x+1)*f, w) - x*f))
			}
		}
	})
	return p
}

// cubic returns the weights of the 4 samples around a position. t is the
// distance from the second sample, from 0 to 1.
func cubic(t float32) [4]float32 {
	return [4]float32{
		t * (-0.5 + t*(1-0.5*t)),
		1 + t*t*(-2.5+1.5*t),
		t * (0.5 + t*(2-1.5*t)),
		t * t * (-0.5 + 0.5*t),
	}
}

// enlarge returns a source for p at f times its size.
func enlarge(p *plane, f int) source {
	return enlargeFrom(p, f, image.Point{})
}

// enlargeFrom returns a source for a part of p at f times its size. The part starts at
// a position in the enlarged picture, whose coordinates must be multiples of f.
func enlargeFrom(p *plane, f int, start image.Point) source {
	if f == 1 {
		return func(y int, dst []float32) { copy(dst, p.row(y + start.Y)[start.X:]) }
	}
	// For each position in a block: the first of its samples, relative to the
	// sample of the block, and their weights.
	first, weights := make([]int, f), make([][4]float32, f)
	for i := range f {
		at := (float64(i)+0.5)/float64(f) - 0.5
		floor := math.Floor(at)
		first[i], weights[i] = int(floor)-1, cubic(float32(at-floor))
	}
	return func(y int, dst []float32) {
		y += start.Y
		// line has 2 more samples on each side. Past the edges of p, the samples repeat.
		count := (len(dst) + f - 1) / f
		line := make([]float32, count+4)
		k := weights[y%f]
		var from [4][]float32
		for i := range from {
			from[i] = p.row(min(max(y/f+first[y%f]+i, 0), p.h-1))
		}
		a, b, c, d := from[0], from[1], from[2], from[3]
		for i := range line {
			x := min(max(start.X/f+i-2, 0), p.w-1)
			line[i] = k[0]*a[x] + k[1]*b[x] + k[2]*c[x] + k[3]*d[x]
		}
		for x := range count {
			for i, rest := 0, dst[min(x*f, len(dst)):min((x+1)*f, len(dst))]; i < len(rest); i++ {
				q, k := line[x+2+first[i]:][:4], &weights[i]
				rest[i] = k[0]*q[0] + k[1]*q[1] + k[2]*q[2] + k[3]*q[3]
			}
		}
	}
}

// addPairs adds k*(a+b) to dst.
func addPairs(dst, a, b []float32, k float32) {
	a, b = a[:len(dst)], b[:len(dst)]
	for i := range dst {
		dst[i] += k * (a[i] + b[i])
	}
}

// blurReach is how far a blur reaches, in standard deviations. The light that is left out
// beyond that is too weak to leave a visible edge.
const blurReach = 4

// gauss blurs p in place. sigma is the standard deviation in pixels. The picture
// continues past its edges as its mirror image. scratch has the size of p, and
// gauss changes its contents.
func (s workspace) gauss(p, scratch *plane, sigma float64) {
	// A narrower blur would change almost nothing.
	if sigma < 0.15 {
		return
	}
	r := int(blurReach*sigma + 1)
	kernel, sum := make([]float32, r+1), 0.0
	for i := range kernel {
		v := math.Exp(-float64(i*i) / (2 * sigma * sigma))
		kernel[i] = float32(v)
		sum += v
		if i > 0 {
			sum += v
		}
	}
	for i := range kernel {
		kernel[i] /= float32(sum)
	}
	mirror := func(i, n int) int {
		if i %= 2 * n; i < 0 {
			i += 2 * n
		}
		return min(i, 2*n-1-i)
	}

	s.rows(p.h, func() func(int) {
		line := make([]float32, p.w+2*r)
		return func(y int) {
			row, dst := p.row(y), scratch.row(y)
			copy(line[r:], row)
			for i := range r {
				line[i] = row[mirror(i-r, p.w)]
				line[r+p.w+i] = row[mirror(p.w+i, p.w)]
			}
			for x, v := range row {
				dst[x] = kernel[0] * v
			}
			for i := 1; i <= r; i++ {
				addPairs(dst, line[r-i:], line[r+i:], kernel[i])
			}
		}
	})
	s.rows(p.h, func() func(int) {
		return func(y int) {
			dst := p.row(y)
			for x, v := range scratch.row(y) {
				dst[x] = kernel[0] * v
			}
			for i := 1; i <= r; i++ {
				addPairs(dst, scratch.row(mirror(y-i, p.h)), scratch.row(mirror(y+i, p.h)), kernel[i])
			}
		}
	})
}

// blur returns a source for a blurred picture of w by h pixels. A wide blur
// leaves no detail, so blur computes it at a smaller size.
func (s workspace) blur(w, h int, src source, sigma float64) source {
	f := 1
	for sigma/float64(2*f) >= 3 {
		f *= 2
	}
	p := s.shrink(w, h, src, f)
	// The averages of the blocks are a slight blur already.
	size := float64(f)
	s.gauss(p, newPlane(p.w, p.h), math.Sqrt(max(sigma*sigma-(size*size-1)/12, 0))/size)
	return enlarge(p, f)
}

// zoom enlarges p in place by 1/scale. p is a part of a picture of the size whole that
// begins at start, and the center of the whole picture stays in place.
func (s workspace) zoom(p, scratch *plane, scale float64, whole, start image.Point) {
	// weigh returns the first of the 4 samples for a position in p, and their weights.
	// n is the size of the whole picture in that direction.
	weigh := func(i, n, start int) (int, [4]float32) {
		at := (float64(i+start)+0.5-float64(n)/2)*scale + float64(n)/2 - 0.5 - float64(start)
		floor := math.Floor(at)
		return int(floor) - 1, cubic(float32(at - floor))
	}
	first, weights := make([]int, p.w), make([][4]float32, p.w)
	for x := range p.w {
		first[x], weights[x] = weigh(x, whole.X, start.X)
	}
	s.rows(p.h, func() func(int) {
		return func(y int) {
			row, dst := p.row(y), scratch.row(y)
			for x := range dst {
				var sum float32
				for i, k := range weights[x] {
					sum += k * row[min(max(first[x]+i, 0), p.w-1)]
				}
				dst[x] = sum
			}
		}
	})
	s.rows(p.h, func() func(int) {
		return func(y int) {
			at, k := weigh(y, whole.Y, start.Y)
			var from [4][]float32
			for i := range from {
				from[i] = scratch.row(min(max(at+i, 0), p.h-1))
			}
			a, b, c, d := from[0], from[1], from[2], from[3]
			for x := range p.row(y) {
				p.row(y)[x] = max(k[0]*a[x]+k[1]*b[x]+k[2]*c[x]+k[3]*d[x], 0)
			}
		}
	})
}
