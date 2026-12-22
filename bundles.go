package hexgrid

import (
	"cmp"
	"errors"
	"fmt"
	"math"
	"slices"

	"github.com/sector-f/hexgrid/geometry"
	"github.com/sector-f/hexgrid/internal/gridgeom"
)

// Several traces can leave or enter the same side of a component. The traces at
// one side form a single bundle that is centered on that side, and each trace
// occupies a contiguous group of the bundle's lines. A trace's position within
// the bundle at its source side can differ from its position within the bundle
// at its destination side, so the trace moves from one position to the other
// along the way. It moves at a turn if it can, because the corner of a turn can
// join two straight segments at any two offsets. Otherwise it moves with a short
// jog along a neighboring grid axis.
//
// Several traces can also start or end at the same free cell, which is a cell
// that holds no component of the trace's layer. The traces that leave or enter a
// free cell in the same direction form a bundle in the same way, so that their
// lines and terminal pads stay apart.
//
// A trace can also pass through a free cell where another trace starts or ends,
// in the direction in which the other trace leaves or enters that cell. The
// passing trace then joins the bundle at that cell as well, so that it runs
// beside the other trace instead of on top of it. Once the other trace has
// ended, or before it has started, the passing trace moves back to the position
// that its own bundles give it, at a turn or with a jog.
//
// If the other trace instead leaves or enters that free cell along a grid axis
// that the passing trace does not use there, for example where the passing trace
// turns, the two traces share no bundle. The passing trace then moves aside, away
// from the other trace, so that it clears the other trace's terminal pads. If the
// passing trace moves toward the inside of a turn, it can make one of its two
// moves at that turn.
//
// A trace that shares neither of its sides with another trace, and that passes
// no free end of another trace, stays centered on the lattice line for its whole
// length, exactly as a lone trace always has.

// componentSide identifies one side of a component by the component's position
// and the unit grid step that leads away from the component through that side.
// It also identifies the side through which traces leave or enter a free cell, by
// the free cell's position and the unit grid step that leads away from the cell
// along the traces.
type componentSide struct {
	position GridPosition
	step     GridPosition
}

// gridSteps lists the six unit grid steps in clockwise order as they appear on
// the canvas. The order is the same for the pointy and flat orientations.
var gridSteps = [6]GridPosition{{1, 0}, {0, 1}, {-1, 1}, {-1, 0}, {0, -1}, {1, -1}}

// traceEnd identifies a place where a trace belongs to the bundle at a side. That
// place is the trace's start, the trace's end, or a cell in the middle of the
// trace's path where the trace passes the free start or free end of another
// trace.
type traceEnd struct {
	trace int
	// cell is the index, within the trace's cells, of the cell at the side.
	cell int
	// leaving is true if the trace leaves the cell through the side, as it
	// does at its start. It is false if the trace enters the cell through the
	// side, as it does at its end.
	leaving bool
}

// walk returns the cells of the trace in the order in which they lead away from
// the side, starting with the cell at the side.
func (e traceEnd) walk(cells []GridPosition) []GridPosition {
	if e.leaving {
		return cells[e.cell:]
	}
	reversed := slices.Clone(cells[:e.cell+1])
	slices.Reverse(reversed)
	return reversed
}

// passes reports whether the trace passes through the cell at the side instead
// of starting or ending there.
func (e traceEnd) passes(cells []GridPosition) bool {
	return 0 < e.cell && e.cell < len(cells)-1
}

// endPlacement describes where one end of a trace sits within the bundle at a
// component side.
type endPlacement struct {
	// offset is the distance from the lattice line to the center of the trace's
	// lines. A positive offset lies to the right of the trace's direction of
	// travel, and a negative offset lies to its left.
	offset float64
	// totalLines is the number of lines in the whole bundle.
	totalLines int
	// sharedCells counts the cells, starting with the component's own cell,
	// that the trace shares with at least one other trace of the bundle when
	// the path is followed away from the side. It is 1 if no other trace
	// shares the component's next cell.
	sharedCells int
}

// passPlacement describes where a trace sits within the bundle at a free cell
// that the trace passes through, where another trace starts or ends. cell and
// leaving have the same meaning as in traceEnd.
type passPlacement struct {
	cell      int
	leaving   bool
	placement endPlacement
}

