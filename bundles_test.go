package hexgrid

import (
	"cmp"
	"errors"
	"math"
	"slices"
	"strings"
	"testing"

	"github.com/sector-f/hexgrid/geometry"
	"github.com/sector-f/hexgrid/internal/gridgeom"
)

func pointAt(o Options, p GridPosition) geometry.Point {
	return gridgeom.PositionToPoint(p.Q, p.R, o.Width, o.Height, o.Grid.Pitch, o.Orientation)
}

// sideOffset returns the signed distance of p from the line through a and b. A
// positive distance lies to the right of the direction from a to b.
func sideOffset(p, a, b geometry.Point) float64 {
	direction := unitVector(sub(b, a))
	normal := geometry.Point{X: -direction.Y, Y: direction.X}
	d := sub(p, a)
	return d.X*normal.X + d.Y*normal.Y
}

// linesOf splits the traces that BuildGeometry drew for one layer into the
// lines of each GridTrace of that layer.
func linesOf(gridTraces []GridTrace, drawn []geometry.Trace) [][]geometry.Trace {
	result := make([][]geometry.Trace, len(gridTraces))
	next := 0
	for i, trace := range gridTraces {
		result[i] = drawn[next : next+trace.Lines]
		next += trace.Lines
	}
	return result
}

// startOffsets returns the offset of each line of a trace from the lattice line
// that leaves the trace's start, in units of the trace spacing.
func startOffsets(o Options, trace GridTrace, lines []geometry.Trace) []float64 {
	cells := expandCells(append([]GridPosition{trace.Start}, trace.Path...))
	a, b := pointAt(o, cells[0]), pointAt(o, cells[1])
	offsets := make([]float64, len(lines))
	for i, line := range lines {
		offsets[i] = sideOffset(line.Points[0], a, b) / o.TraceSpacing
	}
	return offsets
}

// endOffsets returns the offset of each line of a trace from the lattice line
// that enters the trace's end, in units of the trace spacing.
func endOffsets(o Options, trace GridTrace, lines []geometry.Trace) []float64 {
	cells := expandCells(append([]GridPosition{trace.Start}, trace.Path...))
	a, b := pointAt(o, cells[len(cells)-2]), pointAt(o, cells[len(cells)-1])
	offsets := make([]float64, len(lines))
	for i, line := range lines {
		offsets[i] = sideOffset(line.Points[len(line.Points)-1], a, b) / o.TraceSpacing
	}
	return offsets
}

func checkOffsets(t *testing.T, name string, got, want []float64) {
	t.Helper()
	if len(got) != len(want) {
		t.Errorf("%s: got %d offsets, want %d", name, len(got), len(want))
		return
	}
	for i := range got {
		if math.Abs(got[i]-want[i]) > 1e-6 {
			t.Errorf("%s: offsets = %v, want %v", name, got, want)
			return
		}
	}
}

// jogCount returns the number of jogs in a line. A jog is a segment shorter
// than half the grid pitch that runs 60 degrees away from the two segments
// around it, which run in the same direction.
func jogCount(o Options, line geometry.Trace) int {
	count := 0
	for i := 2; i+1 < len(line.Points); i++ {
		before := unitVector(sub(line.Points[i-1], line.Points[i-2]))
		jog := unitVector(sub(line.Points[i], line.Points[i-1]))
		after := unitVector(sub(line.Points[i+1], line.Points[i]))
		parallel := math.Abs(before.X*after.X+before.Y*after.Y-1) < 1e-9
		d := sub(line.Points[i], line.Points[i-1])
		short := math.Hypot(d.X, d.Y) < o.Grid.Pitch/2
		if parallel && short && math.Abs(before.X*jog.X+before.Y*jog.Y-0.5) < 1e-9 {
			count++
		}
	}
	return count
}

func path(positions ...GridPosition) []GridPosition { return positions }

func components(positions ...GridPosition) []GridComponent {
	result := make([]GridComponent, len(positions))
	for i, p := range positions {
		result[i] = GridComponent{Position: p, Style: ComponentStyleSingle}
	}
	return result
}

// fanOutScene returns a scene in which five traces leave the east side of the
// component at (-4, 0). The scene lists the traces out of order.
func fanOutScene() Scene {
	source := GridPosition{Q: -4}
	return Scene{
		Options: DefaultOptions(),
		Layers: []Layer{{
			Name:       "base",
			Components: components(source, GridPosition{Q: -1, R: 3}, GridPosition{Q: 2}, GridPosition{Q: 2, R: -3}, GridPosition{Q: 0, R: -4}),
			Traces: []GridTrace{
				// 0 turns right at (-1, 0).
				{Start: source, Path: path(GridPosition{Q: -1}, GridPosition{Q: -1, R: 3}), Lines: 2},
				// 1 goes straight.
				{Start: source, Path: path(GridPosition{Q: 2}), Lines: 3},
				// 2 turns left at (-1, 0). It runs beside trace 3 until (0, -1)
				// and has no turn after that, so it must jog.
				{Start: source, Path: path(GridPosition{Q: -1}, GridPosition{Q: 2, R: -3}), Lines: 2},
				// 3 turns left at (-1, 0) and again at (0, -1).
				{Start: source, Path: path(GridPosition{Q: -1}, GridPosition{Q: 0, R: -1}, GridPosition{Q: 0, R: -4}), Lines: 1},
				// 4 ends at a free terminal while it still runs beside the others.
				{Start: source, Path: path(GridPosition{Q: -2}), Lines: 1},
			},
		}},
	}
}

