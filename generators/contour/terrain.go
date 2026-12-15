package contour

import (
	"context"
	"math"
	"math/rand"
	"slices"

	"github.com/sector-f/hexgrid/internal/genutil"
)

const (
	// pixelsPerInch is the resolution of the heightmap. It does not depend on
	// the pitch, so the same seed gives the same landscape at every pitch.
	pixelsPerInch = 20
	// noiseOctaves is the number of octaves of the noise that shapes the
	// hills and the mountain ranges.
	noiseOctaves = 7
	// erosionScale turns Options.Erosion into the factor of the stream power
	// law, so that the default erosion of 1 carves valleys of a realistic
	// depth.
	erosionScale = 0.01
	// erosionSteps is the number of time steps of the river erosion.
	erosionSteps = 40
	// areaExponent is the exponent m of the stream power law. The usual value
	// of 0.5 gives river profiles their typical concave shape.
	areaExponent = 0.5
	// hillslopeDiffusion is the share of the difference from the average of
	// its four neighbors that each pixel loses in each time step. It rounds
	// the channels that the rivers cut, which are one pixel wide, into
	// V-shaped valleys.
	hillslopeDiffusion = 0.1
)

// heightmap is a raster of heights with square pixels that covers the canvas.
// The heights run from 0 to 1.
type heightmap struct {
	w, h int
	v    []float64
}

func (m *heightmap) at(x, y int) float64 { return m.v[y*m.w+x] }

// sample returns the height at the pixel coordinates (px, py) by bilinear
// interpolation, and the gradient of the bilinear patch there. It clamps the
// coordinates to the raster.
func (m *heightmap) sample(px, py float64) (height, gx, gy float64) {
	px = min(max(px, 0), float64(m.w-1)-1e-9)
	py = min(max(py, 0), float64(m.h-1)-1e-9)
	x, y := int(px), int(py)
	u, v := px-float64(x), py-float64(y)
	nw, ne := m.at(x, y), m.at(x+1, y)
	sw, se := m.at(x, y+1), m.at(x+1, y+1)
	gx = (ne-nw)*(1-v) + (se-sw)*v
	gy = (sw-nw)*(1-u) + (se-ne)*u
	height = nw*(1-u)*(1-v) + ne*u*(1-v) + sw*(1-u)*v + se*u*v
	return height, gx, gy
}

// heightAt returns the height at a point of the canvas, in inches.
func (m *heightmap) heightAt(x, y float64) float64 {
	height, _, _ := m.sample(x*pixelsPerInch, y*pixelsPerInch)
	return height
}

// shade returns the brightness of the ground at a point of the canvas, in
// inches, under a light from the northwest, 45 degrees above the horizon. The
// brightness runs from 0 for a slope that faces away from the light to 1 for a
// slope that faces it, and flat ground has a brightness of about 0.58. relief
// exaggerates the slopes.
func (m *heightmap) shade(x, y, relief float64) float64 {
	_, gx, gy := m.sample(x*pixelsPerInch, y*pixelsPerInch)
	nx, ny, nz := -gx*relief, -gy*relief, 1.0
	// The light comes from the direction (-1, -1, 1), because y grows
	// downward on the canvas.
	brightness := (-nx - ny + nz) / math.Sqrt(3) / math.Sqrt(nx*nx+ny*ny+nz*nz)
	return max(brightness, 0)
}

// normalize scales the heights to run from 0 to 1.
func (m *heightmap) normalize() {
	lo, hi := slices.Min(m.v), slices.Max(m.v)
	for i := range m.v {
		if hi > lo {
			m.v[i] = (m.v[i] - lo) / (hi - lo)
		} else {
			m.v[i] = 0
		}
	}
}

// newTerrain builds the heightmap. It sums fractal noise for rolling hills
// and ridged noise for mountain ranges, warps both with more noise so that the
// landforms bend and branch, and then lets rivers cut valleys into the result.
func newTerrain(ctx context.Context, o Options, rng *rand.Rand) (*heightmap, error) {
	m := &heightmap{w: int(o.Width*pixelsPerInch) + 2, h: int(o.Height*pixelsPerInch) + 2}
	m.v = make([]float64, m.w*m.h)
	hills, ridges, warpX, warpY, ranges := newPerlin(rng), newPerlin(rng), newPerlin(rng), newPerlin(rng), newPerlin(rng)
	for y := range m.h {
		for x := range m.w {
			u := float64(x) / pixelsPerInch / o.FeatureSize
			v := float64(y) / pixelsPerInch / o.FeatureSize
			wu := u + o.Warp*warpX.fbm(u, v, 4)
			wv := v + o.Warp*warpY.fbm(u, v, 4)
			height := hills.fbm(wu, wv, noiseOctaves)
			// The ranges noise confines the mountains to part of the map, so
			// that the map has both lowlands and mountain ranges.
			inRange := smoothstep(-0.15, 0.35, ranges.fbm(u*0.5, v*0.5, 3))
			height += o.Mountains * inRange * ridges.ridged(wu*1.3, wv*1.3, noiseOctaves)
			m.v[y*m.w+x] = height
		}
	}
	m.normalize()
	if o.Erosion > 0 {
		if err := m.carve(ctx, o.WaterFraction, o.Erosion*erosionScale); err != nil {
			return nil, err
		}
		m.normalize()
	}
	return m, nil
}

