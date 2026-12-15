package hive

import (
	"context"
	"maps"
	"math"
	"slices"

	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/internal/genutil"
	"github.com/sector-f/hexgrid/internal/gridgeom"
	"github.com/sector-f/hexgrid/internal/latticepath"
)

const (
	// minLoopCells is the number of cells in the shortest loop that the
	// generator draws. A shorter loop would be a tiny knot of sharp turns.
	minLoopCells = 6
	// minOpenPathCells is the number of cells in the shortest open path that
	// the generator draws. A shorter path would be a stub beside the edge of
	// the canvas.
	minOpenPathCells = 4
	// maxExtensionSteps is the greatest number of steps that an open path
	// takes past the last cell on the canvas to leave the canvas.
	maxExtensionSteps = 6
)

// ringPath is one ring of a space, or one part of a ring, before the generator
// draws it as a trace.
type ringPath struct {
	cells []hexgrid.GridPosition
	// closed reports whether the path is a loop, which runs from cells[0]
	// through the other cells and returns to cells[0]. A path that is not
	// closed runs into an open edge of the canvas at both of its ends. before
	// and after are the cells beside the edge, or the positions beyond it,
	// that come just before cells[0] and just after the last cell along the
	// edge of the ring.
	closed        bool
	before, after hexgrid.GridPosition
	// space is the index of the empty space that holds the path.
	space int
	// ring is 1 for a path that runs along the edge of its space, 2 for a
	// path that runs along the inside of a ring-1 path, and so on.
	ring int
}

// addLoops fills the empty spaces between the clusters and the ribbons with
// concentric rings of traces. A space is a connected set of free cells. The
// first ring of each space runs one step from the clusters, the ribbons, and
// the straight edges of the canvas, and each later ring runs one step inside
// the ring before it, until the space has no room left. The generator then
// keeps the outer o.LoopFill of the rings of each space.
//
// A straight edge of the canvas runs along a lattice axis. The other two
// edges are open: a ring that follows one of them would zigzag, so the rings
// treat the space as if it continued past them, and no ring runs through the
// cells beside an open edge. A ring that reaches an open edge stops being a
// closed loop, and its parts run straight off the canvas.
func (h *hive) addLoops(ctx context.Context) error {
	if h.o.LoopFill == 0 {
		return nil
	}
	region := make(map[hexgrid.GridPosition]bool)
	var free []hexgrid.GridPosition
	for _, p := range h.cells {
		if h.free(p) {
			region[p] = true
			free = append(free, p)
		}
	}
	space := make(map[hexgrid.GridPosition]int)
	for index, component := range components(free, region) {
		for _, p := range component {
			space[p] = index
		}
	}
	open := h.openCells()
	edge := h.edgeCells(open)

	var paths []ringPath
	rings := make(map[int]int)
	for ring := 1; len(region) > 0; ring++ {
		if err := genutil.CheckContext(ctx); err != nil {
			return err
		}
		onRing := make(map[hexgrid.GridPosition]bool)
		for _, path := range ringPaths(h.cells, region, open, edge) {
			path.space, path.ring = space[path.cells[0]], ring
			paths = append(paths, path)
			rings[path.space] = max(rings[path.space], ring)
			for _, p := range path.cells {
				onRing[p] = true
			}
		}
		// The next ring runs through the cells that are one step inside this
		// ring, which are the cells whose neighbors all lie in the region or
		// beyond an open edge.
		inner := make(map[hexgrid.GridPosition]bool)
		for p := range region {
			if !onRing[p] && surrounded(p, region, open) {
				inner[p] = true
			}
		}
		region = inner
	}

	for _, path := range paths {
		// The small tolerance keeps a product such as 0.3 * 10 from rounding
		// up to the next whole ring.
		if path.ring > int(math.Ceil(h.o.LoopFill*float64(rings[path.space])-1e-9)) {
			continue
		}
		if path.closed {
			h.addLoop(path.cells)
		} else {
			h.addOpenPath(path, edge)
		}
	}
	return nil
}