// crossingPlacement describes a cell in the middle of a trace's path where
// another trace starts or ends at a free cell, and where that other trace leaves
// or enters the cell along a grid axis that the passing trace does not use there.
// The passing trace holds offset at that cell, so that it stays clear of the
// other trace's terminal pads.
type crossingPlacement struct {
	cell   int
	offset float64
	// totalLines is the number of lines of the passing trace together with the
	// lines that end at the cell. It sets how far a jog stays from the cell.
	totalLines int
	// insideTurn is true if the trace turns at the cell and moves aside toward
	// the inside of the turn. The trace then clears the terminal pads if only
	// one of the two straight pieces that meet at the turn holds the offset, so
	// the trace can move at the turn.
	insideTurn bool
}

// tracePlan describes how drawLayer draws one trace. The centerline runs
// through the center of the trace's lines, so each line is the centerline
// offset by the line's position within the trace.
type tracePlan struct {
	source      endPlacement
	destination endPlacement
	passes      []passPlacement
	crossings   []crossingPlacement
	centerline  []geometry.Point
	// closed is true if the trace is a closed loop. A closed loop belongs to
	// no bundle at its start and end, so source and destination center it on
	// the lattice line there.
	closed bool
}

// layerTrace identifies one trace of a scene by the index of its layer and its
// index within that layer.
type layerTrace struct {
	layer, trace int
}

// bundleHalfWidth returns the distance from the center of a bundle to the
// centerline of its outermost line.
func bundleHalfWidth(lines int, spacing float64) float64 {
	return float64(lines-1) * spacing / 2
}