func TestSharedSourceSideOrdersTracesByWhereTheyGo(t *testing.T) {
	scene := fanOutScene()
	visual, err := BuildGeometry(scene)
	if err != nil {
		t.Fatal(err)
	}
	lines := linesOf(scene.Layers[0].Traces, visual.Layers[0].Traces)
	// From left to right, the bundle holds traces 3, 2, 1, 4, and 0. Trace 4
	// ties with trace 1 because it ends before trace 1 separates from it, and
	// it comes after trace 1 in the list.
	want := [][]float64{{3, 4}, {-1, 0, 1}, {-3, -2}, {-4}, {2}}
	for i, trace := range scene.Layers[0].Traces {
		checkOffsets(t, "trace "+string(rune('0'+i))+" start", startOffsets(scene.Options, trace, lines[i]), want[i])
	}
}

func TestSharedSourceSideArrivesCentered(t *testing.T) {
	scene := fanOutScene()
	visual, err := BuildGeometry(scene)
	if err != nil {
		t.Fatal(err)
	}
	lines := linesOf(scene.Layers[0].Traces, visual.Layers[0].Traces)
	want := [][]float64{{-0.5, 0.5}, {-1, 0, 1}, {-0.5, 0.5}, {0}, {2}}
	for i, trace := range scene.Layers[0].Traces {
		checkOffsets(t, "trace "+string(rune('0'+i))+" end", endOffsets(scene.Options, trace, lines[i]), want[i])
	}

	// Trace 2 is the only trace that has no turn where it can move, so it is
	// the only trace that jogs.
	for i := range scene.Layers[0].Traces {
		wantJogs := 0
		if i == 2 {
			wantJogs = 1
		}
		for j, line := range lines[i] {
			if got := jogCount(scene.Options, line); got != wantJogs {
				t.Errorf("trace %d line %d has %d jogs, want %d", i, j, got, wantJogs)
			}
		}
	}
}

func TestStraightTraceJogsIntoItsDestinationBundle(t *testing.T) {
	source, joiner, end := GridPosition{Q: -5}, GridPosition{Q: -2, R: 3}, GridPosition{Q: 4}
	scene := Scene{
		Options: DefaultOptions(),
		Layers: []Layer{{
			Name:       "base",
			Components: components(source, joiner, end, GridPosition{Q: -3, R: -3}, GridPosition{Q: 1, R: -3}),
			Traces: []GridTrace{
				{Start: source, Path: path(end), Lines: 4},
				{Start: source, Path: path(GridPosition{Q: -3}, GridPosition{Q: -3, R: -3}), Lines: 3},
				{Start: source, Path: path(GridPosition{Q: -2}, GridPosition{Q: 1, R: -3}), Lines: 3},
				// This trace joins trace 0 at (1, 0) and enters the same side of
				// the component at (4, 0).
				{Start: joiner, Path: path(GridPosition{Q: 1}, end), Lines: 3},
			},
		}},
	}
	visual, err := BuildGeometry(scene)
	if err != nil {
		t.Fatal(err)
	}
	lines := linesOf(scene.Layers[0].Traces, visual.Layers[0].Traces)
	o := scene.Options

	// Trace 0 leaves on the right of the source bundle, because the other two
	// traces turn left, and it enters on the left of the destination bundle,
	// because trace 3 joins it from the right.
	checkOffsets(t, "trace 0 start", startOffsets(o, scene.Layers[0].Traces[0], lines[0]), []float64{1.5, 2.5, 3.5, 4.5})
	checkOffsets(t, "trace 0 end", endOffsets(o, scene.Layers[0].Traces[0], lines[0]), []float64{-3, -2, -1, 0})
	checkOffsets(t, "trace 3 end", endOffsets(o, scene.Layers[0].Traces[3], lines[3]), []float64{1, 2, 3})
	for j, line := range lines[0] {
		if len(line.Points) != 4 {
			t.Errorf("trace 0 line %d has %d points, want 4", j, len(line.Points))
		}
		if got := jogCount(scene.Options, line); got != 1 {
			t.Errorf("trace 0 line %d has %d jogs, want 1", j, got)
		}
	}
	// The jog lies between (-2, 0), where trace 2 leaves, and (1, 0), where
	// trace 3 joins.
	from, to := pointAt(o, GridPosition{Q: -2}).X, pointAt(o, GridPosition{Q: 1}).X
	for j, line := range lines[0] {
		if line.Points[1].X <= from || line.Points[2].X >= to {
			t.Errorf("trace 0 line %d jogs from x = %g to x = %g, outside (%g, %g)", j, line.Points[1].X, line.Points[2].X, from, to)
		}
	}
}

