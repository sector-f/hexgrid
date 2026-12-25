// Package containment generates a machine that surrounds something in the middle of the
// canvas from all sides, without touching it.
package containment

import (
	"fmt"
	"strings"

	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/generators/genopts"
)

// The kinds of things that the machine can hold.
const (
	// SpecimenAuto lets the seed choose the specimen.
	SpecimenAuto = "auto"
	// SpecimenMirrored is a body with limbs whose left and right sides are mirror images
	// of each other.
	SpecimenMirrored = "mirrored"
	// SpecimenThreeWay is a body with limbs that looks the same from three directions.
	SpecimenThreeWay = "three-way"
	// SpecimenSixWay is a body with limbs that looks the same from six directions.
	SpecimenSixWay = "six-way"
	// SpecimenCrystal has no limbs. It consists of shells around a bright core.
	SpecimenCrystal = "crystal"
)

// The places where the magnets of the machine can be.
const (
	// MagnetsAuto lets the seed choose the places, or no magnets.
	MagnetsAuto = "auto"
	// MagnetsNone draws no magnets.
	MagnetsNone = "none"
	// MagnetsSides puts a magnet in the middle of each section.
	MagnetsSides = "sides"
	// MagnetsCorners puts a magnet between each two sections.
	MagnetsCorners = "corners"
)

const (
	// DamagedAuto lets the seed choose whether a section is damaged.
	DamagedAuto = -1
	// Sections is the number of sections of the machine.
	Sections = 6
	// minLineSpacingLimit and maxLineSpacingLimit bound the distance between
	// neighboring lines.
	minLineSpacingLimit, maxLineSpacingLimit = 2, 8
	// minSize and maxSize bound the size of the opening.
	minSize, maxSize = 0.2, 0.9
)

// Options contains the settings used to generate a containment. All dimensions are
// expressed in inches, except that the distances between the lines are numbers of
// lattice lines.
type Options struct {
	// Canvas holds the canvas size, the hexagon orientation, and the background.
	// The orientation must be "flat", because only then can the left and right
	// sides of the specimen be mirror images of each other.
	genopts.Canvas
	// Palette holds two of the three colors and the glow settings. BaseColor draws
	// most of the machine, and AccentColor draws the specimen and the parts of the
	// machine that it has taken over. The base glow also applies to SecondColor.
	genopts.Palette
	// SecondColor draws the magnets, their cables, and some of the emitters. It must
	// not be empty.
	SecondColor string
	// Lattice holds the pitch and the sizes of the components and traces. The
	// sizes of the components scale with the pitch. TraceSpacing is the distance
	// between the three traces of a cable. The drawing has no terminal pads and no
	// double or triple components, so NodeRadius, TerminalStyle, and the scales of
	// the inner hexagons have no effect.
	genopts.Lattice
	// BackgroundGrid controls the background hexagon grid.
	genopts.BackgroundGrid
	// FrameOptions holds the frame around the design and the wear of the print.
	genopts.FrameOptions

	// Specimen is one of the Specimen constants.
	Specimen string
	// Size is about how much of the shorter side of the canvas the opening in the middle
	// spans, from 0.2 to 0.9. The seed makes it up to a fifth larger or smaller.
	Size float64
	// Magnets is one of the Magnets constants. The generator leaves the magnets out if
	// there is no room for them.
	Magnets string
	// Cables draws a cable from each magnet above or below the middle to the edge of the
	// canvas.
	Cables bool
	// Damaged is the number of damaged sections, from 0 to 6, or DamagedAuto. Most of a
	// damaged section is dark, and some of its lines have AccentColor.
	Damaged int
	// MinLineSpacing and MaxLineSpacing set the range of the distance between
	// neighboring lines, from 2 to 8. The seed chooses one distance for each kind of
	// section. The number counts the lines of the lattice, which are 0.87 times the
	// pitch apart.
	MinLineSpacing, MaxLineSpacing int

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
		Specimen:       SpecimenMirrored,
		Size:           0.5,
		Magnets:        MagnetsAuto,
		Cables:         true,
		Damaged:        DamagedAuto,
		MinLineSpacing: 2,
		MaxLineSpacing: 4,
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
	if o.Orientation != "flat" {
		return o, fmt.Errorf("this generator needs the flat orientation, because its specimens are symmetric about a vertical lattice line")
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

	switch o.Specimen {
	case SpecimenAuto, SpecimenMirrored, SpecimenThreeWay, SpecimenSixWay, SpecimenCrystal:
	default:
		return o, fmt.Errorf("specimen must be %s, %s, %s, %s, or %s", SpecimenAuto, SpecimenMirrored, SpecimenThreeWay, SpecimenSixWay, SpecimenCrystal)
	}
	switch o.Magnets {
	case MagnetsAuto, MagnetsNone, MagnetsSides, MagnetsCorners:
	default:
		return o, fmt.Errorf("magnets must be %s, %s, %s, or %s", MagnetsAuto, MagnetsNone, MagnetsSides, MagnetsCorners)
	}
	if o.Damaged < DamagedAuto || o.Damaged > Sections {
		return o, fmt.Errorf("damaged must be between 0 and %d, or %d to let the seed choose", Sections, DamagedAuto)
	}
	if o.MinLineSpacing < minLineSpacingLimit || o.MinLineSpacing > o.MaxLineSpacing || o.MaxLineSpacing > maxLineSpacingLimit {
		return o, fmt.Errorf("line spacings must satisfy %d <= minimum <= maximum <= %d", minLineSpacingLimit, maxLineSpacingLimit)
	}
	// The negated comparison also rejects NaN.
	if !(minSize <= o.Size && o.Size <= maxSize) {
		return o, fmt.Errorf("size must be between %g and %g", minSize, maxSize)
	}
	if o.Light, err = o.Light.normalize(); err != nil {
		return o, err
	}

	// The limbs of a specimen run along neighboring lines of the lattice, and the gaps
	// between them must stay visible.
	if o.TraceStrokeWidth >= o.Pitch/2 {
		return o, fmt.Errorf("trace stroke width must be less than half of the pitch, but %g is not less than %g / 2", o.TraceStrokeWidth, o.Pitch)
	}
	// A cable fits between the lines that stop beside it.
	if o.Cables && 2*o.TraceSpacing+o.TraceStrokeWidth > cableWidth*o.Pitch {
		return o, fmt.Errorf("the cables are too wide for the pitch; reduce the trace spacing or the trace stroke width, or draw no cables")
	}
	return o, nil
}
