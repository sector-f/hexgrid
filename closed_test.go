package hexgrid

import (
	"errors"
	"strings"
	"testing"

	"github.com/sector-f/hexgrid/geometry"
)

// loopScene returns a scene with one layer that holds the given traces and no
// components.
func loopScene(traces ...GridTrace) Scene {
	return Scene{Options: DefaultOptions(), Layers: []Layer{{Name: "base", Traces: traces}}}
}

// samePoint reports whether two points are equal within a small tolerance.
func samePoint(a, b geometry.Point) bool {
	return distance(a, b) < 1e-9
}

// sameCycle reports whether two closed polylines visit the same corners in the
// same order, whatever point each one starts at. Each polyline repeats its first
// point at its end.
func sameCycle(a, b []geometry.Point) bool {
	a, b = a[:len(a)-1], b[:len(b)-1]
	if len(a) != len(b) {
		return false
	}
	for shift := range b {
		matches := true
		for i := range a {
			if !samePoint(a[i], b[(i+shift)%len(b)]) {
				matches = false
				break
			}
		}
		if matches {
			return true
		}
	}
	return false
}

func TestClosedLoopRequiresHideTerminal(t *testing.T) {
	scene := loopScene(GridTrace{Start: GridPosition{}, Path: path(GridPosition{Q: 2}, GridPosition{R: 2}, GridPosition{}), Lines: 1})
	_, err := buildGeometryScene(scene)
	if err == nil || !strings.Contains(err.Error(), "closed loop") {
		t.Fatalf("buildGeometryScene() error = %v, want an error about a closed loop that shows its terminal", err)
	}
}

func TestClosedLoopCannotReverseWhereItCloses(t *testing.T) {
	// The loop leaves its start cell toward +Q and returns to it toward -Q.
	scene := loopScene(GridTrace{
		Start:        GridPosition{},
		Path:         path(GridPosition{Q: 3}, GridPosition{Q: 3, R: -1}, GridPosition{Q: 1, R: 1}, GridPosition{Q: 1}, GridPosition{}),
		Lines:        1,
		HideTerminal: true,
	})
	_, err := buildGeometryScene(scene)
	if err == nil || !strings.Contains(err.Error(), "reverses direction where it closes") {
		t.Fatalf("buildGeometryScene() error = %v, want an error about reversing where the loop closes", err)
	}
}

func TestClosedLoopJoinsLikeATurn(t *testing.T) {
	// Both traces follow the same triangle, but they start at different
	// corners. Each line of the first trace must close at the same corner at
	// which the matching line of the second trace turns.
	triangle := func(start GridPosition, corners ...GridPosition) GridTrace {
		return GridTrace{Start: start, Path: append(corners, start), Lines: 3, HideTerminal: true}
	}
	a, b, c := GridPosition{}, GridPosition{Q: 2}, GridPosition{R: 2}
	first, err := buildGeometryScene(loopScene(triangle(a, b, c)))
	if err != nil {
		t.Fatalf("buildGeometryScene() error = %v", err)
	}
	second, err := buildGeometryScene(loopScene(triangle(b, c, a)))
	if err != nil {
		t.Fatalf("buildGeometryScene() error = %v", err)
	}

	got, want := first.Layers[0], second.Layers[0]
	if len(got.Terminals) != 0 {
		t.Errorf("got %d terminal pads, want none", len(got.Terminals))
	}
	if len(got.Traces) != 3 || len(want.Traces) != 3 {
		t.Fatalf("got %d and %d lines, want 3 each", len(got.Traces), len(want.Traces))
	}
	for i, line := range got.Traces {
		if !line.Closed {
			t.Errorf("line %d is not closed", i)
		}
		if !samePoint(line.Points[0], line.Points[len(line.Points)-1]) {
			t.Errorf("line %d starts at %+v but ends at %+v", i, line.Points[0], line.Points[len(line.Points)-1])
		}
		if !sameCycle(line.Points, want.Traces[i].Points) {
			t.Errorf("line %d = %+v, want the corners of %+v", i, line.Points, want.Traces[i].Points)
		}
	}

	rendered, err := Render(loopScene(triangle(a, b, c)))
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	_, group, found := strings.Cut(rendered, `id="base-traces"`)
	group, _, _ = strings.Cut(group, "</g>")
	if !found || strings.Count(group, "<polygon") != 3 || strings.Contains(group, "<polyline") {
		t.Errorf("Render() did not draw the loop's lines as three closed polygons: %s", group)
	}
}

func TestClosedLoopRejectsFreeEndAtItsStart(t *testing.T) {
	loop := GridTrace{Start: GridPosition{}, Path: path(GridPosition{Q: 2}, GridPosition{R: 2}, GridPosition{}), Lines: 1, HideTerminal: true}
	other := GridTrace{Start: GridPosition{}, Path: path(GridPosition{Q: -2}), Lines: 1}
	_, err := buildGeometryScene(loopScene(loop, other))
	traceErr, ok := errors.AsType[*TraceError](err)
	if !ok || traceErr.Trace != 0 || !strings.Contains(err.Error(), "another trace starts or ends") {
		t.Fatalf("buildGeometryScene() error = %v, want a *TraceError for trace 0 about the other trace's free end", err)
	}
}

func TestClosedLoopMovesBackToTheCenterWhereItCloses(t *testing.T) {
	// The second trace starts at a free cell on the loop's first side and
	// follows the loop for one cell, so the loop joins its bundle there. The
	// loop must still close at the center of its start cell.
	loop := GridTrace{Start: GridPosition{}, Path: path(GridPosition{Q: 4}, GridPosition{R: 4}, GridPosition{}), Lines: 2, HideTerminal: true}
	other := GridTrace{Start: GridPosition{Q: 2}, Path: path(GridPosition{Q: 3}, GridPosition{Q: 3, R: -2}), Lines: 2}
	scene := loopScene(loop, other)

	centerlines, err := TraceCenterlines(scene)
	if err != nil {
		t.Fatalf("TraceCenterlines() error = %v", err)
	}
	centerline := centerlines[0][0]
	start := pointAt(scene.Options, GridPosition{})
	if !samePoint(centerline[0], start) || !samePoint(centerline[len(centerline)-1], start) {
		t.Errorf("loop centerline runs from %+v to %+v, want both ends at %+v", centerline[0], centerline[len(centerline)-1], start)
	}
	if len(centerline) <= 4 {
		t.Errorf("loop centerline %+v has no jog, want the loop to move aside for the other trace", centerline)
	}

	visual, err := buildGeometryScene(scene)
	if err != nil {
		t.Fatalf("buildGeometryScene() error = %v", err)
	}
	for i, line := range visual.Layers[0].Traces[:loop.Lines] {
		if !line.Closed || !samePoint(line.Points[0], line.Points[len(line.Points)-1]) {
			t.Errorf("loop line %d is not a closed polyline: %+v", i, line.Points)
		}
	}
}

func TestTraceThatReturnsToItsComponentIsNotALoop(t *testing.T) {
	scene := loopScene(GridTrace{Start: GridPosition{}, Path: path(GridPosition{Q: 2}, GridPosition{R: 2}, GridPosition{}), Lines: 1, HideTerminal: true})
	scene.Layers[0].Components = components(GridPosition{})
	visual, err := buildGeometryScene(scene)
	if err != nil {
		t.Fatalf("buildGeometryScene() error = %v", err)
	}
	if line := visual.Layers[0].Traces[0]; line.Closed {
		t.Errorf("trace that leaves and enters its component is closed: %+v", line.Points)
	}
}
