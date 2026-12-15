package landscape

import (
	"context"
	"math"
	"math/rand"

	"github.com/sector-f/hexgrid/internal/terrain"
)

const (
	// pixelsPerKilometer is the resolution of the heightmap, so that each
	// pixel is 100 meters across. The default feature size of 8 kilometers
	// then spans 80 pixels, which is about what the contour generator's
	// default feature size spans, so the erosion carves valleys of the same
	// shape.
	pixelsPerKilometer = 10
	// detailOctaves is the number of octaves of the detail noise.
	detailOctaves = 5
	// waveSize is the size of the largest waves, in kilometers.
	waveSize = 0.3
	// waveOctaves is the number of octaves of the wave noise.
	waveOctaves = 3
	// normalStep is the distance, in kilometers, between the points whose
	// heights give the slope of the ground at a point.
	normalStep = 0.02
	// minMarchStep is the shortest step of a ray march near the camera, in
	// kilometers, and marchStepGrowth is the share of the distance from the
	// camera that a step grows by. Distant ground fills less of the canvas, so
	// the march takes longer steps there.
	minMarchStep    = 0.02
	marchStepGrowth = 0.002
	// marchStepShare is the share of a ray's height above the surface that
	// one step of the march covers. A smaller share misses fewer thin ridges
	// and takes longer.
	marchStepShare = 0.25
	// bisections is the number of times that the march halves the last step
	// to find where a ray meets the surface.
	bisections = 10
)

// world holds the terrain in kilometers, with x growing toward the east from
// the western edge, y growing toward the south from the northern edge, and z
// growing upward from the surface of the sea. These are the axes of the
// heightmap, which keeps the arithmetic of the lookups simple. The options
// use coordinates with their origin at the middle of the world and y growing
// toward the north, and newCamera converts them.
type world struct {
	width, height float64
	ground        *terrain.Heightmap
	// water holds the level of the water at each pixel of ground.
	water *terrain.Heightmap
	// seaLevel is the normalized height of the sea in ground and water.
	seaLevel float64
	// scale is the number of kilometers of height per unit of normalized
	// height.
	scale float64
	// top is the greatest height of the ground with its detail, in
	// kilometers. A ray above top that does not descend never meets the
	// ground.
	top float64

	detail       *terrain.Perlin
	detailHeight float64
	detailSize   float64
	waveX, waveY *terrain.Perlin
	waves        float64
}

// newWorld builds the terrain and the water on it.
func newWorld(ctx context.Context, o Options, rng *rand.Rand) (*world, error) {
	ground, err := terrain.New(ctx, terrain.Options{
		Width:         o.WorldWidth,
		Height:        o.WorldHeight,
		Resolution:    pixelsPerKilometer,
		FeatureSize:   o.FeatureSize,
		Mountains:     o.Mountains,
		Warp:          o.Warp,
		Erosion:       o.Erosion,
		WaterFraction: o.WaterFraction,
		Island:        o.Island,
	}, rng)
	if err != nil {
		return nil, err
	}
	seaLevel := ground.Quantile(o.WaterFraction)
	w := &world{
		width:    o.WorldWidth,
		height:   o.WorldHeight,
		ground:   ground,
		water:    ground.WaterLevels(seaLevel, o.MinLakeArea),
		seaLevel: seaLevel,
		// The heights run from 0 to 1, so the highest point lies 1 - seaLevel
		// above the sea.
		scale:        o.Relief / 1000 / max(1-seaLevel, 1e-9),
		detail:       terrain.NewPerlin(rng),
		detailHeight: o.Detail / 1000,
		detailSize:   o.DetailSize,
		waveX:        terrain.NewPerlin(rng),
		waveY:        terrain.NewPerlin(rng),
		waves:        o.Waves,
	}
	w.top = o.Relief/1000 + w.detailHeight
	return w, nil
}

// inside reports whether the point (x, y) lies inside the world.
func (w *world) inside(x, y float64) bool {
	return x >= 0 && y >= 0 && x <= w.width && y <= w.height
}

// waterLevel returns the height of the water's surface at (x, y). Outside the
// world, the water is the sea.
func (w *world) waterLevel(x, y float64) float64 {
	if !w.inside(x, y) {
		return 0
	}
	return (w.water.HeightAt(x, y) - w.seaLevel) * w.scale
}

