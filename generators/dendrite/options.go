// Package dendrite generates branching, tree-shaped artwork on a hexagonal
// lattice. The generator grows one tree from each of several roots, either by
// diffusion-limited aggregation, which gives lightning and coral shapes, or by
// space colonization, which gives roots and neural arbors. Each branch's number
// of parallel traces follows its Strahler order, so twigs merge into thicker
// limbs on the way to the root. The structure is a forest of trees, so the
// traces never cross.
package dendrite

import (
	"fmt"
	"math"
	"strings"
)

// The values that Options.Growth accepts.
const (
	// GrowthAggregation grows the trees by diffusion-limited aggregation:
	// random walkers wander across the canvas and stick to the trees where
	// they touch them.
	GrowthAggregation = "aggregation"
	// GrowthColonization grows the trees by space colonization: the trees
	// grow toward randomly scattered attractors and consume them.
	GrowthColonization = "colonization"
)

// The values that Options.RootPlacement accepts.
const (
	RootPlacementCenter    = "center"
	RootPlacementScattered = "scattered"
	RootPlacementEdge      = "edge"
	RootPlacementTop       = "top"
	RootPlacementBottom    = "bottom"
	RootPlacementLeft      = "left"
	RootPlacementRight     = "right"
)

// Options contains the settings used to generate dendrites. All dimensions are
// expressed in inches.
type Options struct {
	// Width and Height are the physical dimensions of the SVG canvas.
	Width  float64
	Height float64
	// Orientation is "pointy" or "flat", and it selects the orientation of the
	// hexagons.
	Orientation string

	// BaseColor is the color of most branches and of their components.
	BaseColor string
	// AccentColor is the color of the main branches.
	AccentColor string
	// GridColor is the color of the background grid. If it is empty, the
	// background grid uses BaseColor.
	GridColor string
	// Background is the canvas fill. The values "none" and "transparent" leave
	// the canvas transparent.
	Background string

	// BaseGlow adds a neon bloom to the base-color branches and components.
	BaseGlow bool
	// BaseGlowBlurRadius is the Gaussian blur standard deviation of the base
	// glow, in inches.
	BaseGlowBlurRadius float64
	// BaseGlowOpacity is the opacity of the base glow, from 0 to 1.
	BaseGlowOpacity float64
	// AccentGlow adds a neon bloom to the main branches.
	AccentGlow bool
	// AccentGlowBlurRadius is the Gaussian blur standard deviation of the
	// accent glow, in inches.
	AccentGlowBlurRadius float64
	// AccentGlowOpacity is the opacity of the accent glow, from 0 to 1.
	AccentGlowOpacity float64

	// Growth selects the growth algorithm. It is "aggregation" or
	// "colonization".
	Growth string
	// RootCount is the number of roots (1-12). One tree grows from each root.
	RootCount int
	// RootPlacement selects where the roots are. It is "center", "scattered",
	// "edge", "top", "bottom", "left", or "right".
	RootPlacement string
	// GrowthStep is the number of lattice steps between two places where a
	// branch can turn or fork (1-4).
	GrowthStep int
	// Density sets how much of the canvas the trees fill, from 0 to 1. With
	// aggregation, it is the fraction of the growth cells that the trees
	// fill. With colonization, it is the probability that a growth cell holds
	// an attractor. A growth cell is a lattice position whose coordinates are
	// multiples of GrowthStep.
	Density float64
	// Stickiness is the probability that a random walker sticks to a tree
	// when it touches the tree, from 0.01 to 1. It applies only to
	// aggregation. Lower values let walkers slip deeper into the gaps between
	// the branches, which gives denser and fuzzier trees.
	Stickiness float64
	// Reach is the distance, in growth cells, at which an attractor pulls on
	// a branch (2-16). It applies only to colonization. A larger reach gives
	// longer and straighter branches.
	Reach int
	// BranchThreshold is the number of growth cells that a branch must hold,
	// counted from a cell out to all of the tips beyond it, before the
	// generator draws that cell (1-1000). A larger threshold trims the short
	// twigs.
	BranchThreshold int
	// MaxLines is the number of parallel traces in the branches of the
	// highest Strahler order (1-3). Each lower order has one trace fewer, down
	// to one trace.
	MaxLines int
	// AccentTrees is the number of trees whose main branch uses AccentColor
	// (0-12). The generator picks the largest trees. The main branch of a
	// tree runs from its root to the tip that is the most steps away from the
	// root.
	AccentTrees int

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
	// parallel traces in a branch.
	TraceSpacing float64
	// NodeRadius is the radius of the hollow terminal pads at the tips of the
	// branches.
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
		BaseColor:                   "#A66CFF",
		AccentColor:                 "#7DF9FF",
		Background:                  "none",
		BaseGlowBlurRadius:          0.03,
		BaseGlowOpacity:             0.55,
		AccentGlowBlurRadius:        0.05,
		AccentGlowOpacity:           0.6,
		Growth:                      GrowthAggregation,
		RootCount:                   1,
		RootPlacement:               RootPlacementCenter,
		GrowthStep:                  1,
		Density:                     0.3,
		Stickiness:                  1,
		Reach:                       5,
		BranchThreshold:             4,
		MaxLines:                    3,
		AccentTrees:                 1,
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
// error that Generate would return before it starts to grow the trees.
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
	if o.Growth == "" {
		o.Growth = GrowthAggregation
	}
	if o.Growth != GrowthAggregation && o.Growth != GrowthColonization {
		return o, fmt.Errorf("growth must be either %q or %q", GrowthAggregation, GrowthColonization)
	}
	if o.RootPlacement == "" {
		o.RootPlacement = RootPlacementCenter
	}
	switch o.RootPlacement {
	case RootPlacementCenter, RootPlacementScattered, RootPlacementEdge,
		RootPlacementTop, RootPlacementBottom, RootPlacementLeft, RootPlacementRight:
	default:
		return o, fmt.Errorf("root placement must be %q, %q, %q, %q, %q, %q, or %q",
			RootPlacementCenter, RootPlacementScattered, RootPlacementEdge,
			RootPlacementTop, RootPlacementBottom, RootPlacementLeft, RootPlacementRight)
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

	if o.RootCount < 1 || o.RootCount > 12 {
		return o, fmt.Errorf("root count must be from 1 to 12")
	}
	if o.GrowthStep < 1 || o.GrowthStep > 4 {
		return o, fmt.Errorf("growth step must be from 1 to 4")
	}
	if !isFinite(o.Density) || o.Density <= 0 || o.Density > 1 {
		return o, fmt.Errorf("density must be greater than 0 and at most 1")
	}
	if !isFinite(o.Stickiness) || o.Stickiness < 0.01 || o.Stickiness > 1 {
		return o, fmt.Errorf("stickiness must be from 0.01 to 1")
	}
	if o.Reach < 2 || o.Reach > 16 {
		return o, fmt.Errorf("reach must be from 2 to 16")
	}
	if o.BranchThreshold < 1 || o.BranchThreshold > 1000 {
		return o, fmt.Errorf("branch threshold must be from 1 to 1000")
	}
	if o.MaxLines < 1 || o.MaxLines > 3 {
		return o, fmt.Errorf("maximum line count must be from 1 to 3")
	}
	if o.AccentTrees < 0 || o.AccentTrees > 12 {
		return o, fmt.Errorf("accent tree count must be from 0 to 12")
	}

	// The widest bundle must fit inside the components at the forks.
	bundleWidth := float64(o.MaxLines-1)*o.TraceSpacing + o.TraceStrokeWidth
	if bundleWidth/2 >= forkRadiusScale*o.Pitch*sqrt3/2 {
		return o, fmt.Errorf("a bundle of %d traces is too wide for the components at pitch %g; reduce the trace spacing or the maximum line count, or increase the pitch", o.MaxLines, o.Pitch)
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
