// Package sigil generates symmetric, emblem-like artwork on a hexagonal
// lattice. The generator places hexagonal components of several sizes around a
// central component and connects them with trace bundles. Every component and
// every trace is repeated by the rotations and mirror images of a symmetry
// group, so the design reads as a seal or a sigil that suits a patch.
package sigil

import (
	"fmt"
	"math"
	"strings"
)

// Options contains the settings used to generate a sigil. All dimensions are
// expressed in inches, except the component radii, which are multiples of the
// pitch.
type Options struct {
	// Width and Height are the physical dimensions of the SVG canvas. The
	// sigil fits inside a circle whose diameter is the smaller of the two.
	Width  float64
	Height float64
	// Orientation is "pointy" or "flat", and it selects the orientation of the
	// hexagons.
	Orientation string

	// BaseColor is the color of most traces and components.
	BaseColor string
	// AccentColor is the color of the accented traces and of the center.
	AccentColor string
	// BreachColor is the color of the breach routes and of the components on
	// them, including the central component if a breach reaches it.
	BreachColor string
	// GridColor is the color of the background grid. If it is empty, the
	// background grid uses BaseColor.
	GridColor string
	// Background is the canvas fill. The values "none" and "transparent" leave
	// the canvas transparent.
	Background string

	// BaseGlow adds a neon bloom to the base-color traces and components.
	BaseGlow bool
	// BaseGlowBlurRadius is the Gaussian blur standard deviation of the base
	// glow, in inches.
	BaseGlowBlurRadius float64
	// BaseGlowOpacity is the opacity of the base glow, from 0 to 1.
	BaseGlowOpacity float64
	// AccentGlow adds a neon bloom to the accent traces and components.
	AccentGlow bool
	// AccentGlowBlurRadius is the Gaussian blur standard deviation of the
	// accent glow, in inches.
	AccentGlowBlurRadius float64
	// AccentGlowOpacity is the opacity of the accent glow, from 0 to 1.
	AccentGlowOpacity float64
	// BreachGlow adds a neon bloom to the breach routes.
	BreachGlow bool
	// BreachGlowBlurRadius is the Gaussian blur standard deviation of the
	// breach glow, in inches.
	BreachGlowBlurRadius float64
	// BreachGlowOpacity is the opacity of the breach glow, from 0 to 1.
	BreachGlowOpacity float64

	// Symmetry selects the symmetry of the design: SymmetryD6, SymmetryD3,
	// SymmetryD2, or SymmetryMirror.
	Symmetry string
	// ComponentGroups is the number of groups of symmetric components around
	// the center (1-40). The symmetry repeats each group up to 12 times. The
	// generator places fewer groups if it runs out of room.
	ComponentGroups int
	// CenterRadius is the radius of the central component, as a multiple of
	// the pitch (0-6). Zero omits the central component.
	CenterRadius float64
	// MinComponentRadius and MaxComponentRadius bound the radii of the other
	// components, as multiples of the pitch (0.3-4). The generator places the
	// largest components first.
	MinComponentRadius float64
	MaxComponentRadius float64
	// ExtraConnections is the number of additional groups of traces that
	// form loops after every component is connected (0-20).
	ExtraConnections int
	// MinLines and MaxLines bound the number of parallel traces in each
	// connection (1-3).
	MinLines int
	MaxLines int
	// RayProbability is the probability, from 0 to 1, that a group of
	// components sends a group of short traces outward that end at terminal
	// pads.
	RayProbability float64
	// AccentProbability is the probability, from 0 to 1, that a group of
	// traces between components uses AccentColor. The rays always use
	// BaseColor.
	AccentProbability float64
	// AccentCenter draws the central component in AccentColor.
	AccentCenter bool
	// Corruption is the probability, from 0 to 1, that each component other
	// than the central one is removed, and that each trace between two
	// components is cut. Corruption breaks the symmetry of the design.
	Corruption float64
	// Breaches is the number of breach routes (0-8). A breach has no
	// symmetry: it starts at a port on the rim of the sigil, finds its own way
	// to a component, and follows undamaged traces to the central component,
	// in BreachColor. No two breaches share a trace. A sigil without a
	// central component has no breaches.
	Breaches int
	// ComponentBranchGroups and PadBranchGroups are the best-effort numbers of
	// groups of branches (0-20). A branch leaves a component beside an
	// existing trace, shares its bundle, and turns away from it to end at
	// another component or at a terminal pad. The symmetry repeats each branch
	// like any other trace.
	ComponentBranchGroups int `json:",omitempty"`
	PadBranchGroups       int `json:",omitempty"`
	// Overgrowth is the probability, from 0 to 1, that each trace grows one
	// branch without symmetry after the corruption and the breaches. A branch
	// from a breach route has the breach color.
	Overgrowth float64 `json:",omitempty"`

	// Pitch is the center-to-center spacing of neighboring lattice positions.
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
	// parallel traces in a connection.
	TraceSpacing float64
	// NodeRadius is the radius of the hollow terminal pads at the ends of the
	// rays.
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
		Height:                      10,
		Orientation:                 "pointy",
		BaseColor:                   "#F2C14E",
		AccentColor:                 "#B15EFF",
		BreachColor:                 "#FF2E63",
		Background:                  "none",
		BaseGlowBlurRadius:          0.03,
		BaseGlowOpacity:             0.55,
		AccentGlowBlurRadius:        0.05,
		AccentGlowOpacity:           0.7,
		BreachGlowBlurRadius:        0.05,
		BreachGlowOpacity:           0.7,
		Symmetry:                    SymmetryD6,
		ComponentGroups:             8,
		CenterRadius:                2.2,
		MinComponentRadius:          0.4,
		MaxComponentRadius:          1.6,
		ExtraConnections:            2,
		MinLines:                    1,
		MaxLines:                    3,
		RayProbability:              0.4,
		AccentProbability:           0.25,
		AccentCenter:                true,
		Pitch:                       0.18,
		ComponentStrokeWidth:        0.008,
		ComponentMiddleHexagonScale: 0.60,
		ComponentInnerHexagonScale:  0.34,
		TraceStrokeWidth:            0.007,
		TraceSpacing:                0.022,
		NodeRadius:                  0.011,
		GridStrokeWidth:             0.003,
	}
}

