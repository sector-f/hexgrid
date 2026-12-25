package sixfold

import (
	"math"
	"testing"

	"github.com/sector-f/hexgrid"
)

func TestPositionInverse(t *testing.T) {
	for q := -5; q <= 5; q++ {
		for r := -5; r <= 5; r++ {
			at := hexgrid.GridPosition{Q: q, R: r}
			if got := PointAt(at).Position(); got != at {
				t.Errorf("%v becomes %v", at, got)
			}
		}
	}
}

func TestTurnAndFlip(t *testing.T) {
	for _, p := range []Point{{}, {0, -4}, {3, -7}, {-2, 6}, {5, 1}} {
		if p.Turn(6) != p || p.Turn(2).Turn(4) != p || p.Flip().Flip() != p {
			t.Errorf("the turns or the reflections of %v do not cancel out", p)
		}
		for k := range 6 {
			if q := p.Turn(k); math.Abs(q.Radius()-p.Radius()) > 1e-9 {
				t.Errorf("%d turns change the radius of %v from %g to %g", k, p, p.Radius(), q.Radius())
			}
		}
	}
	for d, step := range Directions {
		if Directions[0].Turn(d) != step || step.Radius() != 1 || step.Section() != d {
			t.Errorf("direction %d is %v, which has the radius %g and lies in section %d", d, step, step.Radius(), step.Section())
		}
	}
}

// TestChannels checks that the channels of a section stay in it.
func TestChannels(t *testing.T) {
	for section := range Directions {
		for _, radius := range []float64{10, 17, 30} {
			last := LastChannel(radius, 1)
			for channel := -last; channel <= last; channel++ {
				at := Channel(section, channel, int(radius))
				if at.Section() != section || math.Abs(at.Radius()-radius) > 0.51 {
					t.Errorf("channel %d of section %d has the point %v at the radius %g, in section %d", channel, section, at, at.Radius(), at.Section())
				}
				if first := FirstRadius(channel, 1); float64(first) > radius+1 {
					t.Errorf("channel %d starts at the radius %d, but it exists at %g", channel, first, radius)
				}
			}
		}
	}
}

func render(t *testing.T, d *Drawing) []hexgrid.Layer {
	t.Helper()
	layers := d.Layers([]string{"#ff0000", "#00ff00"}, "#000000", func(*hexgrid.Layer, int) {})
	options := hexgrid.DefaultOptions()
	options.Width, options.Height = 40, 40
	options.Orientation = "flat"
	options.ComponentRadius = options.Grid.Pitch
	options.TerminalStyle = hexgrid.TerminalStyleNone
	if _, err := hexgrid.Render(hexgrid.Scene{Options: options, Layers: layers}); err != nil {
		t.Error(err)
	}
	return layers
}

func everywhere(Point) bool { return true }

// TestCrossingLines checks that lines that share points and steps can be rendered, and
// that no step belongs to two traces of a layer.
func TestCrossingLines(t *testing.T) {
	d := NewDrawing(everywhere)
	ink := Ink{Color: 0, Shade: Lit}
	d.Line(0, ink, Walk(Point{0, 0}, Leg{0, 10}), 1, 1)
	d.Line(0, ink, Walk(Point{0, -4}, Leg{0, 3}, Leg{1, 5}), 1, 1)
	d.Line(0, ink, Walk(Point{-4, -4}, Leg{1, 6}), 1, 1)
	d.Line(0, ink, Walk(Point{0, -8}, Leg{5, 4}), 1, 0.5)
	steps := map[[2]hexgrid.GridPosition]int{}
	for _, layer := range render(t, d) {
		for _, trace := range layer.Traces {
			at := trace.Start
			for _, next := range trace.Path {
				n, off := at.DistanceTo(next), next.Sub(at)
				for k := range n {
					a := at.Add(hexgrid.GridPosition{Q: off.Q * k / n, R: off.R * k / n})
					b := at.Add(hexgrid.GridPosition{Q: off.Q * (k + 1) / n, R: off.R * (k + 1) / n})
					steps[[2]hexgrid.GridPosition{a, b}]++
					steps[[2]hexgrid.GridPosition{b, a}]++
				}
				at = next
			}
		}
	}
	// Ten steps, five that leave the first line, six across it, and four to the left.
	if len(steps) != 2*(10+5+6+4) {
		t.Errorf("the traces have %d steps, want 25", len(steps)/2)
	}
	for step, n := range steps {
		if n != 1 {
			t.Errorf("%d traces have the step %v", n, step)
		}
	}
}

// TestLineStopsAtHexagon checks that a line to a hexagon in another layer ends at its
// outline, even if a smaller hexagon at the same position is in the layer of the line.
func TestLineStopsAtHexagon(t *testing.T) {
	d := NewDrawing(everywhere)
	big := Directions[0].Times(10)
	d.Outline(1, Ink{Color: 1, Shade: Lit}, big, 6, 1)
	d.Outline(0, Ink{Color: 0, Shade: Lit}, big, 2, 1)
	d.Line(0, Ink{Color: 0, Shade: Lit}, Walk(Point{}, Leg{0, 10}), 1, 1)
	for _, layer := range render(t, d) {
		for _, trace := range layer.Traces {
			end := trace.Path[len(trace.Path)-1]
			found := false
			for _, c := range layer.Components {
				if c.Position == end || c.Position == trace.Start {
					if at := PointAt(c.Position); at == big {
						found = math.Abs(c.RadiusScale-6*slope) < 1e-9
					}
				}
			}
			if !found {
				t.Errorf("the line of the layer %s does not stop at the large hexagon", layer.Name)
			}
		}
	}
}
