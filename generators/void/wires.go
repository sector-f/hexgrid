package void

import (
	"cmp"
	"context"
	"errors"
	"iter"
	"maps"
	"math"
	"math/rand"
	"slices"

	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/geometry"
	"github.com/sector-f/hexgrid/internal/genutil"
	"github.com/sector-f/hexgrid/internal/latticepath"
)

// The radii of the pads, in pitches.
const (
	dotRadius  = 0.32
	ringRadius = 0.44
)

// wire is a trace from the edge of the canvas or from the void to a pad, or the parallel traces of a breach.
type wire struct {
	hexgrid.GridTrace
	bundle int
	// breach is the index of the breach, or -1.
	breach int
	// start is the first cell of the way, and fromCorner reports whether the wire starts at a corner of
	// the void.
	start      int
	fromCorner bool
}

func (w wire) end() hexgrid.GridPosition { return w.Path[len(w.Path)-1] }

// newWire returns a wire that follows the cells of a way.
func (b *board) newWire(way []int, lines, bundle, breach int) wire {
	path := make([]hexgrid.GridPosition, 0, len(way)+1)
	// The wire starts one step before the way.
	first, second := b.cells[way[0]], b.cells[way[1]]
	path = append(path, first.Add(first.Sub(second)))
	for _, cell := range way {
		path = append(path, b.cells[cell])
	}
	return wire{hexgrid.GridTrace{Start: path[0], Path: latticepath.CompressPath(path), Lines: lines, HideTerminal: breach >= 0}, bundle, breach, way[0], false}
}

// route connects the breaches and the pads with the edge of the canvas.
func (p *picture) route(ctx context.Context) error {
	pads := p.board.placePads(p.thing, stageRand(*p.o.Seed, stagePads))
	p.places = pads
	if p.thing.emits {
		return p.routeFromVoid(ctx, pads)
	}
	border := 0
	if p.thing.bordered {
		for border < len(pads) && p.board.steps[pads[border]] == p.thing.moat {
			border++
		}
	}
	corners := p.orderCorners(pads)
	order, err := p.orderBorder(ctx, pads, corners, border)
	if err != nil {
		return err
	}
	r := p.startRouter(pads)
	if e := p.thing.eclipse; e != nil {
		p.routeBreaches(r, e)
	}
	add := func(way []int, bundle int, ok bool) {
		if ok {
			p.wires = append(p.wires, p.board.newWire(way, 1, bundle, -1))
		}
	}
	r.connectCorners(corners, add)
	for _, pad := range append(order, pads[border:]...) {
		if err := genutil.CheckContext(ctx); err != nil {
			return err
		}
		add(r.connectPad(pad))
	}
	return nil
}

// routeFromVoid connects the pads with the void.
func (p *picture) routeFromVoid(ctx context.Context, pads []int) error {
	r := p.startRouter(pads)
	used, err := p.routeFromCorners(ctx, r, pads)
	if err != nil {
		return err
	}
	for _, pad := range pads {
		if err := genutil.CheckContext(ctx); err != nil {
			return err
		}
		if used[pad] {
			continue
		}
		if way, bundle, ok := r.connectPad(pad); ok {
			p.wires = append(p.wires, p.board.newWire(way, 1, bundle, -1))
		}
	}
	return nil
}

// routeFromCorners adds a trace from each corner of the void, and it returns the cells of their pads.
// These traces come first, so that no other one is in their way.
func (p *picture) routeFromCorners(ctx context.Context, r *router, pads []int) (map[int]bool, error) {
	used := map[int]bool{}
	starts := p.board.starts
	defer func() { p.board.starts = starts }()
	var lines [][]Point
	for _, cell := range slices.Sorted(maps.Keys(p.thing.corners)) {
		// Only this corner is open for now.
		p.board.starts = make([][6]bool, len(starts))
		for _, d := range p.board.cornerExits(p.thing, cell) {
			p.board.starts[cell][(d+3)%6] = true
		}
		for end := range p.cornerEnds(cell, pads) {
			if err := genutil.CheckContext(ctx); err != nil {
				return nil, err
			}
			if used[end] {
				continue
			}
			squares, limits := slices.Clone(r.squares), slices.Clone(r.limits)
			// The trace is alone in its bundle, so that it starts exactly at the corner.
			way, bundle, ok := r.connect(end, []int{0, 1, 2, 3, 4, 5}, 1, 1)
			if ok {
				w := p.board.newWire(way, 1, bundle, -1)
				w.fromCorner = true
				var line []Point
				for _, c := range way {
					line = append(line, p.board.at[c])
				}
				line = p.fromCorner(withoutFlatCorners(line), w)
				tooClose := func(other []Point) bool { return !stayApart(line, other, 2*p.o.padRoom()) }
				if p.reaches(line, w) && !turnsBack(line) && !slices.ContainsFunc(lines, tooClose) {
					p.wires, lines = append(p.wires, w), append(lines, line)
					used[end] = true
					r.close(end)
					break
				}
			}
			r.squares, r.limits = squares, limits
		}
	}
	return used, nil
}

