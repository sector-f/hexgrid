package geometry

import (
	"cmp"
	"fmt"
	"html"
	"math"
	"slices"
	"strings"

	svgo "github.com/ajstarks/svgo"
)

// ColorStop is the color of a trace at one place along it. Between two stops, the
// color changes gradually from one to the other. Before the first stop and after
// the last one, the trace keeps the color of that stop.
type ColorStop struct {
	// Offset is the distance from the start of the trace, measured along its
	// bends, as a share of the length of the trace. It is from 0 to 1.
	Offset float64
	// Color is a hex color or a CSS color name.
	Color string
}

// ValidateColorStops returns an error if a stop has an invalid offset or color, or
// if the stops are not in the order of their offsets. Two stops can have the same
// offset, in which case the color changes abruptly there.
func ValidateColorStops(stops []ColorStop) error {
	for i, stop := range stops {
		if !(stop.Offset >= 0 && stop.Offset <= 1) {
			return fmt.Errorf("color stop %d: offset %g must be between 0 and 1", i, stop.Offset)
		}
		if i > 0 && stop.Offset < stops[i-1].Offset {
			return fmt.Errorf("color stop %d: offset %g is less than the offset %g of the stop before it", i, stop.Offset, stops[i-1].Offset)
		}
		if _, err := parseColor(stop.Color); err != nil {
			return fmt.Errorf("color stop %d: color %w", i, err)
		}
	}
	return nil
}

// maxGradientAngle is the largest angle between a segment of a trace and the axis
// of its gradient. A linear gradient cannot change the color along a segment that
// is perpendicular to its axis. The angle is a little more than 60 degrees, so
// that one gradient fits a trace that turns by 120 degrees on the lattice.
const maxGradientAngle = 61 * math.Pi / 180

// gradientRun is a part of a trace that one linear gradient can color, because
// every segment of the part advances along the axis of the gradient.
type gradientRun struct {
	points []Point
	// offsets holds the offset of each point, as in a ColorStop.
	offsets []float64
	// axis is the direction of the gradient, in radians.
	axis float64
}

// gradientRuns splits a trace into as few runs as possible. It splits the trace
// only at its points. It returns nil if the trace has no length.
func gradientRuns(points []Point) []gradientRun {
	var runs []gradientRun
	// low and high are the smallest and the largest direction of the segments of
	// the current run.
	var low, high, traveled float64
	for i := 1; i < len(points); i++ {
		a, b := points[i-1], points[i]
		length := math.Hypot(b.X-a.X, b.Y-a.Y)
		if length == 0 {
			continue
		}
		direction := math.Atan2(b.Y-a.Y, b.X-a.X)
		// Of the angles that describe this direction, use the one closest to the
		// middle of the run.
		middle := (low + high) / 2
		direction = middle + math.Remainder(direction-middle, 2*math.Pi)
		if len(runs) == 0 || max(high, direction)-min(low, direction) > 2*maxGradientAngle {
			runs = append(runs, gradientRun{points: []Point{a}, offsets: []float64{traveled}})
			low, high = direction, direction
		}
		low, high = min(low, direction), max(high, direction)
		traveled += length

		run := &runs[len(runs)-1]
		run.points = append(run.points, b)
		run.offsets = append(run.offsets, traveled)
		run.axis = (low + high) / 2
	}
	for _, run := range runs {
		for i := range run.offsets {
			run.offsets[i] /= traveled
		}
	}
	return runs
}

// along returns how far p lies from the start of the run in the direction of the
// axis.
func (r gradientRun) along(p Point) float64 {
	sin, cos := math.Sincos(r.axis)
	return (p.X-r.points[0].X)*cos + (p.Y-r.points[0].Y)*sin
}

// at returns the point of the run that has the given offset.
func (r gradientRun) at(offset float64) Point {
	i, exact := slices.BinarySearch(r.offsets, offset)
	if exact {
		return r.points[i]
	}
	a, b := r.points[i-1], r.points[i]
	share := (offset - r.offsets[i-1]) / (r.offsets[i] - r.offsets[i-1])
	return Point{X: a.X + share*(b.X-a.X), Y: a.Y + share*(b.Y-a.Y)}
}

// definition returns the <linearGradient> element that colors the run. stops must
// have a stop at each point of the run.
func (r gradientRun) definition(id string, stops []ColorStop) string {
	first, last := r.points[0], len(r.points)-1
	reach := r.along(r.points[last])
	sin, cos := math.Sincos(r.axis)

	var elements strings.Builder
	for _, stop := range stops {
		if stop.Offset >= r.offsets[0] && stop.Offset <= r.offsets[last] {
			fmt.Fprintf(&elements, `<stop offset="%.4f" stop-color="%s"/>`, r.along(r.at(stop.Offset))/reach, stop.Color)
		}
	}
	return fmt.Sprintf(`<linearGradient id="%s" gradientUnits="userSpaceOnUse" x1="%d" y1="%d" x2="%d" y2="%d">%s</linearGradient>`,
		id, userUnits(first.X), userUnits(first.Y), userUnits(first.X+reach*cos), userUnits(first.Y+reach*sin), elements.String())
}

// colorAt returns the color between the stops at an offset.
func colorAt(stops []ColorStop, offset float64) string {
	next := slices.IndexFunc(stops, func(s ColorStop) bool { return s.Offset > offset })
	switch next {
	case -1:
		return stops[len(stops)-1].Color
	case 0:
		return stops[0].Color
	}
	a, b := stops[next-1], stops[next]
	color, err := MixColors(a.Color, b.Color, (offset-a.Offset)/(b.Offset-a.Offset))
	if err != nil {
		// Only the program that shows the SVG could know one of the colors.
		return a.Color
	}
	return color
}

// withStopsAtPoints returns the stops together with a stop at each point of the
// runs. A trace advances along the axis of its gradient at a different rate after
// a bend, so the gradient needs a stop there.
func withStopsAtPoints(stops []ColorStop, runs []gradientRun) []ColorStop {
	all := slices.Clone(stops)
	for _, run := range runs {
		for _, offset := range run.offsets {
			if !slices.ContainsFunc(all, func(s ColorStop) bool { return s.Offset == offset }) {
				all = append(all, ColorStop{Offset: offset, Color: colorAt(stops, offset)})
			}
		}
	}
	slices.SortStableFunc(all, func(a, b ColorStop) int { return cmp.Compare(a.Offset, b.Offset) })
	return all
}

// drawGradientTrace draws a line with the colors of trace.Stops. The line is a
// single polyline unless it turns back, because the ends of two lines that meet
// overlap, and the overlap looks brighter than the rest of the line. id is a
// prefix for the IDs of the gradients, and width is the style of the line's width, or
// empty for the usual width.
func drawGradientTrace(canvas *svgo.SVG, scene Scene, id string, points []Point, trace Trace, width string) {
	runs := gradientRuns(points)
	stops := withStopsAtPoints(trace.Stops, runs)
	for i := range stops {
		color, _ := scene.dimmed(stops[i].Color, trace.Dimming)
		stops[i].Color = html.EscapeString(color)
	}
	if len(runs) == 0 {
		drawPolyline(canvas, points, joinStyles(width, "stroke:"+stops[0].Color))
	}
	for i, run := range runs {
		runID := fmt.Sprintf("%s-%d", id, i)
		fmt.Fprintln(canvas.Writer, run.definition(runID, stops))
		drawPolyline(canvas, run.points, joinStyles(width, "stroke:url(#"+runID+")"))
	}
}
