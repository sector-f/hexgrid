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

	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/generators/genopts"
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
	// Canvas holds the canvas size, the hexagon orientation, and the
	// background.
	genopts.Canvas
	// Palette holds the colors and their glow settings. BaseColor draws most
	// branches and their components, and AccentColor draws the main branches.
	genopts.Palette
	// Lattice holds the pitch and the sizes of the components and traces. The
	// sizes of the components scale with the pitch.
	genopts.Lattice
	// BackgroundGrid controls the background hexagon grid.
	genopts.BackgroundGrid
	// FrameOptions holds the frame around the design and the wear of the print.
	genopts.FrameOptions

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

	// Seed makes generation reproducible. If it is nil, the generator chooses a
	// new seed for each generation.
	Seed *int64
}

// DefaultOptions returns the default settings for SVG generation.
func DefaultOptions() Options {
	return Options{
		Canvas: genopts.Canvas{
			Width:       10,
			Height:      8,
			Orientation: "pointy",
			Background:  "none",
		},
		Palette: genopts.Palette{
			BaseColor:            "#A66CFF",
			AccentColor:          "#7DF9FF",
			BaseGlowBlurRadius:   0.03,
			BaseGlowOpacity:      0.55,
			BaseGlowStyle:        hexgrid.GlowStyleSoft,
			AccentGlowBlurRadius: 0.05,
			AccentGlowOpacity:    0.6,
			AccentGlowStyle:      hexgrid.GlowStyleSoft,
		},
		Lattice: genopts.Lattice{
			Pitch:                       0.16,
			ComponentStrokeWidth:        0.007,
			ComponentMiddleHexagonScale: 0.60,
			ComponentInnerHexagonScale:  0.34,
			TraceStrokeWidth:            0.006,
			TraceSpacing:                0.02,
			NodeRadius:                  0.009,
			TerminalStyle:               hexgrid.TerminalStyleHollow,
		},
		BackgroundGrid: genopts.BackgroundGrid{
			GridStrokeWidth: 0.003,
			GridScale:       0.92,
			TileOptions:     genopts.DefaultTileOptions(),
		},
		Growth:          GrowthAggregation,
		RootCount:       1,
		RootPlacement:   RootPlacementCenter,
		GrowthStep:      1,
		Density:         0.3,
		Stickiness:      1,
		Reach:           5,
		BranchThreshold: 4,
		MaxLines:        3,
		AccentTrees:     1,
	}
}

// Validate reports whether the options are acceptable. It returns nil, or the
// error that Generate would return before it starts to grow the trees.
func (o Options) Validate() error {
	_, err := normalizeOptions(o)
	return err
}

// normalizeOptions normalizes the shared options, as the Normalize method of
// each genopts type describes, and it checks the options of this generator.
func normalizeOptions(o Options) (Options, error) {
	var err error
	if o.Canvas, err = o.Canvas.Normalize(); err != nil {
		return o, err
	}
	if o.Palette, err = o.Palette.Normalize(); err != nil {
		return o, err
	}
	if o.Lattice, err = o.Lattice.Normalize(); err != nil {
		return o, err
	}
	if o.BackgroundGrid, err = o.BackgroundGrid.Normalize(); err != nil {
		return o, err
	}
	if o.FrameOptions, err = o.FrameOptions.Normalize(); err != nil {
		return o, err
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
	if err := o.CheckHollowPads(); err != nil {
		return o, err
	}
	return o, nil
}

func isFinite(value float64) bool {
	return !math.IsNaN(value) && !math.IsInf(value, 0)
}