// groundHeight returns the height of the ground at (x, y), with its detail.
// The detail fades out toward the water, so that it raises no islands in
// shallow water.
func (w *world) groundHeight(x, y float64) float64 {
	z := (w.ground.HeightAt(x, y) - w.seaLevel) * w.scale
	if w.detailHeight > 0 {
		fade := terrain.Smoothstep(0, w.detailHeight, z-w.waterLevel(x, y))
		z += fade * w.detailHeight * w.detail.Fbm(x/w.detailSize, y/w.detailSize, detailOctaves)
	}
	return z
}

// surfaceHeight returns the height of the ground or of the water over it at
// (x, y). Outside the world, the surface is the sea.
func (w *world) surfaceHeight(x, y float64) float64 {
	if !w.inside(x, y) {
		return 0
	}
	return max(w.groundHeight(x, y), w.waterLevel(x, y))
}

// wet reports whether the point (x, y) lies under water.
func (w *world) wet(x, y float64) bool {
	return !w.inside(x, y) || w.waterLevel(x, y) >= w.groundHeight(x, y)
}

// groundNormal returns the unit normal of the ground at (x, y).
func (w *world) groundNormal(x, y float64) vec {
	dx := (w.groundHeight(x+normalStep, y) - w.groundHeight(x-normalStep, y)) / (2 * normalStep)
	dy := (w.groundHeight(x, y+normalStep) - w.groundHeight(x, y-normalStep)) / (2 * normalStep)
	return vec{-dx, -dy, 1}.normalize()
}

// waterNormal returns the unit normal of the water's surface at (x, y), which
// the waves tilt.
func (w *world) waterNormal(x, y float64) vec {
	if w.waves == 0 {
		return vec{0, 0, 1}
	}
	sx := w.waves * w.waveX.Fbm(x/waveSize, y/waveSize, waveOctaves)
	sy := w.waves * w.waveY.Fbm(x/waveSize, y/waveSize, waveOctaves)
	return vec{-sx, -sy, 1}.normalize()
}

// exitDistance returns the distance along the ray from o in the direction d
// at which the ray leaves the world for the last time. The point o may lie
// outside the world, as it does for a reflection on the sea beyond the edge.
// The distance is zero or negative if the ray never passes over the world
// after o.
func (w *world) exitDistance(o, d vec) float64 {
	t := math.Inf(1)
	if d.x > 0 {
		t = min(t, (w.width-o.x)/d.x)
	} else if d.x < 0 {
		t = min(t, -o.x/d.x)
	}
	if d.y > 0 {
		t = min(t, (w.height-o.y)/d.y)
	} else if d.y < 0 {
		t = min(t, -o.y/d.y)
	}
	return t
}

// march follows the ray from o in the direction d, where o lies above the
// surface and d is a unit vector. It returns the distance at which the ray
// meets the land or the water, and false if the ray never meets them.
//
// While the ray passes over the world, the march steps along it. Each step
// covers a share of the ray's height above the surface, so the steps are short
// near the ground and long high above it. When a step passes below the
// surface, the march halves the step until it finds the crossing. After the
// ray leaves the world, the surface is the flat sea, so the march finds the
// crossing directly.
func (w *world) march(o, d vec) (float64, bool) {
	exit := w.exitDistance(o, d)
	previous, t := 0.0, 0.0
	for t < exit {
		p := o.add(d.scale(t))
		above := p.z - w.surfaceHeight(p.x, p.y)
		if above < 0 {
			lo, hi := previous, t
			for range bisections {
				mid := (lo + hi) / 2
				q := o.add(d.scale(mid))
				if q.z < w.surfaceHeight(q.x, q.y) {
					hi = mid
				} else {
					lo = mid
				}
			}
			return hi, true
		}
		if p.z > w.top && d.z >= 0 {
			return 0, false
		}
		previous = t
		t += max(marchStepShare*above, minMarchStep+marchStepGrowth*t)
	}
	if d.z < 0 {
		return max(-o.z/d.z, exit), true
	}
	return 0, false
}