// Validate reports whether the options are acceptable. It returns nil, or the
// error that Generate would return before it starts to lay out the sigil.
func (o Options) Validate() error {
	_, err := normalizeOptions(o)
	return err
}

// normalizeOptions trims the color strings, fills in the defaults for empty
// strings, and checks every value.
func normalizeOptions(o Options) (Options, error) {
	o.BaseColor = strings.TrimSpace(o.BaseColor)
	o.AccentColor = strings.TrimSpace(o.AccentColor)
	o.BreachColor = strings.TrimSpace(o.BreachColor)
	o.GridColor = strings.TrimSpace(o.GridColor)
	o.Background = strings.TrimSpace(o.Background)
	if o.BaseColor == "" {
		return o, fmt.Errorf("base color cannot be empty")
	}
	if o.AccentColor == "" {
		return o, fmt.Errorf("accent color cannot be empty")
	}
	if o.BreachColor == "" {
		return o, fmt.Errorf("breach color cannot be empty")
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
	if o.Symmetry == "" {
		o.Symmetry = SymmetryD6
	}
	switch o.Symmetry {
	case SymmetryD6, SymmetryD3, SymmetryD2, SymmetryMirror:
	default:
		return o, fmt.Errorf("symmetry must be %q, %q, %q, or %q", SymmetryD6, SymmetryD3, SymmetryD2, SymmetryMirror)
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
		{"breach", o.BreachGlow, o.BreachGlowBlurRadius, o.BreachGlowOpacity},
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

	if o.ComponentGroups < 1 || o.ComponentGroups > 40 {
		return o, fmt.Errorf("component group count must be from 1 to 40")
	}
	if o.Breaches < 0 || o.Breaches > 8 {
		return o, fmt.Errorf("breach count must be from 0 to 8")
	}
	if o.ComponentBranchGroups < 0 || o.ComponentBranchGroups > 20 || o.PadBranchGroups < 0 || o.PadBranchGroups > 20 {
		return o, fmt.Errorf("branch group counts must be from 0 to 20")
	}
	if o.ExtraConnections < 0 || o.ExtraConnections > 20 {
		return o, fmt.Errorf("extra connection count must be from 0 to 20")
	}
	if !isFinite(o.CenterRadius) || o.CenterRadius < 0 || o.CenterRadius > 6 {
		return o, fmt.Errorf("center radius must be from 0 to 6")
	}
	if !isFinite(o.MinComponentRadius) || !isFinite(o.MaxComponentRadius) ||
		o.MinComponentRadius < 0.3 || o.MaxComponentRadius > 4 || o.MinComponentRadius > o.MaxComponentRadius {
		return o, fmt.Errorf("component radii must satisfy 0.3 <= minimum <= maximum <= 4")
	}
	if o.MinLines < 1 || o.MaxLines > 3 || o.MinLines > o.MaxLines {
		return o, fmt.Errorf("line counts must satisfy 1 <= minimum <= maximum <= 3")
	}
	for _, item := range []struct {
		name  string
		value float64
	}{
		{"ray probability", o.RayProbability},
		{"accent probability", o.AccentProbability},
		{"corruption", o.Corruption},
		{"overgrowth", o.Overgrowth},
	} {
		if !isFinite(item.value) || item.value < 0 || item.value > 1 {
			return o, fmt.Errorf("%s must be between 0 and 1", item.name)
		}
	}

	// Two connections can run along neighboring parallel lattice lines. The
	// widest bundle must be at most half as wide as the distance between those
	// lines, so that a visible gap separates them. It must also fit inside the
	// smallest component.
	bundleWidth := float64(o.MaxLines-1)*o.TraceSpacing + o.TraceStrokeWidth
	lineDistance := o.Pitch * sqrt3 / 2
	if bundleWidth > lineDistance/2 {
		return o, fmt.Errorf("a bundle of %d traces is too wide for pitch %g; reduce the trace spacing or the maximum line count, or increase the pitch", o.MaxLines, o.Pitch)
	}
	if bundleWidth/2 >= o.MinComponentRadius*lineDistance {
		return o, fmt.Errorf("a bundle of %d traces is too wide for the smallest components at pitch %g", o.MaxLines, o.Pitch)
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
