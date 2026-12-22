package truchet

import (
	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/internal/regionmap"
)

// The levels of the regions inside loops and of the regions between the other
// curves. Regions that lie next to each other do not touch, because the curve
// between them belongs to no region.
var (
	loopLevels    = []float64{0.8, 0.55, 0.95}
	outsideLevels = []float64{0.12, 0.3, 0.2, 0.4}
)

// regions divides the canvas along the curves. A region inside a loop has the
// color of the innermost loop around it. accent reports whether each curve of
// p.Curves has the accent color.
func (p pattern) regions(o Options, accent []bool) []hexgrid.Region {
	m := regionmap.New(o.Width, o.Height, o.Pitch, o.Orientation, o.Outline())
	onCurve := make(map[hexgrid.GridPosition]bool)
	for _, c := range p.Curves {
		for _, point := range c.points {
			onCurve[point] = true
		}
	}
	groups := m.Fill(0, func(cell hexgrid.GridPosition) bool { return onCurve[cell] })

	// innermost maps each group to the shortest loop around it, or to -1.
	innermost := make([]int, len(groups))
	for i, group := range groups {
		innermost[i] = -1
		for j, c := range p.Curves {
			if c.closed && c.encloses(group[0]) && (innermost[i] < 0 || len(c.points) < len(p.Curves[innermost[i]].points)) {
				innermost[i] = j
			}
		}
	}

	colors, levels := make([]string, len(groups)), make([]float64, len(groups))
	for i := range groups {
		colors[i], levels[i] = o.BaseColor, outsideLevels[i%len(outsideLevels)]
		if loop := innermost[i]; loop >= 0 {
			levels[i] = loopLevels[i%len(loopLevels)]
			if accent[loop] {
				colors[i] = o.AccentColor
			}
		}
	}
	return m.Regions(colors, func(_ hexgrid.GridPosition, i int) float64 { return levels[i] })
}

// encloses reports whether the closed curve c runs around the cell p, which is
// not on c. It counts how often c crosses a ray that runs from p in the
// direction of a growing Q, just beside the row of p.
func (c curve) encloses(p hexgrid.GridPosition) bool {
	inside := false
	for i, a := range c.points {
		b := c.points[(i+1)%len(c.points)]
		if (a.R > p.R) == (b.R > p.R) {
			continue
		}
		// One end of the step is in the row of p, and the ray passes that end.
		if a.R != p.R {
			a = b
		}
		if a.Q > p.Q {
			inside = !inside
		}
	}
	return inside
}
