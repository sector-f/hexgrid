// Package terrain builds landscapes for the generators that draw terrain. It
// sums Perlin noise into hills and mountain ranges, lets rivers erode valleys
// into them, and stores the result as a heightmap.
package terrain

import (
	"context"
	"math"
	"math/rand"
	"slices"

	"github.com/sector-f/hexgrid/internal/genutil"
)

const (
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

// Options contains the settings of the terrain. The lengths use whatever unit
// the caller chooses, such as inches or kilometers.
type Options struct {
	// Width and Height are the size of the area that the terrain covers.
	Width  float64
	Height float64
	// Resolution is the number of pixels of the heightmap per unit of
	// length. The erosion works in pixels, so a caller that keeps
	// FeatureSize*Resolution the same gets landforms of the same shape.
	Resolution float64
	// FeatureSize is the size of the largest hills and mountain ranges.
	FeatureSize float64
	// Mountains is the weight of the mountain ranges against the rolling
	// hills. A value of 0 leaves only the hills.
	Mountains float64
	// Warp is how far the landforms bend, as a fraction of FeatureSize.
	Warp float64
	// Erosion is how deeply the rivers cut their valleys into the land. A
	// value of 0 turns the erosion off.
	Erosion float64
	// WaterFraction is the fraction of the area that will lie under the sea.
	// The erosion drains the water into this lowest part of the terrain.
	WaterFraction float64
	// Island pulls the heights near the edges of the area down toward the
	// lowest height of the terrain, so that the terrain becomes an island in
	// an open sea (0-1). A value of 1 lowers the edges all the way, so that
	// they lie under the sea whatever WaterFraction is. A value of 0 leaves
	// the edges as the noise makes them.
	Island float64
}

// Heightmap is a raster of heights with square pixels that covers the area of
// the terrain. The heights run from 0 to 1.
type Heightmap struct {
	w, h int
	v    []float64
	// resolution is the number of pixels per unit of length.
	resolution float64
}

func (m *Heightmap) at(x, y int) float64 { return m.v[y*m.w+x] }

// sample returns the height at the pixel coordinates (px, py) by bilinear
// interpolation, and the gradient of the bilinear patch there. It clamps the
// coordinates to the raster.
func (m *Heightmap) sample(px, py float64) (height, gx, gy float64) {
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

// HeightAt returns the height at the point (x, y), measured in the units of
// Options from the top left corner of the area, with y growing downward.
func (m *Heightmap) HeightAt(x, y float64) float64 {
	height, _, _ := m.sample(x*m.resolution, y*m.resolution)
	return height
}

// Shade returns the brightness of the ground at the point (x, y) under a
// light from the northwest, 45 degrees above the horizon. The brightness runs
// from 0 for a slope that faces away from the light to 1 for a slope that
// faces it, and flat ground has a brightness of about 0.58. relief
// exaggerates the slopes.
func (m *Heightmap) Shade(x, y, relief float64) float64 {
	_, gx, gy := m.sample(x*m.resolution, y*m.resolution)
	nx, ny, nz := -gx*relief, -gy*relief, 1.0
	// The light comes from the direction (-1, -1, 1), because y grows
	// downward.
	brightness := (-nx - ny + nz) / math.Sqrt(3) / math.Sqrt(nx*nx+ny*ny+nz*nz)
	return max(brightness, 0)
}

// normalize scales the heights to run from 0 to 1.
func (m *Heightmap) normalize() {
	lo, hi := slices.Min(m.v), slices.Max(m.v)
	for i := range m.v {
		if hi > lo {
			m.v[i] = (m.v[i] - lo) / (hi - lo)
		} else {
			m.v[i] = 0
		}
	}
}

// New builds the heightmap. It sums fractal noise for rolling hills and
// ridged noise for mountain ranges, warps both with more noise so that the
// landforms bend and branch, and then lets rivers cut valleys into the result.
// New stops if ctx is done, in which case it returns an error that wraps
// ctx.Err().
func New(ctx context.Context, o Options, rng *rand.Rand) (*Heightmap, error) {
	m := &Heightmap{w: int(o.Width*o.Resolution) + 2, h: int(o.Height*o.Resolution) + 2, resolution: o.Resolution}
	m.v = make([]float64, m.w*m.h)
	hills, ridges, warpX, warpY, ranges := NewPerlin(rng), NewPerlin(rng), NewPerlin(rng), NewPerlin(rng), NewPerlin(rng)
	for y := range m.h {
		for x := range m.w {
			u := float64(x) / o.Resolution / o.FeatureSize
			v := float64(y) / o.Resolution / o.FeatureSize
			wu := u + o.Warp*warpX.Fbm(u, v, 4)
			wv := v + o.Warp*warpY.Fbm(u, v, 4)
			height := hills.Fbm(wu, wv, noiseOctaves)
			// The ranges noise confines the mountains to part of the map, so
			// that the map has both lowlands and mountain ranges.
			inRange := Smoothstep(-0.15, 0.35, ranges.Fbm(u*0.5, v*0.5, 3))
			height += o.Mountains * inRange * ridges.ridged(wu*1.3, wv*1.3, noiseOctaves)
			m.v[y*m.w+x] = height
		}
	}
	if o.Island > 0 {
		m.sinkEdges(o.Island)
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

// sinkEdges moves each height toward the lowest height of the terrain by a
// share that grows toward the edges. The share is 0 in the middle of the area,
// and it rises along a smooth curve to island at the middle of each edge and
// beyond, so that the corners sink as far as the edges. The curve starts 65%
// of the way from the middle to the edges, which leaves a round island.
func (m *Heightmap) sinkEdges(island float64) {
	lowest := slices.Min(m.v)
	for y := range m.h {
		for x := range m.w {
			u := 2*float64(x)/float64(m.w-1) - 1
			v := 2*float64(y)/float64(m.h-1) - 1
			share := island * Smoothstep(0.65, 1, math.Hypot(u, v))
			i := y*m.w + x
			m.v[i] = (1-share)*m.v[i] + share*lowest
		}
	}
}

// Smoothstep returns 0 below lo, 1 above hi, and a smooth S-shaped curve
// between them.
func Smoothstep(lo, hi, x float64) float64 {
	t := min(max((x-lo)/(hi-lo), 0), 1)
	return t * t * (3 - 2*t)
}

// Quantile returns the height below which the given fraction of the pixels
// lie. A fraction of 0 returns the lowest height, and a fraction of 1 returns
// the highest.
func (m *Heightmap) Quantile(fraction float64) float64 {
	sorted := slices.Sorted(slices.Values(m.v))
	return sorted[int(fraction*float64(len(sorted)-1))]
}

// outlets reports, for each pixel, whether water leaves the terrain there.
// The outlets are the pixels on the edges of the raster and the pixels at or
// below seaLevel.
func (m *Heightmap) outlets(seaLevel float64) []bool {
	outlet := make([]bool, m.w*m.h)
	for y := range m.h {
		for x := range m.w {
			i := y*m.w + x
			outlet[i] = x == 0 || y == 0 || x == m.w-1 || y == m.h-1 || m.v[i] <= seaLevel
		}
	}
	return outlet
}

// WaterLevels returns a raster with the same size and resolution as m that
// holds the level of the water at each pixel. The level is the height of the
// surface of a lake, or seaLevel everywhere else, and water covers each pixel
// whose level lies above its ground.
//
// WaterLevels finds the basins without an outlet by a priority flood from
// the edges of the raster and from the pixels at or below seaLevel, as Barnes,
// Lehman, and Mulla (2014) describe. The water in a basin rises to the height
// where the basin spills over. A basin becomes a lake if it covers at least
// minLakeArea, in the units of Options squared. A smaller basin stays dry.
func (m *Heightmap) WaterLevels(seaLevel, minLakeArea float64) *Heightmap {
	outlet := m.outlets(seaLevel)
	_, _, level := m.flood(outlet)
	water := &Heightmap{w: m.w, h: m.h, v: make([]float64, len(m.v)), resolution: m.resolution}
	for i := range water.v {
		water.v[i] = seaLevel
	}
	flooded := func(i int) bool { return !outlet[i] && level[i] > m.v[i] }
	minPixels := minLakeArea * m.resolution * m.resolution
	seen := make([]bool, len(m.v))
	for i := range m.v {
		if seen[i] || !flooded(i) {
			continue
		}
		// Each connected group of flooded pixels is one basin.
		seen[i] = true
		basin := []int{i}
		for next := 0; next < len(basin); next++ {
			x, y := basin[next]%m.w, basin[next]/m.w
			for _, d := range pixelOffsets {
				nx, ny := x+d.dx, y+d.dy
				if nx < 0 || ny < 0 || nx >= m.w || ny >= m.h {
					continue
				}
				if j := ny*m.w + nx; !seen[j] && flooded(j) {
					seen[j] = true
					basin = append(basin, j)
				}
			}
		}
		if float64(len(basin)) >= minPixels {
			for _, j := range basin {
				water.v[j] = level[j]
			}
		}
	}
	return water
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
func (m *Heightmap) carve(ctx context.Context, waterFraction, strength float64) error {
	outlet := m.outlets(m.Quantile(waterFraction))
	area := make([]float64, m.w*m.h)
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
func (m *Heightmap) diffuse() {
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
func (m *Heightmap) drainage(outlet []bool) (order, receiver []int) {
	order, receiver, level := m.flood(outlet)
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

// flood runs a priority flood from the outlets, which always spreads next
// from the lowest pixel that it has reached. It returns the order in which
// the flood reaches the pixels, the pixel that the flood reached each pixel
// from, or -1 for an outlet, and the level of the water at each pixel. A
// pixel that the flood reaches from a higher level lies in a basin, and its
// level is the height where the basin spills over.
func (m *Heightmap) flood(outlet []bool) (order, receiver []int, level []float64) {
	n := m.w * m.h
	level = make([]float64, n)
	reached := make([]bool, n)
	receiver = make([]int, n)
	var queue FloodQueue[int]
	for i := range n {
		receiver[i] = -1
		if outlet[i] {
			reached[i] = true
			level[i] = m.v[i]
			queue.Push(i, m.v[i])
		}
	}
	order = make([]int, 0, n)
	for queue.Len() > 0 {
		i, height := queue.Pop()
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
			queue.Push(j, level[j])
		}
	}
	return order, receiver, level
}
