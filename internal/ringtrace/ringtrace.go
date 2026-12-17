// Package ringtrace contains repository-internal helpers that trace the edges
// of sets of lattice positions as paths for traces. The hive generator uses
// them to fill empty space with concentric loops, and the contour generator
// uses them to draw contour lines.
package ringtrace

import (
	"maps"
	"slices"

	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/geometry"
	"github.com/sector-f/hexgrid/internal/gridgeom"
	"github.com/sector-f/hexgrid/internal/latticepath"
)

const (
	// MinLoopCells is the number of cells in the shortest loop that Paths
	// returns. A shorter loop would be a tiny knot of sharp turns.
	MinLoopCells = 6
	// MinOpenPathCells is the number of cells in the shortest open path that
	// Paths returns. A shorter path would be a stub beside an open edge.
	MinOpenPathCells = 4
	// MaxExtensionSteps is the greatest number of steps that Extension takes
	// past the last cell of an open path to leave the canvas.
	MaxExtensionSteps = 6
)

// Path is a path along the edge of a set of cells, which a generator can draw
// as a trace.
type Path struct {
	Cells []hexgrid.GridPosition
	// Closed reports whether the path is a loop, which runs from Cells[0]
	// through the other cells and returns to Cells[0]. A path that is not
	// closed stops at a position that it may not pass through at both of its
	// ends. Before and After are those positions: the positions that come
	// just before Cells[0] and just after the last cell along the edge.
	Closed        bool
	Before, After hexgrid.GridPosition
}

// Components returns the connected components of the cells in region. order
// lists the cells in the order in which Components visits them, so that the
// result is deterministic, and the cells of order that are not in region are
// ignored.
func Components(order []hexgrid.GridPosition, region map[hexgrid.GridPosition]bool) [][]hexgrid.GridPosition {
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

// Surrounded reports whether every neighbor of p lies in region or in open.
func Surrounded(p hexgrid.GridPosition, region, open map[hexgrid.GridPosition]bool) bool {
	for _, d := range latticepath.Directions {
		next := p.Add(d)
		if !region[next] && !open[next] {
			return false
		}
	}
	return true
}

// Paths returns the paths that run along the edges of the components of
// region. A component with holes has one path along its outside and one path
// around each hole. The positions in open, which usually lie just beyond the
// open edges of the canvas, count as part of each component that they touch,
// so the edge of a component can pass beyond the canvas. Paths cuts those
// parts out of the edge, and it also cuts out the cells in undrawable. The
// parts of the edge that remain become open paths. A path that never leaves
// the canvas or passes through a cell in undrawable is a closed loop.
//
// A path must not pass through a cell twice, and two paths must not share a
// cell. Both happen where a component narrows to one cell, so Paths removes
// those cells and traces the edges of the rest again. It skips the loops that
// are shorter than MinLoopCells and the open paths that are shorter than
// MinOpenPathCells. order lists the cells in the order in which Paths visits
// them, as in Components.
func Paths(order []hexgrid.GridPosition, region, open, undrawable map[hexgrid.GridPosition]bool) []Path {
	var result []Path
	pending := Components(order, region)
	for len(pending) > 0 {
		component := pending[0]
		pending = pending[1:]
		inComponent := make(map[hexgrid.GridPosition]bool, len(component))
		for _, p := range component {
			inComponent[p] = true
		}
		// The edge walk visits the component's cells and the open positions
		// beside them.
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
			pending = append(pending, Components(rest, remaining)...)
			continue
		}
		drawable := make(map[hexgrid.GridPosition]bool, len(component))
		for _, p := range component {
			if !undrawable[p] {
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
func splitAtOpenEdges(edge []hexgrid.GridPosition, drawable map[hexgrid.GridPosition]bool) []Path {
	first := slices.IndexFunc(edge, func(p hexgrid.GridPosition) bool { return !drawable[p] })
	if first < 0 {
		if len(edge) < MinLoopCells {
			return nil
		}
		return []Path{{Cells: edge, Closed: true}}
	}
	// Start the walk at a cell that is not drawable, so that no drawable part
	// wraps around the end of the walk.
	walk := append(slices.Clone(edge[first:]), edge[:first]...)
	walk = append(walk, walk[0])
	var result []Path
	for i := 0; i < len(walk); {
		if !drawable[walk[i]] {
			i++
			continue
		}
		start := i
		for drawable[walk[i]] {
			i++
		}
		if i-start >= MinOpenPathCells {
			result = append(result, Path{
				Cells:  slices.Clone(walk[start:i]),
				Before: walk[start-1],
				After:  walk[i],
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

// Extension returns the positions that lead from end, the last cell of an open
// path, straight off the canvas. The path reaches end from previous, and its
// edge walk continues from end to beyond. Extension prefers to keep the path's
// direction, and it turns toward beyond only if the path's direction does not
// leave the canvas. The positions end with the first one for which offCanvas
// reports true. Every position must be one for which passable reports true.
// Extension returns nil if neither direction leaves the canvas within
// MaxExtensionSteps steps through passable positions.
func Extension(end, previous, beyond hexgrid.GridPosition, passable, offCanvas func(hexgrid.GridPosition) bool) []hexgrid.GridPosition {
	for _, d := range []hexgrid.GridPosition{end.Sub(previous), beyond.Sub(end)} {
		var result []hexgrid.GridPosition
		p := end
		for range MaxExtensionSteps {
			p = p.Add(d)
			if !passable(p) {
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

// BeyondCanvas reports whether the center of p lies more than half a pitch
// beyond an edge of outline on a canvas of the given size. A terminal pad at
// such a position lies wholly outside the outline, so the image crops it. The
// zero outline is the whole canvas. The dimensions are in inches.
func BeyondCanvas(p hexgrid.GridPosition, width, height, pitch float64, orientation string, outline geometry.Outline) bool {
	// The terminal pad and the lines that meet it lie within half a pitch of
	// the position's center.
	clearance := pitch / 2
	c := gridgeom.PositionToPoint(p.Q, p.R, width, height, pitch, orientation)
	return !outline.Contains(c, width, height, -clearance)
}