func TestTracesThatNeverSeparateKeepTheirOrder(t *testing.T) {
	source, end := GridPosition{Q: -3}, GridPosition{Q: 1, R: -2}
	trace := GridTrace{Start: source, Path: path(GridPosition{Q: -1}, end), Lines: 1}
	scene := Scene{
		Options: DefaultOptions(),
		Layers: []Layer{{
			Name:       "base",
			Components: components(source, end),
			Traces:     []GridTrace{trace, trace},
		}},
	}
	visual, err := BuildGeometry(scene)
	if err != nil {
		t.Fatal(err)
	}
	lines := linesOf(scene.Layers[0].Traces, visual.Layers[0].Traces)
	for i, want := range []float64{-0.5, 0.5} {
		checkOffsets(t, "start", startOffsets(scene.Options, trace, lines[i]), []float64{want})
		checkOffsets(t, "end", endOffsets(scene.Options, trace, lines[i]), []float64{want})
		if got := len(lines[i][0].Points); got != 3 {
			t.Errorf("trace %d has %d points, want 3", i, got)
		}
	}
}

// TestTracesShareFreeCells checks that two traces that enter the same free cell
// from the same direction form a bundle there, just as they do at the side of a
// component.
func TestTracesShareFreeCells(t *testing.T) {
	source, joiner, end := GridPosition{Q: -3}, GridPosition{Q: -3, R: 2}, GridPosition{Q: 1}
	traces := []GridTrace{
		{Start: source, Path: path(end), Lines: 1},
		{Start: joiner, Path: path(GridPosition{Q: -1}, end), Lines: 1},
	}
	want := [][]float64{{-0.5}, {0.5}}
	for _, endsAtComponent := range []bool{true, false} {
		scene := Scene{
			Options: DefaultOptions(),
			Layers: []Layer{{
				Name:       "base",
				Components: components(source, joiner),
				Traces:     traces,
			}},
		}
		name := "free cell"
		if endsAtComponent {
			scene.Layers[0].Components = components(source, joiner, end)
			name = "component"
		}
		visual, err := BuildGeometry(scene)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		lines := linesOf(scene.Layers[0].Traces, visual.Layers[0].Traces)
		for i, trace := range scene.Layers[0].Traces {
			checkOffsets(t, name+" trace "+string(rune('0'+i))+" end", endOffsets(scene.Options, trace, lines[i]), want[i])
		}
		if len(visual.Layers[0].Terminals) != 2 || visual.Layers[0].Terminals[0] == visual.Layers[0].Terminals[1] {
			t.Errorf("%s: terminals = %v, want two separate terminals", name, visual.Layers[0].Terminals)
		}
	}
}

func TestTracesShareSidesAcrossLayers(t *testing.T) {
	source, baseEnd, powerEnd := GridPosition{Q: -2}, GridPosition{Q: 2}, GridPosition{Q: 0, R: 2}
	powerComponents := components(source, powerEnd)
	powerComponents[0].Hidden = true
	scene := Scene{
		Options: DefaultOptions(),
		Layers: []Layer{{
			Name:       "base",
			Components: components(source, baseEnd),
			Traces:     []GridTrace{{Start: source, Path: path(baseEnd), Lines: 1}},
		}, {
			Name:       "power",
			Color:      "#ff0000",
			Components: powerComponents,
			// This trace turns right at (0, 0), so it sits on the right.
			Traces: []GridTrace{{Start: source, Path: path(GridPosition{}, powerEnd), Lines: 1}},
		}},
	}
	visual, err := BuildGeometry(scene)
	if err != nil {
		t.Fatal(err)
	}
	o := scene.Options
	base, power := scene.Layers[0].Traces[0], scene.Layers[1].Traces[0]
	checkOffsets(t, "base start", startOffsets(o, base, visual.Layers[0].Traces), []float64{-0.5})
	checkOffsets(t, "power start", startOffsets(o, power, visual.Layers[1].Traces), []float64{0.5})
	checkOffsets(t, "base end", endOffsets(o, base, visual.Layers[0].Traces), []float64{0})
	checkOffsets(t, "power end", endOffsets(o, power, visual.Layers[1].Traces), []float64{0})
}

