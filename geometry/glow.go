package geometry

import (
	"fmt"
	"slices"

	svgo "github.com/ajstarks/svgo"
)

// These constants are the values of Layer.GlowStyle.
const (
	// GlowStyleSoft draws the layer in its own color, with a blurred copy
	// behind it.
	GlowStyleSoft = "soft"
	// GlowStyleLaser draws a white core along the middle of every line, so
	// that the layer's color remains as an edge on both sides, and it adds a
	// blurred halo around the lines.
	GlowStyleLaser = "laser"
	// GlowStyleCrisp is GlowStyleLaser without the halo. It uses no blur.
	GlowStyleCrisp = "crisp"
)

// ValidateGlowStyle returns an error if style is neither empty nor one of the
// GlowStyle constants.
func ValidateGlowStyle(style string) error {
	switch style {
	case "", GlowStyleSoft, GlowStyleLaser, GlowStyleCrisp:
		return nil
	}
	return fmt.Errorf("glow style must be %q, %q, or %q", GlowStyleSoft, GlowStyleLaser, GlowStyleCrisp)
}

const (
	// coreScale is the size of the white core of a line, a filled component,
	// or a solid terminal pad, as a fraction of the whole.
	coreScale = 0.5
	// coreOpacity lets a little of the layer's color through the core.
	coreOpacity = 0.93
	// haloSpread is how far the source of the halo reaches past each side of a
	// line, as a multiple of the blur radius. Without it, the blur would spread
	// a thin line so far that the halo would be too faint to see.
	haloSpread = 0.75
)

// hasCore reports whether the layer draws white cores.
func (l Layer) hasCore() bool {
	return l.GlowEnabled && (l.GlowStyle == GlowStyleLaser || l.GlowStyle == GlowStyleCrisp)
}

// hasBlur reports whether the layer needs a glow filter.
func (l Layer) hasBlur() bool {
	return l.GlowEnabled && l.GlowStyle != GlowStyleCrisp
}

// drawCoredShapes draws the traces, the components, and the terminal pads of a
// layer with white cores. It draws all the halos first, then all the shapes in
// the layer's color, and then all the cores, so that the cores of lines that
// meet run into each other.
func drawCoredShapes(canvas *svgo.SVG, scene Scene, prefix, color string, layer Layer) {
	draw := func(scene Scene, prefix, color string, layer Layer) {
		drawTraces(canvas, scene, prefix+"traces", color, "", layer.Traces)
		drawComponents(canvas, scene, prefix+"components", color, "", layer.Components)
		drawTerminals(canvas, scene, prefix+"terminal-pads", color, "", layer.Terminals)
	}
	if layer.hasBlur() {
		wide := scene
		spread := 2 * haloSpread * layer.GlowBlurRadius
		wide.TraceStrokeWidth += spread
		wide.ComponentStrokeWidth += spread
		halo := layer
		halo.Traces = slices.Clone(layer.Traces)
		for i := range halo.Traces {
			if halo.Traces[i].StrokeWidth > 0 {
				halo.Traces[i].StrokeWidth += spread
			}
		}
		canvas.Group(fmt.Sprintf(`id="%shalo"`, prefix), fmt.Sprintf(`filter="url(#%s)"`, prefix+glowFilterID))
		draw(wide, prefix+"halo-", color, halo)
		canvas.Gend()
	}
	draw(scene, prefix, color, layer)
	canvas.Group(fmt.Sprintf(`id="%score"`, prefix), fmt.Sprintf(`opacity="%s"`, formatFloat(coreOpacity)))
	thin, core := coreOf(scene, layer)
	draw(thin, prefix+"core-", "#fff", core)
	canvas.Gend()
}

// coreOf returns the scene settings and the layer that draw the white cores of
// a layer.
func coreOf(scene Scene, layer Layer) (Scene, Layer) {
	thin := scene
	thin.TraceStrokeWidth *= coreScale
	thin.ComponentStrokeWidth *= coreScale

	core := layer
	core.Traces = make([]Trace, len(layer.Traces))
	for i, trace := range layer.Traces {
		// An end cap closes a gap beside the wall of a component, which the
		// core does not reach.
		trace.EndCaps = nil
		trace.Color, trace.Stops = "", nil
		trace.StrokeWidth *= coreScale
		core.Traces[i] = trace
	}
	core.Components = make([]Component, len(layer.Components))
	for i, component := range layer.Components {
		if component.Style == ComponentStyleFilled {
			component.Radius *= coreScale
		}
		component.Color = ""
		core.Components[i] = component
	}
	core.Terminals = make([]Terminal, len(layer.Terminals))
	for i, terminal := range layer.Terminals {
		if terminal.isDisc(scene.TraceStrokeWidth) {
			// A disc is as large as its radius plus half a trace, and the
			// thinner trace already scales the second part.
			terminal.Radius *= coreScale
			terminal.Solid = true
		}
		core.Terminals[i] = terminal
	}
	return thin, core
}
