package landscape

import "math"

// The brightness of the scene runs from 0 to 1, and it sets the size of each
// dot. The constants below shape the light.
const (
	// zenithBrightness is the brightness of the sky straight overhead, and
	// horizonGain is how much brighter the sky grows toward the horizon.
	// horizonFalloff sets how quickly the sky darkens above the horizon.
	zenithBrightness = 0.04
	horizonGain      = 0.3
	horizonFalloff   = 6
	// The sky also grows brighter around the sun. haloGain and haloFalloff
	// shape a broad halo, and glareGain and glareFalloff shape a tight glare
	// close to the disc.
	haloGain     = 0.25
	haloFalloff  = 6
	glareGain    = 0.5
	glareFalloff = 150
	// groundAmbient is the light that reaches the land in shadow, and
	// skyLight is the extra light that the sky gives to ground that faces up.
	// sunLight is the light that the sun gives to ground that faces it.
	groundAmbient = 0.03
	skyLight      = 0.12
	sunLight      = 0.85
	// waterBody is the brightness of the water itself, which shows where the
	// water reflects little.
	waterBody = 0.08
	// sunGlint and sunGlintFalloff shape the reflection of the sun on the
	// water.
	sunGlint        = 2.5
	sunGlintFalloff = 400
	// surfaceOffset is the distance, in kilometers, by which a ray that
	// starts on the land or the water starts above it, so that the ray does
	// not meet the surface that it starts from.
	surfaceOffset = 0.001
)

// surface identifies what a ray meets.
type surface int

const (
	sky surface = iota
	sun
	land
	water
	surfaceCount
)

// sample is what one ray sees. haze is the share of the brightness that comes
// from the haze between the camera and the surface.
type sample struct {
	surface    surface
	brightness float64
	haze       float64
}

// lighting holds the sun and the haze, which light every ray.
type lighting struct {
	w *world
	// sun is the unit vector that points toward the sun, and sunCos is the
	// cosine of the angular radius of the sun's disc.
	sun          vec
	sunCos       float64
	sunSize      float64
	hazeDistance float64
}

func newLighting(o Options, w *world) lighting {
	return lighting{
		w:            w,
		sun:          direction(o.SunAzimuth, o.SunElevation),
		sunCos:       math.Cos(o.SunSize * math.Pi / 180),
		sunSize:      o.SunSize,
		hazeDistance: o.HazeDistance,
	}
}

// trace follows one ray from the camera at o in the direction d.
func (l lighting) trace(o, d vec) sample {
	t, hit := l.w.march(o, d)
	if !hit {
		if l.sunSize > 0 && d.dot(l.sun) >= l.sunCos {
			return sample{surface: sun, brightness: 1}
		}
		return sample{surface: sky, brightness: l.skyBrightness(d)}
	}
	p := o.add(d.scale(t))
	if l.w.wet(p.x, p.y) {
		return l.hazed(water, l.waterBrightness(p, d), t, d)
	}
	return l.hazed(land, l.landBrightness(p), t, d)
}

// hazed returns the sample of a surface with the given brightness at the
// distance t along the ray in the direction d. The haze mixes the brightness
// with the brightness of the sky at the horizon.
func (l lighting) hazed(s surface, brightness, t float64, d vec) sample {
	haze := l.haze(t)
	return sample{
		surface:    s,
		brightness: (1-haze)*brightness + haze*l.horizonBrightness(d),
		haze:       haze,
	}
}

// haze returns the share of the light from a surface at the distance t that
// the haze replaces.
func (l lighting) haze(t float64) float64 {
	if l.hazeDistance == 0 {
		return 0
	}
	return 1 - math.Exp(-t/l.hazeDistance)
}

// skyBrightness returns the brightness of the sky in the direction d. The sky
// is darkest overhead and brightest at the horizon and around the sun.
func (l lighting) skyBrightness(d vec) float64 {
	elevation := max(d.z, 0)
	b := zenithBrightness + horizonGain*math.Pow(1-elevation, horizonFalloff)
	toward := max(d.dot(l.sun), 0)
	b += haloGain*math.Pow(toward, haloFalloff) + glareGain*math.Pow(toward, glareFalloff)
	return min(b, 1)
}

// horizonBrightness returns the brightness of the haze in the direction d,
// which is the brightness of the sky just above the horizon in that compass
// direction.
func (l lighting) horizonBrightness(d vec) float64 {
	return l.skyBrightness(vec{d.x, d.y, 0.02}.normalize())
}

// landBrightness returns the brightness of the land at p. The sun lights the
// slopes that face it, unless other land casts a shadow on them, and the sky
// lights the ground that faces up.
func (l lighting) landBrightness(p vec) float64 {
	n := l.w.groundNormal(p.x, p.y)
	direct := max(n.dot(l.sun), 0)
	if direct > 0 {
		if l.sun.z <= 0 {
			direct = 0
		} else if _, blocked := l.w.march(p.add(n.scale(surfaceOffset)), l.sun); blocked {
			direct = 0
		}
	}
	return groundAmbient + skyLight*(0.5+0.5*n.z) + sunLight*direct
}

// waterBrightness returns the brightness of the water at p, seen along the
// ray in the direction d. The water reflects more light at a grazing angle,
// as the Fresnel equations describe, and it reflects the land if the
// reflected ray meets the land, or the sky and the sun if it does not.
func (l lighting) waterBrightness(p, d vec) float64 {
	n := l.w.waterNormal(p.x, p.y)
	cos := max(-d.dot(n), 0)
	reflected := d.add(n.scale(2 * cos))
	// A steep wave can reflect the ray downward, and the reflection then
	// stays just above the surface.
	reflected.z = math.Abs(reflected.z)
	reflected = reflected.normalize()
	// Schlick's approximation of the Fresnel equations, for water.
	fresnel := 0.02 + 0.98*math.Pow(1-cos, 5)

	start := p.add(vec{0, 0, surfaceOffset})
	var mirror float64
	if t, hit := l.w.march(start, reflected); hit {
		q := start.add(reflected.scale(t))
		mirror = waterBody
		if !l.w.wet(q.x, q.y) {
			mirror = l.landBrightness(q)
		}
		haze := l.haze(t)
		mirror = (1-haze)*mirror + haze*l.horizonBrightness(reflected)
	} else {
		mirror = l.skyBrightness(reflected)
		if l.sun.z > 0 {
			mirror += sunGlint * math.Pow(max(reflected.dot(l.sun), 0), sunGlintFalloff)
		}
	}
	return min(fresnel*mirror+(1-fresnel)*waterBody, 1)
}
