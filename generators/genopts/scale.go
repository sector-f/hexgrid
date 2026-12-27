package genopts

import (
	"cmp"
	"context"
	"fmt"
	"math"
	"slices"

	"github.com/sector-f/hexgrid"
)

// Design returns the canvas that a generator designs for: c reduced by its
// Scale. Finish enlarges the design to the size of c again.
func (c Canvas) Design() Canvas {
	scale := cmp.Or(c.Scale, 1)
	c.Width /= scale
	c.Height /= scale
	c.TopWidth /= scale
	c.BottomWidth /= scale
	c.Scale, c.LineWeight = 0, 0
	return c
}

// maxBundleFill is the largest trace width that a line weight produces, as a
// fraction of the distance between the centers of two parallel traces. The rest
// of that distance stays visible as a gap.
const maxBundleFill = 0.75

// Finish enlarges a scene that was designed for c.Design() to the size of c,
// and it applies the line weight of c. If that weight would close the gaps
// between the traces of a bundle, or if the thicker traces would not fit inside
// their components, Finish applies the largest weight that avoids this and
// reports it through Notify.
func (c Canvas) Finish(ctx context.Context, scene hexgrid.Scene) hexgrid.Scene {
	scale, weight := cmp.Or(c.Scale, 1), cmp.Or(c.LineWeight, 1)
	if scale == 1 && weight == 1 {
		return scene
	}
	if limit := maxLineWeight(scene, weight); limit < weight {
		Notify(ctx, fmt.Sprintf("Line weight %g is too heavy for this design, so it uses %g, the heaviest that keeps the traces apart and inside their components.", weight, limit))
		weight = limit
	}
	scene = withLineWeight(scene, weight)

	o := &scene.Options
	o.Width, o.Height, o.Outline = c.Width, c.Height, c.Outline()
	for _, length := range []*float64{
		&o.Grid.Pitch, &o.Grid.Radius, &o.Grid.StrokeWidth, &o.Tiles.Radius,
		&o.ComponentRadius, &o.ComponentStrokeWidth,
		&o.TraceStrokeWidth, &o.TraceSpacing, &o.NodeRadius, &o.LabelFontSize,
	} {
		*length *= scale
	}
	scene.Layers = slices.Clone(scene.Layers)
	for i := range scene.Layers {
		layer := &scene.Layers[i]
		layer.GlowBlurRadius *= scale
		layer.Labels = slices.Clone(layer.Labels)
		for j := range layer.Labels {
			label := &layer.Labels[j]
			label.Gap *= scale
			label.Padding *= scale
			label.ObjectGap *= scale
		}
	}
	return scene
}

// withLineWeight returns scene with its lines and terminal pads enlarged by
// weight.
func withLineWeight(scene hexgrid.Scene, weight float64) hexgrid.Scene {
	scene.Options.ComponentStrokeWidth *= weight
	scene.Options.TraceStrokeWidth *= weight
	scene.Options.NodeRadius *= weight
	return scene
}

// maxLineWeight returns the largest line weight up to weight that suits the
// traces of scene, as Finish describes. It rounds a smaller weight down to two
// decimals, and it returns at least 1 if weight is at least 1.
func maxLineWeight(scene hexgrid.Scene, weight float64) float64 {
	if weight <= 1 {
		return weight
	}
	traces, bundles := false, false
	for _, layer := range scene.Layers {
		if len(layer.FreeTraces) > 0 {
			// Free traces can run side by side like the traces of a bundle.
			traces, bundles = true, true
		}
		for _, trace := range layer.Traces {
			traces = true
			bundles = bundles || trace.Lines > 1
		}
	}
	if !traces {
		return weight
	}
	// Two traces that run side by side in neighboring rows of cells are this far
	// apart. The traces of a bundle are closer.
	rowDistance := scene.Options.Grid.Pitch * sqrt3 / 2
	limit := min(weight, maxBundleFill*rowDistance/scene.Options.TraceStrokeWidth)
	if bundles {
		limit = min(limit, maxBundleFill*scene.Options.TraceSpacing/scene.Options.TraceStrokeWidth)
	}
	fits := func(w float64) bool {
		_, err := hexgrid.BuildGeometry(withLineWeight(scene, w))
		return err == nil
	}
	if limit > 1 && !fits(limit) {
		low, high := 1.0, limit
		for high-low > 0.01 {
			if middle := (low + high) / 2; fits(middle) {
				low = middle
			} else {
				high = middle
			}
		}
		limit = low
	}
	if limit < weight {
		// The small addend keeps a limit such as 2.5 from rounding to 2.49.
		limit = max(1, math.Floor(limit*100+1e-6)/100)
	}
	return limit
}