// planBundles places every trace of every layer within the bundles at its two
// sides, checks that the bundles fit inside their components, and computes the
// trace's centerline. It returns one plan for each trace, indexed first by layer
// and then by the trace's index within the layer.
//
// If one end of a trace is a free cell, which holds no component of the trace's
// layer, the trace shares a bundle at that end only with the other traces that
// leave or enter the same cell in the same direction. If no other trace does so,
// the trace has no bundle at that end, and it keeps the offset of the bundle at
// its other end for its whole length. A trace whose two ends are free cells that
// it shares with no other trace stays centered on the lattice line.
func planBundles(o Options, layers []preparedLayer) ([][]tracePlan, error) {
	var all []layerTrace
	plans := make([][]tracePlan, len(layers))
	for l, layer := range layers {
		plans[l] = make([]tracePlan, len(layer.traces))
		for t := range layer.traces {
			all = append(all, layerTrace{layer: l, trace: t})
		}
	}
	traceError := func(i int, err error) error {
		ref := all[i]
		return inLayer(layers[ref.layer].name, &TraceError{Trace: ref.trace, Err: err})
	}

	// Group the ends of all traces by the component side that they touch. The
	// list of sides keeps the groups in a fixed order, so that the same scene
	// always reports the same error.
	cells := make([][]GridPosition, len(all))
	lines := make([]int, len(all))
	startSides := make([]componentSide, len(all))
	endSides := make([]componentSide, len(all))
	freeStarts := make([]bool, len(all))
	freeEnds := make([]bool, len(all))
	groups := make(map[componentSide][]traceEnd)
	var sides []componentSide
	for i, ref := range all {
		layer := layers[ref.layer]
		cells[i] = expandCells(layer.positions[ref.trace])
		lines[i] = layer.traces[ref.trace].Lines
		if layer.closes(ref.trace) {
			// A closed loop has no ends, so it joins no bundle at its start
			// cell, and it stays centered on the lattice line there.
			plan := &plans[ref.layer][ref.trace]
			plan.closed = true
			plan.source = endPlacement{totalLines: lines[i], sharedCells: 1}
			plan.destination = plan.source
			continue
		}
		_, sourceFound := layer.components[cells[i][0]]
		_, destinationFound := layer.components[cells[i][len(cells[i])-1]]
		freeStarts[i] = !sourceFound
		freeEnds[i] = !destinationFound
		last := len(cells[i]) - 1
		for _, end := range []traceEnd{{trace: i, cell: 0, leaving: true}, {trace: i, cell: last, leaving: false}} {
			walk := end.walk(cells[i])
			side := componentSide{position: walk[0], step: walk[1].Sub(walk[0])}
			if _, exists := groups[side]; !exists {
				sides = append(sides, side)
			}
			groups[side] = append(groups[side], end)
			if end.leaving {
				startSides[i] = side
			} else {
				endSides[i] = side
			}
		}
	}

	// A closed loop does not move aside where it closes, so another trace
	// cannot start or end at that cell.
	for i, ref := range all {
		if !plans[ref.layer][ref.trace].closed {
			continue
		}
		closure := cells[i][0]
		for _, side := range sides {
			if side.position == closure && isFreeSide(groups[side], freeStarts, freeEnds) {
				return nil, traceError(i, fmt.Errorf("is a closed loop that starts at grid position (%d, %d), where another trace starts or ends; start the loop at another cell of its path", closure.Q, closure.R))
			}
		}
	}

	// A trace that passes through a free cell where another trace starts or
	// ends in the same direction joins the bundle there. A trace that crosses
	// such a cell in another direction moves aside. If the trace spacing is
	// zero, the traces cannot move apart, so they overlap there as they did
	// before.
	if o.TraceSpacing > 0 {
		visits := interiorVisits(cells)
		passes := passingTraces(sides, groups, cells, visits, freeStarts, freeEnds)
		crossings := crossingTraces(o, sides, groups, passes, cells, lines, visits, freeStarts, freeEnds)
		for _, side := range sides {
			groups[side] = append(groups[side], passes[side]...)
		}
		for i, ref := range all {
			plans[ref.layer][ref.trace].crossings = crossings[i]
		}
	}

	for _, side := range sides {
		ends := groups[side]
		placements := placeEnds(ends, lines, cells, o.TraceSpacing)
		for j, end := range ends {
			if placements[j].totalLines > 1 && o.TraceSpacing == 0 {
				if end.leaving && freeStarts[end.trace] {
					return nil, traceError(end.trace, errors.New("starts at the same free cell as another trace but trace spacing is zero"))
				}
				if !end.leaving && freeEnds[end.trace] {
					return nil, traceError(end.trace, errors.New("ends at the same free cell as another trace but trace spacing is zero"))
				}
				return nil, traceError(end.trace, errors.New("shares a component side with another trace but trace spacing is zero"))
			}
			ref := all[end.trace]
			plan := &plans[ref.layer][ref.trace]
			switch {
			case end.passes(cells[end.trace]):
				plan.passes = append(plan.passes, passPlacement{cell: end.cell, leaving: end.leaving, placement: placements[j]})
			case end.leaving:
				plan.source = placements[j]
			default:
				plan.destination = placements[j]
			}
		}
	}

	for i, ref := range all {
		layer := layers[ref.layer]
		trace := layer.traces[ref.trace]
		plan := &plans[ref.layer][ref.trace]
		source, sourceFound := layer.components[trace.Start]
		destination, destinationFound := layer.components[cells[i][len(cells[i])-1]]
		// A free end that no other trace shares has no bundle, so the trace
		// keeps the offset of the bundle at its other end. If neither end has a
		// bundle, placeEnds has already centered both ends.
		lonelyStart := freeStarts[i] && len(groups[startSides[i]]) == 1
		lonelyEnd := freeEnds[i] && len(groups[endSides[i]]) == 1
		if lonelyEnd && !lonelyStart {
			plan.destination = endPlacement{offset: plan.source.offset, totalLines: lines[i], sharedCells: 1}
		}
		if lonelyStart && !lonelyEnd {
			plan.source = endPlacement{offset: plan.destination.offset, totalLines: lines[i], sharedCells: 1}
		}

		// The whole bundle at the source side must fit inside the source
		// component. At the destination, the trace's own lines must fit at the
		// trace's position within the destination side's bundle.
		if sourceFound && bundleHalfWidth(plan.source.totalLines, o.TraceSpacing)+o.TraceStrokeWidth/2 >= source.Radius*sqrt3/2 {
			if plan.source.totalLines > trace.Lines {
				return nil, traceError(i, errors.New("and the traces that share its source side do not fit inside their source component"))
			}
			return nil, traceError(i, errors.New("bundle does not fit inside its source component"))
		}
		if destinationFound {
			margin := o.padRadius()
			if layer.endsAtBorder(ref.trace) {
				margin = 0
			}
			offset := math.Abs(plan.destination.offset) + bundleHalfWidth(trace.Lines, o.TraceSpacing)
			if offset+margin+o.TraceStrokeWidth/2 >= destination.Radius*sqrt3/2 {
				if plan.destination.totalLines > trace.Lines {
					return nil, traceError(i, errors.New("and the traces that share its destination side do not fit inside their destination component"))
				}
				return nil, traceError(i, errors.New("bundle does not fit inside its destination component"))
			}
		}

		centerline, err := traceCenterline(o, layer.positions[ref.trace], cells[i], *plan, source.Radius, destination.Radius)
		if err != nil {
			return nil, traceError(i, err)
		}
		plan.centerline = centerline
	}
	return plans, nil
}