// openCells returns the positions just beyond the open edges of the canvas,
// which are the positions next to a cell of the canvas that lie past an edge
// that does not run along a lattice axis. A position past the corner where an
// open edge meets a straight edge is not open, because the straight edge
// still bounds the rings there.
func (h *hive) openCells() map[hexgrid.GridPosition]bool {
	o := h.o
	open := make(map[hexgrid.GridPosition]bool)
	for _, p := range h.cells {
		for _, d := range latticepath.Directions {
			next := p.Add(d)
			if h.onCanvas[next] || open[next] {
				continue
			}
			c := gridgeom.PositionToPoint(next.Q, next.R, o.Width, o.Height, o.Pitch, o.Orientation)
			// In the pointy orientation, the rows of the lattice run
			// horizontally, so the top and bottom edges are straight and the
			// side edges are open. The flat orientation is the other way
			// around.
			across, along, acrossSize, alongSize := c.X, c.Y, o.Width, o.Height
			if o.Orientation == "flat" {
				across, along, acrossSize, alongSize = c.Y, c.X, o.Height, o.Width
			}
			pastOpenEdge := across < o.Pitch || across > acrossSize-o.Pitch
			pastStraightEdge := along < o.Pitch || along > alongSize-o.Pitch
			if pastOpenEdge && !pastStraightEdge {
				open[next] = true
			}
		}
	}
	return open
}

// edgeCells returns the cells of the canvas that lie beside an open position.
func (h *hive) edgeCells(open map[hexgrid.GridPosition]bool) map[hexgrid.GridPosition]bool {
	edge := make(map[hexgrid.GridPosition]bool)
	for _, p := range h.cells {
		for _, d := range latticepath.Directions {
			if open[p.Add(d)] {
				edge[p] = true
				break
			}
		}
	}
	return edge
}

// surrounded reports whether every neighbor of p lies in region or in open.
func surrounded(p hexgrid.GridPosition, region, open map[hexgrid.GridPosition]bool) bool {
	for _, d := range latticepath.Directions {
		next := p.Add(d)
		if !region[next] && !open[next] {
			return false
		}
	}
	return true
}

// components returns the connected components of the cells in region. order
// lists the cells in the order in which components visits them, so that the
// result is deterministic, and the cells of order that are not in region are
// ignored.
func components(order []hexgrid.GridPosition, region map[hexgrid.GridPosition]bool) [][]hexgrid.GridPosition {
	seen := make(map[hexgrid.GridPosition]bool)
	var result [][]hexgrid.GridPosition
	for _, start := range order {
		if !region[start] || seen[start] {
			continue
		}
		seen[start] = true
		component := []hexgrid.GridPosition{start}
		for i := 0; i < len(component); i++ {
			for _, d := range latticepath.Directions {
				next := component[i].Add(d)
				if region[next] && !seen[next] {
					seen[next] = true
					component = append(component, next)
				}
			}
		}
		result = append(result, component)
	}
	return result
}

// ringPaths returns the paths that run along the edges of the components of
// region. A component with holes has one path along its outside and one path
// around each hole. The open positions beyond the open edges of the canvas
// count as part of each component that they touch, so the edge of a component
// can pass beyond the canvas. ringPaths cuts those parts out of the edge, and
// it also cuts out the cells in edge, which lie beside an open position. The
// parts of the edge that remain become open paths. A path that never leaves
// the canvas or passes through a cell in edge is a closed loop.
//
// A path must not pass through a cell twice, and two paths must not share a
// cell. Both happen where a component narrows to one cell, so ringPaths
// removes those cells and traces the edges of the rest again. It skips the
// loops that are shorter than minLoopCells and the open paths that are
// shorter than minOpenPathCells. order lists the cells in the order in which
// ringPaths visits them, as in components.
func ringPaths(order []hexgrid.GridPosition, region, open, edge map[hexgrid.GridPosition]bool) []ringPath {
	var result []ringPath
	pending := components(order, region)
	for len(pending) > 0 {
		component := pending[0]
		pending = pending[1:]
		inComponent := make(map[hexgrid.GridPosition]bool, len(component))
		for _, p := range component {
			inComponent[p] = true
		}
		// The edge walk visits the component's cells and the open
		// positions beside them.
		inside := maps.Clone(inComponent)
		cells := slices.Clone(component)
		for _, p := range component {
			for _, d := range latticepath.Directions {
				if next := p.Add(d); open[next] && !inside[next] {
					inside[next] = true
					cells = append(cells, next)
				}
			}
		}
		edges := edgeLoops(cells, inside)

		visits := make(map[hexgrid.GridPosition]int)
		for _, edge := range edges {
			for _, p := range edge {
				visits[p]++
			}
		}
		var rest []hexgrid.GridPosition
		for _, p := range component {
			if visits[p] < 2 {
				rest = append(rest, p)
			}
		}
		if len(rest) < len(component) {
			remaining := make(map[hexgrid.GridPosition]bool, len(rest))
			for _, p := range rest {
				remaining[p] = true
			}
			pending = append(pending, components(rest, remaining)...)
			continue
		}
		drawable := make(map[hexgrid.GridPosition]bool, len(component))
		for _, p := range component {
			if !edge[p] {
				drawable[p] = true
			}
		}
		for _, walk := range edges {
			result = append(result, splitAtOpenEdges(walk, drawable)...)
		}
	}
	return result
}

