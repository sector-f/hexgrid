package geometry

import (
	"math"
	"strings"
	"testing"

	"github.com/sector-f/hexgrid/internal/svgtest"
)

// gradientScene returns a scene with one trace that changes from red to blue.
func gradientScene(points ...Point) Scene {
	return Scene{Width: 4, Height: 3, TraceStrokeWidth: 0.01, Layers: []Layer{{Name: "wires", Color: "#ffffff", Traces: []Trace{{
		Points: points, HideTerminal: true, Dimming: 0.5,
		Stops: []ColorStop{{Offset: 0, Color: "#ff0000"}, {Offset: 1, Color: "blue"}},
	}}}}}
}

func TestGradientFollowsTheBendsOfATrace(t *testing.T) {
	// Both segments are 1 inch long and turn by 60 degrees, so the bend lies halfway.
	svg := Render(gradientScene(Point{X: 1, Y: 1}, Point{X: 2, Y: 1}, Point{X: 2.5, Y: 1 + math.Sqrt(3)/2}))
	svgtest.CheckWellFormed(t, svg)
	if n := strings.Count(svg, "<polyline"); n != 1 {
		t.Errorf("the SVG has %d polylines, want 1", n)
	}
	for _, want := range []string{
		`<stop offset="0.0000" stop-color="#ff0000"/><stop offset="0.5000" stop-color="#800080"/><stop offset="1.0000" stop-color="blue"/>`,
		`<polyline points="1000,1000 2000,1000 2500,1866" style="stroke:url(#wires-traces-gradient-0-0)"`,
	} {
		if !strings.Contains(svg, want) {
			t.Errorf("the SVG lacks %s:\n%s", want, svg)
		}
	}
}

func TestGradientStopsAccountForTheDirectionOfEachSegment(t *testing.T) {
	// The axis of the gradient lies at 60 degrees. The first segment is parallel to the X axis,
	// and the second one is twice as long and turns by 120 degrees. Both advance along the
	// axis at half of their length, so the bend lies at a third of the trace and of the axis.
	runs := gradientRuns([]Point{{}, {X: 1}, {X: 0, Y: math.Sqrt(3)}})
	if len(runs) != 1 {
		t.Fatalf("the trace has %d runs, want 1", len(runs))
	}
	run := runs[0]
	if degrees := run.axis * 180 / math.Pi; math.Abs(degrees-60) > 1e-9 {
		t.Errorf("the axis is at %g degrees, want 60", degrees)
	}
	if got := run.along(run.at(1.0/3)) / run.along(run.at(1)); math.Abs(got-1.0/3) > 1e-9 {
		t.Errorf("the bend lies at %g of the axis, want 1/3", got)
	}
}

func TestGradientRunsSplitWhereATraceTurnsBack(t *testing.T) {
	circle := make([]Point, 101)
	for i := range circle {
		sin, cos := math.Sincos(2 * math.Pi * float64(i) / 100)
		circle[i] = Point{X: cos, Y: sin}
	}
	for name, test := range map[string]struct {
		points []Point
		want   int
	}{
		"straight":     {[]Point{{}, {X: 1}, {X: 2}}, 1},
		"no length":    {[]Point{{X: 1}, {X: 1}}, 0},
		"leftward zig": {[]Point{{}, {X: -1, Y: 0.1}, {X: -2, Y: -0.1}, {X: -3}}, 1},
		"back":         {[]Point{{}, {X: 1}, {X: 0.5}}, 2},
		"circle":       {circle, 3},
	} {
		runs := gradientRuns(test.points)
		if len(runs) != test.want {
			t.Errorf("%s: %d runs, want %d", name, len(runs), test.want)
		}
		for i, run := range runs {
			if i > 0 && run.points[0] != runs[i-1].points[len(runs[i-1].points)-1] {
				t.Errorf("%s: run %d does not start where the run before it ends", name, i)
			}
			for j := 1; j < len(run.points); j++ {
				if run.along(run.points[j]) <= run.along(run.points[j-1]) {
					t.Errorf("%s: run %d does not advance at point %d", name, i, j)
				}
			}
		}
	}
}

func TestAnAbruptChangeKeepsBothColors(t *testing.T) {
	scene := gradientScene(Point{X: 1, Y: 1}, Point{X: 2, Y: 1}, Point{X: 3, Y: 1})
	scene.Layers[0].Traces[0].Stops = []ColorStop{{Offset: 0.5, Color: "#ff0000"}, {Offset: 0.5, Color: "#0000ff"}}
	want := `<stop offset="0.0000" stop-color="#ff0000"/><stop offset="0.5000" stop-color="#ff0000"/>` +
		`<stop offset="0.5000" stop-color="#0000ff"/><stop offset="1.0000" stop-color="#0000ff"/>`
	if svg := Render(scene); !strings.Contains(svg, want) {
		t.Errorf("the SVG lacks %s:\n%s", want, svg)
	}
}

func TestRenderLightDimsTheStops(t *testing.T) {
	svg := RenderLight(gradientScene(Point{X: 1, Y: 1}, Point{X: 2, Y: 1}))
	for _, want := range []string{`stop-color="#bc0000"`, `stop-color="#0000bc"`} {
		if !strings.Contains(svg, want) {
			t.Errorf("the SVG lacks %s", want)
		}
	}
}

func TestValidateColorStops(t *testing.T) {
	if err := ValidateColorStops([]ColorStop{{Offset: 0, Color: "#f00"}, {Offset: 0.5, Color: "teal"}, {Offset: 0.5, Color: "#00ff00"}, {Offset: 1, Color: "blue"}}); err != nil {
		t.Errorf("valid stops: %v", err)
	}
	for name, stops := range map[string][]ColorStop{
		"below 0":       {{Offset: -0.1, Color: "red"}},
		"above 1":       {{Offset: 1.1, Color: "red"}},
		"not a number":  {{Offset: math.NaN(), Color: "red"}},
		"wrong order":   {{Offset: 0.6, Color: "red"}, {Offset: 0.5, Color: "blue"}},
		"no color":      {{Offset: 0}},
		"unknown color": {{Offset: 0, Color: "url(#x)"}},
	} {
		if err := ValidateColorStops(stops); err == nil {
			t.Errorf("%s: ValidateColorStops() returned no error", name)
		}
	}
}