// passingTraces finds the traces that pass through a free cell where another
// trace starts or ends. A side is free if at least one trace starts or ends there
// at a free cell. For each free side, passingTraces returns the traces that pass
// through the side's cell and that leave or enter it through the side.
//
// passingTraces leaves out a trace that follows the same cells as a trace that
// starts or ends at the side, all the way from the side to where both traces
// stop. The two traces then already share the bundle at the side where they
// stop, so they already run apart. It also leaves out a trace that itself starts
// or ends at the side.
func passingTraces(sides []componentSide, groups map[componentSide][]traceEnd, cells [][]GridPosition, visits map[GridPosition][]traceEnd, freeStarts, freeEnds []bool) map[componentSide][]traceEnd {
	passes := make(map[componentSide][]traceEnd)
	for _, side := range sides {
		ends := groups[side]
		if !isFreeSide(ends, freeStarts, freeEnds) {
			continue
		}
		for _, visit := range visits[side.position] {
			traceCells := cells[visit.trace]
			switch side.step {
			case traceCells[visit.cell+1].Sub(traceCells[visit.cell]):
				visit.leaving = true
			case traceCells[visit.cell-1].Sub(traceCells[visit.cell]):
				visit.leaving = false
			default:
				continue
			}
			walk := visit.walk(traceCells)
			skip := slices.ContainsFunc(ends, func(end traceEnd) bool {
				return end.trace == visit.trace || slices.Equal(end.walk(cells[end.trace]), walk)
			})
			if !skip {
				passes[side] = append(passes[side], visit)
			}
		}
	}
	return passes
}

// interiorVisits lists, for each cell, every place where a trace passes through
// that cell without starting or ending there. The leaving field of each visit is
// false.
func interiorVisits(cells [][]GridPosition) map[GridPosition][]traceEnd {
	visits := make(map[GridPosition][]traceEnd)
	for i, traceCells := range cells {
		for k := 1; k+1 < len(traceCells); k++ {
			visits[traceCells[k]] = append(visits[traceCells[k]], traceEnd{trace: i, cell: k})
		}
	}
	return visits
}

// isFreeSide reports whether at least one of the trace ends at a side starts or
// ends at a free cell.
func isFreeSide(ends []traceEnd, freeStarts, freeEnds []bool) bool {
	return slices.ContainsFunc(ends, func(end traceEnd) bool {
		return end.leaving && freeStarts[end.trace] || !end.leaving && freeEnds[end.trace]
	})
}

