package void

import (
	"math"
	"math/rand"
	"slices"
)

const (
	riftLines = 8
	riftSpace = 0.4
	// riftEnds is half of the distance between the two sides at the ends of the rift.
	riftEnds = 2.4
)

// newRift returns a tear between two bundles of traces. widest is about the distance between the
// two sides in the middle.
func (p *picture) newRift(center Point, widest float64, rng *rand.Rand) *thing {
	u, angle, length := p.riftAxis(center, rng)
	v := Point{X: -u.Y, Y: u.X}
	// The rift is drawn along the X axis first, and then turned.
	turned := func(line []Point) []Point {
		moved := make([]Point, len(line))
		for i, q := range line {
			moved[i] = add(center, add(times(u, q.X), times(v, q.Y)))
		}
		return moved
	}
	half := max(1, widest/2-riftEnds)
	share := func(x float64) float64 { return min(1, max(0, x/length+0.5)) }
	opening := func(x float64) float64 { return riftEnds + half*math.Pow(math.Sin(math.Pi*share(x)), 1.4) }
	upper, lower := p.riftSides(length, math.Tan(angle), opening, rng)

	var strands []strand
	var lines [][]Point
	place := func(s strand) {
		s.points = turned(s.points)
		strands = append(strands, s)
		lines = append(lines, s.points)
	}
	tails := [][]Point{upper, lower}
	for i, bank := range [][]Point{upper, lower} {
		side := float64(2*i - 1)
		first, last := 0.0, lengthOf(bank)
		// start and stop are the X coordinates at which the line before left the bundle.
		start, stop := math.Inf(-1), math.Inf(1)
		for k := range riftLines {
			color, strength := p.inks.accent, 1.15-0.1*float64(k)
			switch k {
			case 0:
				color, strength = p.inks.hot(0.75), 1
			case 1:
				color, strength = p.inks.hot(0.34), 1
			}
			// Each line is shorter than the one before, so the bundle is thin at its ends.
			line := beside(bank, side*float64(k)*riftSpace)
			first += 4 + 7*rng.Float64()
			last -= 4 + 7*rng.Float64()
			from, to := levelPlace(line, first), levelPlace(line, last)
			const apartX = 1.5 // keeps the end of a line away from the end of the line before
			for placeAt(line, from).X < start+apartX && first < last {
				first++
				from = levelPlace(line, first)
			}
			for placeAt(line, to).X > stop-apartX && first < last {
				last--
				to = levelPlace(line, last)
			}
			if to-from < 6 {
				break
			}
			middle := section(line, from, to)
			start, stop = middle[0].X, middle[len(middle)-1].X
			// The ends of the line leave the bundle and end somewhere outside.
			end := func(at Point, outward, onward float64) []Point {
				var tail []Point
				for range 12 {
					q := add(at, toward(side*outward, 4+13*rng.Float64()))
					tail = []Point{q}
					if rng.Float64() < 0.65 {
						tail = append(tail, add(q, toward(onward, 2.4+7*rng.Float64())))
					}
					whole := append([]Point{at}, tail...)
					// The start of the tail touches its own line, so the check begins a bit later.
					rest := section(whole, 1, lengthOf(whole))
					if !slices.ContainsFunc(tails, func(other []Point) bool { return !stayApart(rest, other, 0.7) }) {
						tails = append(tails, whole)
						return tail
					}
				}
				return nil
			}
			head := end(middle[0], 2*math.Pi/3, math.Pi)
			slices.Reverse(head)
			tail := end(middle[len(middle)-1], math.Pi/3, 0)
			// A line that has no room to leave the bundle has no room for a pad either.
			place(strand{
				points: slices.Concat(head, middle, tail), color: color, strength: strength, cools: true,
				padStart: len(head) > 0, padEnd: len(tail) > 0, pad: 0.36,
			})
		}
	}
	back := slices.Clone(lower)
	slices.Reverse(back)
	wall := turned(slices.Concat(upper, back))

	// The torn connections hang from both sides into the opening.
	var torn [][]Point
	for i, bank := range [][]Point{upper, lower} {
		side := float64(2*i - 1)
		total := lengthOf(bank)
		for d := 0.13 * total; d < 0.87*total; d += 4 + 9*rng.Float64() {
			at := placeAt(bank, d)
			angle := math.Pi / 3 * float64(1+rng.Intn(2))
			end := add(at, toward(-side*angle, 2*opening(at.X)*(0.12+0.25*rng.Float64())))
			line := []Point{at, end}
			rest := section(line, 0.5, lengthOf(line))
			if len(rest) < 2 || slices.ContainsFunc(append(torn, upper, lower), func(other []Point) bool { return !stayApart(rest, other, 0.6) }) {
				continue
			}
			torn = append(torn, line)
			place(strand{points: line, color: p.inks.accent, strength: 0.75, padEnd: true, pad: 0.36})
		}
	}
	return &thing{walls: [][]Point{wall}, lines: lines, strands: strands, moat: 3}
}

