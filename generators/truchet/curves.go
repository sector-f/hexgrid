package truchet

import (
	"math/rand"
	"slices"

	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/internal/latticepath"
)

// The radius scales below are fractions of the pitch, because the generator
// renders with hexgrid.Options.ComponentRadius set to the pitch.
const (
	// viaRadiusScale is the radius scale of the components on the curves.
	viaRadiusScale = 0.32
	// minCenterScale and maxCenterScale bound the radius scale of a component
	// at a tile center that has routes through ring 1.
	minCenterScale = 0.3
	maxCenterScale = 0.45
	// minChipScale and maxChipScale bound the radius scale of a component at
	// a tile center whose ring 1 is empty, which leaves more room.
	minChipScale = 0.8
	maxChipScale = 1.1
	// minOpenCurveLength is the smallest number of positions that an open
	// curve must have. The generator drops shorter open curves, which would
	// appear as stray stubs.
	minOpenCurveLength = 4
	// minViaGap is the smallest number of steps between two vias on a curve.
	minViaGap = 2
)

// curve is a sequence of neighboring positions that the routes form. A closed
// curve returns from its last position to its first.
type curve struct {
	points []hexgrid.GridPosition
	closed bool
}

// findCurves follows the routes on the canvas and returns the curves that they
// form. A curve ends where it leaves the canvas or reaches an empty tile.
func (t *tiling) findCurves() []curve {
	// neighbors lists the neighbors of a position along the routes, limited
	// to the positions on the canvas.
	neighbors := func(p hexgrid.GridPosition) []hexgrid.GridPosition {
		var result []hexgrid.GridPosition
		for _, q := range t.links[p] {
			if t.inDomain[q] {
				result = append(result, q)
			}
		}
		return result
	}
	visited := make(map[hexgrid.GridPosition]bool)
	// walk follows the routes from start until it reaches the end of an open
	// curve or returns to start.
	walk := func(start hexgrid.GridPosition) curve {
		c := curve{points: []hexgrid.GridPosition{start}}
		visited[start] = true
		previous, current := start, start
		for {
			var next hexgrid.GridPosition
			found := false
			for _, q := range neighbors(current) {
				if q != previous && (!visited[q] || q == start) {
					next, found = q, true
					break
				}
			}
			if !found {
				return c
			}
			if next == start {
				c.closed = true
				return c
			}
			c.points = append(c.points, next)
			visited[next] = true
			previous, current = current, next
		}
	}

	var curves []curve
	// The open curves start at positions with one neighbor. The positions that
	// remain unvisited afterward lie on closed curves.
	for _, p := range t.cells {
		if !visited[p] && len(neighbors(p)) == 1 {
			curves = append(curves, walk(p))
		}
	}
	for _, p := range t.cells {
		if !visited[p] && len(neighbors(p)) == 2 {
			curves = append(curves, walk(p))
		}
	}
	return curves
}

// layer holds the components and traces that share one color.
type layer struct {
	components []hexgrid.GridComponent
	traces     []hexgrid.GridTrace
}

// drawCurve splits a curve at randomly chosen vias and adds the vias and the
// traces between them to l. The two ends of an open curve become terminal pads.
// If an open curve has no vias, drawCurve draws it as one trace that starts at
// a free cell, so the renderer draws a terminal pad at each end.
func drawCurve(o Options, rng *rand.Rand, c curve, lines int, l *layer) {
	vias := chooseVias(o, rng, c)
	for _, i := range vias {
		style := hexgrid.ComponentStyleSingle
		if rng.Intn(10) < 3 {
			style = hexgrid.ComponentStyleDouble
		}
		l.components = append(l.components, hexgrid.GridComponent{
			Position:    c.points[i],
			Style:       style,
			RadiusScale: viaRadiusScale,
		})
	}

	addTrace := func(path []hexgrid.GridPosition, hideTerminal bool) {
		l.traces = append(l.traces, hexgrid.GridTrace{
			Start:        path[0],
			Path:         latticepath.CompressPath(path),
			Lines:        lines,
			HideTerminal: hideTerminal,
		})
	}

	if !c.closed && len(vias) == 0 {
		addTrace(c.points, false)
		return
	}
	if !c.closed {
		first, last := vias[0], vias[len(vias)-1]
		toStart := slices.Clone(c.points[:first+1])
		slices.Reverse(toStart)
		addTrace(toStart, false)
		for i := 1; i < len(vias); i++ {
			addTrace(c.points[vias[i-1]:vias[i]+1], true)
		}
		addTrace(c.points[last:], false)
		return
	}

	// A closed curve is rotated so that it starts at its first via. Its last
	// trace then runs from the last via back to the first one.
	offset := vias[0]
	points := append(slices.Clone(c.points[offset:]), c.points[:offset]...)
	points = append(points, points[0])
	for i := range vias {
		vias[i] -= offset
	}
	vias = append(vias, len(points)-1)
	for i := 1; i < len(vias); i++ {
		addTrace(points[vias[i-1]:vias[i]+1], true)
	}
}

// chooseVias returns, in increasing order, the indexes of the curve positions
// that hold vias. Each position becomes a via with probability
// o.ViaProbability, unless it is within minViaGap steps of an earlier via. The
// ends of an open curve never hold vias, because they hold terminal pads.
//
// An open curve can have no vias. A closed curve needs at least one via,
// because a loop that started and ended at the same free cell would draw two
// terminal pads there. If no position on a closed curve becomes a via,
// chooseVias picks one at random.
func chooseVias(o Options, rng *rand.Rand, c curve) []int {
	low, high := 0, len(c.points)-1
	if !c.closed {
		low, high = 1, len(c.points)-2
	}
	var vias []int
	for i := low; i <= high; i++ {
		roll := rng.Float64()
		if len(vias) > 0 && i-vias[len(vias)-1] < minViaGap {
			continue
		}
		// On a closed curve, the last via must also leave a gap before the
		// first via, which follows it around the loop.
		if c.closed && len(vias) > 0 && vias[0]+len(c.points)-i < minViaGap {
			continue
		}
		if roll < o.ViaProbability {
			vias = append(vias, i)
		}
	}
	if c.closed && len(vias) == 0 {
		vias = append(vias, low+rng.Intn(high-low+1))
	}
	return vias
}
