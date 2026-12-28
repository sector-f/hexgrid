package void

import (
	"math"
	"math/rand"
	"slices"
)

// deadStrength is how much the wiring without power stands out from the background.
const deadStrength = 0.07

// drain takes the power from the traces that come close to the void.
type drain struct {
	p   *picture
	rng *rand.Rand
	// reach is how far from the void each bundle fails.
	reach map[int]float64
}

// failure describes how a wire loses its power on the way from the edge of the canvas.
type failure struct {
	d    *drain
	line []Point
	// reach is how far from the void the wire fails, and at is the distance from its start to that
	// place. Everything behind it is dead, even if the wire turns away from the void again.
	reach, at float64
	flickers  []flicker
}

// flicker is a short part of a dead wire that still has a little power.
type flicker struct{ from, to, voltage float64 }

// away returns the distance from a place to the moat.
func (d *drain) away(at Point) float64 {
	return max(0, d.p.thing.distance(at)-math.Sqrt(3)/2*float64(d.p.thing.moat))
}

// fail finds out where a wire loses its power.
func (d *drain) fail(line []Point, w wire) failure {
	reach, ok := d.reach[w.bundle]
	if !ok {
		reach = d.p.o.Drain * (0.45 + 1.1*d.rng.Float64())
		d.reach[w.bundle] = reach
	}
	reach *= 0.85 + 0.3*d.rng.Float64()
	if d.rng.Float64() < 0.05 {
		// A few traces hold out longer than the rest of their bundle.
		reach *= 0.3
	}
	f := failure{d: d, line: line, reach: reach}
	total := lengthOf(line)
	for f.at < total {
		left := d.away(placeAt(line, f.at)) - reach
		if left <= 0 {
			break
		}
		// The wire cannot fail before it has come this much closer to the void.
		f.at += max(0.2, left)
	}
	for end := f.at; d.rng.Float64() < 0.5; {
		from := end + 2 + 9*d.rng.Float64()
		end = from + 1.2 + 3.5*d.rng.Float64()
		if end > total {
			break
		}
		f.flickers = append(f.flickers, flicker{from, end, 0.2 + 0.4*d.rng.Float64()})
	}
	return f
}

// color returns the color of the wire at a place. strength is 1 for the usual color.
func (f failure) color(at Point, strength float64) string {
	inks := f.d.p.inks
	traveled := distanceAlong(f.line, at)
	if traveled >= f.at {
		i := slices.IndexFunc(f.flickers, func(k flicker) bool { return traveled >= k.from && traveled <= k.to })
		if i < 0 {
			return inks.blend(strength*deadStrength, 0)
		}
		return inks.blend(0, strength*f.flickers[i].voltage)
	}
	// The accent color takes over while the voltage falls, and then it gets darker.
	voltage := level(min(1, max(0, f.d.away(at)-f.reach)/(1.1*f.d.p.o.Drain)))
	strength *= 0.3 + 0.7*smooth(voltage, 0, 0.4)
	return inks.blend(strength*math.Pow(voltage, 2.2), strength*math.Pow(1-voltage, 1.1))
}