// crossingTraces finds, for each trace, the cells in the middle of its path
// where it crosses the free start or free end of another trace. At such a cell,
// the other trace leaves or enters the cell along a grid axis that the passing
// trace does not use there, so the two traces share no bundle. The passing trace
// moves aside to the part of the cell that faces away from the other trace, far
// enough that its lines stay one trace spacing away from the other trace's
// terminal pads. It returns the crossings of each trace by the trace's index.
//
// If free ends lie on both sides of the passing trace at the same cell, the
// trace cannot move away from all of them, so crossingTraces leaves out that
// cell and the trace stays where it is. It also leaves out a cell where the
// trace already joins a bundle because it passes a free end in the direction in
// which that end leaves or enters the cell, and a cell where the passing trace
// itself starts or ends.
func crossingTraces(o Options, sides []componentSide, groups map[componentSide][]traceEnd, passes map[componentSide][]traceEnd, cells [][]GridPosition, lines []int, visits map[GridPosition][]traceEnd, freeStarts, freeEnds []bool) map[int][]crossingPlacement {
	type traceCell struct{ trace, cell int }
	joined := make(map[traceCell]bool)
	for _, side := range sides {
		for _, pass := range passes[side] {
			joined[traceCell{pass.trace, pass.cell}] = true
		}
	}

	// need records, for one cell of one trace, the sides of the trace on which
	// free ends lie and the largest number of lines that end there together.
	type need struct {
		onRight, onLeft bool
		endLines        int
	}
	needs := make(map[traceCell]*need)
	var order []traceCell
	for _, side := range sides {
		ends := groups[side]
		if !isFreeSide(ends, freeStarts, freeEnds) {
			continue
		}
		endLines := 0
		for _, end := range ends {
			endLines += lines[end.trace]
		}
		for _, visit := range visits[side.position] {
			key := traceCell{visit.trace, visit.cell}
			back, out := neighborSteps(cells[visit.trace], visit.cell)
			sameAxis := side.step == back || side.step == out
			ownEnd := slices.ContainsFunc(ends, func(end traceEnd) bool { return end.trace == visit.trace })
			if sameAxis || ownEnd || joined[key] {
				continue
			}
			n := needs[key]
			if n == nil {
				n = &need{}
				needs[key] = n
				order = append(order, key)
			}
			if raysClockwise(out, side.step) < raysClockwise(out, back) {
				n.onRight = true
			} else {
				n.onLeft = true
			}
			n.endLines = max(n.endLines, endLines)
		}
	}

	crossings := make(map[int][]crossingPlacement)
	for _, key := range order {
		n := needs[key]
		if n.onRight && n.onLeft {
			continue
		}
		// Count the grid axes that leave the cell on each side of the trace.
		// The side with fewer axes is the inside of the trace's turn there.
		back, out := neighborSteps(cells[key.trace], key.cell)
		rightAxes := raysClockwise(out, back) - 1
		leftAxes := 4 - rightAxes
		distance := bundleHalfWidth(lines[key.trace], o.TraceSpacing) + bundleHalfWidth(n.endLines, o.TraceSpacing) + o.TraceSpacing
		crossing := crossingPlacement{cell: key.cell, totalLines: lines[key.trace] + n.endLines}
		if n.onRight {
			crossing.offset = -distance
			crossing.insideTurn = leftAxes < rightAxes
		} else {
			crossing.offset = distance
			crossing.insideTurn = rightAxes < leftAxes
		}
		crossings[key.trace] = append(crossings[key.trace], crossing)
	}
	return crossings
}

// neighborSteps returns the unit grid step from the cell with index k of a
// trace's cells back to the cell before it, and the step forward to the cell
// after it.
func neighborSteps(cells []GridPosition, k int) (back, out GridPosition) {
	return cells[k-1].Sub(cells[k]), cells[k+1].Sub(cells[k])
}

// raysClockwise returns the number of sixths of a full turn that lie clockwise
// on the canvas from the unit grid step from to the unit grid step to.
func raysClockwise(from, to GridPosition) int {
	return (slices.Index(gridSteps[:], to) - slices.Index(gridSteps[:], from) + 6) % 6
}

// placeEnds orders the trace ends at one component side from left to right, as
// seen when looking out of the component through that side, and it returns the
// placement of each end in the order of ends.
//
// The order compares the turns that the traces make as they lead away from the
// side. Where two traces separate, the trace that turns further left takes the
// lines on the left. A trace that ends before it separates from another trace
// counts as continuing straight ahead. If two traces never separate, the trace
// that comes first in the list takes the lines on the left where it leaves a
// side and on the right where it enters one, so that the two traces keep the
// same order along their whole shared path.
func placeEnds(ends []traceEnd, lines []int, cells [][]GridPosition, spacing float64) []endPlacement {
	walks := make([][]GridPosition, len(ends))
	turns := make([][]int, len(ends))
	longest := 0
	for j, end := range ends {
		walks[j] = end.walk(cells[end.trace])
		turns[j] = turnSequence(walks[j])
		longest = max(longest, len(turns[j]))
	}
	// Pad the turn sequences with zeros so that a trace that ends early compares
	// as if it continued straight ahead.
	for j := range turns {
		turns[j] = append(turns[j], make([]int, longest-len(turns[j]))...)
	}
	tieBreak := func(end traceEnd) int {
		if end.leaving {
			return end.trace
		}
		return -end.trace - 1
	}
	order := make([]int, len(ends))
	totalLines := 0
	for j, end := range ends {
		order[j] = j
		totalLines += lines[end.trace]
	}
	slices.SortFunc(order, func(a, b int) int {
		return cmp.Or(slices.Compare(turns[a], turns[b]), cmp.Compare(tieBreak(ends[a]), tieBreak(ends[b])))
	})

	placements := make([]endPlacement, len(ends))
	firstLine := 0
	for _, j := range order {
		traceLines := lines[ends[j].trace]
		// This offset is measured looking away from the side. Where a trace
		// enters the side, that direction is the reverse of the trace's
		// direction of travel, so the offset changes sign.
		offset := (float64(firstLine) + float64(traceLines-1)/2 - float64(totalLines-1)/2) * spacing
		if !ends[j].leaving {
			offset = -offset
		}
		shared := 1
		for other := range ends {
			if other != j {
				shared = max(shared, commonPrefixLength(walks[j], walks[other]))
			}
		}
		placements[j] = endPlacement{offset: offset, totalLines: totalLines, sharedCells: shared}
		firstLine += traceLines
	}
	return placements
}