func TestSharedSideErrors(t *testing.T) {
	source, end := GridPosition{Q: -3}, GridPosition{Q: 1}
	tests := []struct {
		name      string
		scene     func() Scene
		wantLayer string
		wantTrace int
		want      string
	}{
		{
			name: "traces that share every cell cannot move",
			scene: func() Scene {
				// Traces 0 and 1 run side by side for their whole length, and
				// trace 2 joins them at (0, 0), so both would have to move.
				joiner := GridPosition{Q: -2, R: 2}
				return Scene{
					Options: DefaultOptions(),
					Layers: []Layer{{
						Name:       "base",
						Components: components(source, end, joiner),
						Traces: []GridTrace{
							{Start: source, Path: path(end), Lines: 1},
							{Start: source, Path: path(end), Lines: 1},
							{Start: joiner, Path: path(GridPosition{}, end), Lines: 1},
						},
					}},
				}
			},
			wantLayer: "base",
			wantTrace: 0,
			want:      "trace 0 cannot move",
		},
		{
			name: "no room for a jog",
			scene: func() Scene {
				// Trace 1 leaves trace 0 at (-2, 0), and trace 2 joins it at
				// (-1, 0), which leaves no room for trace 0's jog.
				left, joiner := GridPosition{Q: 1, R: -3}, GridPosition{Q: -3, R: 2}
				return Scene{
					Options: DefaultOptions(),
					Layers: []Layer{{
						Name:       "base",
						Components: components(source, GridPosition{Q: 0}, left, joiner),
						Traces: []GridTrace{
							{Start: source, Path: path(GridPosition{Q: 0}), Lines: 1},
							{Start: source, Path: path(GridPosition{Q: -2}, left), Lines: 8},
							{Start: joiner, Path: path(GridPosition{Q: -1}, GridPosition{Q: 0}), Lines: 8},
						},
					}},
				}
			},
			wantLayer: "base",
			wantTrace: 0,
			want:      "trace 0 does not have room for the jog",
		},
		{
			name: "zero spacing",
			scene: func() Scene {
				o := DefaultOptions()
				o.TraceSpacing = 0
				return Scene{
					Options: o,
					Layers: []Layer{{
						Name:       "base",
						Components: components(source, end),
						Traces: []GridTrace{
							{Start: source, Path: path(end), Lines: 1},
							{Start: source, Path: path(end), Lines: 1},
						},
					}},
				}
			},
			wantLayer: "base",
			wantTrace: 0,
			want:      "trace 0 shares a component side with another trace but trace spacing is zero",
		},
		{
			name: "zero spacing at a free cell",
			scene: func() Scene {
				o := DefaultOptions()
				o.TraceSpacing = 0
				joiner := GridPosition{Q: -3, R: 2}
				return Scene{
					Options: o,
					Layers: []Layer{{
						Name:       "base",
						Components: components(source, joiner),
						Traces: []GridTrace{
							{Start: source, Path: path(end), Lines: 1},
							{Start: joiner, Path: path(GridPosition{Q: -1}, end), Lines: 1},
						},
					}},
				}
			},
			wantLayer: "base",
			wantTrace: 0,
			want:      "trace 0 ends at the same free cell as another trace but trace spacing is zero",
		},
		{
			name: "source bundle too wide",
			scene: func() Scene {
				return Scene{
					Options: DefaultOptions(),
					Layers: []Layer{{
						Name:       "base",
						Components: components(source),
						Traces: []GridTrace{
							{Start: source, Path: path(GridPosition{Q: 0}), Lines: 11},
							{Start: source, Path: path(GridPosition{Q: -1}), Lines: 11},
						},
					}},
				}
			},
			wantLayer: "base",
			wantTrace: 0,
			want:      "trace 0 and the traces that share its source side do not fit inside their source component",
		},
		{
			name: "destination bundle too wide",
			scene: func() Scene {
				joiner := GridPosition{Q: -3, R: 2}
				parts := components(source, end, joiner)
				parts[1].RadiusScale = 0.5
				return Scene{
					Options: DefaultOptions(),
					Layers: []Layer{{
						Name:       "base",
						Components: parts,
						Traces: []GridTrace{
							{Start: source, Path: path(end), Lines: 5},
							{Start: joiner, Path: path(GridPosition{Q: -1}, end), Lines: 5},
						},
					}},
				}
			},
			wantLayer: "base",
			wantTrace: 0,
			want:      "trace 0 and the traces that share its destination side do not fit inside their destination component",
		},
		{
			name: "trace of a later layer",
			scene: func() Scene {
				return Scene{
					Options: DefaultOptions(),
					Layers: []Layer{{
						Name:       "base",
						Components: components(source, end),
						Traces:     []GridTrace{{Start: source, Path: path(end), Lines: 1}},
					}, {
						Name:       "power",
						Color:      "#ff0000",
						Components: components(source, end),
						Traces:     []GridTrace{{Start: source, Path: path(end), Lines: 1}, {Start: source, Path: path(end), Lines: 0}},
					}},
				}
			},
			wantLayer: "power",
			wantTrace: 1,
			want:      `layer "power": trace 1 must contain at least one line`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := BuildGeometry(tt.scene())
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("error = %v, want one that contains %q", err, tt.want)
			}
			var traceErr *TraceError
			if !errors.As(err, &traceErr) {
				t.Fatalf("error %v is not a *TraceError", err)
			}
			if traceErr.Layer != tt.wantLayer || traceErr.Trace != tt.wantTrace {
				t.Errorf("TraceError names layer %q trace %d, want layer %q trace %d", traceErr.Layer, traceErr.Trace, tt.wantLayer, tt.wantTrace)
			}
		})
	}
}

func TestTurnBetween(t *testing.T) {
	east, northeast, northwest := GridPosition{Q: 1}, GridPosition{Q: 1, R: -1}, GridPosition{Q: 0, R: -1}
	southeast, southwest := GridPosition{Q: 0, R: 1}, GridPosition{Q: -1, R: 1}
	tests := []struct {
		from, to GridPosition
		want     int
	}{
		{east, east, 0},
		{east, northeast, -1},
		{east, northwest, -2},
		{east, southeast, 1},
		{east, southwest, 2},
		{northwest, east, 2},
	}
	for _, tt := range tests {
		if got := turnBetween(tt.from, tt.to); got != tt.want {
			t.Errorf("turnBetween(%v, %v) = %d, want %d", tt.from, tt.to, got, tt.want)
		}
	}
}

