package core

import (
	"math"
	"math/rand"
	"slices"

	"github.com/sector-f/hexgrid/internal/latticepath"
)

// shape describes a core apart from its size.
type shape struct {
	kind string
	// count is the number of parts of a row or of a split hexagon.
	count int
	// gap is half of the distance between the parts.
	gap int
	// turns is how often the shape is turned by 60 degrees.
	turns int
}

func newShape(kind string, rng *rand.Rand) shape {
	s := shape{kind: kind, gap: 1 + rng.Intn(2), turns: rng.Intn(6)}
	switch kind {
	case ShapeRow:
		s.count = 2 + rng.Intn(2)
	case ShapeSplit:
		s.count = 3 + 3*rng.Intn(2)
		s.gap = 1
	}
	return s
}

// parts returns the parts of the core around the origin. The size is about the
// distance from the origin to the sides. The function returns nil if the parts would
// be too small.
func (s shape) parts(size int) []region {
	share := func(x float64) int { return int(math.Round(x * float64(size))) }
	hexagon := func(n int) region { return region{[3]int{-n, -n, -n}, [3]int{n, n, n}} }
	const smallest = 2
	var parts []region
	d := latticepath.Direction
	switch s.kind {
	case ShapeHexagon:
		parts = []region{hexagon(size)}
	case ShapeTriangle:
		low, high := share(0.66), share(1.2)
		parts = []region{{[3]int{-low, -low, -low}, [3]int{high, high, high}}}
	case ShapeBar:
		long, short := share(1.35), share(0.55)
		parts = []region{{[3]int{-long, -short, -long}, [3]int{long, short, long}}}
	case ShapeDiamond:
		short, long := share(0.75), share(1.25)
		parts = []region{{[3]int{-short, -short, -long}, [3]int{short, short, long}}}
	case ShapeRow:
		n := share(0.6)
		if s.count == 3 {
			n = share(0.45)
		}
		if n < smallest {
			return nil
		}
		// The origin is the middle between two hexagons only if their distance is
		// even.
		step := n + s.gap
		if s.count == 2 && step%2 == 1 {
			n++
			step++
		}
		for i := range s.count {
			offset := times(d(0).Add(d(1)), step*(2*i-s.count+1)/2)
			parts = append(parts, hexagon(n).add(offset))
		}
	case ShapeTriad:
		n := share(0.52)
		if n < smallest {
			return nil
		}
		for _, i := range []int{0, 2, 4} {
			parts = append(parts, hexagon(n).add(times(d(i), n+s.gap)))
		}
	case ShapeFlower:
		n := (size - 2*s.gap) / 3
		if n < smallest {
			return nil
		}
		parts = append(parts, hexagon(n))
		for i := range 6 {
			parts = append(parts, hexagon(n).add(times(d(i).Add(d(i+1)), n+s.gap)))
		}
	case ShapeSplit:
		if size < 3*smallest {
			return nil
		}
		// A part lies between two of the lines from the center to the corners. In
		// three parts, these are every other line.
		part := region{[3]int{s.gap, s.gap, -size}, [3]int{size, size, size}}
		if s.count == 3 {
			part = region{[3]int{-size, s.gap, -size}, [3]int{size, size, -s.gap}}
		}
		for i := range 6 {
			if s.count == 6 || i%2 == 0 {
				parts = append(parts, part.tight())
			}
			part = part.turn()
		}
	}
	for i := range parts {
		for range s.turns {
			parts[i] = parts[i].turn()
		}
		parts[i] = parts[i].tight()
		if parts[i].empty() {
			return nil
		}
	}
	return parts
}

// smallest returns the smallest size, of at least smallestCore, at which the shape
// has room for its parts.
func (s shape) smallest() int {
	size := smallestCore
	for s.parts(size) == nil {
		size++
	}
	return size
}

// hull returns the smallest region that contains all parts.
func hull(parts []region) region {
	all := parts[0]
	for _, p := range parts[1:] {
		all = all.union(p)
	}
	return all
}

// symmetry returns how often the parts repeat in one turn around the origin.
func symmetry(parts []region) int {
	turned := slices.Clone(parts)
	for turns := 1; turns < 6; turns++ {
		for i := range turned {
			turned[i] = turned[i].turn()
		}
		same := !slices.ContainsFunc(turned, func(r region) bool { return !slices.Contains(parts, r) })
		if same && 6%turns == 0 {
			return 6 / turns
		}
	}
	return 1
}
