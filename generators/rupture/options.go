// Package rupture generates calm, parallel lines on a hexagonal lattice and
// something that breaks through them. The lines near a rupture bend around it and
// light up, and the lines in its way snap and end in bright dots.
package rupture

import (
	"fmt"
	"strings"

	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/generators/genopts"
)

// The kinds of ruptures.
const (
	// KindAuto lets the seed choose the kind.
	KindAuto = "auto"
	// KindCluster is a group of bright hexagons that pushes through the lines.
	KindCluster = "cluster"
	// KindTear is an empty gap in the lines.
	KindTear = "tear"
)

const (
	// MaxCount is the largest number of ruptures.
	MaxCount = 8
	// minLineSpacingLimit and maxLineSpacingLimit bound the distance between
	// neighboring lines.
	minLineSpacingLimit, maxLineSpacingLimit = 2, 12
	// minSize and maxSize bound the size of a rupture.
	minSize, maxSize = 0.1, 1
)

// Options contains the settings used to generate a rupture. All dimensions are
// expressed in inches, except that the distances between the lines are numbers of
// lattice lines.
type Options struct {
	// Canvas holds the canvas size, the hexagon orientation, and the background.
	genopts.Canvas
	// Palette holds two of the three colors and the glow settings. BaseColor draws
	// most of the lines, and AccentColor draws everything that is hot: the parts of
	// the lines near a rupture, the dots at their broken ends, the hexagons of a
	// cluster, and the splinters. The base glow also applies to SecondColor.
	genopts.Palette
	// SecondColor draws the other lines. It must not be empty.
	SecondColor string
	// Lattice holds the pitch and the sizes of the components and traces. The
	// sizes of the components scale with the pitch. The drawing has no bundles and
	// no terminal pads, so TraceSpacing, NodeRadius, and TerminalStyle have no
	// effect. It has no double or triple components either.
	genopts.Lattice
	// BackgroundGrid controls the background hexagon grid.
	genopts.BackgroundGrid
	// FrameOptions holds the frame around the design and the wear of the print.
	genopts.FrameOptions

	// Kind is one of the Kind constants.
	Kind string
	// Count is the number of ruptures, up to MaxCount. With 0, the seed chooses. The
	// generator draws fewer if there is no room for all of them.
	Count int
	// Size is about how much of the shorter side of the canvas one rupture spans,
	// from 0.1 to 1. If there are several, each of them is smaller.
	Size float64
	// MinLineSpacing and MaxLineSpacing set the range of the distance between
	// neighboring lines, from 2 to 12. The seed chooses one distance for the whole
	// picture. The number counts the lines of the lattice, which are 0.87 times the
	// pitch apart.
	MinLineSpacing, MaxLineSpacing int
	// SecondShare is the approximate share of the lines that have SecondColor, from
	// 0 to 1.
	SecondShare float64
	// Splinters is how many small hexagons drift away from the ruptures, from 0 to 1.
	Splinters float64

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
			BaseColor:            "#22C4D6",
			AccentColor:          "#FF3A30",
			BaseGlowBlurRadius:   0.02,
			BaseGlowOpacity:      0.4,
			BaseGlowStyle:        hexgrid.GlowStyleSoft,
			AccentGlowBlurRadius: 0.05,
			AccentGlowOpacity:    0.6,
			AccentGlowStyle:      hexgrid.GlowStyleSoft,
		},
		SecondColor: "#FFB43A",
		Lattice: genopts.Lattice{
			Pitch:                       0.08,
			ComponentStrokeWidth:        0.015,
			ComponentMiddleHexagonScale: 0.60,
			ComponentInnerHexagonScale:  0.34,
			TraceStrokeWidth:            0.015,
			TraceSpacing:                0.024,
			NodeRadius:                  0.007,
			TerminalStyle:               hexgrid.TerminalStyleHollow,
		},
		BackgroundGrid: genopts.BackgroundGrid{
			GridStrokeWidth: 0.003,
			GridScale:       0.92,
			TileOptions:     genopts.DefaultTileOptions(),
		},
		Kind:           KindAuto,
		Size:           0.4,
		MinLineSpacing: 2,
		MaxLineSpacing: 4,
		SecondShare:    0.12,
		Splinters:      0.5,
		Light:          DefaultLight(),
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

	if o.Kind != KindAuto && o.Kind != KindCluster && o.Kind != KindTear {
		return o, fmt.Errorf("kind must be %s, %s, or %s", KindAuto, KindCluster, KindTear)
	}
	if o.Count < 0 || o.Count > MaxCount {
		return o, fmt.Errorf("count must be between 0 and %d", MaxCount)
	}
	if o.MinLineSpacing < minLineSpacingLimit || o.MinLineSpacing > o.MaxLineSpacing || o.MaxLineSpacing > maxLineSpacingLimit {
		return o, fmt.Errorf("line spacings must satisfy %d <= minimum <= maximum <= %d", minLineSpacingLimit, maxLineSpacingLimit)
	}
	// The negated comparisons also reject NaN.
	if !(minSize <= o.Size && o.Size <= maxSize) {
		return o, fmt.Errorf("size must be between %g and %g", minSize, float64(maxSize))
	}
	if !(0 <= o.SecondShare && o.SecondShare <= 1) {
		return o, fmt.Errorf("second share must be between 0 and 1")
	}
	if !(0 <= o.Splinters && o.Splinters <= 1) {
		return o, fmt.Errorf("splinters must be between 0 and 1")
	}
	if o.Light, err = o.Light.normalize(); err != nil {
		return o, err
	}

	// Bent lines run along neighboring lines of the lattice, and the gaps between them
	// must stay visible.
	if o.TraceStrokeWidth >= o.Pitch/2 {
		return o, fmt.Errorf("trace stroke width must be less than half of the pitch, but %g is not less than %g / 2", o.TraceStrokeWidth, o.Pitch)
	}
	return o, nil
}