func TestTraceCenterlinesFollowTheCentersOfTheBundles(t *testing.T) {
	scene := fanOutScene()
	centerlines, err := TraceCenterlines(scene)
	if err != nil {
		t.Fatal(err)
	}
	if len(centerlines) != 1 || len(centerlines[0]) != len(scene.Layers[0].Traces) {
		t.Fatalf("got centerlines for %d layers, want %d centerlines for 1 layer", len(centerlines), len(scene.Layers[0].Traces))
	}
	o := scene.Options
	// The centers of the traces' groups of lines, from TestSharedSourceSideOrdersTracesByWhereTheyGo
	// and TestSharedSourceSideArrivesCentered, in units of the trace spacing.
	wantStart := []float64{3.5, 0, -2.5, -4, 2}
	wantEnd := []float64{0, 0, 0, 0, 2}
	for i, trace := range scene.Layers[0].Traces {
		path := centerlines[0][i]
		line := []geometry.Trace{{Points: path}}
		checkOffsets(t, "trace start", startOffsets(o, trace, line), []float64{wantStart[i]})
		checkOffsets(t, "trace end", endOffsets(o, trace, line), []float64{wantEnd[i]})
	}
}

func TestTraceCenterlinesIncludeEveryLayer(t *testing.T) {
	source, baseEnd, powerEnd := GridPosition{Q: -2}, GridPosition{Q: 2}, GridPosition{Q: 0, R: 2}
	powerComponents := components(source, powerEnd)
	powerComponents[0].Hidden = true
	powerTrace := GridTrace{Start: source, Path: path(GridPosition{}, powerEnd), Lines: 1}
	scene := Scene{
		Options: DefaultOptions(),
		Layers: []Layer{{
			Name:       "base",
			Components: components(source, baseEnd),
			Traces:     []GridTrace{{Start: source, Path: path(baseEnd), Lines: 1}},
		}, {Name: "power", Color: "#ff0000", Components: powerComponents, Traces: []GridTrace{powerTrace}}},
	}
	centerlines, err := TraceCenterlines(scene)
	if err != nil {
		t.Fatal(err)
	}
	if len(centerlines) != 2 || len(centerlines[1]) != 1 {
		t.Fatalf("got centerlines %v, want two layers, and one path in the second layer", centerlines)
	}
	checkOffsets(t, "power start", startOffsets(scene.Options, powerTrace, []geometry.Trace{{Points: centerlines[1][0]}}), []float64{0.5})
}

// TestTracesShareFreeStarts checks that two traces that leave the same free cell
// in the same direction form a bundle there, ordered and spaced exactly as they
// are when they leave the side of a component. Each trace draws a terminal pad
// at its start, and the pads stay apart.
func TestTracesShareFreeStarts(t *testing.T) {
	start, straightEnd, turnEnd := GridPosition{Q: -3}, GridPosition{Q: 1}, GridPosition{Q: -1, R: 2}
	traces := []GridTrace{
		// Trace 0 goes straight, so it takes the left lines.
		{Start: start, Path: path(straightEnd), Lines: 2, HideTerminal: true},
		// Trace 1 turns right at (-1, 0), so it takes the right lines.
		{Start: start, Path: path(GridPosition{Q: -1}, turnEnd), Lines: 1, HideTerminal: true},
	}
	wantStart := [][]float64{{-1, 0}, {1}}
	wantEnd := [][]float64{{-0.5, 0.5}, {0}}
	for _, startsAtComponent := range []bool{true, false} {
		scene := Scene{
			Options: DefaultOptions(),
			Layers: []Layer{{
				Name:       "base",
				Components: components(straightEnd, turnEnd),
				Traces:     traces,
			}},
		}
		name := "free cell"
		if startsAtComponent {
			scene.Layers[0].Components = components(start, straightEnd, turnEnd)
			name = "component"
		}
		visual, err := BuildGeometry(scene)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		lines := linesOf(scene.Layers[0].Traces, visual.Layers[0].Traces)
		for i, trace := range scene.Layers[0].Traces {
			label := name + " trace " + string(rune('0'+i))
			checkOffsets(t, label+" start", startOffsets(scene.Options, trace, lines[i]), wantStart[i])
			checkOffsets(t, label+" end", endOffsets(scene.Options, trace, lines[i]), wantEnd[i])
		}
		// Trace 0 runs beside trace 1 until (-1, 0) and has no turn after
		// that, so it jogs to the center of its destination side. Trace 1
		// moves at its turn.
		for i, wantJogs := range []int{1, 0} {
			for j, line := range lines[i] {
				if got := jogCount(scene.Options, line); got != wantJogs {
					t.Errorf("%s: trace %d line %d has %d jogs, want %d", name, i, j, got, wantJogs)
				}
			}
		}

		if startsAtComponent {
			if len(visual.Layers[0].Terminals) != 0 {
				t.Errorf("%s: %d terminal pads, want none", name, len(visual.Layers[0].Terminals))
			}
			continue
		}
		// Each line starts in its own terminal pad at the start cell, which
		// lies on the line's offset from the lattice line.
		if len(visual.Layers[0].Terminals) != 3 {
			t.Fatalf("%s: %d terminal pads, want 3", name, len(visual.Layers[0].Terminals))
		}
		center := pointAt(scene.Options, start)
		east := pointAt(scene.Options, GridPosition{Q: -2})
		var pads []float64
		for _, pad := range visual.Layers[0].Terminals {
			pads = append(pads, sideOffset(geometry.Point{X: pad.X, Y: pad.Y}, center, east)/scene.Options.TraceSpacing)
			if along := distance(geometry.Point{X: pad.X, Y: pad.Y}, center); along > scene.Options.TraceSpacing*1.5 {
				t.Errorf("%s: terminal pad (%g, %g) is not at the start cell", name, pad.X, pad.Y)
			}
		}
		checkOffsets(t, name+" pads", pads, []float64{-1, 0, 1})
		// The lines begin at the edges of their pads.
		for i, line := range visual.Layers[0].Traces {
			pad := visual.Layers[0].Terminals[i]
			if got := distance(line.Points[0], geometry.Point{X: pad.X, Y: pad.Y}); math.Abs(got-scene.Options.NodeRadius) > 1e-9 {
				t.Errorf("%s: line %d starts %g from the center of its pad, want %g", name, i, got, scene.Options.NodeRadius)
			}
		}
	}
}

