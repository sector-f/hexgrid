// Package serpent generates a dragon on a hexagonal lattice. Its body is a bundle
// of traces that runs between chips along the spine, and it can coil over and under
// itself. The dragon flies through clouds and chases a glowing pearl.
package serpent

import (
	"fmt"
	"slices"
	"strings"

	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/generators/genopts"
)

// Auto lets the seed choose the pose, the head, the skin, or the style of the clouds.
const Auto = "auto"

// The poses. With Auto, a dragon stretches out on a wide canvas and coils on others.
const (
	// PoseWave is a gentle wave from one end of the canvas to the other.
	PoseWave = "wave"
	// PoseBends has deeper bends, but the body does not cross itself.
	PoseBends = "bends"
	// PoseLoop is stretched out like PoseBends and crosses itself once.
	PoseLoop = "loop"
	// PoseCoiled is a tangle of loops.
	PoseCoiled = "coiled"
)

// The heads.
const (
	// HeadDragon has a raised nose, whiskers, a beard, and a mane.
	HeadDragon = "dragon"
	// HeadViper has a closed mouth, fangs, and a forked tongue. Its body has no legs
	// and ends in a rattle.
	HeadViper = "viper"
	// HeadWyrm has long horns and a heavy jaw with spikes.
	HeadWyrm = "wyrm"
	// HeadMachine has a visor instead of eyes, and a mane of cables.
	HeadMachine = "machine"
	// HeadSkull has a hollow eye and bare teeth.
	HeadSkull = "skull"
)

// The patterns along the spine.
const (
	// SkinRings is a row of triple hexagons that are far apart.
	SkinRings = "rings"
	// SkinLinks is a row of double hexagons.
	SkinLinks = "links"
	// SkinLights is a dense row of hexagons with an accent-colored center.
	SkinLights = "lights"
)

// The styles of the clouds.
const (
	// CloudContours is lines inside each other that follow the outline.
	CloudContours = "contours"
	// CloudHalftone is dots that become smaller toward the bottom.
	CloudHalftone = "halftone"
	// CloudStripes is broken lines from side to side.
	CloudStripes = "stripes"
)

// The values that Auto chooses from.
var (
	poses       = []string{PoseWave, PoseBends, PoseLoop, PoseCoiled}
	headKinds   = []string{HeadDragon, HeadViper, HeadWyrm, HeadMachine, HeadSkull}
	skins       = []string{SkinRings, SkinLinks, SkinLights}
	cloudStyles = []string{CloudContours, CloudHalftone, CloudStripes}
)

// maxLegs is the largest number of legs.
const maxLegs = 8

// Options contains the settings used to generate a dragon. All dimensions are
// expressed in inches.
type Options struct {
	// Canvas holds the canvas size, the hexagon orientation, and the background.
	genopts.Canvas
	// Palette holds the colors and their glow settings. BaseColor draws the body,
	// and AccentColor draws the mane, the fins, the eye, and the pearl. The generator
	// derives the colors of the other parts from these two and the background.
	genopts.Palette
	// Lattice holds the pitch and the sizes of the components and traces. The body
	// of the dragon always has the same width in lattice steps, so a larger pitch
	// gives a thicker and shorter dragon. The generator draws no bundles and no
	// terminal pads, so TraceSpacing, NodeRadius, and TerminalStyle have no effect.
	genopts.Lattice
	// BackgroundGrid controls the background hexagon grid.
	genopts.BackgroundGrid
	// FrameOptions holds the frame around the design and the wear of the print.
	genopts.FrameOptions

	// Pose is Auto or one of the Pose constants.
	Pose string
	// Head is Auto or one of the Head constants.
	Head string
	// Skin is Auto or one of the Skin constants.
	Skin string
	// Legs is the largest number of legs, from 0 to 8. A dragon has fewer if there is
	// no room for them, and a viper has none.
	Legs int
	// Pearl turns on the pearl in front of the head. The generator leaves it out if
	// the body is in its way.
	Pearl bool
	// CloudCover sets how much of the space around the dragon the clouds fill, from 0
	// to 1. With 0, there are no clouds.
	CloudCover float64
	// CloudStyle is Auto or one of the Cloud constants.
	CloudStyle string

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
			BaseColor:            "#E8364B",
			AccentColor:          "#F2A922",
			BaseGlowBlurRadius:   0.03,
			BaseGlowOpacity:      0.5,
			BaseGlowStyle:        hexgrid.GlowStyleSoft,
			AccentGlowBlurRadius: 0.05,
			AccentGlowOpacity:    0.6,
			AccentGlowStyle:      hexgrid.GlowStyleSoft,
		},
		Lattice: genopts.Lattice{
			Pitch:                       0.065,
			ComponentStrokeWidth:        0.008,
			ComponentMiddleHexagonScale: 0.60,
			ComponentInnerHexagonScale:  0.34,
			TraceStrokeWidth:            0.013,
			TraceSpacing:                0.03,
			NodeRadius:                  0.01,
			TerminalStyle:               hexgrid.TerminalStyleHollow,
		},
		BackgroundGrid: genopts.BackgroundGrid{
			GridStrokeWidth: 0.003,
			GridScale:       0.92,
			TileOptions:     genopts.DefaultTileOptions(),
		},
		Pose:       Auto,
		Head:       Auto,
		Skin:       Auto,
		Legs:       4,
		Pearl:      true,
		CloudCover: 0.6,
		CloudStyle: Auto,
	}
}

// Validate reports whether the options are acceptable. It returns nil, or the
// error that Generate would return before it starts to look for a path.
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
		name, value string
		known       []string
	}{
		{"pose", o.Pose, poses},
		{"head", o.Head, headKinds},
		{"skin", o.Skin, skins},
		{"cloud style", o.CloudStyle, cloudStyles},
	} {
		if item.value != Auto && !slices.Contains(item.known, item.value) {
			return o, fmt.Errorf("%s must be %s, or one of %s", item.name, Auto, strings.Join(item.known, ", "))
		}
	}
	if o.Legs < 0 || o.Legs > maxLegs {
		return o, fmt.Errorf("legs must be between 0 and %d", maxLegs)
	}
	// The negated comparison also rejects NaN.
	if !(0 <= o.CloudCover && o.CloudCover <= 1) {
		return o, fmt.Errorf("cloud cover must be between 0 and 1")
	}
	if o.TraceStrokeWidth > maxTraceShare*o.Pitch {
		return o, fmt.Errorf("the traces are too wide for pitch %g; reduce the trace width or increase the pitch", o.Pitch)
	}
	return o, nil
}
