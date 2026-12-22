package hexgrid

import (
	"math"
	"strings"
	"testing"

	"github.com/sector-f/hexgrid/geometry"
)

// terminalTestScene returns a scene with one trace that starts at a component
// and ends at a free cell.
func terminalTestScene(style string) Scene {
	o := DefaultOptions()
	o.TerminalStyle = style
	return Scene{Options: o, Layers: []Layer{{
		Name:       "base",
		Components: components(GridPosition{Q: -2}),
		Traces:     []GridTrace{{Start: GridPosition{Q: -2}, Path: []GridPosition{{Q: 2}}, Lines: 1}},
	}}}
}

func TestTerminalStyles(t *testing.T) {
	o := DefaultOptions()
	end := pointAt(o, GridPosition{Q: 2})
	pad := func(radius float64, solid bool) []geometry.Terminal {
		return []geometry.Terminal{{X: end.X, Y: end.Y, Radius: radius, Solid: solid}}
	}
	tests := []struct {
		name, style string
		traceWidth  float64
		want        []geometry.Terminal
	}{
		{"default", "", o.TraceStrokeWidth, pad(o.NodeRadius, false)},
		{"hollow", TerminalStyleHollow, o.TraceStrokeWidth, pad(o.NodeRadius, false)},
		{"solid", TerminalStyleSolid, o.TraceStrokeWidth, pad(o.NodeRadius, true)},
		{"none", TerminalStyleNone, o.TraceStrokeWidth, nil},
		// The wide trace has flat ends, because the component's wall is too
		// thin to hide a round one, so a disc rounds its free end.
		{"none on a wide trace", TerminalStyleNone, 2 * o.ComponentStrokeWidth, pad(0, true)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			scene := terminalTestScene(tt.style)
			scene.Options.TraceStrokeWidth = tt.traceWidth
			visual, err := BuildGeometry(scene)
			if err != nil {
				t.Fatal(err)
			}
			layer := visual.Layers[0]
			if len(layer.Terminals) != len(tt.want) {
				t.Fatalf("terminals = %+v, want %+v", layer.Terminals, tt.want)
			}
			for i, got := range layer.Terminals {
				want := tt.want[i]
				if math.Hypot(got.X-want.X, got.Y-want.Y) > 1e-9 || got.Radius != want.Radius || got.Solid != want.Solid {
					t.Errorf("terminal = %+v, want %+v", got, want)
				}
			}
			trace := layer.Traces[0]
			if want := tt.style == TerminalStyleNone; trace.HideTerminal != want {
				t.Errorf("HideTerminal = %t, want %t", trace.HideTerminal, want)
			}
			if last := trace.Points[len(trace.Points)-1]; math.Hypot(last.X-end.X, last.Y-end.Y) > 1e-9 {
				t.Errorf("the trace ends at %v, want %v", last, end)
			}
		})
	}
}

// TestTraceWithoutPadsStartsAtItsFreeCell checks that a trace that starts at a
// free cell is not shortened for a pad that the style does not draw.
func TestTraceWithoutPadsStartsAtItsFreeCell(t *testing.T) {
	scene := terminalTestScene(TerminalStyleNone)
	scene.Layers[0].Components = nil
	visual, err := BuildGeometry(scene)
	if err != nil {
		t.Fatal(err)
	}
	want := pointAt(scene.Options, GridPosition{Q: -2})
	if got := visual.Layers[0].Traces[0].Points[0]; math.Hypot(got.X-want.X, got.Y-want.Y) > 1e-9 {
		t.Errorf("the trace starts at %v, want %v", got, want)
	}
}

func TestRenderRejectsAnUnknownTerminalStyle(t *testing.T) {
	if _, err := Render(terminalTestScene("square")); err == nil || !strings.Contains(err.Error(), "terminal style") {
		t.Errorf("Render() error = %v, want an error about the terminal style", err)
	}
}