// TestFreeStartSharesBundleWithFreeEnd checks that a trace that starts at a free
// cell and a trace that ends at the same cell form one bundle if they leave and
// enter the cell along the same side, so that their lines and terminal pads stay
// apart.
func TestFreeStartSharesBundleWithFreeEnd(t *testing.T) {
	cell, east, turnEnd := GridPosition{}, GridPosition{Q: 3}, GridPosition{Q: 2, R: 2}
	scene := Scene{
		Options: DefaultOptions(),
		Layers: []Layer{{
			Name:       "base",
			Components: components(east, turnEnd),
			Traces: []GridTrace{
				// Trace 0 enters the cell from the east, and it continues
				// straight on when it is followed away from the cell.
				{Start: east, Path: path(cell), Lines: 1},
				// Trace 1 leaves the cell to the east and turns right at (2, 0).
				{Start: cell, Path: path(GridPosition{Q: 2}, turnEnd), Lines: 1, HideTerminal: true},
			},
		}},
	}
	visual, err := BuildGeometry(scene)
	if err != nil {
		t.Fatal(err)
	}
	o := scene.Options
	lines := linesOf(scene.Layers[0].Traces, visual.Layers[0].Traces)
	// Seen from the cell looking east, trace 1 turns right, so it takes the
	// south side and trace 0 takes the north side. Trace 0 travels west, so
	// the north side lies on its right.
	checkOffsets(t, "trace 0 end", endOffsets(o, scene.Layers[0].Traces[0], lines[0]), []float64{0.5})
	checkOffsets(t, "trace 1 start", startOffsets(o, scene.Layers[0].Traces[1], lines[1]), []float64{0.5})
	if len(visual.Layers[0].Terminals) != 2 {
		t.Fatalf("%d terminal pads, want 2", len(visual.Layers[0].Terminals))
	}
	a, b := visual.Layers[0].Terminals[0], visual.Layers[0].Terminals[1]
	if got, want := math.Hypot(a.X-b.X, a.Y-b.Y), o.TraceSpacing; math.Abs(got-want) > 1e-9 {
		t.Errorf("the terminal pads are %g apart, want %g", got, want)
	}
}

// TestLoneFreeStartKeepsDestinationOffset checks that a trace whose free start
// no other trace shares has no bundle there. It starts at the offset of the
// bundle at its destination, so it runs straight without a jog. A trace whose
// two ends are both unshared free cells stays centered on the lattice line.
func TestLoneFreeStartKeepsDestinationOffset(t *testing.T) {
	start, joiner, end := GridPosition{Q: -3}, GridPosition{Q: 0, R: 2}, GridPosition{Q: 3}
	scene := Scene{
		Options: DefaultOptions(),
		Layers: []Layer{{
			Name:       "base",
			Components: components(joiner, end),
			Traces: []GridTrace{
				{Start: start, Path: path(end), Lines: 1, HideTerminal: true},
				// Trace 1 joins trace 0 at (0, 0) and enters the west side of
				// the component at (3, 0) on the south.
				{Start: joiner, Path: path(GridPosition{}, end), Lines: 1, HideTerminal: true},
				// Trace 2 runs between two free cells.
				{Start: GridPosition{Q: -3, R: -2}, Path: path(GridPosition{Q: 1, R: -2}), Lines: 2},
			},
		}},
	}
	visual, err := BuildGeometry(scene)
	if err != nil {
		t.Fatal(err)
	}
	o := scene.Options
	lines := linesOf(scene.Layers[0].Traces, visual.Layers[0].Traces)
	checkOffsets(t, "trace 0 start", startOffsets(o, scene.Layers[0].Traces[0], lines[0]), []float64{-0.5})
	checkOffsets(t, "trace 0 end", endOffsets(o, scene.Layers[0].Traces[0], lines[0]), []float64{-0.5})
	if got := len(lines[0][0].Points); got != 2 {
		t.Errorf("trace 0 has %d points, want 2", got)
	}
	checkOffsets(t, "trace 2 start", startOffsets(o, scene.Layers[0].Traces[2], lines[2]), []float64{-0.5, 0.5})
	checkOffsets(t, "trace 2 end", endOffsets(o, scene.Layers[0].Traces[2], lines[2]), []float64{-0.5, 0.5})
	// Trace 0 has a pad at its start, and trace 2 has a pad at each end of
	// each line.
	if got := len(visual.Layers[0].Terminals); got != 5 {
		t.Errorf("%d terminal pads, want 5", got)
	}
}

