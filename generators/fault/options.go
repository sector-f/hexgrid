// Package fault generates artwork in which fractures propagate through an
// ordered substrate. The generator first covers the canvas with a regular
// lattice of small components that short, straight traces connect. It then
// grows fracture trees from a few impact points along the lattice axes. Each
// fracture cuts the substrate traces that it crosses into stubs that end in
// terminal pads. Each substrate component that a fracture passes through either
// disappears or buckles into a larger double or triple component, and
// Options.BuckleProbability sets the chance that it buckles.
package fault

import (
	"fmt"
	"math"

	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/generators/genopts"
)

// Options contains the settings used to generate a fault image. All dimensions
// are expressed in inches.
type Options struct {
	// Canvas holds the canvas size, the hexagon orientation, and the
	// background.
	genopts.Canvas
	// Palette holds the colors and their glow settings. BaseColor draws the
	// substrate, and AccentColor draws the fractures and the impact points.
	genopts.Palette
	// Lattice holds the pitch and the sizes of the components and traces. The
	// sizes of the components scale with the pitch.
	genopts.Lattice
	// BackgroundGrid controls the background hexagon grid.
	genopts.BackgroundGrid
	// FrameOptions holds the frame around the design and the wear of the print.
	genopts.FrameOptions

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
	// BuckleProbability is the probability, from 0 to 1, that a substrate
	// component that a fracture passes through buckles into a larger double
	// or triple component. Every other such component disappears, and the
	// substrate traces that lead to it end in terminal pads beside the
	// fracture. If BuckleProbability is 0, every such component disappears,
	// and if it is 1, every such component buckles.
	BuckleProbability float64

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
			BaseColor:            "#2B7A8C",
			AccentColor:          "#FF4D6D",
			BaseGlowBlurRadius:   0.03,
			BaseGlowOpacity:      0.55,
			BaseGlowStyle:        hexgrid.GlowStyleSoft,
			AccentGlow:           true,
			AccentGlowBlurRadius: 0.05,
			AccentGlowOpacity:    0.6,
			AccentGlowStyle:      hexgrid.GlowStyleSoft,
		},
		Lattice: genopts.Lattice{
			Pitch:                       0.1,
			ComponentStrokeWidth:        0.006,
			ComponentMiddleHexagonScale: 0.60,
			ComponentInnerHexagonScale:  0.34,
			TraceStrokeWidth:            0.005,
			TraceSpacing:                0.016,
			NodeRadius:                  0.011,
			TerminalStyle:               hexgrid.TerminalStyleHollow,
		},
		BackgroundGrid: genopts.BackgroundGrid{
			GridStrokeWidth: 0.003,
			GridScale:       0.92,
			TileOptions:     genopts.DefaultTileOptions(),
		},
		SubstrateSpacing: 3,
		SubstrateAxes:    2,
		Impacts:          3,
		MinRays:          3,
		MaxRays:          5,
		CrackLength:      45,
		TurnProbability:  0.25,
		BendProbability:  0.2,
		ForkProbability:  0.06,
		TrunkLines:       2,
	}
}

// Validate reports whether the options are acceptable. It returns nil, or the
// error that Generate would return before it starts to lay out the image.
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
		{"buckle probability", o.BuckleProbability},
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
	if err := o.CheckPads(); err != nil {
		return o, err
	}
	return o, nil
}

func isFinite(value float64) bool {
	return !math.IsNaN(value) && !math.IsInf(value, 0)
}