// cornerEnds yields the cells where a trace from a corner of the void can end, with the best ones first.
// They are the pads in front of the corner, then the other pads, and then the cells without a pad.
func (p *picture) cornerEnds(corner int, pads []int) iter.Seq[int] {
	b := p.board
	at := p.thing.corners[corner]
	out := sub(at, middleOf(p.thing.walls[0]))
	inFront := func(cell int) bool {
		way := sub(b.at[cell], at)
		return dot(way, out) > 0.85*apart(way, Point{})*apart(out, Point{})
	}
	nearest := func(x, y int) int { return cmp.Compare(apart(b.at[x], at), apart(b.at[y], at)) }
	return func(yield func(int) bool) {
		var others []int
		for _, pad := range pads {
			if !inFront(pad) {
				others = append(others, pad)
			} else if !yield(pad) {
				return
			}
		}
		slices.SortStableFunc(others, nearest)
		for _, pad := range others {
			if !yield(pad) {
				return
			}
		}
		// Only a few pictures have no pad that the corner can reach.
		var free []int
		for cell := range b.cells {
			const closest = 4
			if b.steps[cell] >= closest && b.toEdge[cell] >= -startsBeyond && inFront(cell) {
				free = append(free, cell)
			}
		}
		slices.SortStableFunc(free, nearest)
		for _, cell := range free {
			besidePad := slices.ContainsFunc(pads, func(pad int) bool { return b.cells[pad].DistanceTo(b.cells[cell]) < 2 })
			if !besidePad && !yield(cell) {
				return
			}
		}
	}
}

// fromCorner returns the line of a wire, which starts beside a corner of the void, so that it starts exactly
// at the corner.
func (p *picture) fromCorner(line []Point, w wire) []Point {
	corner, _ := p.cornerOf(w)
	var headings []Point
	for _, d := range p.board.cornerExits(p.thing, w.start) {
		headings = append(headings, times(p.board.step[d], -1/apart(p.board.step[d], Point{})))
	}
	line = slices.Clone(line)
	slices.Reverse(line)
	line = aimed(line, corner, headings)
	slices.Reverse(line)
	return line
}

// orderCorners returns the pads at the corners of the void in an order in which the router can connect
// all of them, if it finds one. They get in each other's way if the void is small.
func (p *picture) orderCorners(pads []int) []int {
	order := slices.Clone(pads[:len(p.thing.corners)])
	for range order {
		var connected, failed []int
		next := 0
		p.startRouter(pads).connectCorners(order, func(_ []int, _ int, ok bool) {
			if ok {
				connected = append(connected, order[next])
			} else {
				failed = append(failed, order[next])
			}
			next++
		})
		if len(failed) == 0 {
			break
		}
		order = append(failed, connected...)
	}
	return order
}

// orderBorder returns the first pads, which form the row around the void, in the order in which
// the router can connect the most of them. It leaves out the corners, which always come first. The row shows the shape of the void, so it should have
// few gaps.
func (p *picture) orderBorder(ctx context.Context, pads, corners []int, border int) ([]int, error) {
	order := slices.Clone(pads[len(corners):border])
	best, fewest := order, border+1
	const attempts = 12
	for range attempts {
		if fewest == 0 || border == 0 {
			break
		}
		if err := genutil.CheckContext(ctx); err != nil {
			return nil, err
		}
		r := p.startRouter(pads)
		r.connectCorners(corners, func([]int, int, bool) {})
		var connected, failed []int
		for _, pad := range order {
			if _, _, ok := r.connectPad(pad); ok {
				connected = append(connected, pad)
			} else {
				failed = append(failed, pad)
			}
		}
		if len(failed) < fewest {
			best, fewest = order, len(failed)
		}
		// The pads that other traces have boxed in come first in the next attempt.
		order = append(failed, connected...)
	}
	return best, nil
}