// TestZeroSpacingAtFreeStart checks the error for two traces that start at the
// same free cell when the trace spacing is zero.
func TestZeroSpacingAtFreeStart(t *testing.T) {
	o := DefaultOptions()
	o.TraceSpacing = 0
	start := GridPosition{Q: -3}
	scene := Scene{
		Options: o,
		Layers: []Layer{{
			Name: "base",
			Traces: []GridTrace{
				{Start: start, Path: path(GridPosition{Q: 1}), Lines: 1},
				{Start: start, Path: path(GridPosition{Q: -1}, GridPosition{Q: -1, R: 2}), Lines: 1},
			},
		}},
	}
	_, err := BuildGeometry(scene)
	want := "trace 0 starts at the same free cell as another trace but trace spacing is zero"
	if err == nil || !strings.Contains(err.Error(), want) {
		t.Errorf("error = %v, want one that contains %q", err, want)
	}
}

// distanceToPolyline returns the shortest distance from p to any segment of the
// polyline through points.
func distanceToPolyline(p geometry.Point, points []geometry.Point) float64 {
	shortest := math.Inf(1)
	for i := 1; i < len(points); i++ {
		a, b := points[i-1], points[i]
		ab, ap := sub(b, a), sub(p, a)
		t := (ap.X*ab.X + ap.Y*ab.Y) / (ab.X*ab.X + ab.Y*ab.Y)
		t = max(0, min(1, t))
		shortest = min(shortest, distance(p, add(a, scale(ab, t))))
	}
	return shortest
}

// TestPassingTraceMovesAsideForFreeEnd checks that a trace that passes through a
// free cell where another trace ends or starts runs beside that trace instead of
// on top of it. The two traces join the lattice line from different directions,
// so they share no bundle at their other ends. The passing trace moves aside at
// its turn, and it jogs back to the center of the lattice line after the shorter
// trace has ended, or before the shorter trace has started.
func TestPassingTraceMovesAsideForFreeEnd(t *testing.T) {
	north, south := GridPosition{Q: 0, R: -1}, GridPosition{Q: -1, R: 1}
	far, near := GridPosition{Q: 2}, GridPosition{Q: 1}
	tests := []struct {
		name       string
		components []GridComponent
		// Trace 0 is the longer trace, and trace 1 is the shorter trace.
		traces             []GridTrace
		wantStart, wantEnd [][]float64
		// shortEnd is the free cell where the shorter trace stops or starts.
		shortEnd GridPosition
	}{
		{
			name:       "longer trace ends at a component",
			components: components(north, south, far),
			traces: []GridTrace{
				{Start: north, Path: path(GridPosition{}, far), Lines: 1},
				{Start: south, Path: path(GridPosition{}, near), Lines: 1},
			},
			wantStart: [][]float64{{0}, {0}},
			wantEnd:   [][]float64{{0}, {0.5}},
			shortEnd:  near,
		},
		{
			name:       "longer trace ends at a free cell",
			components: components(north, south),
			traces: []GridTrace{
				{Start: north, Path: path(GridPosition{}, far), Lines: 1},
				{Start: south, Path: path(GridPosition{}, near), Lines: 1},
			},
			wantStart: [][]float64{{0}, {0}},
			wantEnd:   [][]float64{{0}, {0.5}},
			shortEnd:  near,
		},
		{
			name:       "shorter trace starts at a free cell",
			components: components(north, south),
			traces: []GridTrace{
				{Start: far, Path: path(GridPosition{}, north), Lines: 1},
				{Start: near, Path: path(GridPosition{}, south), Lines: 1},
			},
			wantStart: [][]float64{{0}, {-0.5}},
			wantEnd:   [][]float64{{0}, {0}},
			shortEnd:  near,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			scene := Scene{
				Options: DefaultOptions(),
				Layers:  []Layer{{Name: "base", Components: tt.components, Traces: tt.traces}},
			}
			visual, err := BuildGeometry(scene)
			if err != nil {
				t.Fatal(err)
			}
			o := scene.Options
			lines := linesOf(tt.traces, visual.Layers[0].Traces)
			for i, trace := range tt.traces {
				label := "trace " + string(rune('0'+i))
				checkOffsets(t, label+" start", startOffsets(o, trace, lines[i]), tt.wantStart[i])
				checkOffsets(t, label+" end", endOffsets(o, trace, lines[i]), tt.wantEnd[i])
			}
			for i, wantJogs := range []int{1, 0} {
				if got := jogCount(o, lines[i][0]); got != wantJogs {
					t.Errorf("trace %d has %d jogs, want %d", i, got, wantJogs)
				}
			}
			// The longer trace stays one trace spacing away from the center
			// of the terminal pad at the shorter trace's free end.
			cell := pointAt(o, tt.shortEnd)
			pad := slices.MinFunc(visual.Layers[0].Terminals, func(a, b geometry.Terminal) int {
				return cmp.Compare(distance(geometry.Point{X: a.X, Y: a.Y}, cell), distance(geometry.Point{X: b.X, Y: b.Y}, cell))
			})
			padCenter := geometry.Point{X: pad.X, Y: pad.Y}
			if got := distanceToPolyline(padCenter, lines[0][0].Points); got < o.TraceSpacing-1e-6 {
				t.Errorf("the longer trace passes %g from the center of the shorter trace's terminal pad, want at least %g", got, o.TraceSpacing)
			}
		})
	}

	// If the trace spacing is zero, the traces cannot move apart, so they
	// overlap as they did before traces moved aside for free ends.
	scene := Scene{
		Options: DefaultOptions(),
		Layers:  []Layer{{Name: "base", Components: tests[0].components, Traces: tests[0].traces}},
	}
	scene.Options.TraceSpacing = 0
	if _, err := BuildGeometry(scene); err != nil {
		t.Errorf("zero spacing: %v", err)
	}
}

