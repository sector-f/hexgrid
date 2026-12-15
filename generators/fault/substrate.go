package fault

import (
	"math/rand"

	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/internal/latticepath"
)

// substrateDirections lists the directions, as indexes into
// latticepath.Directions, along which the substrate connects its components.
// The substrate uses the first SubstrateAxes entries, which are east,
// southeast, and northeast in the pointy orientation.
var substrateDirections = []int{0, 1, 5}

// substrate is the regular lattice of components and traces that the fractures
// break.
type substrate struct {
	spacing    int
	directions []int
	// positions lists the substrate components in a fixed order.
	positions []hexgrid.GridPosition
	isPresent map[hexgrid.GridPosition]bool
}

// newSubstrate places a substrate component at each of the cells whose two
// axial coordinates are both multiples of SubstrateSpacing. Those cells form a
// triangular lattice whose neighbors lie SubstrateSpacing steps apart along
// every lattice axis.
func newSubstrate(o Options, cells []hexgrid.GridPosition) *substrate {
	s := &substrate{
		spacing:    o.SubstrateSpacing,
		directions: substrateDirections[:o.SubstrateAxes],
		isPresent:  make(map[hexgrid.GridPosition]bool),
	}
	for _, cell := range cells {
		if mod(cell.Q, s.spacing) != 0 || mod(cell.R, s.spacing) != 0 {
			continue
		}
		s.positions = append(s.positions, cell)
		s.isPresent[cell] = true
	}
	return s
}

// components returns the substrate components. A component that a fracture
// passes through buckles into a larger double or triple component, and the
// impacts destroy the components in their craters.
func (s *substrate) components(rng *rand.Rand, f *fractures) []hexgrid.GridComponent {
	var result []hexgrid.GridComponent
	for _, position := range s.positions {
		if f.inCrater(position) {
			continue
		}
		component := hexgrid.GridComponent{
			Position:    position,
			Style:       hexgrid.ComponentStyleSingle,
			RadiusScale: substrateScale,
		}
		if f.isCracked[position] {
			component.Style = hexgrid.ComponentStyleDouble
			if rng.Intn(2) == 0 {
				component.Style = hexgrid.ComponentStyleTriple
			}
			component.RadiusScale = buckledScale
		}
		result = append(result, component)
	}
	return result
}

// traces returns the substrate traces. Each trace connects a component to its
// neighbor along one of the substrate's directions. If fractures or craters cut
// the trace, traces returns the uncut stretches of the trace as separate stubs,
// and each stub ends in a terminal pad where it was cut.
func (s *substrate) traces(f *fractures) []hexgrid.GridTrace {
	var result []hexgrid.GridTrace
	for _, from := range s.positions {
		for _, index := range s.directions {
			step := latticepath.Directions[index]
			to := from
			for range s.spacing {
				to = to.Add(step)
			}
			if !s.isPresent[to] {
				continue
			}
			// A stub is a stretch of cells that no fracture or crater cuts.
			// The components at both ends survive a fracture that passes
			// through them, but not a crater.
			var stub []hexgrid.GridPosition
			cell := from
			for i := 0; i <= s.spacing; i++ {
				isComponent := i == 0 || i == s.spacing
				if f.inCrater(cell) || (f.isCracked[cell] && !isComponent) {
					result = appendStub(result, stub, false)
					stub = nil
				} else {
					stub = append(stub, cell)
				}
				cell = cell.Add(step)
			}
			// If the last cell was cut, stub is empty, and appendStub adds
			// nothing.
			result = appendStub(result, stub, true)
		}
	}
	return result
}

// appendStub appends a straight trace along the cells of stub if stub spans at
// least one step. endsAtComponent reports whether the last cell of stub holds a
// component.
func appendStub(traces []hexgrid.GridTrace, stub []hexgrid.GridPosition, endsAtComponent bool) []hexgrid.GridTrace {
	if len(stub) < 2 {
		return traces
	}
	return append(traces, hexgrid.GridTrace{
		Start:        stub[0],
		Path:         []hexgrid.GridPosition{stub[len(stub)-1]},
		Lines:        1,
		HideTerminal: endsAtComponent,
	})
}