// startRouter returns a router for an empty board with pads.
func (p *picture) startRouter(pads []int) *router {
	r := newRouter(p.board, p.thing, stageRand(*p.o.Seed, stageRoutes))
	for _, pad := range pads {
		r.close(pad)
	}
	return r
}

// cornerBundle is the largest number of traces in a bundle that leads to a corner of the void. The
// traces of a wide bundle run far from its cells, so they can miss the corner.
const cornerBundle = 7

// connectCorners connects the pads at the corners of the void with the edge of the canvas. Each of them
// has its own bundle, so that they do not get in each other's way. The other traces can join later.
func (r *router) connectCorners(corners []int, connected func(way []int, bundle int, ok bool)) {
	for _, pad := range corners {
		connected(r.connect(pad, r.cornerExits(r.thing, pad), 1, 1))
	}
	if len(corners) > 0 {
		for bundle := range r.limits {
			r.limits[bundle] = min(cornerBundle, r.o.MaxBundle)
		}
	}
}

// connectPad connects one pad with the edge of the canvas.
func (r *router) connectPad(pad int) (way []int, bundle int, ok bool) {
	directions := []int{0, 1, 2, 3, 4, 5}
	if r.thing.bordered && r.steps[pad] == r.thing.moat {
		directions = r.exits(r.thing, pad)
	}
	return r.connect(pad, directions, 1, r.o.MaxBundle)
}

// routeBreaches connects the breaches of an eclipse with the edge of the canvas.
func (p *picture) routeBreaches(r *router, e *eclipse) {
	ends := map[int]bool{}
	for i, b := range e.breaches {
		cell := p.board.nearest(b.from)
		if ends[cell] {
			continue
		}
		ends[cell] = true
		// The bundle crosses the moat in a straight line.
		for at := cell; at >= 0 && (p.board.steps[at] < p.thing.moat || r.squares[at].most < b.lines); at = p.board.next[at][b.direction] {
			r.squares[at].open = true
			r.squares[at].ground = 0
			r.squares[at].most = b.lines
			r.squares[at].blocked = true
		}
		// Some other traces can join the bundle, but it leaves room for its neighbors.
		limit := max(b.lines, min(b.lines+4, r.widest[1]))
		if way, bundle, ok := r.connect(cell, []int{b.direction}, b.lines, limit); ok {
			p.breached[bundle] = true
			p.wires = append(p.wires, p.board.newWire(way, b.lines, bundle, i))
		}
	}
}

// nearest returns the cell that is closest to a place.
func (b *board) nearest(p Point) int {
	best := 0
	for i, at := range b.at {
		if apart(at, p) < apart(b.at[best], p) {
			best = i
		}
	}
	return best
}

// layOut returns the lines of each wire. It removes the wires that would touch others.
func (p *picture) layOut(ctx context.Context) ([][][]Point, error) {
	for {
		if err := genutil.CheckContext(ctx); err != nil {
			return nil, err
		}
		visual, err := hexgrid.BuildGeometry(p.wiring())
		var problem *hexgrid.TraceError
		if errors.As(err, &problem) && len(p.wires) > 1 {
			// The bundles have no room for this wire.
			p.wires = slices.Delete(p.wires, problem.Trace, problem.Trace+1)
			continue
		}
		if err != nil {
			return nil, err
		}
		traces := visual.Layers[0].Traces
		lines := make([][][]Point, len(p.wires))
		for i, w := range p.wires {
			for range w.Lines {
				line := make([]Point, len(traces[0].Points))
				for j, q := range traces[0].Points {
					line[j] = p.o.fromCanvas(q)
				}
				heading := sub(p.o.position(w.Path[0]), p.o.position(w.Start))
				switch corner, ok := p.cornerOf(w); {
				case w.fromCorner:
					// The line has its first point inside the void.
					line[0] = p.board.at[w.start]
					line = p.fromCorner(line, w)
				case p.thing.emits:
					line = p.fromVoid(line, heading)
				default:
					line = p.o.fromOutside(line, heading)
					if ok {
						line = aimed(line, corner, p.arrivals(w))
					}
				}
				lines[i] = append(lines[i], line)
				traces = traces[1:]
			}
		}
		crowded := p.crowded(lines)
		if len(crowded) == 0 {
			return lines, nil
		}
		p.keepCorners(crowded)
		// The other traces of a bundle move when one disappears, so the layout starts again.
		kept := p.wires[:0]
		for i, w := range p.wires {
			if !crowded[i] {
				kept = append(kept, w)
			}
		}
		p.wires = kept
	}
}

