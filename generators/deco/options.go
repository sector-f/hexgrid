// Package deco generates a wall of overlapping panels. Most panels have art deco
// designs, and the others are lit displays, which can show one large image together.
package deco

import (
	"fmt"
	"slices"
	"strings"

	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/generators/genopts"
	"github.com/sector-f/hexgrid/geometry"
)

// The images that the lit panels can show together.
const (
	// ImageAuto lets the seed choose one of the others.
	ImageAuto = "auto"
	// ImageNone lets every lit panel show a display of its own.
	ImageNone = "none"
	// ImageSignal consists of rings of bands, lines, and characters.
	ImageSignal = "signal"
	// ImageProcessor is a processor whose buses run across the wall.
	ImageProcessor = "processor"
)

// The places where the middle of the image can be.
const (
	// PositionAuto lets the seed choose a place near the center of the canvas.
	PositionAuto        = "auto"
	PositionCenter      = "center"
	PositionTop         = "top"
	PositionBottom      = "bottom"
	PositionLeft        = "left"
	PositionRight       = "right"
	PositionTopLeft     = "top-left"
	PositionTopRight    = "top-right"
	PositionBottomLeft  = "bottom-left"
	PositionBottomRight = "bottom-right"
)

// The ways to spread the art deco designs over the panels of a wall. A wall has a few designs, and
// all patterns except MetalPatternRandom and MetalPatternUniform repeat them in the same order.
const (
	// MetalPatternAuto lets the seed choose one of the others.
	MetalPatternAuto = "auto"
	// MetalPatternRandom chooses the design of each panel on its own.
	MetalPatternRandom = "random"
	// MetalPatternUniform gives all panels the same design.
	MetalPatternUniform = "uniform"
	// MetalPatternRows gives each row of panels a design.
	MetalPatternRows = "rows"
	// MetalPatternColumns gives each column of panels a design.
	MetalPatternColumns = "columns"
	// MetalPatternChevrons gives a design to each row of panels that falls to both sides of
	// the middle of the image.
	MetalPatternChevrons = "chevrons"
	// MetalPatternRings gives a design to each ring around the middle of the image. The
	// rings are diamonds, or hexagons if the panels have flat tops.
	MetalPatternRings = "rings"
)

