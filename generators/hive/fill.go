package hive

import (
	"context"
	"math"
	"slices"

	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/internal/genutil"
	"github.com/sector-f/hexgrid/internal/gridgeom"
	"github.com/sector-f/hexgrid/internal/latticepath"
	"github.com/sector-f/hexgrid/internal/ringtrace"
)

// ringPath is one ring of a space, or one part of a ring, before the generator
// draws it as a trace. A path that is not closed runs into an open edge of the
// canvas at both of its ends, so its Before and After positions are the cells
// beside the edge, or the positions beyond it.
type ringPath struct {
	ringtrace.Path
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
	for index, component := range ringtrace.Components(free, region) {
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
		for _, path := range ringtrace.Paths(h.cells, region, open, edge) {
			index := space[path.Cells[0]]
			paths = append(paths, ringPath{Path: path, space: index, ring: ring})
			rings[index] = max(rings[index], ring)
			for _, p := range path.Cells {
				onRing[p] = true
			}
		}
		// The next ring runs through the cells that are one step inside this
		// ring, which are the cells whose neighbors all lie in the region or
		// beyond an open edge.
		inner := make(map[hexgrid.GridPosition]bool)
		for p := range region {
			if !onRing[p] && ringtrace.Surrounded(p, region, open) {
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
		if path.Closed {
			h.addLoop(path.Cells)
		} else {
			h.addOpenPath(path, edge)
		}
	}
	return nil
}

// openCells returns the positions just beyond the open edges of the outline,
// which are the positions next to a cell of the canvas that lie past an edge
// that does not run along a lattice axis. A position past the corner where an
// open edge meets a straight edge is not open, because the straight edge
// still bounds the rings there.
//
// The left and right sides of the outline are open edges in the pointy
// orientation. They are also open in the flat orientation if they slant,
// because a ring that followed a slanted side would form a staircase along
// it. The outline then has no straight edge, and the rings run off all four
// edges.
func (h *hive) openCells() map[hexgrid.GridPosition]bool {
	o := h.o
	outline := o.Outline()
	corners := outline.Polygon(o.Width, o.Height)
	slanted := corners[0].X != corners[3].X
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
			top, right, bottom, left := outline.EdgeDistances(c, o.Width, o.Height)
			sides, ends := min(left, right), min(top, bottom)
			pastOpenEdge, pastStraightEdge := sides < o.Pitch, ends < o.Pitch
			if o.Orientation == "flat" {
				pastOpenEdge = ends < o.Pitch || slanted && sides < o.Pitch
				pastStraightEdge = !slanted && sides < o.Pitch
			}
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

// addLoop adds a closed trace that runs once around cells. The trace starts and
// ends at the free cell cells[0], so the renderer joins its two ends like any
// other corner, and the loop has no visible start.
func (h *hive) addLoop(cells []hexgrid.GridPosition) {
	path := append(slices.Clone(cells), cells[0])
	h.traces = append(h.traces, hexgrid.GridTrace{
		Start:        cells[0],
		Path:         latticepath.CompressPath(path),
		Lines:        h.o.LoopLines,
		HideTerminal: true,
	})
	for _, p := range cells {
		h.used[p] = true
	}
}

// addOpenPath adds a trace along an open path whose two ends run straight off
// the canvas. The trace starts and ends at free positions beyond the canvas,
// so that the image crops its terminal pads and the lines appear to run into
// the edge. addOpenPath skips the path if either end has no clear way off the
// canvas. edge holds the cells of the canvas beside an open edge.
func (h *hive) addOpenPath(path ringPath, edge map[hexgrid.GridPosition]bool) {
	cells := path.Cells
	n := len(cells)
	head := h.extension(cells[0], cells[1], path.Before, edge)
	tail := h.extension(cells[n-1], cells[n-2], path.After, edge)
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
// of an open path, straight off the canvas, as ringtrace.Extension describes.
// On the canvas, the positions may pass only through free cells in edge, which
// lie beside an open edge, and no position may be one that another trace
// uses.
func (h *hive) extension(end, previous, beyond hexgrid.GridPosition, edge map[hexgrid.GridPosition]bool) []hexgrid.GridPosition {
	o := h.o
	passable := func(p hexgrid.GridPosition) bool {
		return !h.used[p] && (!h.onCanvas[p] || edge[p] && h.free(p))
	}
	offCanvas := func(p hexgrid.GridPosition) bool {
		return ringtrace.BeyondCanvas(p, o.Width, o.Height, o.Pitch, o.Orientation, o.Outline())
	}
	return ringtrace.Extension(end, previous, beyond, passable, offCanvas)
}