// fromOutside returns a line that starts outside of the canvas with the given heading. The outer traces
// of a very wide bundle can start inside, so the line goes back in a straight line from there.
func (o Options) fromOutside(line []Point, heading Point) []Point {
	back := times(heading, -1/apart(heading, Point{}))
	if dot(sub(line[0], line[1]), back) < 0 {
		// The first bend of a wide bundle can lie before the start of its inner traces.
		line[0] = add(line[1], back)
	}
	for o.edgeDistance(line[0]) > -2*drawnBeyond {
		line[0] = add(line[0], back)
	}
	return line
}

// fromVoid returns a line that starts inside the void with the given heading, if the way back in a
// straight line leads there.
func (p *picture) fromVoid(line []Point, heading Point) []Point {
	back := times(heading, -1/apart(heading, Point{}))
	if dot(sub(line[0], line[1]), back) < 0 {
		line[0] = add(line[1], times(back, 0.1))
	}
	const farthest = 8
	for range farthest {
		if p.thing.covers(line[0]) {
			break
		}
		line[0] = add(line[0], back)
	}
	if attached, ok := p.thing.attach(line, false); ok {
		// The lines can get closer to each other inside the void, so the layout has to know them.
		return attached
	}
	// The line does not start at the void, so it disappears later.
	return line[len(line)-2:]
}

// keepCorners replaces the wires to the corners of the void in a set of crowded wires. It adds half of
// the other traces of their bundles instead, because a wire runs closer to its cells in a thin bundle.
// If a wire is alone, the bundle of another corner is in its way.
func (p *picture) keepCorners(crowded map[int]bool) {
	// others holds the other traces of each bundle that leads to a corner, and all holds those of all
	// these bundles. The wires to the corners come first.
	leads, others := map[int]bool{}, map[int][]int{}
	var all []int
	for i, w := range p.wires {
		if _, ok := p.cornerOf(w); ok {
			leads[w.bundle] = true
		} else if leads[w.bundle] {
			others[w.bundle] = append(others[w.bundle], i)
			all = append(all, i)
		}
	}
	for i, w := range p.wires {
		if _, ok := p.cornerOf(w); !ok || !crowded[i] {
			continue
		}
		others := others[w.bundle]
		if len(others) == 0 {
			others = all
		}
		if len(others) > 0 {
			delete(crowded, i)
			for _, j := range others[len(others)/2:] {
				crowded[j] = true
			}
		}
	}
}

// wiring returns a scene with the wires as traces on the lattice.
func (p *picture) wiring() hexgrid.Scene {
	options := hexgrid.DefaultOptions()
	options.Width, options.Height, options.Orientation = p.o.Width, p.o.Height, p.o.Orientation
	options.Grid.Pitch = p.o.Pitch
	options.ComponentRadius = p.o.Pitch
	options.ComponentStrokeWidth = p.o.ComponentStrokeWidth
	options.TraceStrokeWidth = p.o.TraceStrokeWidth
	options.TraceSpacing = p.o.TraceSpacing
	options.TerminalStyle = hexgrid.TerminalStyleNone

	layer := hexgrid.Layer{Name: "wires"}
	hidden := map[hexgrid.GridPosition]bool{}
	// anchor puts a hidden component where a breach ends. Its sides are as wide as the widest
	// breach.
	widest := 0
	for _, w := range p.wires {
		widest = max(widest, w.Lines)
	}
	size := max(1.15, (float64(widest)*p.o.TraceSpacing+p.o.ComponentStrokeWidth)/p.o.Pitch)
	anchor := func(at hexgrid.GridPosition) {
		if !hidden[at] {
			hidden[at] = true
			layer.Components = append(layer.Components, hexgrid.GridComponent{Position: at, Style: hexgrid.ComponentStyleSingle, RadiusScale: size, Hidden: true})
		}
	}
	for _, w := range p.wires {
		layer.Traces = append(layer.Traces, w.GridTrace)
		if w.breach >= 0 {
			anchor(w.end())
		}
	}
	return hexgrid.Scene{Options: options, Layers: []hexgrid.Layer{layer}}
}

