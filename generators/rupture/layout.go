package rupture

import (
	"cmp"
	"math"
	"math/rand"
	"slices"
)

// body is a hexagon that the lines have to pass.
type body struct {
	p pt
	r float64 // the distance from its middle to its sides, in pitches
	// bright reports whether a body of a cluster has a large core.
	bright bool
}

// group is the ruptures that lie on about the same column, one behind the other. The
// lines on both sides of the column go around them.
type group struct {
	col    int
	bodies []body
}

// extent returns how far bodies reach from a column, in columns, and where they start
// and end along the lines, in pitches.
func extent(bodies []body, col int) (reach, first, last float64) {
	first, last = math.Inf(1), math.Inf(-1)
	for _, b := range bodies {
		reach = max(reach, math.Abs(float64(b.p.x-col))+b.r*4/3)
		first, last = min(first, b.p.Y()-b.r), max(last, b.p.Y()+b.r)
	}
	return reach, first, last
}

// The sizes below are for a rupture of the size 1, and a cluster spans about span
// pitches then.
const span = 60

func within(rng *rand.Rand, low, high float64) float64 { return low + (high-low)*rng.Float64() }

// newCluster returns bodies that lie close together.
func newCluster(rng *rand.Rand, size float64) []body {
	const least = 1 // the smallest body whose core is visible
	bodies := []body{{pt{}, max(least, within(rng, 9, 13)*size), true}}
	count := 6 + rng.Intn(4)
	for try := 0; try < 900 && len(bodies) < count; try++ {
		from := bodies[rng.Intn(len(bodies))]
		r := max(least, within(rng, 3, 9.5)*size)
		p := from.p.add(directions[rng.Intn(6)].mul(int(from.r + r + 1.4))).add(across(rng.Intn(6)).mul(rng.Intn(3)))
		fits, close := math.Hypot(p.X(), p.Y()*0.75) < max(span/2*size, 3*least), false
		for _, b := range bodies {
			gap := apart(p, b.p) - b.r - r
			fits = fits && gap > 0.8
			close = close || gap < 3
		}
		if fits && close {
			bodies = append(bodies, body{p, r, rng.Intn(4) == 0})
		}
	}
	return bodies
}

// newTear returns a chain of bodies that cover each other, which nothing draws.
func newTear(rng *rand.Rand, size float64) []body {
	turn := within(rng, -1.5, 1.5) // from the direction of the lines
	long, wide := within(rng, 36, 62)*size, within(rng, 8, 15)*size
	bend, ragged := newWave(rng), newWave(rng)
	var bodies []body
	for t := -1.0; t <= 1; t += 0.004 {
		off := 10 * size * bend.at(3.2*t)
		r := max(0.8, wide*(0.12+0.88*math.Pow(max(0, 1-t*t), 0.8))*(0.8+0.5*ragged.at(7*t)))
		p := at(t*long*math.Sin(turn)+off*math.Cos(turn), t*long*math.Cos(turn)-off*math.Sin(turn))
		if n := len(bodies); n == 0 || apart(p, bodies[n-1].p) >= 1 {
			bodies = append(bodies, body{p: p, r: r})
		}
	}
	return bodies
}

// wave is a smooth random curve between -1 and 1.
type wave [24]float64

func newWave(rng *rand.Rand) *wave {
	w := new(wave)
	for i := range w {
		w[i] = 2*rng.Float64() - 1
	}
	return w
}

// at returns the height of w at a place from -8 to 8.
func (w *wave) at(x float64) float64 {
	x += float64(len(w)) / 2
	i := math.Floor(x)
	t := x - i
	t = t * t * (3 - 2*t)
	return w[int(i)]*(1-t) + w[int(i)+1]*t
}

// placement is where ruptures can lie.
type placement struct {
	rng *rand.Rand
	// spot returns a random position for the middle of a rupture.
	spot func() pt
	// unit is the size of a single rupture.
	unit float64
}

// groups lays out count ruptures. If there is no room for all of them, it makes them
// smaller, and then it returns as many as fit. It also returns how many there are.
func (l placement) groups(kind string, count int) (groups []*group, placed int) {
	for range 6 {
		if more, n := l.try(kind, count); n > placed {
			groups, placed = more, n
		}
		if placed == count {
			break
		}
		l.unit *= 0.88
	}
	return groups, placed
}

// try lays out up to count ruptures.
func (l placement) try(kind string, count int) ([]*group, int) {
	// The candidates for each rupture are random, and the one that is farthest from
	// the others wins, so that the ruptures do not bunch up.
	const candidates, tries, shrinks = 10, 250, 4
	var groups []*group
	var middles []pt
	for range count {
		size := l.unit
		if count > 1 {
			size *= within(l.rng, 0.75, 1.3) / math.Sqrt(float64(count))
		}
		for range shrinks {
			var shape []body
			if kind == KindCluster || l.rng.Intn(4) == 0 {
				shape = newCluster(l.rng, size)
			} else {
				shape = newTear(l.rng, size)
			}
			best, farthest, found := pt{}, -1.0, 0
			for try := 0; try < tries && found < candidates; try++ {
				p := l.spot()
				if _, ok := l.home(groups, moved(shape, p), p.x); !ok {
					continue
				}
				found++
				nearest := math.Inf(1)
				for _, m := range middles {
					nearest = min(nearest, math.Hypot(p.X()-m.X(), p.Y()-m.Y()))
				}
				if nearest > farthest {
					best, farthest = p, nearest
				}
				if len(middles) == 0 {
					break
				}
			}
			if found == 0 {
				size *= 0.8
				continue
			}
			bodies := moved(shape, best)
			if g, _ := l.home(groups, bodies, best.x); g != nil {
				g.bodies = append(g.bodies, bodies...)
			} else {
				groups = append(groups, &group{best.x, bodies})
			}
			middles = append(middles, best)
			break
		}
	}
	slices.SortFunc(groups, func(a, b *group) int { return cmp.Compare(a.col, b.col) })
	return groups, len(middles)
}

func moved(bodies []body, by pt) []body {
	bodies = slices.Clone(bodies)
	for i := range bodies {
		bodies[i].p = bodies[i].p.add(by)
	}
	return bodies
}

// home reports whether there is room for a rupture around column col. If it lies in
// front of or behind the ruptures of a group, home also returns that group.
func (l placement) home(groups []*group, bodies []body, col int) (home *group, ok bool) {
	reach, first, last := extent(bodies, col)
	for _, g := range groups {
		theirs, start, end := extent(g.bodies, g.col)
		between := math.Abs(float64(g.col - col))
		switch {
		case between < 2+14*l.unit && (first > end+4+16*l.unit || last < start-4-16*l.unit):
			home = g
		case between < 1.12*(reach+theirs)+4+18*l.unit:
			return nil, false
		}
	}
	return home, true
}
