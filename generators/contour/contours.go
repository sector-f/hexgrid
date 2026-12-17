package contour

import (
	"context"
	"slices"

	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/geometry"
	"github.com/sector-f/hexgrid/internal/genutil"
	"github.com/sector-f/hexgrid/internal/latticepath"
	"github.com/sector-f/hexgrid/internal/ringtrace"
)

// contourPath is one contour line, or one part of a contour line, before the
// generator draws it as a trace.
type contourPath struct {
	ringtrace.Path
	// level is the contour level of the line. Level 1 is the lowest contour
	// line on land, and level 0 is the shore in the water.
	level int
}

// drawing collects the components and the traces of the map, and the cells
// that they take up.
type drawing struct {
	l *landscape
	// open holds the positions just beyond the edges of the canvas, and edge
	// holds the cells of the canvas beside them.
	open, edge map[hexgrid.GridPosition]bool
	// blocked holds the cells that a trace may not pass through, which are
	// the cells that hold a component in either layer, and the water when
	// the generator draws the contour lines on land.
	blocked map[hexgrid.GridPosition]bool
	// used holds the cells that a trace of either layer passes through.
	used map[hexgrid.GridPosition]bool
	// anchors holds the cells where a contour line on land may end, because
	// the base layer holds a hidden component there.
	anchors map[hexgrid.GridPosition]bool

	landDots, waterDots     []hexgrid.GridComponent
	landTraces, waterTraces []hexgrid.GridTrace
}

func newDrawing(l *landscape) *drawing {
	d := &drawing{
		l:       l,
		open:    make(map[hexgrid.GridPosition]bool),
		edge:    make(map[hexgrid.GridPosition]bool),
		blocked: make(map[hexgrid.GridPosition]bool),
		used:    make(map[hexgrid.GridPosition]bool),
		anchors: make(map[hexgrid.GridPosition]bool),
	}
	// Every edge of the canvas is open, so the contour lines run off all four
	// sides of the map.
	for _, p := range l.cells {
		for _, dir := range latticepath.Directions {
			if next := p.Add(dir); !l.onCanvas[next] {
				d.open[next] = true
				d.edge[p] = true
			}
		}
	}
	return d
}

// peel traces contour lines. The region of the first level holds the cells of
// start for which inBand(p, first) is true, and peel traces the edges of that
// region as the contour lines of level first. The region of each later level
// holds the cells of the region before it that lie one step inside that
// region's edge and for which inBand is true at the new level. Each contour
// line therefore lies at least one cell inside the line below it, even where
// the ground climbs more than one level in the width of one cell. peel stops
// after level last or when the region is empty.
//
// The cells in fixed stay in the region for as long as they are in the band,
// even beside the edge of the region below, and no line runs through them.
// peel passes the lakes as fixed cells when it traces the land, because a lake
// is flat: a contour line below the surface of a lake runs around the lake
// rather than through it.
//
// The cells in stops are part of the terrain like any other cell, but no line
// runs through them. peel passes the rivers as stops, so that a contour line
// that reaches a river ends there and continues on the far side.
func (d *drawing) peel(ctx context.Context, start map[hexgrid.GridPosition]bool, inBand func(p hexgrid.GridPosition, level int) bool, fixed, stops map[hexgrid.GridPosition]bool, first, last int) ([]contourPath, error) {
	undrawable := make(map[hexgrid.GridPosition]bool)
	for _, set := range []map[hexgrid.GridPosition]bool{d.edge, fixed, stops} {
		for p := range set {
			undrawable[p] = true
		}
	}
	region := make(map[hexgrid.GridPosition]bool)
	for p := range start {
		if inBand(p, first) {
			region[p] = true
		}
	}
	var result []contourPath
	for level := first; level <= last && len(region) > 0; level++ {
		if err := genutil.CheckContext(ctx); err != nil {
			return nil, err
		}
		onLine := make(map[hexgrid.GridPosition]bool)
		for _, path := range ringtrace.Paths(d.l.cells, region, d.open, undrawable) {
			result = append(result, contourPath{Path: path, level: level})
			for _, p := range path.Cells {
				onLine[p] = true
			}
			// The stops where the line ends count as part of the line, so
			// that the next line does not end at the same stops.
			if !path.Closed {
				onLine[path.Before] = onLine[path.Before] || stops[path.Before]
				onLine[path.After] = onLine[path.After] || stops[path.After]
			}
		}
		next := make(map[hexgrid.GridPosition]bool)
		for p := range region {
			inside := !onLine[p] && ringtrace.Surrounded(p, region, d.open)
			if (fixed[p] || inside) && inBand(p, level+1) {
				next[p] = true
			}
		}
		region = next
	}
	return result, nil
}