// segment is a straight part of a line of a wire.
type segment struct {
	a, b Point
	wire int
}

// segments holds the segments of all lines by the square of the canvas that they pass.
type segments map[area][]segment

// area is a square with sides of one pitch.
type area struct{ x, y int }

func squareOf(p Point) area { return area{int(math.Floor(p.X)), int(math.Floor(p.Y))} }

// places returns points on a segment that are at most half a pitch apart.
func (s segment) places() []Point {
	steps := max(1, math.Ceil(2*apart(s.a, s.b)))
	places := make([]Point, 0, int(steps)+1)
	for k := 0.0; k <= steps; k++ {
		places = append(places, between(s.a, s.b, k/steps))
	}
	return places
}

func segmentsOf(lines [][][]Point) segments {
	all := segments{}
	for i, wire := range lines {
		for _, line := range wire {
			all.insert(line, i)
		}
	}
	return all
}

// insert adds the segments of a line of a wire.
func (all segments) insert(line []Point, wire int) {
	for j := 1; j < len(line); j++ {
		s := segment{line[j-1], line[j], wire}
		last := area{math.MinInt, 0}
		for _, p := range s.places() {
			if at := squareOf(p); at != last {
				all[at] = append(all[at], s)
				last = at
			}
		}
	}
}

// anyNear reports whether a condition is true for a segment that comes closer to a place than
// three quarters of a pitch. It can also try segments that are a bit farther away.
func (all segments) anyNear(p Point, condition func(segment) bool) bool {
	at := squareOf(p)
	for x := at.x - 1; x <= at.x+1; x++ {
		for y := at.y - 1; y <= at.y+1; y++ {
			if slices.ContainsFunc(all[area{x, y}], condition) {
				return true
			}
		}
	}
	return false
}

// padRoom returns the distance that a line must keep from the middle of a pad.
func (o Options) padRoom() float64 { return ringRadius + 1.5*o.TraceStrokeWidth/o.Pitch }

// crowded returns the indexes of the wires that touch an earlier wire, turn back, enter the moat, or
// miss the edge of the empty area, and of those whose pads touch the lines of other wires or come too
// close to an earlier pad of the row around the area. The router keeps most wires apart, but it does
// not know on which side of a bundle each trace runs.
func (p *picture) crowded(lines [][][]Point) map[int]bool {
	all, room := segmentsOf(lines), p.o.padRoom()
	closest := 0.9 * p.o.TraceSpacing / p.o.Pitch
	crowded := map[int]bool{}
	var row, corners []Point
	for i, w := range p.wires {
		corner, isCorner := p.cornerOf(w)
		if w.breach < 0 {
			pad := lines[i][0][len(lines[i][0])-1]
			crowded[i] = all.anyNear(pad, func(s segment) bool {
				// The pads at the corners stay, and the later traces beside them disappear.
				return s.wire != i && (!isCorner || s.wire < i) && toSegment(pad, s.a, s.b) < room
			})
		}
		crowded[i] = crowded[i] || isCorner && !p.reaches(lines[i][0], w) || slices.ContainsFunc(corners, func(other Point) bool {
			return slices.ContainsFunc(lines[i], func(line []Point) bool { return toLine(other, line) < room })
		})
		crowded[i] = crowded[i] || slices.ContainsFunc(lines[i], func(line []Point) bool {
			return turnsBack(line) || w.breach < 0 && !w.fromCorner && p.entersMoat(line) || all.touches(line, i, closest, crowded)
		})
		if !crowded[i] && isCorner {
			row, corners = append(row, corner), append(corners, corner)
			if w.fromCorner {
				// The other end has a pad too, and this trace stays if a later one touches it.
				corners = append(corners, lines[i][0][len(lines[i][0])-1])
			}
		} else if !crowded[i] && p.isBorder(w) {
			// The row of pads is even, although the traces run beside their cells.
			at, ok := p.meetsEdge(lines[i][0])
			crowded[i] = !ok || slices.ContainsFunc(row, func(other Point) bool { return apart(at, other) < 0.5*float64(p.o.PadSpacing) })
			if !crowded[i] {
				row = append(row, at)
			}
		}
		if !crowded[i] {
			delete(crowded, i)
		}
	}
	return crowded
}

