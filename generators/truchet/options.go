// Package truchet generates Truchet-tile artwork on a hexagonal lattice. The
// generator covers the canvas with hexagonal tiles, and each tile joins the
// midpoints of its six sides in pairs with short traces. The traces of
// neighboring tiles meet at the shared midpoints, so they combine into long,
// non-crossing curves and closed loops.
package truchet

import (
	"fmt"
	"math"

	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/generators/genopts"
)

// Options contains the settings used to generate a Truchet pattern. All
// dimensions are expressed in inches.
type Options struct {
	// Canvas holds the canvas size, the hexagon orientation, and the
	// background.
	genopts.Canvas
	// Palette holds the colors and their glow settings. BaseColor draws most
	// curves and the components, and AccentColor draws the closed loops that
	// the generator picks for emphasis.
	genopts.Palette
	// Lattice holds the pitch and the sizes of the components and traces.
	// Tiles are four steps apart, and the sizes of the components scale with
	// the pitch.
	genopts.Lattice
	// BackgroundGrid controls the background hexagon grid.
	genopts.BackgroundGrid
	// FrameOptions holds the frame around the design and the wear of the print.
	genopts.FrameOptions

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
			BaseColor:            "#20C4B0",
			AccentColor:          "#F2A541",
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
		StraightProbability:   0.3,
		OuterArcProbability:   0.35,
		EmptyTileProbability:  0.04,
		MinLines:              1,
		MaxLines:              3,
		AccentLoopProbability: 0.25,
		ViaProbability:        0.04,
		CenterProbability:     0.6,
	}
}

// Validate reports whether the options are acceptable. It returns nil, or the
// error that Generate would return before it starts to lay out the pattern.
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
	if err := o.CheckHollowPads(); err != nil {
		return o, err
	}
	return o, nil
}

func isFinite(value float64) bool {
	return !math.IsNaN(value) && !math.IsInf(value, 0)
}
