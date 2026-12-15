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
// A trace that shares neither of its sides with another trace stays centered on
// the lattice line for its whole length, exactly as a lone trace always has.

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

// traceEnd identifies the start of a trace if atStart is true, and the end of the
// trace otherwise.
type traceEnd struct {
	trace   int
	atStart bool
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

// tracePlan describes how drawLayer draws one trace. The centerline runs
// through the center of the trace's lines, so each line is the centerline
// offset by the line's position within the trace.
type tracePlan struct {
	source      endPlacement
	destination endPlacement
	centerline  []geometry.Point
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
		_, sourceFound := layer.components[cells[i][0]]
		_, destinationFound := layer.components[cells[i][len(cells[i])-1]]
		freeStarts[i] = !sourceFound
		freeEnds[i] = !destinationFound
		for _, end := range []traceEnd{{trace: i, atStart: true}, {trace: i, atStart: false}} {
			walk := walkAway(cells[i], end.atStart)
			side := componentSide{position: walk[0], step: walk[1].Sub(walk[0])}
			if _, exists := groups[side]; !exists {
				sides = append(sides, side)
			}
			groups[side] = append(groups[side], end)
			if end.atStart {
				startSides[i] = side
			} else {
				endSides[i] = side
			}
		}
	}

	for _, side := range sides {
		ends := groups[side]
		placements := placeEnds(ends, lines, cells, o.TraceSpacing)
		for j, end := range ends {
			if placements[j].totalLines > 1 && o.TraceSpacing == 0 {
				if end.atStart && freeStarts[end.trace] {
					return nil, traceError(end.trace, errors.New("starts at the same free cell as another trace but trace spacing is zero"))
				}
				if !end.atStart && freeEnds[end.trace] {
					return nil, traceError(end.trace, errors.New("ends at the same free cell as another trace but trace spacing is zero"))
				}
				return nil, traceError(end.trace, errors.New("shares a component side with another trace but trace spacing is zero"))
			}
			ref := all[end.trace]
			if end.atStart {
				plans[ref.layer][ref.trace].source = placements[j]
			} else {
				plans[ref.layer][ref.trace].destination = placements[j]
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
			margin := o.NodeRadius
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

// placeEnds orders the trace ends at one component side from left to right, as
// seen when looking out of the component through that side, and it returns the
// placement of each end in the order of ends.
//
// The order compares the turns that the traces make as they lead away from the
// side. Where two traces separate, the trace that turns further left takes the
// lines on the left. A trace that ends before it separates from another trace
// counts as continuing straight ahead. If two traces never separate, the trace
// that comes first in the list takes the lines on the left at its start and on
// the right at its end, so that the two traces keep the same order along their
// whole shared path.
func placeEnds(ends []traceEnd, lines []int, cells [][]GridPosition, spacing float64) []endPlacement {
	walks := make([][]GridPosition, len(ends))
	turns := make([][]int, len(ends))
	longest := 0
	for j, end := range ends {
		walks[j] = walkAway(cells[end.trace], end.atStart)
		turns[j] = turnSequence(walks[j])
		longest = max(longest, len(turns[j]))
	}
	// Pad the turn sequences with zeros so that a trace that ends early compares
	// as if it continued straight ahead.
	for j := range turns {
		turns[j] = append(turns[j], make([]int, longest-len(turns[j]))...)
	}
	tieBreak := func(end traceEnd) int {
		if end.atStart {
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
		// This offset is measured looking away from the side. At the end of a
		// trace, that direction is the reverse of the trace's direction of
		// travel, so the offset changes sign.
		offset := (float64(firstLine) + float64(traceLines-1)/2 - float64(totalLines-1)/2) * spacing
		if !ends[j].atStart {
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

// traceCenterline returns the centerline of a trace that moves from its offset
// in the source bundle to its offset in the destination bundle. The trace stays
// at its source offset while it shares cells with the other traces of the source
// bundle, and it reaches its destination offset before it shares cells with the
// other traces of the destination bundle. In between, it changes offset at the
// first turn, or with a jog if it does not turn there. If the trace starts at a
// free cell, sourceRadius is zero, and if it ends at a free cell,
// destinationRadius is zero.
func traceCenterline(o Options, positions, cells []GridPosition, plan tracePlan, sourceRadius, destinationRadius float64) ([]geometry.Point, error) {
	point := func(position GridPosition) geometry.Point {
		return gridgeom.PositionToPoint(position.Q, position.R, o.Width, o.Height, o.Grid.Pitch, o.Orientation)
	}
	source, destination := plan.source, plan.destination
	if source.offset == 0 && destination.offset == 0 {
		// A centered trace follows its waypoints exactly, as it always has.
		points := make([]geometry.Point, len(positions))
		for i, position := range positions {
			points[i] = point(position)
		}
		return points, nil
	}

	// Split the path into straight pieces at the cells where it turns.
	last := len(cells) - 1
	bounds := []int{0}
	for i := 1; i < last; i++ {
		if cells[i+1].Sub(cells[i]) != cells[i].Sub(cells[i-1]) {
			bounds = append(bounds, i)
		}
	}
	bounds = append(bounds, last)
	pieces := make([]centerPiece, len(bounds)-1)
	for j := range pieces {
		pieces[j] = centerPiece{from: point(cells[bounds[j]]), to: point(cells[bounds[j+1]]), offset: source.offset}
	}
	if source.offset == destination.offset {
		return joinPieces(pieces), nil
	}

	// The trace can change offset anywhere from the last cell that it shares
	// with the source bundle to the first cell that it shares with the
	// destination bundle.
	freeFrom := source.sharedCells - 1
	freeTo := last - (destination.sharedCells - 1)
	for j := 1; j < len(bounds)-1; j++ {
		if freeFrom <= bounds[j] && bounds[j] <= freeTo {
			for k := j; k < len(pieces); k++ {
				pieces[k].offset = destination.offset
			}
			return joinPieces(pieces), nil
		}
	}
	if freeFrom >= freeTo {
		return nil, fmt.Errorf("cannot move from its position in the bundle at its source side to its position in the bundle at its destination side, because it shares every cell with other traces of those bundles")
	}

	// No turn lies in the free cells, so they all lie on one straight piece.
	// The jog runs along the neighboring grid axis, 60 degrees from the
	// direction of travel, and it sits in the middle of the free stretch,
	// clear of the components and of the corners where other traces leave or
	// join the lattice line. If the trace starts or ends at a free cell, the
	// jog also stays clear of the terminal pads of the bundle at that cell.
	piece := 0
	for piece+1 < len(pieces) && bounds[piece+1] <= freeFrom {
		piece++
	}
	start := point(cells[freeFrom])
	direction := unitVector(sub(point(cells[freeFrom+1]), start))
	stretch := float64(freeTo-freeFrom) * o.Grid.Pitch
	clearance := func(cell int, radius float64, bundle endPlacement) float64 {
		if (cell == 0 || cell == last) && radius > 0 {
			return radius
		}
		return 2*bundleHalfWidth(bundle.totalLines, o.TraceSpacing) + o.TraceSpacing
	}
	nearClearance := clearance(freeFrom, sourceRadius, source)
	farClearance := clearance(freeTo, destinationRadius, destination)
	jogLength := math.Abs(destination.offset-source.offset) / sqrt3
	if stretch-nearClearance-farClearance < jogLength {
		return nil, fmt.Errorf("does not have room for the jog that moves it from its position in the bundle at its source side to its position in the bundle at its destination side")
	}
	middle := (nearClearance + stretch - farClearance) / 2
	before := centerPiece{
		from:   pieces[piece].from,
		to:     add(start, scale(direction, middle-jogLength/2)),
		offset: source.offset,
	}
	after := centerPiece{
		from:      add(start, scale(direction, middle+jogLength/2)),
		to:        pieces[piece].to,
		offset:    destination.offset,
		jogBefore: true,
	}
	for k := piece + 1; k < len(pieces); k++ {
		pieces[k].offset = destination.offset
	}
	pieces = slices.Replace(pieces, piece, piece+1, before, after)
	return joinPieces(pieces), nil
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

// walkAway returns the cells of a trace in the order in which they lead away
// from the trace's start if atStart is true, or away from its end otherwise.
func walkAway(cells []GridPosition, atStart bool) []GridPosition {
	if atStart {
		return cells
	}
	reversed := slices.Clone(cells)
	slices.Reverse(reversed)
	return reversed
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
