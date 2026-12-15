// Package truchet generates Truchet-tile artwork on a hexagonal lattice. The
// generator covers the canvas with hexagonal tiles, and each tile joins the
// midpoints of its six sides in pairs with short traces. The traces of
// neighboring tiles meet at the shared midpoints, so they combine into long,
// non-crossing curves and closed loops.
package truchet

import (
	"fmt"
	"math"
	"strings"
)

// Options contains the settings used to generate a Truchet pattern. All
// dimensions are expressed in inches.
type Options struct {
	// Width and Height are the physical dimensions of the SVG canvas.
	Width  float64
	Height float64
	// Orientation is "pointy" or "flat", and it selects the orientation of the
	// hexagons.
	Orientation string

	// BaseColor is the color of most curves and of the components.
	BaseColor string
	// AccentColor is the color of the closed loops that the generator picks
	// for emphasis.
	AccentColor string
	// GridColor is the color of the background grid. If it is empty, the
	// background grid uses BaseColor.
	GridColor string
	// Background is the canvas fill. The values "none" and "transparent" leave
	// the canvas transparent.
	Background string

	// BaseGlow adds a neon bloom to the base-color curves and components.
	BaseGlow bool
	// BaseGlowBlurRadius is the Gaussian blur standard deviation of the base
	// glow, in inches.
	BaseGlowBlurRadius float64
	// BaseGlowOpacity is the opacity of the base glow, from 0 to 1.
	BaseGlowOpacity float64
	// AccentGlow adds a neon bloom to the accent loops.
	AccentGlow bool
	// AccentGlowBlurRadius is the Gaussian blur standard deviation of the
	// accent glow, in inches.
	AccentGlowBlurRadius float64
	// AccentGlowOpacity is the opacity of the accent glow, from 0 to 1.
	AccentGlowOpacity float64

	// StraightProbability is the probability, from 0 to 1, that a tile joins
	// two opposite sides with a straight line through its center. Such a tile
	// joins its other four sides with two arcs. Every other tile joins its six
	// sides with three arcs.
	StraightProbability float64
	// OuterArcProbability is the probability, from 0 to 1, that an arc follows
	// the tile's edge instead of curving around the tile's center. The
	// generator uses the inner arc instead if the outer arc would make a sharp
	// turn where it meets the neighboring tile's curve.
	OuterArcProbability float64
	// EmptyTileProbability is the probability, from 0 to 1, that a tile has no
	// arcs. The curves that reach an empty tile end at terminal pads.
	EmptyTileProbability float64

	// MinLines and MaxLines bound the number of parallel traces in each curve
	// (1-3). Each curve has a random number of traces in that range.
	MinLines int
	MaxLines int
	// AccentLoopProbability is the probability, from 0 to 1, that a closed
	// loop is drawn in AccentColor.
	AccentLoopProbability float64
	// ViaProbability is the probability, from 0 to 1, that a position on a
	// curve holds a small component. If ViaProbability is 0, open curves have
	// no vias, and each closed loop has exactly one, because a loop needs a
	// component to start and end at.
	ViaProbability float64
	// CenterProbability is the probability, from 0 to 1, that the free center
	// of a tile holds a component. A center is free if no straight line passes
	// through it.
	CenterProbability float64

	// Pitch is the center-to-center spacing of neighboring lattice positions.
	// Tiles are four steps apart, and the sizes of the components scale with
	// the pitch.
	Pitch float64
	// ComponentStrokeWidth is the outline width of the components.
	ComponentStrokeWidth float64
	// ComponentMiddleHexagonScale and ComponentInnerHexagonScale set the sizes
	// of the inner outlines relative to each component's outer radius.
	ComponentMiddleHexagonScale float64
	ComponentInnerHexagonScale  float64
	// TraceStrokeWidth is the width of each trace.
	TraceStrokeWidth float64
	// TraceSpacing is the perpendicular distance between the centerlines of
	// parallel traces in a curve.
	TraceSpacing float64
	// NodeRadius is the radius of the hollow terminal pads where curves end.
	NodeRadius float64

	// ShowBackgroundGrid draws the background hexagon grid.
	ShowBackgroundGrid bool
	// GridStrokeWidth is the outline width of the background hexagons.
	GridStrokeWidth float64

	// Seed makes generation reproducible. If it is nil, the generator chooses a
	// new seed for each generation.
	Seed *int64
}

// DefaultOptions returns the default settings for SVG generation.
func DefaultOptions() Options {
	return Options{
		Width:                       10,
		Height:                      8,
		Orientation:                 "pointy",
		BaseColor:                   "#20C4B0",
		AccentColor:                 "#F2A541",
		Background:                  "none",
		BaseGlowBlurRadius:          0.03,
		BaseGlowOpacity:             0.55,
		AccentGlowBlurRadius:        0.05,
		AccentGlowOpacity:           0.6,
		StraightProbability:         0.3,
		OuterArcProbability:         0.35,
		EmptyTileProbability:        0.04,
		MinLines:                    1,
		MaxLines:                    3,
		AccentLoopProbability:       0.25,
		ViaProbability:              0.04,
		CenterProbability:           0.6,
		Pitch:                       0.16,
		ComponentStrokeWidth:        0.007,
		ComponentMiddleHexagonScale: 0.60,
		ComponentInnerHexagonScale:  0.34,
		TraceStrokeWidth:            0.006,
		TraceSpacing:                0.02,
		NodeRadius:                  0.009,
		GridStrokeWidth:             0.003,
	}
}