// smoothstep returns 0 below lo, 1 above hi, and a smooth S-shaped curve
// between them.
func smoothstep(lo, hi, x float64) float64 {
	t := min(max((x-lo)/(hi-lo), 0), 1)
	return t * t * (3 - 2*t)
}

// pixelOffsets lists the eight neighbors of a pixel and their distances.
var pixelOffsets = [8]struct {
	dx, dy   int
	distance float64
}{
	{1, 0, 1}, {1, 1, math.Sqrt2}, {0, 1, 1}, {-1, 1, math.Sqrt2},
	{-1, 0, 1}, {-1, -1, math.Sqrt2}, {0, -1, 1}, {1, -1, math.Sqrt2},
}

// carve lets rivers cut valleys into the heightmap with the stream power law,
// which says that a river lowers its bed at a rate of strength * A^m * S,
// where A is the area that drains through the bed and S is the slope. Large
// rivers therefore cut deep valleys, small streams cut shallow gullies, and the
// valleys join into branching networks.
//
// Each time step finds where the water from each pixel goes, adds up the area
// that drains through each pixel, and lowers each pixel toward the pixel that
// it drains into. The update is the implicit scheme of Braun and Willett
// (2013), which visits the pixels from the outlets upstream and stays stable
// for any strength. The outlets are the edges of the raster and the lowest
// waterFraction of it, which will lie under the sea. The outlets keep their
// heights, except that the hillslope diffusion smooths the sea floor.
func (m *heightmap) carve(ctx context.Context, waterFraction, strength float64) error {
	n := m.w * m.h
	sorted := slices.Sorted(slices.Values(m.v))
	seaLevel := sorted[int(waterFraction*float64(n-1))]
	outlet := make([]bool, n)
	for y := range m.h {
		for x := range m.w {
			i := y*m.w + x
			outlet[i] = x == 0 || y == 0 || x == m.w-1 || y == m.h-1 || m.v[i] <= seaLevel
		}
	}
	area := make([]float64, n)
	for range erosionSteps {
		if err := genutil.CheckContext(ctx); err != nil {
			return err
		}
		order, receiver := m.drainage(outlet)
		for i := range area {
			area[i] = 1
		}
		for _, i := range slices.Backward(order) {
			if r := receiver[i]; r >= 0 {
				area[r] += area[i]
			}
		}
		for _, i := range order {
			r := receiver[i]
			if outlet[i] || r < 0 {
				continue
			}
			distance := math.Hypot(float64(i%m.w-r%m.w), float64(i/m.w-r/m.w))
			f := strength * math.Pow(area[i], areaExponent) / distance
			m.v[i] = (m.v[i] + f*m.v[r]) / (1 + f)
		}
		m.diffuse()
	}
	return nil
}

// diffuse moves each pixel that is not on the edge of the raster toward the
// average of its four neighbors.
func (m *heightmap) diffuse() {
	before := slices.Clone(m.v)
	for y := 1; y < m.h-1; y++ {
		for x := 1; x < m.w-1; x++ {
			i := y*m.w + x
			average := (before[i-1] + before[i+1] + before[i-m.w] + before[i+m.w]) / 4
			m.v[i] += hillslopeDiffusion * (average - before[i])
		}
	}
}

// drainage returns the order in which a priority flood from the outlets
// reaches the pixels, and the pixel that each pixel drains into, or -1 for an
// outlet. Water runs to the neighbor down the steepest slope of the flooded
// surface. In a basin, which has no slope down, it runs back along the path of
// the flood toward the basin's outlet. Either way, every pixel drains into a
// pixel that comes before it in the order.
func (m *heightmap) drainage(outlet []bool) (order, receiver []int) {
	n := m.w * m.h
	level := make([]float64, n)
	reached := make([]bool, n)
	receiver = make([]int, n)
	var queue floodQueue[int]
	for i := range n {
		receiver[i] = -1
		if outlet[i] {
			reached[i] = true
			level[i] = m.v[i]
			queue.push(i, m.v[i])
		}
	}
	order = make([]int, 0, n)
	for queue.len() > 0 {
		i, height := queue.pop()
		order = append(order, i)
		x, y := i%m.w, i/m.w
		for _, d := range pixelOffsets {
			nx, ny := x+d.dx, y+d.dy
			if nx < 0 || ny < 0 || nx >= m.w || ny >= m.h || reached[ny*m.w+nx] {
				continue
			}
			j := ny*m.w + nx
			reached[j] = true
			receiver[j] = i
			level[j] = max(m.v[j], height)
			queue.push(j, level[j])
		}
	}
	for _, i := range order {
		if outlet[i] {
			continue
		}
		x, y := i%m.w, i/m.w
		steepest := 0.0
		for _, d := range pixelOffsets {
			nx, ny := x+d.dx, y+d.dy
			if nx < 0 || ny < 0 || nx >= m.w || ny >= m.h {
				continue
			}
			j := ny*m.w + nx
			if slope := (level[i] - level[j]) / d.distance; slope > steepest {
				steepest = slope
				receiver[i] = j
			}
		}
	}
	return order, receiver
}
