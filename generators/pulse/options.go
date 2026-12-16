// Package pulse generates artwork in which hexagonal wavefronts from several
// emitters interfere. Each emitter sends out concentric hexagonal rings. Where
// two rings meet in phase, the generator places a junction component and
// merges the rings into one bundle wherever they run along the same cells.
// Where two rings meet out of phase, the generator breaks the weaker ring and
// leaves terminal pads at the gap.
package pulse

import (
	"fmt"
	"math"
	"strings"
)

// Options contains the settings used to generate a pulse image. All dimensions
// are expressed in inches.
type Options struct {
	// Width and Height are the physical dimensions of the SVG canvas.
	Width  float64
	Height float64
	// Orientation is "pointy" or "flat", and it selects the orientation of the
	// hexagons.
	Orientation string

	// BaseColor is the color of the base emitters and their rings.
	BaseColor string
	// AccentColor is the color of the accent emitter and its rings.
	AccentColor string
	// GridColor is the color of the background grid. If it is empty, the
	// background grid uses BaseColor.
	GridColor string
	// Background is the canvas fill. The values "none" and "transparent" leave
	// the canvas transparent.
	Background string

	// BaseGlow adds a neon bloom to the base emitters and their rings.
	BaseGlow bool
	// BaseGlowBlurRadius is the Gaussian blur standard deviation of the base
	// glow, in inches.
	BaseGlowBlurRadius float64
	// BaseGlowOpacity is the opacity of the base glow, from 0 to 1.
	BaseGlowOpacity float64
	// AccentGlow adds a neon bloom to the accent emitter and its rings.
	AccentGlow bool
	// AccentGlowBlurRadius is the Gaussian blur standard deviation of the
	// accent glow, in inches.
	AccentGlowBlurRadius float64
	// AccentGlowOpacity is the opacity of the accent glow, from 0 to 1.
	AccentGlowOpacity float64

	// Emitters is the number of base emitters (0-12). The generator also
	// places one accent emitter. It places fewer base emitters if the canvas
	// has no room for more.
	Emitters int
	// RingSpacing is the number of lattice steps (2-6) between neighboring
	// rings of one emitter.
	RingSpacing int
	// MinRings and MaxRings bound the number of rings (1-40) of each base
	// emitter. Each base emitter has a random number of rings in that range.
	MinRings int
	MaxRings int
	// AccentRings is the number of rings (1-40) of the accent emitter.
	AccentRings int
	// BaseLines and AccentLines are the numbers of parallel traces (1-3) in
	// each ring of a base emitter and in each ring of the accent emitter.
	BaseLines   int
	AccentLines int
	// GapMargin is the number of cells (0-3) that a broken ring also gives up
	// on each side of the cells where it meets a stronger ring out of phase.
	GapMargin int
	// Align places every emitter at a position whose axial coordinates are
	// both multiples of RingSpacing. The sides of all the rings then lie on
	// shared lattice lines, so rings of different emitters run together over
	// long stretches instead of only crossing at single cells.
	Align bool

	// Pitch is the center-to-center spacing of neighboring lattice positions.
	// The sizes of the components scale with the pitch.
	Pitch float64
	// JunctionScale is the radius of the filled junction components, as a
	// fraction of the pitch. A smaller junction holds fewer parallel traces,
	// so more of the weaker in-phase rings break where several rings meet.
	// Junctions larger than about 0.58 overlap the junctions in neighboring
	// cells.
	JunctionScale float64
	// ComponentStrokeWidth is the outline width of the emitter components.
	ComponentStrokeWidth float64
	// ComponentMiddleHexagonScale and ComponentInnerHexagonScale set the sizes
	// of the inner outlines relative to each emitter's outer radius.
	ComponentMiddleHexagonScale float64
	ComponentInnerHexagonScale  float64
	// TraceStrokeWidth is the width of each trace.
	TraceStrokeWidth float64
	// TraceSpacing is the perpendicular distance between the centerlines of
	// parallel traces.
	TraceSpacing float64
	// NodeRadius is the radius of the hollow terminal pads at the ends of the
	// broken rings.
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
		BaseColor:                   "#2B7A8C",
		AccentColor:                 "#FF4D6D",
		Background:                  "none",
		BaseGlowBlurRadius:          0.03,
		BaseGlowOpacity:             0.55,
		AccentGlow:                  true,
		AccentGlowBlurRadius:        0.05,
		AccentGlowOpacity:           0.6,
		Emitters:                    4,
		RingSpacing:                 3,
		MinRings:                    5,
		MaxRings:                    10,
		AccentRings:                 12,
		BaseLines:                   1,
		AccentLines:                 2,
		GapMargin:                   1,
		Pitch:                       0.12,
		JunctionScale:               0.3,
		ComponentStrokeWidth:        0.006,
		ComponentMiddleHexagonScale: 0.60,
		ComponentInnerHexagonScale:  0.34,
		TraceStrokeWidth:            0.005,
		TraceSpacing:                0.016,
		NodeRadius:                  0.011,
		GridStrokeWidth:             0.003,
	}
}

// Validate reports whether the options are acceptable. It returns nil, or the
// error that Generate would return before it starts to lay out the image.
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
		name     string
		value    int
		min, max int
	}{
		{"base emitter count", o.Emitters, 0, 12},
		{"ring spacing", o.RingSpacing, 2, 6},
		{"accent ring count", o.AccentRings, 1, 40},
		{"base line count", o.BaseLines, 1, 3},
		{"accent line count", o.AccentLines, 1, 3},
		{"gap margin", o.GapMargin, 0, 3},
	} {
		if item.value < item.min || item.value > item.max {
			return o, fmt.Errorf("%s must be between %d and %d", item.name, item.min, item.max)
		}
	}
	if o.MinRings < 1 || o.MaxRings > 40 || o.MinRings > o.MaxRings {
		return o, fmt.Errorf("ring counts must satisfy 1 <= minimum <= maximum <= 40")
	}

	if !isFinite(o.JunctionScale) || o.JunctionScale <= 0 {
		return o, fmt.Errorf("junction scale must be finite and greater than zero")
	}

	// Where two rings run along the same cells, their traces form one bundle,
	// and that bundle must fit inside the junction components at its ends.
	// The generator breaks a third ring that does not fit.
	if junctionLines(o) < 2*max(o.BaseLines, o.AccentLines) {
		return o, fmt.Errorf("two rings of %d traces are too wide for the junction components at pitch %g and junction scale %g; reduce the trace spacing or the line counts, or increase the junction scale or the pitch", max(o.BaseLines, o.AccentLines), o.Pitch, o.JunctionScale)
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