// Options contains the settings used to generate a wall. All dimensions are expressed in
// inches, unless a field says otherwise.
type Options struct {
	// Canvas holds the canvas size, the hexagon orientation, and the background. With
	// flat hexagons, the panels have flat tops too.
	genopts.Canvas
	// Palette holds two of the five colors and the glow settings. BaseColor draws the
	// metal of the panels, and AccentColor is the first color of the displays. The
	// accent glow applies to all the displays.
	genopts.Palette
	// SecondColor, ThirdColor, and FourthColor are the other colors of the displays.
	SecondColor string
	ThirdColor  string
	FourthColor string
	// Lattice holds the pitch and the widths of the lines. TraceSpacing is the distance
	// between the lines of a band. The panels do not follow the lattice, so the pitch
	// affects only the background grid and the tiles. The drawing has no terminal pads
	// and only filled components, so NodeRadius, TerminalStyle, and the scales of the
	// inner hexagons have no effect.
	genopts.Lattice
	// BackgroundGrid controls the background hexagon grid.
	genopts.BackgroundGrid
	// FrameOptions holds the frame around the design and the wear of the print.
	genopts.FrameOptions

	// Image is one of the Image constants.
	Image string
	// Position is one of the Position constants. Without an image, it is the place around
	// which there are the most displays.
	Position string
	// Lit is about how many of the panels are displays, from 0 to 1. The panels in the
	// middle of an image are always displays.
	Lit float64
	// ImageShare is about how many of the displays far from the middle of the image
	// show a part of it, from 0 to 1. The others show displays of their own.
	ImageShare float64
	// Metal is how strongly the metal stands out from the background, from 0 to 1.
	Metal float64
	// MetalPattern is one of the MetalPattern constants.
	MetalPattern string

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
			Width:       16,
			Height:      9,
			Orientation: "pointy",
			Background:  "none",
		},
		Palette: genopts.Palette{
			BaseColor:            "#CDB284",
			AccentColor:          "#FF2F7E",
			BaseGlowBlurRadius:   0.02,
			BaseGlowOpacity:      0.3,
			BaseGlowStyle:        hexgrid.GlowStyleSoft,
			AccentGlowBlurRadius: 0.05,
			AccentGlowOpacity:    0.6,
			AccentGlowStyle:      hexgrid.GlowStyleSoft,
		},
		SecondColor: "#22D3E8",
		ThirdColor:  "#FFAB2E",
		FourthColor: "#8A5CFF",
		Lattice: genopts.Lattice{
			Pitch:                       0.1,
			ComponentStrokeWidth:        0.008,
			ComponentMiddleHexagonScale: 0.60,
			ComponentInnerHexagonScale:  0.34,
			TraceStrokeWidth:            0.0095,
			TraceSpacing:                0.0165,
			NodeRadius:                  0.007,
			TerminalStyle:               hexgrid.TerminalStyleHollow,
		},
		BackgroundGrid: genopts.BackgroundGrid{
			GridStrokeWidth: 0.003,
			GridScale:       0.92,
			TileOptions:     genopts.DefaultTileOptions(),
		},
		Image:        ImageSignal,
		Position:     PositionAuto,
		Lit:          0.34,
		ImageShare:   0.5,
		Metal:        0.68,
		MetalPattern: MetalPatternRandom,
		Light:        DefaultLight(),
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

	switch o.Image {
	case ImageAuto, ImageNone, ImageSignal, ImageProcessor:
	default:
		return o, fmt.Errorf("image must be %s, %s, %s, or %s", ImageAuto, ImageNone, ImageSignal, ImageProcessor)
	}
	if _, ok := positions[o.Position]; !ok && o.Position != PositionAuto {
		return o, fmt.Errorf("position must be %s, %s, %s, %s, %s, %s, %s, %s, %s, or %s", PositionAuto, PositionCenter, PositionTop, PositionBottom, PositionLeft, PositionRight, PositionTopLeft, PositionTopRight, PositionBottomLeft, PositionBottomRight)
	}
	if o.MetalPattern != MetalPatternAuto && !slices.Contains(metalPatterns, o.MetalPattern) {
		return o, fmt.Errorf("metal pattern must be %s, or %s", strings.Join(metalPatterns, ", "), MetalPatternAuto)
	}
	for _, share := range []struct {
		name  string
		value float64
	}{{"share of lit panels", o.Lit}, {"image share", o.ImageShare}, {"metal strength", o.Metal}} {
		// The negated comparison also rejects NaN.
		if !(share.value >= 0 && share.value <= 1) {
			return o, fmt.Errorf("%s must be between 0 and 1", share.name)
		}
	}
	// The lines have mixtures of the colors, so all colors must be known.
	for _, color := range []struct {
		name  string
		value *string
	}{
		{"base", &o.BaseColor}, {"accent", &o.AccentColor}, {"second", &o.SecondColor},
		{"third", &o.ThirdColor}, {"fourth", &o.FourthColor},
	} {
		*color.value = strings.TrimSpace(*color.value)
		if _, err := geometry.MixColors(*color.value, *color.value, 0); err != nil {
			return o, fmt.Errorf("%s color: %w", color.name, err)
		}
	}
	if o.Background != "none" && o.Background != "transparent" {
		if _, err := geometry.MixColors(o.Background, o.Background, 0); err != nil {
			return o, fmt.Errorf("background: %w", err)
		}
	}
	if o.Light, err = o.Light.normalize(); err != nil {
		return o, err
	}
	return o, nil
}