// riftAxis returns the direction of the lattice that the rift follows, the angle between it and the
// rift, and the length of the rift. The rift follows the longest way across the canvas.
func (p *picture) riftAxis(center Point, rng *rand.Rand) (u Point, angle, length float64) {
	tilt := 0.12 + 0.16*rng.Float64()
	best := 0.0
	for _, i := range rng.Perm(6) {
		direction, a := p.board.step[i%3], tilt*float64(2*(i/3)-1)
		heading := toward(angleOf(direction)+a, 1)
		// Half of the rift is as long as the shorter one of the two ways to the edge.
		reach := math.Inf(1)
		for _, sign := range []float64{1, -1} {
			d := 0.0
			for p.o.edgeDistance(add(center, times(heading, sign*(d+1)))) > 0 {
				d++
			}
			reach = min(reach, d)
		}
		// Ways of about the same length are equally good.
		if reach > 1.08*best {
			u, angle, best = direction, a, reach
		}
	}
	return u, angle, 1.62 * best * math.Cos(angle)
}

// riftSides returns the two sides of a rift along the X axis. slope is that of the rift, and
// opening returns half of the distance between the sides.
func (p *picture) riftSides(length, slope float64, opening func(x float64) float64, rng *rand.Rand) (upper, lower []Point) {
	side := func(sign float64) []Point {
		target := func(x float64) float64 { return slope*x + sign*opening(x) }
		return p.riftSide(length, target, rng)
	}
	const attempts = 60
	for range attempts {
		upper, lower = side(-1), side(1)
		if stayApart(upper, lower, 1.5) {
			break
		}
	}
	return upper, lower
}

// riftSide returns a line that follows a target height. It goes straight ahead, or up or down by
// 60 degrees, like every other trace.
func (p *picture) riftSide(length float64, target func(x float64) float64, rng *rand.Rand) []Point {
	row := math.Sqrt(3) / 2
	at := Point{X: -length / 2, Y: target(-length / 2)}
	line := []Point{at}
	for at.X < length/2 {
		// Go straight ahead for a while, and then return to the target or a bit beyond it.
		at.X += float64(3 + rng.Intn(7))
		line = append(line, at)
		off := target(at.X) - at.Y
		// The sides are rough in the middle and calm at the ends.
		rough := int(3 * math.Sin(math.Pi*min(1, max(0, at.X/length+0.5))))
		steps := math.Round(math.Abs(off)/row) + float64(1+rng.Intn(1+rough))
		at = Point{X: at.X + steps/2, Y: at.Y + math.Copysign(steps*row, off)}
		line = append(line, at)
	}
	return append(line, Point{X: at.X + 4, Y: at.Y})
}

// levelPlace returns the distance along a line to the middle of a horizontal piece. It chooses the
// piece that is closest to the wanted distance.
func levelPlace(line []Point, wanted float64) float64 {
	best, traveled := math.Inf(1), 0.0
	for i := 1; i < len(line); i++ {
		length := apart(line[i-1], line[i])
		middle := traveled + length/2
		if math.Abs(line[i].Y-line[i-1].Y) < 1e-6 && math.Abs(middle-wanted) < math.Abs(best-wanted) {
			best = middle
		}
		traveled += length
	}
	return best
}

// placeAt returns the place on a line at a distance from its start.
func placeAt(line []Point, distance float64) Point {
	for i := 1; i < len(line); i++ {
		length := apart(line[i-1], line[i])
		if distance <= length {
			return between(line[i-1], line[i], distance/max(length, 1e-12))
		}
		distance -= length
	}
	return line[len(line)-1]
}
