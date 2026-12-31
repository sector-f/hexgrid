package void

import (
	"math"
	"math/rand"
	"slices"

	"github.com/sector-f/hexgrid/internal/terrain"
)

// deadStrength is how much the wiring without power stands out from the background.
const deadStrength = 0.1

// drain takes the power from the traces that come close to the void or far from the edge.
type drain struct {
	p   *picture
	rng *rand.Rand
	// noise makes neighboring bundles fail at similar distances from the edge.
	noise *terrain.Perlin
	// reach is the distance at which each bundle fails.
	reach map[int]float64
}

func newDrain(p *picture, rng *rand.Rand) *drain {
	return &drain{p: p, rng: rng, noise: terrain.NewPerlin(rng), reach: map[int]float64{}}
}

// failure describes how a wire loses its power on the way from the edge of the canvas.
type failure struct {
	d    *drain
	line []Point
	// reach is the distance at which the wire fails, and at is the distance from its start to that
	// place. Everything behind it is dead, even if the wire turns away from the void again.
	reach, at float64
	flickers  []flicker
}

// flicker is a short part of a dead wire that still has a little power.
type flicker struct{ from, to, voltage float64 }

// fromStart reports whether the traces fail at a distance from the place where they start, which is
// the edge or the void.
func (d *drain) fromStart() bool { return d.p.o.DrainFrom == DrainFromEdge || d.p.thing.emits }

// depth returns the distance from where the traces start to a place.
func (d *drain) depth(at Point) float64 {
	if d.p.thing.emits {
		return d.p.thing.away(at)
	}
	return d.p.board.flow.depth(at)
}

// left returns how much closer to the void, or farther from the edge, a wire can come before it
// fails.
func (d *drain) left(at Point, reach float64) float64 {
	if d.fromStart() {
		return reach - d.depth(at)
	}
	return d.away(at) - reach
}

// away returns the distance from a place to the moat.
func (d *drain) away(at Point) float64 { return d.p.thing.away(at) }

// reachOf chooses the distance at which a bundle fails.
func (d *drain) reachOf(start Point) float64 {
	drain := d.p.o.Drain
	if !d.fromStart() {
		return drain * (0.45 + 1.1*d.rng.Float64())
	}
	const scale = 0.026
	rough := d.noise.Fbm(start.X*scale, start.Y*scale, 3) + 0.35*(d.rng.Float64()-0.5)
	return drain * (0.36 + 1.28*smooth(rough, -0.45, 0.45))
}

// fail finds out where a wire loses its power.
func (d *drain) fail(line []Point, w wire) failure {
	reach, ok := d.reach[w.bundle]
	if !ok {
		reach = d.reachOf(line[0])
		d.reach[w.bundle] = reach
	}
	f := failure{d: d, line: line}
	if d.fromStart() && !d.p.thing.emits && d.p.board.flow.toSource(line[0]) > 0 {
		// The power comes from the edge, so the traces from the sides never had any.
		return f
	}
	f.reach = reach * (0.85 + 0.3*d.rng.Float64())
	if d.rng.Float64() < 0.05 {
		// A few traces hold out longer than the rest of their bundle.
		if d.fromStart() {
			f.reach *= 1.2 + 0.5*d.rng.Float64()
		} else {
			f.reach *= 0.3
		}
	}
	f.run()
	total := lengthOf(line)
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

// failBranch finds out where a line that branches off from another one loses its power.
func (d *drain) failBranch(line []Point, parent failure) failure {
	f := failure{d: d, line: line, reach: parent.reach}
	if distanceAlong(parent.line, line[0]) < parent.at {
		f.run()
	}
	return f
}

// run follows the line from its start to the place where it fails.
func (f *failure) run() {
	total := lengthOf(f.line)
	for f.at < total {
		left := f.d.left(placeAt(f.line, f.at), f.reach)
		if left <= 0 {
			break
		}
		// The wire cannot fail before it has come this much farther.
		f.at += max(0.2, left)
	}
}

// color returns the color of the wire at a place. strength is 1 for the usual color.
func (f failure) color(at Point, strength float64) string {
	inks := f.d.p.inks
	// If the traces fail near the void, its color marks the failure. Otherwise, the void sheds its
	// light on the traces around it, even if they have no power.
	near := 0.0
	if f.d.fromStart() {
		near = f.d.p.spill(at)
	}
	lit := strength * litShare(near)
	strength *= math.Pow(1-near, 3)
	traveled := distanceAlong(f.line, at)
	if traveled >= f.at {
		i := slices.IndexFunc(f.flickers, func(k flicker) bool { return traveled >= k.from && traveled <= k.to })
		if i < 0 {
			inks.base = inks.dead
			return inks.blend(strength*deadStrength, lit)
		}
		return inks.blend(0, max(lit, strength*f.flickers[i].voltage))
	}
	// The accent color takes over while the voltage falls, and then it gets darker.
	voltage := f.voltage(at)
	strength *= 0.3 + 0.7*smooth(voltage, 0, 0.4)
	return inks.blend(strength*math.Pow(voltage, 2.2), max(lit, strength*math.Pow(1-voltage, 1.1)))
}

// voltage returns how much power a wire still has at a place, from 0 to 1.
func (f failure) voltage(at Point) float64 {
	if f.d.fromStart() {
		// The wire keeps its full power for a long time.
		way := min(1, max(0, f.d.depth(at)/f.reach))
		return level(1 - 0.9*math.Pow(way, 2.2))
	}
	return level(min(1, max(0, f.d.away(at)-f.reach)/(1.1*f.d.p.o.Drain)))
}
