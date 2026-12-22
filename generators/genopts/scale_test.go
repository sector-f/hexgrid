package genopts_test

import (
	"context"
	"math"
	"strings"
	"testing"

	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/generators/genopts"
	"github.com/sector-f/hexgrid/generators/hive"
	"github.com/sector-f/hexgrid/generators/virus"
)

func virusScene(t *testing.T, change func(*virus.Options)) hexgrid.Scene {
	t.Helper()
	o := virus.DefaultOptions()
	o.Seed = new(int64(4))
	o.Width, o.Height, o.BottomWidth = 6, 5, 5
	change(&o)
	scene, err := virus.GenerateScene(t.Context(), o)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := hexgrid.Render(scene); err != nil {
		t.Fatal(err)
	}
	return scene
}

func sameDesign(t *testing.T, a, b hexgrid.Scene) {
	t.Helper()
	if len(a.Layers) != len(b.Layers) {
		t.Fatalf("the scenes have %d and %d layers", len(a.Layers), len(b.Layers))
	}
	for i := range a.Layers {
		x, y := a.Layers[i], b.Layers[i]
		if len(x.Components) != len(y.Components) || len(x.Traces) != len(y.Traces) {
			t.Fatalf("layer %q differs", x.Name)
		}
		for j := range x.Components {
			if x.Components[j] != y.Components[j] {
				t.Fatalf("layer %q: component %d differs", x.Name, j)
			}
		}
	}
}

// TestScaleEnlargesTheSmallerDesign checks that a design at scale 2 is the
// design of a canvas of half the size, with every length doubled.
func TestScaleEnlargesTheSmallerDesign(t *testing.T) {
	small := virusScene(t, func(*virus.Options) {})
	large := virusScene(t, func(o *virus.Options) {
		o.Width, o.Height, o.BottomWidth, o.Scale = 12, 10, 10, 2
	})
	sameDesign(t, small, large)
	a, b := small.Options, large.Options
	for name, pair := range map[string][2]float64{
		"width": {a.Width, b.Width}, "bottom width": {a.Outline.BottomWidth, b.Outline.BottomWidth},
		"pitch": {a.Grid.Pitch, b.Grid.Pitch}, "component radius": {a.ComponentRadius, b.ComponentRadius},
		"component stroke": {a.ComponentStrokeWidth, b.ComponentStrokeWidth}, "trace stroke": {a.TraceStrokeWidth, b.TraceStrokeWidth},
		"trace spacing": {a.TraceSpacing, b.TraceSpacing}, "node radius": {a.NodeRadius, b.NodeRadius},
		"font size": {a.LabelFontSize, b.LabelFontSize}, "blur": {small.Layers[0].GlowBlurRadius, large.Layers[0].GlowBlurRadius},
	} {
		if math.Abs(pair[1]-2*pair[0]) > 1e-9 {
			t.Errorf("the %s is %g at scale 1 and %g at scale 2", name, pair[0], pair[1])
		}
	}
}

func TestLineWeightKeepsTheDesign(t *testing.T) {
	plain := virusScene(t, func(*virus.Options) {})
	bold := virusScene(t, func(o *virus.Options) { o.LineWeight = 2 })
	sameDesign(t, plain, bold)
	if got, want := bold.Options.TraceStrokeWidth, 2*plain.Options.TraceStrokeWidth; got != want {
		t.Errorf("trace stroke width = %g, want %g", got, want)
	}
	if bold.Options.Grid.Pitch != plain.Options.Grid.Pitch {
		t.Error("the line weight changes the pitch")
	}
}

func TestCanvasNormalizesTheSizeFactors(t *testing.T) {
	canvas := genopts.Canvas{Width: 10, Height: 8, Scale: 1, LineWeight: 1}
	got, err := canvas.Normalize()
	if err != nil || got.Scale != 0 || got.LineWeight != 0 {
		t.Errorf("Normalize = %+v, %v, want no scale and no line weight", got, err)
	}
	for _, bad := range []float64{-1, 0.01, 100, math.NaN(), math.Inf(1)} {
		c := canvas
		c.Scale = bad
		if _, err := c.Normalize(); err == nil {
			t.Errorf("Normalize accepted a scale of %g", bad)
		}
		c = canvas
		c.LineWeight = bad
		if _, err := c.Normalize(); err == nil {
			t.Errorf("Normalize accepted a line weight of %g", bad)
		}
	}
}

// TestLineWeightKeepsTheTracesApart checks that a generator lowers a line weight
// that would merge the traces of a bundle, and that it reports the change.
func TestLineWeightKeepsTheTracesApart(t *testing.T) {
	o := hive.DefaultOptions()
	o.Seed = new(int64(1))
	o.Width, o.Height, o.LineWeight = 6, 5, 6
	var notices []string
	ctx := genopts.WithNotices(context.Background(), func(message string) { notices = append(notices, message) })
	scene, err := hive.GenerateScene(ctx, o)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := hexgrid.Render(scene); err != nil {
		t.Fatal(err)
	}
	got := scene.Options
	if got.TraceStrokeWidth <= o.TraceStrokeWidth || got.TraceStrokeWidth > 0.75*got.TraceSpacing+1e-9 {
		t.Errorf("trace stroke width = %g with a spacing of %g", got.TraceStrokeWidth, got.TraceSpacing)
	}
	if len(notices) != 1 || !strings.Contains(notices[0], "Line weight 6") {
		t.Errorf("notices = %q, want one about the line weight", notices)
	}

	notices = nil
	o.LineWeight = 1.5
	if _, err := hive.GenerateScene(ctx, o); err != nil {
		t.Fatal(err)
	}
	if len(notices) != 0 {
		t.Errorf("a line weight that fits gives the notices %q", notices)
	}
}