// centerPiece is a straight piece of a trace's centerline. It runs parallel to
// the lattice line from the point from to the point to, at the given offset to
// the right of that line. If jogBefore is true, a diagonal jog joins the piece to
// the piece before it. Otherwise the two pieces meet at a corner.
type centerPiece struct {
	from, to  geometry.Point
	offset    float64
	jogBefore bool
}

// station is a stretch of a trace's path along which the trace holds the offset
// of one of its bundles, because it shares the cells of the stretch with other
// traces of that bundle. A station can also be a single cell where the trace
// moves aside for the free end of another trace that crosses its path.
type station struct {
	// first and last are the indices of the first and last cells of the
	// stretch within the trace's cells.
	first, last int
	placement   endPlacement
	// enterAtTurn is true if the trace can reach the station's offset at a
	// turn at the station's first cell, so that the piece that ends at that
	// cell keeps the previous offset. leaveAtTurn is true if the trace can
	// leave the station's offset at a turn at the station's last cell.
	enterAtTurn, leaveAtTurn bool
	// name describes the bundle in error messages.
	name string
}

// offsetChange describes where a trace moves from one offset to the next. If jog
// is false, the trace moves at the corner of the turn at the cell with index
// cell. If jog is true, the trace moves with a jog on the straight stretch that
// leaves that cell, and the middle of the jog lies at the distance jogMiddle from
// the cell's center.
type offsetChange struct {
	cell      int
	jog       bool
	jogMiddle float64
	offset    float64
}