// crossingScenes returns scenes in which trace 1 ends at the free cell (0, 0),
// which trace 0 passes through along other grid axes. wantJogs is the number of
// jogs that trace 0 needs to move aside and back.
func crossingScenes() []struct {
	name     string
	scene    Scene
	wantJogs int
} {
	north, east := GridPosition{Q: 0, R: -1}, GridPosition{Q: 2}
	scene := func(components []GridComponent, traces ...GridTrace) Scene {
		return Scene{
			Options: DefaultOptions(),
			Layers:  []Layer{{Name: "base", Components: components, Traces: traces}},
		}
	}
	return []struct {
		name     string
		scene    Scene
		wantJogs int
	}{
		{
			// Trace 0 turns left at (0, 0), and trace 1 arrives from the
			// outside of the turn. Trace 0 moves aside at its turn and jogs
			// back afterward.
			name: "outside of a turn",
			scene: scene(components(north, GridPosition{Q: -2, R: 2}),
				GridTrace{Start: north, Path: path(GridPosition{}, east), Lines: 1},
				GridTrace{Start: GridPosition{Q: -2, R: 2}, Path: path(GridPosition{}), Lines: 1}),
			wantJogs: 1,
		},
		{
			// Trace 1 arrives from the inside of the turn, so trace 0 must
			// hold its offset on both sides of the turn.
			name: "inside of a turn",
			scene: scene(components(north, GridPosition{Q: 2, R: -2}),
				GridTrace{Start: north, Path: path(GridPosition{}, east), Lines: 1},
				GridTrace{Start: GridPosition{Q: 2, R: -2}, Path: path(GridPosition{}), Lines: 1}),
			wantJogs: 2,
		},
		{
			name: "straight path",
			scene: scene(components(GridPosition{Q: -2}, GridPosition{Q: 0, R: 2}),
				GridTrace{Start: GridPosition{Q: -2}, Path: path(east), Lines: 1},
				GridTrace{Start: GridPosition{Q: 0, R: 2}, Path: path(GridPosition{}), Lines: 1}),
			wantJogs: 2,
		},
	}
}

// TestCrossingTraceMovesAsideForFreeEnd checks that a trace that passes through a
// free cell where another trace ends, along grid axes that the other trace does
// not use, moves aside so that it stays one trace spacing away from the other
// trace's terminal pad. The passing trace still starts and ends at the centers
// of its cells, and the other trace's pad stays at the center of its cell.
func TestCrossingTraceMovesAsideForFreeEnd(t *testing.T) {
	for _, tt := range crossingScenes() {
		t.Run(tt.name, func(t *testing.T) {
			visual, err := BuildGeometry(tt.scene)
			if err != nil {
				t.Fatal(err)
			}
			o := tt.scene.Options
			traces := tt.scene.Layers[0].Traces
			lines := linesOf(traces, visual.Layers[0].Traces)
			checkOffsets(t, "trace 0 start", startOffsets(o, traces[0], lines[0]), []float64{0})
			checkOffsets(t, "trace 0 end", endOffsets(o, traces[0], lines[0]), []float64{0})
			checkOffsets(t, "trace 1 end", endOffsets(o, traces[1], lines[1]), []float64{0})
			if got := jogCount(o, lines[0][0]); got != tt.wantJogs {
				t.Errorf("trace 0 has %d jogs, want %d", got, tt.wantJogs)
			}
			pad := visual.Layers[0].Terminals[len(visual.Layers[0].Terminals)-1]
			padCenter := geometry.Point{X: pad.X, Y: pad.Y}
			if got := distance(padCenter, pointAt(o, GridPosition{})); got > 1e-9 {
				t.Errorf("trace 1's terminal pad is %g from the center of its cell, want 0", got)
			}
			if got := distanceToPolyline(padCenter, lines[0][0].Points); got < o.TraceSpacing-1e-6 {
				t.Errorf("trace 0 passes %g from the center of trace 1's terminal pad, want at least %g", got, o.TraceSpacing)
			}
		})
	}
}

// TestCrossingTraceStaysPutBetweenFreeEnds checks that a trace stays on the
// lattice line if free ends lie on both sides of it at the same cell, because it
// cannot move away from both of them.
func TestCrossingTraceStaysPutBetweenFreeEnds(t *testing.T) {
	west, south, north := GridPosition{Q: -2}, GridPosition{Q: 0, R: 2}, GridPosition{Q: 0, R: -2}
	scene := Scene{
		Options: DefaultOptions(),
		Layers: []Layer{{
			Name:       "base",
			Components: components(west, south, north),
			Traces: []GridTrace{
				{Start: west, Path: path(GridPosition{Q: 2}), Lines: 1},
				{Start: south, Path: path(GridPosition{}), Lines: 1},
				{Start: north, Path: path(GridPosition{}), Lines: 1},
			},
		}},
	}
	visual, err := BuildGeometry(scene)
	if err != nil {
		t.Fatal(err)
	}
	lines := linesOf(scene.Layers[0].Traces, visual.Layers[0].Traces)
	if got := jogCount(scene.Options, lines[0][0]); got != 0 {
		t.Errorf("trace 0 has %d jogs, want 0", got)
	}
}