// touches reports whether a line of a wire comes closer to an earlier wire than the traces of a bundle
// are to each other. It ignores the wires in without.
func (all segments) touches(line []Point, wire int, closest float64, without map[int]bool) bool {
	for j := 1; j < len(line); j++ {
		own := segment{line[j-1], line[j], wire}
		touchesOwn := func(s segment) bool {
			return s.wire < wire && !without[s.wire] && segmentsApart(own.a, own.b, s.a, s.b) < closest
		}
		if slices.ContainsFunc(own.places(), func(p Point) bool { return all.anyNear(p, touchesOwn) }) {
			return true
		}
	}
	return false
}

// segmentsApart returns the distance between two segments.
func segmentsApart(a, b, c, d Point) float64 {
	if geometry.SegmentsIntersect(a, b, c, d) {
		return 0
	}
	return min(toSegment(a, c, d), toSegment(b, c, d), toSegment(c, a, b), toSegment(d, a, b))
}

// entersMoat reports whether a line comes much closer to an eclipse or a rift than the moat allows. The
// outer traces of a wide bundle can do this, because they run beside their cells.
func (p *picture) entersMoat(line []Point) bool {
	if p.thing.overlaid || p.thing.bordered || p.thing.kind == KindFull {
		return false
	}
	if p.thing.emits {
		// The line leaves the void once and never comes back.
		parts := p.thing.split(line, 0)
		return len(parts) != 1 || !parts[0].brokenFirst || parts[0].brokenLast
	}
	const tolerance = 1
	return slices.ContainsFunc(p.thing.split(line, p.thing.gap()-tolerance), func(q part) bool { return q.brokenFirst || q.brokenLast })
}

// turnsBack reports whether a line has a corner that is sharper than those of the lattice.
func turnsBack(line []Point) bool {
	for i := 2; i < len(line); i++ {
		before, after := sub(line[i-1], line[i-2]), sub(line[i], line[i-1])
		if lengths := apart(line[i-1], line[i-2]) * apart(line[i], line[i-1]); lengths > 1e-9 && dot(before, after) < 0.4*lengths {
			return true
		}
	}
	return false
}

// drawBoard draws the wires and their pads. It returns the places where the lines of the breaches
// reach the eclipse.
func (p *picture) drawBoard(lines [][][]Point, rng *rand.Rand) []plug {
	parts := p.breakUp(lines, rng)
	if p.thing.padded {
		p.sizePads(parts)
	}
	var plugs []plug
	for _, part := range parts {
		if part.wire.breach >= 0 {
			at, before := part.line[len(part.line)-1], part.line[len(part.line)-2]
			plugs = append(plugs, plug{at: at, heading: times(sub(at, before), 1/apart(at, before)), breach: part.wire.breach})
		}
		p.drawPart(part)
	}
	return plugs
}

// drawPart draws a part of a trace and its pads.
func (p *picture) drawPart(t part) {
	from, to := 0.0, lengthOf(t.line)
	// The line stops at the side of a ring.
	const inside = ringRadius * 0.866
	if t.first.ring {
		from += inside
	}
	if t.last.ring {
		to -= inside
	}
	if to > from {
		p.drawLine(&p.circuits, section(t.line, from, to), 1-p.light.Traces, func(at Point, _ float64) string { return t.color(at, 1) })
	}
	p.drawPad(t.first, t.line[0], t.color)
	p.drawPad(t.last, t.line[len(t.line)-1], t.color)
}

func (p *picture) drawPad(end pad, at Point, color func(at Point, strength float64) string) {
	if end.radius == 0 || p.o.edgeDistance(at) < -drawnBeyond {
		return
	}
	if !end.junction {
		p.pads++
	}
	component := hexgrid.FreeComponent{Center: at, Style: hexgrid.ComponentStyleFilled, RadiusScale: end.radius, Color: color(at, 1.6), Dimming: 1 - p.light.Pads}
	if end.ring {
		component.Style = hexgrid.ComponentStyleSingle
	}
	p.circuits.FreeComponents = append(p.circuits.FreeComponents, component)
}