// traceCenterline returns the centerline of a trace that moves between its
// offsets in the bundles along its path. The trace starts at its offset in the
// source bundle and ends at its offset in the destination bundle. If it passes a
// free cell where another trace starts or ends, it also holds its offset in the
// bundle at that cell while it shares cells with the other trace. If it crosses
// a free cell where another trace starts or ends in a different direction, it
// moves aside at that cell.
//
// The trace holds each offset while it shares cells with the other traces of
// that offset's bundle, and it reaches the next offset before it shares cells
// with the other traces of the next bundle. In between, it changes offset at the
// first turn, or with a jog if it does not turn there. If the trace starts at a
// free cell, sourceRadius is zero, and if it ends at a free cell,
// destinationRadius is zero.
func traceCenterline(o Options, positions, cells []GridPosition, plan tracePlan, sourceRadius, destinationRadius float64) ([]geometry.Point, error) {
	point := func(position GridPosition) geometry.Point {
		return gridgeom.PositionToPoint(position.Q, position.R, o.Width, o.Height, o.Grid.Pitch, o.Orientation)
	}
	last := len(cells) - 1
	var middle []station
	for _, pass := range plan.passes {
		shared := pass.placement.sharedCells - 1
		s := station{
			first:       pass.cell,
			last:        pass.cell + shared,
			placement:   pass.placement,
			enterAtTurn: true,
			leaveAtTurn: true,
			name:        "the bundle where it passes the free end of another trace",
		}
		if !pass.leaving {
			s.first, s.last = pass.cell-shared, pass.cell
		}
		middle = append(middle, s)
	}
	for _, crossing := range plan.crossings {
		middle = append(middle, station{
			first:       crossing.cell,
			last:        crossing.cell,
			placement:   endPlacement{offset: crossing.offset, totalLines: crossing.totalLines, sharedCells: 1},
			enterAtTurn: crossing.insideTurn,
			leaveAtTurn: crossing.insideTurn,
			name:        "the place where it moves aside for the free end of another trace",
		})
	}
	slices.SortFunc(middle, func(a, b station) int { return cmp.Compare(a.first, b.first) })
	sourceName, destinationName := "the bundle at its source side", "the bundle at its destination side"
	if plan.closed {
		sourceName = "the center of the cell where the loop closes"
		destinationName = sourceName
	}
	stations := []station{{first: 0, last: plan.source.sharedCells - 1, placement: plan.source, leaveAtTurn: true, name: sourceName}}
	stations = append(stations, middle...)
	stations = append(stations, station{first: last - (plan.destination.sharedCells - 1), last: last, placement: plan.destination, enterAtTurn: true, name: destinationName})

	centered := !slices.ContainsFunc(stations, func(s station) bool { return s.placement.offset != 0 })
	if centered {
		// A centered trace follows its waypoints exactly, as it always has.
		points := make([]geometry.Point, len(positions))
		for i, position := range positions {
			points[i] = point(position)
		}
		return points, nil
	}

	// Find the cells where the path turns. bounds also holds the first and last
	// cells, so that consecutive bounds mark the ends of each straight piece of
	// the path.
	bounds := []int{0}
	for i := 1; i < last; i++ {
		if cells[i+1].Sub(cells[i]) != cells[i].Sub(cells[i-1]) {
			bounds = append(bounds, i)
		}
	}
	bounds = append(bounds, last)

	// clearance returns how far a jog must stay from the cell with the given
	// index. The jog stays clear of the components at the ends of the trace
	// and of the corners where other traces of the bundle leave or join the
	// lattice line. If the cell is a free cell where traces start or end, the
	// jog also stays clear of the terminal pads of the bundle at that cell.
	clearance := func(cell int, bundle endPlacement) float64 {
		if cell == 0 && sourceRadius > 0 {
			return sourceRadius
		}
		if cell == last && destinationRadius > 0 {
			return destinationRadius
		}
		return 2*bundleHalfWidth(bundle.totalLines, o.TraceSpacing) + o.TraceSpacing
	}

	// held is the station that reaches furthest along the path so far. A
	// station can end before the station ahead of it ends, so the trace must
	// keep its offset until the last cell of held.
	var changes []offsetChange
	held := &stations[0]
	for i := 1; i < len(stations); i++ {
		previous, next := stations[i-1], &stations[i]
		// The trace can change offset anywhere from the last cell that it
		// shares with the earlier bundles to the first cell of the next one.
		freeFrom, freeTo := held.last, next.first
		nearStation := *held
		if next.last >= held.last {
			held = next
		}
		if previous.placement.offset == next.placement.offset {
			continue
		}
		lowest, highest := freeFrom, freeTo
		if !nearStation.leaveAtTurn {
			lowest++
		}
		if !next.enterAtTurn {
			highest--
		}
		turn := slices.IndexFunc(bounds[1:len(bounds)-1], func(bound int) bool { return lowest <= bound && bound <= highest })
		if turn >= 0 {
			bound := bounds[1+turn]
			changes = append(changes, offsetChange{cell: bound, offset: next.placement.offset})
			// A turn can move the trace only once. If the trace has
			// reached a single-cell station at the turn at that cell, it
			// must leave the station somewhere else.
			if bound == next.last {
				next.leaveAtTurn = false
			}
			continue
		}
		if freeFrom >= freeTo {
			return nil, fmt.Errorf("cannot move from its position in %s to its position in %s, because it shares every cell with other traces of those bundles", previous.name, next.name)
		}

		// No usable turn lies in the free cells, so the cells from freeFrom
		// to freeTo lie on one straight piece. The jog runs along the
		// neighboring grid axis, 60 degrees from the direction of travel, and
		// it sits in the middle of the free stretch.
		stretch := float64(freeTo-freeFrom) * o.Grid.Pitch
		nearClearance := clearance(freeFrom, nearStation.placement)
		farClearance := clearance(freeTo, next.placement)
		if stretch-nearClearance-farClearance < jogLength(previous.placement.offset, next.placement.offset) {
			return nil, fmt.Errorf("does not have room for the jog that moves it from its position in %s to its position in %s", previous.name, next.name)
		}
		changes = append(changes, offsetChange{
			cell:      freeFrom,
			jog:       true,
			jogMiddle: (nearClearance + stretch - farClearance) / 2,
			offset:    next.placement.offset,
		})
	}

	// Build the pieces of the centerline. Each straight piece of the path
	// starts at the offset that the trace has when it reaches the piece. A
	// change at the turn that starts the piece sets the piece's offset, and
	// each jog on the piece splits it in two.
	var pieces []centerPiece
	offset := plan.source.offset
	for j := 0; j+1 < len(bounds); j++ {
		if len(changes) > 0 && !changes[0].jog && changes[0].cell == bounds[j] {
			offset = changes[0].offset
			changes = changes[1:]
		}
		from, to := point(cells[bounds[j]]), point(cells[bounds[j+1]])
		direction := unitVector(sub(to, from))
		piece := centerPiece{from: from, to: to, offset: offset}
		for len(changes) > 0 && changes[0].jog && changes[0].cell < bounds[j+1] {
			change := changes[0]
			changes = changes[1:]
			middle := add(point(cells[change.cell]), scale(direction, change.jogMiddle))
			length := jogLength(offset, change.offset)
			piece.to = add(middle, scale(direction, -length/2))
			pieces = append(pieces, piece)
			piece = centerPiece{from: add(middle, scale(direction, length/2)), to: to, offset: change.offset, jogBefore: true}
			offset = change.offset
		}
		pieces = append(pieces, piece)
	}
	return joinPieces(pieces), nil
}

