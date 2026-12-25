// Package collision generates the picture that a particle detector takes of a collision:
// tracks run from the middle of the canvas to a wall, and bars on the wall show how much
// energy arrives there.
package collision

import (
	"fmt"
	"strings"

	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/generators/genopts"
)

const (
	// MaxJets is the largest number of jets.
	MaxJets = 3
	// MaxChambers is the largest number of rows of chambers.
	MaxChambers = 5
	// minSize and maxSize bound the size of the detector, and maxBarHeight bounds the
	// height of its bars.
	minSize, maxSize, maxBarHeight = 0.3, 1, 0.6
)

// Options contains the settings used to generate a collision. All dimensions are
// expressed in inches.
type Options struct {
	// Canvas holds the canvas size, the hexagon orientation, and the background.
	genopts.Canvas
	// Palette holds two of the three colors and the glow settings. BaseColor draws
	// the wall, most of the tracks, and the lower parts of the bars, and AccentColor
	// draws the tallest bars and the tracks that lead to them. The base glow also applies to SecondColor.
	genopts.Palette
	// SecondColor draws the middle parts of the bars, and the chambers. It must not be
	// empty.
	SecondColor string
	// Lattice holds the pitch and the sizes of the components and traces. The
	// sizes of the components scale with the pitch. The drawing has no bundles, no
	// terminal pads, and no double or triple components, so TraceSpacing, NodeRadius,
	// TerminalStyle, and the scales of the inner hexagons have no effect.
	genopts.Lattice
	// BackgroundGrid controls the background hexagon grid.
	genopts.BackgroundGrid
	// FrameOptions holds the frame around the design and the wear of the print.
	genopts.FrameOptions

	// Size is about how much of the shorter side of the canvas the wall of the detector
	// spans, from 0.3 to 1. The seed makes it up to a quarter larger or smaller.
	Size float64
	// Jets is the number of directions in which most of the energy goes, up to MaxJets.
	// With 0, the seed chooses.
	Jets int
	// Tracks is how many tracks there are, from 0 to 1.
	Tracks float64
	// BarHeight is about how high the tallest bars can be, as a share of the shorter side
	// of the canvas, from 0 to 0.6. The seed makes them up to a quarter higher or lower.
	BarHeight float64
	// Curl draws a track that curls up inside the detector. A picture with three jets has
	// none, because its middle would be too crowded.
	Curl bool
	// Chambers is the number of rows of faint hexagons outside of the wall, up to
	// MaxChambers.
	Chambers int

	// Light sets how bright the parts of the picture are in the output of
	// hexgrid.RenderLight. It has no effect on the output of hexgrid.Render. The
	// zero Light means DefaultLight. Normalization replaces DefaultLight with the
	// zero Light, and JSON leaves that out.
	Light Light `json:",omitzero"`

	// Seed makes generation reproducible. If it is nil, the generator chooses a
	// new seed for each generation.
	Seed *int64
}

// DefaultOptions returns the default settings for SVG generation.
func DefaultOptions() Options {
	return Options{
		Canvas: genopts.Canvas{
			Width:       10,
			Height:      14,
			Orientation: "flat",
			Background:  "none",
		},
		Palette: genopts.Palette{
			BaseColor:            "#1FD0F0",
			AccentColor:          "#FF2A86",
			BaseGlowBlurRadius:   0.02,
			BaseGlowOpacity:      0.4,
			BaseGlowStyle:        hexgrid.GlowStyleSoft,
			AccentGlowBlurRadius: 0.05,
			AccentGlowOpacity:    0.6,
			AccentGlowStyle:      hexgrid.GlowStyleSoft,
		},
		SecondColor: "#7D5CFF",
		Lattice: genopts.Lattice{
			Pitch:                       0.08,
			ComponentStrokeWidth:        0.012,
			ComponentMiddleHexagonScale: 0.60,
			ComponentInnerHexagonScale:  0.34,
			TraceStrokeWidth:            0.012,
			TraceSpacing:                0.028,
			NodeRadius:                  0.007,
			TerminalStyle:               hexgrid.TerminalStyleHollow,
		},
		BackgroundGrid: genopts.BackgroundGrid{
			GridStrokeWidth: 0.003,
			GridScale:       0.92,
			TileOptions:     genopts.DefaultTileOptions(),
		},
		Size:      0.7,
		Tracks:    0.5,
		BarHeight: 0.3,
		Curl:      true,
		Chambers:  3,
		Light:     DefaultLight(),
	}
}

// Validate reports whether the options are acceptable. It returns nil, or the
// error that Generate would return before it starts to lay out the picture.
func (o Options) Validate() error {
	_, err := normalizeOptions(o)
	return err
}

// normalizeOptions normalizes the shared options, as the Normalize method of
// each genopts type describes, and it checks the options of this generator.
func normalizeOptions(o Options) (Options, error) {
	if o.Orientation == "" {
		o.Orientation = "flat"
	}
	var err error
	if o.Canvas, err = o.Canvas.Normalize(); err != nil {
		return o, err
	}
	if o.Palette, err = o.Palette.Normalize(); err != nil {
		return o, err
	}
	if o.SecondColor = strings.TrimSpace(o.SecondColor); o.SecondColor == "" {
		return o, fmt.Errorf("second color cannot be empty")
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

	// The negated comparisons also reject NaN.
	if !(minSize <= o.Size && o.Size <= maxSize) {
		return o, fmt.Errorf("size must be between %g and %g", minSize, float64(maxSize))
	}
	if o.Jets < 0 || o.Jets > MaxJets {
		return o, fmt.Errorf("jets must be between 0 and %d", MaxJets)
	}
	if !(0 <= o.Tracks && o.Tracks <= 1) {
		return o, fmt.Errorf("tracks must be between 0 and 1")
	}
	if !(0 <= o.BarHeight && o.BarHeight <= maxBarHeight) {
		return o, fmt.Errorf("bar height must be between 0 and %g", maxBarHeight)
	}
	if o.Chambers < 0 || o.Chambers > MaxChambers {
		return o, fmt.Errorf("chambers must be between 0 and %d", MaxChambers)
	}
	if o.Light, err = o.Light.normalize(); err != nil {
		return o, err
	}

	// Tracks run along neighboring lines of the lattice, and the gaps between them must
	// stay visible.
	if o.TraceStrokeWidth >= o.Pitch/2 {
		return o, fmt.Errorf("trace stroke width must be less than half of the pitch, but %g is not less than %g / 2", o.TraceStrokeWidth, o.Pitch)
	}
	return o, nil
}