// Validate reports whether the options are acceptable. It returns nil, or the
// error that Generate would return before it starts to lay out the pattern.
func (o Options) Validate() error {
	_, err := normalizeOptions(o)
	return err
}

// normalizeOptions trims the color strings, fills in the defaults for empty
// strings, and checks every value.
func normalizeOptions(o Options) (Options, error) {
	o.BaseColor = strings.TrimSpace(o.BaseColor)
	o.AccentColor = strings.TrimSpace(o.AccentColor)
	o.GridColor = strings.TrimSpace(o.GridColor)
	o.Background = strings.TrimSpace(o.Background)
	if o.BaseColor == "" {
		return o, fmt.Errorf("base color cannot be empty")
	}
	if o.AccentColor == "" {
		return o, fmt.Errorf("accent color cannot be empty")
	}
	if o.Background == "" {
		o.Background = "none"
	}
	if o.Orientation == "" {
		o.Orientation = "pointy"
	}
	if o.Orientation != "pointy" && o.Orientation != "flat" {
		return o, fmt.Errorf("orientation must be either %q or %q", "pointy", "flat")
	}

	for _, item := range []struct {
		name  string
		value float64
	}{
		{"width", o.Width},
		{"height", o.Height},
		{"pitch", o.Pitch},
		{"component stroke width", o.ComponentStrokeWidth},
		{"trace stroke width", o.TraceStrokeWidth},
		{"trace spacing", o.TraceSpacing},
		{"node radius", o.NodeRadius},
	} {
		if !isFinite(item.value) || item.value <= 0 {
			return o, fmt.Errorf("%s must be finite and greater than zero", item.name)
		}
	}
	if !isFinite(o.GridStrokeWidth) || o.GridStrokeWidth < 0 {
		return o, fmt.Errorf("grid stroke width must be finite and greater than or equal to zero")
	}
	for _, glow := range []struct {
		name    string
		enabled bool
		radius  float64
		opacity float64
	}{
		{"base", o.BaseGlow, o.BaseGlowBlurRadius, o.BaseGlowOpacity},
		{"accent", o.AccentGlow, o.AccentGlowBlurRadius, o.AccentGlowOpacity},
	} {
		if !isFinite(glow.radius) || glow.radius < 0 {
			return o, fmt.Errorf("%s glow blur radius must be finite and greater than or equal to zero", glow.name)
		}
		if !isFinite(glow.opacity) || glow.opacity < 0 || glow.opacity > 1 {
			return o, fmt.Errorf("%s glow opacity must be between 0 and 1", glow.name)
		}
		if glow.enabled && (glow.radius == 0 || glow.opacity == 0) {
			return o, fmt.Errorf("enabled %s glow requires a positive blur radius and opacity", glow.name)
		}
	}
	if !validScale(o.ComponentMiddleHexagonScale) || !validScale(o.ComponentInnerHexagonScale) ||
		o.ComponentInnerHexagonScale >= o.ComponentMiddleHexagonScale {
		return o, fmt.Errorf("component inner scales must satisfy 0 < inner < middle < 1")
	}

	for _, item := range []struct {
		name  string
		value float64
	}{
		{"straight probability", o.StraightProbability},
		{"outer arc probability", o.OuterArcProbability},
		{"empty tile probability", o.EmptyTileProbability},
		{"accent loop probability", o.AccentLoopProbability},
		{"via probability", o.ViaProbability},
		{"center probability", o.CenterProbability},
	} {
		if !isFinite(item.value) || item.value < 0 || item.value > 1 {
			return o, fmt.Errorf("%s must be between 0 and 1", item.name)
		}
	}
	if o.MinLines < 1 || o.MaxLines > 3 || o.MinLines > o.MaxLines {
		return o, fmt.Errorf("line counts must satisfy 1 <= minimum <= maximum <= 3")
	}

	// Two curves can run along neighboring parallel lattice lines. The widest
	// bundle must be at most half as wide as the distance between those lines,
	// so that a visible gap separates the two curves.
	bundleWidth := float64(o.MaxLines-1)*o.TraceSpacing + o.TraceStrokeWidth
	lineDistance := o.Pitch * sqrt3 / 2
	if bundleWidth > lineDistance/2 {
		return o, fmt.Errorf("a bundle of %d traces is too wide for pitch %g; reduce the trace spacing or the maximum line count, or increase the pitch", o.MaxLines, o.Pitch)
	}
	// The widest bundle must also fit inside the small components on the
	// curves.
	if bundleWidth/2 >= viaRadiusScale*lineDistance {
		return o, fmt.Errorf("a bundle of %d traces is too wide for the components on the curves at pitch %g", o.MaxLines, o.Pitch)
	}
	if o.NodeRadius+o.TraceStrokeWidth >= o.Pitch/4 {
		return o, fmt.Errorf("node radius must be less than a quarter of the pitch")
	}
	return o, nil
}

func validScale(value float64) bool {
	return isFinite(value) && value > 0 && value < 1
}

func isFinite(value float64) bool {
	return !math.IsNaN(value) && !math.IsInf(value, 0)
}