// splitAtOpenEdges cuts the closed walk edge into the parts whose cells are in
// drawable. It returns the walk as one closed loop if every cell of the walk is
// in drawable.
func splitAtOpenEdges(edge []hexgrid.GridPosition, drawable map[hexgrid.GridPosition]bool) []ringPath {
	first := slices.IndexFunc(edge, func(p hexgrid.GridPosition) bool { return !drawable[p] })
	if first < 0 {
		if len(edge) < minLoopCells {
			return nil
		}
		return []ringPath{{cells: edge, closed: true}}
	}
	// Start the walk at a cell that is not drawable, so that no drawable part
	// wraps around the end of the walk.
	walk := append(slices.Clone(edge[first:]), edge[:first]...)
	walk = append(walk, walk[0])
	var result []ringPath
	for i := 0; i < len(walk); {
		if !drawable[walk[i]] {
			i++
			continue
		}
		start := i
		for drawable[walk[i]] {
			i++
		}
		if i-start >= minOpenPathCells {
			result = append(result, ringPath{
				cells:  slices.Clone(walk[start:i]),
				before: walk[start-1],
				after:  walk[i],
			})
		}
	}
	return result
}

// edgeLoops traces the edges of the connected set of cells inside, whose cells
// cells lists. It returns one closed walk for the outer edge and one for the
// edge of each hole. Each walk lists the cells of the set that touch the edge,
// in order along the edge.
//
// The trace keeps the outside of the set on one side. It stands on a cell
// with an outside neighbor in direction out, and it turns through the other
// directions, starting after out, until it finds a neighbor inside the set.
// It moves to that neighbor, from which the last outside neighbor that it
// passed lies two directions back. A walk ends when it returns to the cell
// and direction where it started.
func edgeLoops(cells []hexgrid.GridPosition, inside map[hexgrid.GridPosition]bool) [][]hexgrid.GridPosition {
	type state struct {
		p   hexgrid.GridPosition
		out int
	}
	visited := make(map[state]bool)
	var result [][]hexgrid.GridPosition
	for _, p := range cells {
		for out := range latticepath.Directions {
			// Every state of a walk has an outside neighbor in direction out
			// and an inside neighbor in the direction before it. Starting at
			// such a state makes the walk return to it.
			if inside[p.Add(latticepath.Direction(out))] || !inside[p.Add(latticepath.Direction(out-1))] {
				continue
			}
			var walk []hexgrid.GridPosition
			for s := (state{p, out}); !visited[s]; {
				visited[s] = true
				walk = append(walk, s.p)
				turn := s.out + 1
				for !inside[s.p.Add(latticepath.Direction(turn))] {
					turn++
				}
				s = state{s.p.Add(latticepath.Direction(turn)), (turn + 4) % 6}
			}
			if len(walk) > 0 {
				result = append(result, walk)
			}
		}
	}
	return result
}

