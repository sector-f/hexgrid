package void

import "math"

// flow describes where the traces come from and in which direction they run.
type flow struct {
	o Options
	// heading is the direction in which the traces run, or the zero Point if they come from all
	// edges.
	heading Point
	// length is the distance across the canvas in that direction.
	length float64
	// source and beside report which edges have the traces of the board, and which ones have the
	// traces from the sides. The order is top, right, bottom, left.
	source, beside [4]bool
}

const (
	// turnedCost and againstCost are the costs of the steps that do not follow the heading.
	turnedCost  = 1.2
	againstCost = 30
	// horizontalCost is the cost of a horizontal step if there is no heading. No step of a lattice with
	// horizontal steps is vertical, so without this cost, most traces would run to the left and right.
	horizontalCost = 0.8
)

func newFlow(o Options, step [6]Point) flow {
	f := flow{o: o, source: [4]bool{true, true, true, true}}
	const top, right, bottom, left = 0, 1, 2, 3
	// come sets the edges, and x and y are the direction that leads away from them.
	come := func(x, y float64, source ...int) {
		f.heading = Point{X: x, Y: y}
		f.source = [4]bool{}
		for _, edge := range source {
			f.source[edge] = true
		}
		for edge := range f.beside {
			// The edge opposite of a single source has no traces of its own.
			opposite := len(source) == 1 && edge == (source[0]+2)%4
			f.beside[edge] = o.Sides && !f.source[edge] && !opposite
		}
	}
	switch o.From {
	case FromTop:
		come(0, 1, top)
	case FromBottom:
		come(0, -1, bottom)
	case FromLeft:
		come(1, 0, left)
	case FromRight:
		come(-1, 0, right)
	case FromTopLeft:
		come(1, 1, top, left)
	case FromTopRight:
		come(-1, 1, top, right)
	case FromBottomLeft:
		come(1, -1, bottom, left)
	case FromBottomRight:
		come(-1, -1, bottom, right)
	default:
		return f
	}
	if f.heading.X != 0 && f.heading.Y != 0 {
		// From a corner, the traces follow the closest direction of the lattice.
		best := step[0]
		for _, s := range step {
			if dot(s, f.heading) > dot(best, f.heading) {
				best = s
			}
		}
		f.heading = best
	}
	f.length = (math.Abs(f.heading.X)*o.Width + math.Abs(f.heading.Y)*o.Height) / o.Pitch
	return f
}

// directed reports whether the traces have a heading.
func (f flow) directed() bool { return f.heading != Point{} }

// toSource returns the distance from a place to the nearest edge where the traces come from. It is
// negative outside of the canvas.
func (f flow) toSource(p Point) float64 { return f.toNearest(p, f.source) }

// toBeside is like toSource for the traces from the sides.
func (f flow) toBeside(p Point) float64 { return f.toNearest(p, f.beside) }

func (f flow) toNearest(p Point, edges [4]bool) float64 {
	nearest := math.Inf(1)
	for i, d := range f.o.edgeDistances(p) {
		if edges[i] {
			nearest = min(nearest, d)
		}
	}
	return nearest
}

// depth returns how far the traces have come on their way to a place, measured from the edge or
// the corner where they start.
func (f flow) depth(p Point) float64 {
	if !f.directed() {
		return f.toSource(p)
	}
	return dot(p, f.heading) + f.length/2
}

// leadsBack reports whether a step leads almost straight back to where the traces come from. The
// router looks for the ways in this direction. If no direction of the lattice is parallel to the
// heading, the two closest ones count.
func (f flow) leadsBack(step Point) bool { return !f.directed() || dot(step, f.heading) < -0.8 }

// cost returns the extra cost of a step of the router.
func (f flow) cost(step Point) float64 {
	if !f.directed() {
		if math.Abs(step.Y) < 1e-9 && f.o.From != FromVoid {
			return horizontalCost
		}
		return 0
	}
	switch along := dot(step, f.heading); {
	case f.leadsBack(step):
		return 0
	case along > 0.1:
		return againstCost
	}
	return turnedCost
}