// free reports whether p is on the canvas and a trace may pass through it.
func (d *drawing) free(p hexgrid.GridPosition) bool {
	return d.l.onCanvas[p] && !d.blocked[p] && !d.used[p]
}

// addLine adds the trace of a contour line with the given number of lines to
// traces. A closed line becomes a loop that starts and ends at its first
// cell. Each end of an open line ends at an anchor if the line stops at one
// and anchored is true, and it runs straight off the canvas otherwise.
// addLine skips an open line if one of its ends has no clear way off the
// canvas, or if its trace would pass through a position twice.
func (d *drawing) addLine(traces *[]hexgrid.GridTrace, path ringtrace.Path, lines int, anchored bool) {
	if path.Closed {
		loop := append(slices.Clone(path.Cells), path.Cells[0])
		*traces = append(*traces, hexgrid.GridTrace{
			Start:        loop[0],
			Path:         latticepath.CompressPath(loop),
			Lines:        lines,
			HideTerminal: true,
		})
		for _, p := range path.Cells {
			d.used[p] = true
		}
		return
	}
	cells := path.Cells
	n := len(cells)
	head := d.lead(cells[0], cells[1], path.Before, anchored)
	tail := d.lead(cells[n-1], cells[n-2], path.After, anchored)
	if head == nil || tail == nil {
		return
	}
	slices.Reverse(head)
	full := slices.Concat(head, cells, tail)
	// Near a corner of the canvas, the two ends can run off the canvas
	// through the same positions, and the trace would then cross itself. A
	// line around a hill that one river crosses starts and ends at the same
	// river cell, which is allowed, because that cell holds an anchor.
	visited := make(map[hexgrid.GridPosition]bool, len(full))
	for _, p := range full {
		if d.anchors[p] {
			continue
		}
		if visited[p] {
			return
		}
		visited[p] = true
	}
	*traces = append(*traces, hexgrid.GridTrace{
		Start:        full[0],
		Path:         latticepath.CompressPath(full),
		Lines:        lines,
		HideTerminal: d.anchors[full[len(full)-1]],
	})
	for _, p := range full {
		if !d.anchors[p] {
			d.used[p] = true
		}
	}
}

// lead returns the positions that lead from end, the last cell of an open
// line, to the place where its trace ends. The line reaches end from previous,
// and the edge of its region continues from end to beyond. If anchored is true
// and beyond is an anchor, the trace ends at beyond. Otherwise, lead runs the
// trace straight off the canvas, as ringtrace.Extension describes. On the
// canvas, the trace may pass only through free cells beside the edge.
func (d *drawing) lead(end, previous, beyond hexgrid.GridPosition, anchored bool) []hexgrid.GridPosition {
	if anchored && d.anchors[beyond] {
		return []hexgrid.GridPosition{beyond}
	}
	o := d.l.o
	passable := func(p hexgrid.GridPosition) bool {
		return !d.used[p] && (!d.l.onCanvas[p] || d.edge[p] && d.free(p))
	}
	offCanvas := func(p hexgrid.GridPosition) bool {
		return ringtrace.BeyondCanvas(p, o.Width, o.Height, o.Pitch, o.Orientation, geometry.Outline{})
	}
	return ringtrace.Extension(end, previous, beyond, passable, offCanvas)
}