// addLoop adds a trace that runs once around cells and a pad where the trace
// starts and ends. The pad is a cell outline of full size. addLoop prefers a
// pad where the loop runs straight and that has no pad or cluster cell beside
// it, and it chooses at random among the cells that qualify.
func (h *hive) addLoop(cells []hexgrid.GridPosition) {
	n := len(cells)
	var straight, clear []int
	for i, p := range cells {
		before, after := cells[(i+n-1)%n], cells[(i+1)%n]
		if p.Sub(before) != after.Sub(p) {
			continue
		}
		straight = append(straight, i)
		if h.padHasRoom(p) {
			clear = append(clear, i)
		}
	}
	candidates := clear
	if len(candidates) == 0 {
		candidates = straight
	}
	start := 0
	if len(candidates) > 0 {
		start = candidates[h.rng.Intn(len(candidates))]
	}

	path := make([]hexgrid.GridPosition, 0, n+1)
	path = append(path, cells[start:]...)
	path = append(path, cells[:start]...)
	path = append(path, cells[start])

	pad := hexgrid.GridComponent{Position: cells[start], Style: hexgrid.ComponentStyleSingle, RadiusScale: 1}
	h.pads = append(h.pads, pad)
	h.isPad[pad.Position] = true
	h.traces = append(h.traces, hexgrid.GridTrace{
		Start:        pad.Position,
		Path:         latticepath.CompressPath(path),
		Lines:        h.o.LoopLines,
		HideTerminal: true,
	})
	for _, p := range cells {
		h.used[p] = true
	}
}

// padHasRoom reports whether no pad and no cluster cell lies beside p.
func (h *hive) padHasRoom(p hexgrid.GridPosition) bool {
	for _, d := range latticepath.Directions {
		next := p.Add(d)
		if _, owned := h.owner[next]; owned || h.isPad[next] {
			return false
		}
	}
	return true
}

// addOpenPath adds a trace along an open path whose two ends run straight off
// the canvas. The trace starts and ends at free positions beyond the canvas,
// so that the image crops its terminal pads and the lines appear to run into
// the edge. addOpenPath skips the path if either end has no clear way off the
// canvas. edge holds the cells of the canvas beside an open edge.
func (h *hive) addOpenPath(path ringPath, edge map[hexgrid.GridPosition]bool) {
	cells := path.cells
	n := len(cells)
	head := h.extension(cells[0], cells[1], path.before, edge)
	tail := h.extension(cells[n-1], cells[n-2], path.after, edge)
	if head == nil || tail == nil {
		return
	}
	slices.Reverse(head)
	full := slices.Concat(head, cells, tail)
	h.traces = append(h.traces, hexgrid.GridTrace{
		Start: full[0],
		Path:  latticepath.CompressPath(full),
		Lines: h.o.LoopLines,
	})
	for _, p := range full {
		h.used[p] = true
	}
}

// extension returns the positions that lead from end, the last drawable cell
// of an open path, straight off the canvas. The path reaches end from
// previous, and its edge walk continues from end to beyond. extension prefers
// to keep the path's direction, and it turns toward beyond only if the path's
// direction does not leave the canvas. The positions end with the first one
// whose center lies far enough past the edge of the canvas that the image
// crops its terminal pad. On the canvas, the positions may pass only through
// free cells in edge, which lie beside an open edge. extension returns nil if
// both directions cross another cell of the canvas or a position that
// another trace uses.
func (h *hive) extension(end, previous, beyond hexgrid.GridPosition, edge map[hexgrid.GridPosition]bool) []hexgrid.GridPosition {
	o := h.o
	// The terminal pad and the lines that meet it lie within half a pitch of
	// the position's center.
	clearance := o.Pitch / 2
	offCanvas := func(p hexgrid.GridPosition) bool {
		c := gridgeom.PositionToPoint(p.Q, p.R, o.Width, o.Height, o.Pitch, o.Orientation)
		return c.X < -clearance || c.X > o.Width+clearance || c.Y < -clearance || c.Y > o.Height+clearance
	}
	for _, d := range []hexgrid.GridPosition{end.Sub(previous), beyond.Sub(end)} {
		var result []hexgrid.GridPosition
		p := end
		for range maxExtensionSteps {
			p = p.Add(d)
			if h.used[p] || (h.onCanvas[p] && !(edge[p] && h.free(p))) {
				break
			}
			result = append(result, p)
			if offCanvas(p) {
				return result
			}
		}
	}
	return nil
}