// wireColor returns the color of a wire at a place. strength is 1 for the usual color.
func (p *picture) wireColor(at Point, w wire, strength float64) string {
	if p.breached[w.bundle] {
		// The color of the eclipse runs along the bundles that have reached it.
		reach := 0.45 * min(p.o.Width, p.o.Height) / p.o.Pitch
		spread := level(math.Exp(-p.thing.distance(at) / reach))
		c := p.inks
		c.accent = c.hot(0.3 * spread * spread * spread)
		return c.blend(strength*(1-spread)*(1-spread), strength*spread)
	}
	near := p.spill(at)
	// The base color fades out before the accent color comes in, because an even mixture of the
	// two looks muddy.
	return p.inks.blend(strength*(math.Pow(1-near, 3)+0.05), strength*litShare(near))
}

// spill returns how much of the light of the void reaches a place, from 0 to 1.
func (p *picture) spill(at Point) float64 {
	if p.o.Spill == 0 {
		return 0
	}
	return level(p.thing.brightness(at) * math.Exp(-p.thing.away(at)/p.o.Spill))
}

// litShare returns the amount of the accent color where the given light of the void falls on a trace.
func litShare(near float64) float64 { return 0.8 * math.Pow(near, 1.5) }

// drawLine adds a line whose color changes along the way. color receives the distance from the
// start of the line.
func (p *picture) drawLine(layer *hexgrid.Layer, line []Point, dimming float64, color func(at Point, traveled float64) string) {
	const step = 0.75 // the distance between two stops of the color
	total := lengthOf(line)
	count := max(1, int(math.Round(total/step)))
	distance := func(i int) float64 { return total * float64(i) / float64(count) }
	places := make([]Point, count+1)
	for i := range places {
		places[i] = placeAt(line, distance(i))
	}
	// visible reports whether the picture contains the part of the line that starts at a place.
	visible := func(i int) bool {
		return p.o.edgeDistance(places[i]) >= -drawnBeyond || p.o.edgeDistance(places[i+1]) >= -drawnBeyond
	}
	// Each group of consecutive visible parts is one trace.
	for first := 0; first < count; first++ {
		last := first
		for last < count && visible(last) {
			last++
		}
		if last == first {
			continue
		}
		var stops []geometry.ColorStop
		for i := first; i <= last; i++ {
			offset := float64(i-first) / float64(last-first)
			stops = append(stops, geometry.ColorStop{Offset: offset, Color: color(places[i], distance(i))})
		}
		layer.FreeTraces = append(layer.FreeTraces, newFreeTrace(section(line, distance(first), distance(last)), stops, dimming))
		first = last
	}
}

// newFreeTrace returns a trace with the given color stops. It leaves out the stops that make no
// difference.
func newFreeTrace(points []Point, stops []geometry.ColorStop, dimming float64) hexgrid.FreeTrace {
	var needed []geometry.ColorStop
	for i, stop := range stops {
		if i > 0 && i < len(stops)-1 && stop.Color == stops[i-1].Color && stop.Color == stops[i+1].Color {
			continue
		}
		needed = append(needed, stop)
	}
	trace := hexgrid.FreeTrace{Points: points, Dimming: dimming}
	if len(needed) == 2 && needed[0].Color == needed[1].Color {
		trace.Color = needed[0].Color
	} else {
		trace.Stops = needed
	}
	return trace
}

// drawStrand draws a line of the thing and the pads at its ends.
func (p *picture) drawStrand(s strand) {
	length := lengthOf(s.points)
	color := func(_ Point, traveled float64) string {
		strength := s.strength
		if strength == 0 {
			strength = 1
		}
		if s.cools {
			const warm = 24
			strength *= 0.35 + 0.65*level(smooth(min(traveled, length-traveled), 0, warm))
		}
		return p.inks.faded(s.color, strength)
	}
	dimming := 1 - p.light.Object
	p.drawLine(&p.object, s.points, dimming, color)
	pad := func(at Point, traveled float64) {
		if p.o.edgeDistance(at) >= -drawnBeyond {
			p.object.FreeComponents = append(p.object.FreeComponents, hexgrid.FreeComponent{Center: at, Style: hexgrid.ComponentStyleFilled, RadiusScale: s.pad, Color: color(at, traveled), Dimming: dimming})
		}
	}
	if s.padStart {
		pad(s.points[0], 0)
	}
	if s.padEnd {
		pad(s.points[len(s.points)-1], length)
	}
}
