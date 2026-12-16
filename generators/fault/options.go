// Package fault generates artwork in which fractures propagate through an
// ordered substrate. The generator first covers the canvas with a regular
// lattice of small components that short, straight traces connect. It then
// grows fracture trees from a few impact points along the lattice axes. Each
// fracture cuts the substrate traces that it crosses into stubs that end in
// terminal pads. A fracture also removes each substrate component that it
// passes through, or, if Options.ComponentDamage asks for it, the component
// buckles into a larger double or triple component.
package fault

import (
	"fmt"
	"math"
	"strings"
)

// The values that Options.ComponentDamage accepts.
const (
	// DamageRemove removes each substrate component that a fracture passes
	// through, and it cuts the substrate traces that lead to the component.
	DamageRemove = "remove"
	// DamageBuckle keeps each substrate component that a fracture passes
	// through, and it draws the component as a larger double or triple
	// component.
	DamageBuckle = "buckle"
)

// Options contains the settings used to generate a fault image. All dimensions
// are expressed in inches.
type Options struct {
	// Width and Height are the physical dimensions of the SVG canvas.
	Width  float64
	Height float64
	// Orientation is "pointy" or "flat", and it selects the orientation of the
	// hexagons.
	Orientation string

	// BaseColor is the color of the substrate.
	BaseColor string
	// AccentColor is the color of the fractures and the impact points.
	AccentColor string
	// GridColor is the color of the background grid. If it is empty, the
	// background grid uses BaseColor.
	GridColor string
	// Background is the canvas fill. The values "none" and "transparent" leave
	// the canvas transparent.
	Background string

	// BaseGlow adds a neon bloom to the substrate.
	BaseGlow bool
	// BaseGlowBlurRadius is the Gaussian blur standard deviation of the base
	// glow, in inches.
	BaseGlowBlurRadius float64
	// BaseGlowOpacity is the opacity of the base glow, from 0 to 1.
	BaseGlowOpacity float64
	// AccentGlow adds a neon bloom to the fractures and the impact points.
	AccentGlow bool
	// AccentGlowBlurRadius is the Gaussian blur standard deviation of the
	// accent glow, in inches.
	AccentGlowBlurRadius float64
	// AccentGlowOpacity is the opacity of the accent glow, from 0 to 1.
	AccentGlowOpacity float64

	// SubstrateSpacing is the number of lattice steps between neighboring
	// substrate components (3-6).
	SubstrateSpacing int
	// SubstrateAxes is the number of lattice axes (1-3) along which the
	// substrate traces connect neighboring components.
	SubstrateAxes int

	// Impacts is the number of impact points from which fractures grow
	// (0-20). The generator places fewer impact points if the canvas has no
	// room for more.
	Impacts int
	// MinRays and MaxRays bound the number of fractures (1-6) that leave each
	// impact point. Each impact point has a random number of fractures in that
	// range.
	MinRays int
	MaxRays int
	// CrackLength is the typical number of lattice steps (1-500) that a
	// fracture travels from its impact point before it stops. The length of
	// each fracture varies from 60% to 140% of CrackLength.
	CrackLength int
	// TurnProbability is the probability, from 0 to 1, that a fracture tip
	// turns 60 degrees at a step. A tip that travels along its heading turns
	// away from it, and a tip that has turned away turns back.
	TurnProbability float64
	// BendProbability is the probability, from 0 to 1, that a tip that would
	// turn back to its heading adopts its current direction as its new heading
	// instead, so that the fracture bends.
	BendProbability float64
	// ForkProbability is the probability, from 0 to 1, that a fracture tip
	// forks at a step.
	ForkProbability float64
	// TrunkLines is the number of parallel traces (1-3) in each fracture that
	// leaves an impact point. Every branch of a fracture has one trace.
	TrunkLines int
	// ComponentDamage selects what happens to a substrate component that a
	// fracture passes through. It is DamageRemove or DamageBuckle, and an
	// empty value means DamageRemove.
	ComponentDamage string

	// Pitch is the center-to-center spacing of neighboring lattice positions.
	// The sizes of the components scale with the pitch.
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
	// the parallel traces of a fracture.
	TraceSpacing float64
	// NodeRadius is the radius of the hollow terminal pads at the cut ends of
	// the substrate traces and at the tips of the fractures.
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
		SubstrateSpacing:            3,
		SubstrateAxes:               2,
		Impacts:                     3,
		MinRays:                     3,
		MaxRays:                     5,
		CrackLength:                 45,
		TurnProbability:             0.25,
		BendProbability:             0.2,
		ForkProbability:             0.06,
		TrunkLines:                  2,
		ComponentDamage:             DamageRemove,
		Pitch:                       0.1,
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
	if o.ComponentDamage == "" {
		o.ComponentDamage = DamageRemove
	}
	if o.ComponentDamage != DamageRemove && o.ComponentDamage != DamageBuckle {
		return o, fmt.Errorf("component damage must be either %q or %q", DamageRemove, DamageBuckle)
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
		{"substrate spacing", o.SubstrateSpacing, 3, 6},
		{"substrate axes", o.SubstrateAxes, 1, 3},
		{"impact count", o.Impacts, 0, 20},
		{"crack length", o.CrackLength, 1, 500},
		{"trunk line count", o.TrunkLines, 1, 3},
	} {
		if item.value < item.min || item.value > item.max {
			return o, fmt.Errorf("%s must be between %d and %d", item.name, item.min, item.max)
		}
	}
	if o.MinRays < 1 || o.MaxRays > 6 || o.MinRays > o.MaxRays {
		return o, fmt.Errorf("ray counts must satisfy 1 <= minimum <= maximum <= 6")
	}
	for _, item := range []struct {
		name  string
		value float64
	}{
		{"turn probability", o.TurnProbability},
		{"bend probability", o.BendProbability},
		{"fork probability", o.ForkProbability},
	} {
		if !isFinite(item.value) || item.value < 0 || item.value > 1 {
			return o, fmt.Errorf("%s must be between 0 and 1", item.name)
		}
	}

	// A fracture passes at least one lattice line away from the cut end of a
	// substrate trace, and two fractures never run along neighboring parallel
	// lattice lines. The widest fracture must therefore be at most half as
	// wide as the distance between neighboring lattice lines, so that a
	// visible gap separates it from the terminal pads beside it.
	halfWidth := float64(o.TrunkLines-1)*o.TraceSpacing/2 + o.TraceStrokeWidth/2
	lineDistance := o.Pitch * sqrt3 / 2
	if 2*halfWidth > lineDistance/2 {
		return o, fmt.Errorf("a fracture of %d traces is too wide for pitch %g; reduce the trace spacing or the trunk line count, or increase the pitch", o.TrunkLines, o.Pitch)
	}
	// A fracture's trunk must also fit inside the small components at its
	// forks.
	if halfWidth >= forkScale*lineDistance {
		return o, fmt.Errorf("a fracture of %d traces is too wide for the components at its forks at pitch %g", o.TrunkLines, o.Pitch)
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