// jogLength returns the distance along the direction of travel that a jog covers
// when it moves a trace from one offset to another. The jog runs 60 degrees away
// from the direction of travel.
func jogLength(from, to float64) float64 {
	return math.Abs(to-from) / sqrt3
}

// joinPieces returns the polyline that runs along the pieces of a centerline.
// Two pieces that meet at a corner are joined where their offset lines
// intersect, and a jog is joined with a straight diagonal.
func joinPieces(pieces []centerPiece) []geometry.Point {
	shifted := func(p geometry.Point, piece centerPiece) geometry.Point {
		direction := unitVector(sub(piece.to, piece.from))
		normal := geometry.Point{X: -direction.Y, Y: direction.X}
		return add(p, scale(normal, piece.offset))
	}
	points := []geometry.Point{shifted(pieces[0].from, pieces[0])}
	for j := 1; j < len(pieces); j++ {
		previous, next := pieces[j-1], pieces[j]
		if next.jogBefore {
			points = append(points, shifted(previous.to, previous), shifted(next.from, next))
			continue
		}
		// Intersect the two offset lines.
		p1, d1 := shifted(previous.to, previous), unitVector(sub(previous.to, previous.from))
		p2, d2 := shifted(next.from, next), unitVector(sub(next.to, next.from))
		t := cross(sub(p2, p1), d2) / cross(d1, d2)
		points = append(points, add(p1, scale(d1, t)))
	}
	lastPiece := pieces[len(pieces)-1]
	return append(points, shifted(lastPiece.to, lastPiece))
}

// expandCells lists every cell along a path whose segments lie on grid axes,
// including the cells that the path's waypoints omit.
func expandCells(positions []GridPosition) []GridPosition {
	cells := []GridPosition{positions[0]}
	for i := 1; i < len(positions); i++ {
		delta := positions[i].Sub(positions[i-1])
		step := GridPosition{Q: cmp.Compare(delta.Q, 0), R: cmp.Compare(delta.R, 0)}
		for range positions[i].DistanceTo(positions[i-1]) {
			cells = append(cells, cells[len(cells)-1].Add(step))
		}
	}
	return cells
}

// turnSequence returns the turn that a walk along cells makes at each cell
// between its first and last cells, as turnBetween counts them.
func turnSequence(cells []GridPosition) []int {
	var turns []int
	for i := 2; i < len(cells); i++ {
		turns = append(turns, turnBetween(cells[i-1].Sub(cells[i-2]), cells[i].Sub(cells[i-1])))
	}
	return turns
}

// turnBetween returns the turn from one unit grid step to the next, counted in
// sixths of a full turn. A negative value is a turn to the left (counterclockwise
// on the canvas), a positive value is a turn to the right, and zero means that the
// path continues straight ahead. The steps must not point in opposite directions.
func turnBetween(from, to GridPosition) int {
	turn := (slices.Index(gridSteps[:], to) - slices.Index(gridSteps[:], from) + 6) % 6
	if turn > 3 {
		turn -= 6
	}
	return turn
}

// commonPrefixLength returns the number of leading cells that a and b share.
func commonPrefixLength(a, b []GridPosition) int {
	n := 0
	for n < len(a) && n < len(b) && a[n] == b[n] {
		n++
	}
	return n
}

func add(a, b geometry.Point) geometry.Point { return geometry.Point{X: a.X + b.X, Y: a.Y + b.Y} }
func scale(p geometry.Point, factor float64) geometry.Point {
	return geometry.Point{X: p.X * factor, Y: p.Y * factor}
}
func cross(a, b geometry.Point) float64 { return a.X*b.Y - a.Y*b.X }
func unitVector(p geometry.Point) geometry.Point {
	return scale(p, 1/math.Hypot(p.X, p.Y))
}
