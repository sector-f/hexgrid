// Package breakout generates a circuit board on a hexagonal lattice, on which a few
// large chips connect to hundreds of pads. Bundles of traces leave the sides of
// the chips and branch again and again, until a single trace reaches each pad.
package breakout

import (
	"fmt"
	"math"

	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/generators/genopts"
)

const (
	// maxChipCount is the largest number of chips.
	maxChipCount = 100
	// maxConnectorCount is the largest number of connectors.
	maxConnectorCount = 50
	// minChipSizeLimit and maxChipSizeLimit bound the sizes of the chips.
	minChipSizeLimit, maxChipSizeLimit = 2, 30
	// minSpacingLimit and maxSpacingLimit bound the distances between pads.
	minSpacingLimit, maxSpacingLimit = 3, 12
	// maxLineLimit is the largest number of parallel traces in a bundle.
	maxLineLimit = 5
	// minReach is the shortest reach, and maxReach is the longest one.
	minReach = 0.05
	maxReach = 3
	// maxRingCount is the largest number of rings. Each ring is a layer of the scene.
	maxRingCount = 12
)

// Options contains the settings used to generate a board. All dimensions are
// expressed in inches, except that the sizes of the chips and the distances
// between the pads are numbers of lattice steps.
type Options struct {
	// Canvas holds the canvas size, the hexagon orientation, and the background.
	// The connectors lie along the edges that lattice lines follow, which are the
	// top and the bottom for the "pointy" orientation, and the left and the right
	// for the "flat" one.
	genopts.Canvas
	// Palette holds the colors and their glow settings. BaseColor draws the board,
	// and AccentColor draws the branches that carry a signal.
	genopts.Palette
	// Lattice holds the pitch and the sizes of the components and traces. The
	// sizes of the components scale with the pitch. The generator draws no
	// terminal pads, so NodeRadius and TerminalStyle have no effect.
	genopts.Lattice
	// BackgroundGrid controls the background hexagon grid.
	genopts.BackgroundGrid
	// FrameOptions holds the frame around the design and the wear of the print.
	genopts.FrameOptions

	// MinChips and MaxChips set the range of the number of chips, from 1 to 100.
	// The board has fewer if there is no room.
	MinChips, MaxChips int
	// MinChipSize and MaxChipSize set the range of the distance from the center of
	// a chip to its sides, from 2 to 30 steps.
	MinChipSize, MaxChipSize int
	// ConnectorCount is the number of connectors that the generator tries to place
	// along the edges of the board, from 0 to 50.
	ConnectorCount int
	// MinPadSpacing and MaxPadSpacing set the range of the distance between
	// neighboring pads, from 3 to 12 steps. Each part of the board has its own
	// distance.
	MinPadSpacing, MaxPadSpacing int
	// PartShare is the share of the pads that are larger parts, from 0 to 1.
	PartShare float64
	// Wander sets how much the traces wander on their way, from 0 to 1. At 0, they
	// take the most direct way.
	Wander float64
	// MaxTraceLines is the largest number of parallel traces in a bundle, from 1
	// to 5.
	MaxTraceLines int
	// AccentShare is the approximate share of the pads that connect to an
	// accent-colored branch, from 0 to 1.
	AccentShare float64

	// The options from Reach to Light were added later, and JSON leaves out their
	// zero values, so that the metadata of the older pictures does not change.

	// Reach is about how far the branches grow from a chip, as a share of the shorter
	// side of the canvas, from 0.05 to 3. With 0, they grow until they reach the edges
	// of the board. With a reach, five or six sides of each chip have a branch, the
	// first chip lies near the middle, and the board has no connectors.
	Reach float64 `json:",omitzero"`
	// CenterChip puts the first chip at the center of the canvas. If there are
	// several chips, it is the largest one, and the others lie around it.
	CenterChip bool `json:",omitzero"`
	// FilledChips fills the chips with lit cells instead of drawing two more
	// outlines inside them. It also fills the junctions.
	FilledChips bool `json:",omitzero"`
	// RingCount is the number of large hexagons around the first chip, from 0 to 12.
	// They have a darker shade of AccentColor and lie behind everything else.
	RingCount int `json:",omitzero"`
	// Scatter is how many small hexagons lie in the empty parts of the board, from 0
	// to 1. They have the same color as the rings.
	Scatter float64 `json:",omitzero"`

	// Light sets how bright the parts of the board are in the output of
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
			Height:      8,
			Orientation: "pointy",
			Background:  "none",
		},
		Palette: genopts.Palette{
			BaseColor:            "#D6336C",
			AccentColor:          "#F2C230",
			BaseGlowBlurRadius:   0.02,
			BaseGlowOpacity:      0.4,
			BaseGlowStyle:        hexgrid.GlowStyleSoft,
			AccentGlowBlurRadius: 0.05,
			AccentGlowOpacity:    0.6,
			AccentGlowStyle:      hexgrid.GlowStyleSoft,
		},
		Lattice: genopts.Lattice{
			Pitch:                       0.1,
			ComponentStrokeWidth:        0.01,
			ComponentMiddleHexagonScale: 0.60,
			ComponentInnerHexagonScale:  0.34,
			TraceStrokeWidth:            0.011,
			TraceSpacing:                0.025,
			NodeRadius:                  0.012,
			TerminalStyle:               hexgrid.TerminalStyleHollow,
		},
		BackgroundGrid: genopts.BackgroundGrid{
			GridStrokeWidth: 0.003,
			GridScale:       0.92,
			TileOptions:     genopts.DefaultTileOptions(),
		},
		MinChips:       2,
		MaxChips:       8,
		MinChipSize:    2,
		MaxChipSize:    6,
		ConnectorCount: 2,
		MinPadSpacing:  3,
		MaxPadSpacing:  5,
		PartShare:      0.07,
		Wander:         0.5,
		MaxTraceLines:  4,
		AccentShare:    0.2,
		Light:          DefaultLight(),
	}
}

// Validate reports whether the options are acceptable. It returns nil, or the
// error that Generate would return before it starts to lay out the board.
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
		name                 string
		low, high, min, most int
	}{
		{"chip counts", o.MinChips, o.MaxChips, 1, maxChipCount},
		{"chip sizes", o.MinChipSize, o.MaxChipSize, minChipSizeLimit, maxChipSizeLimit},
		{"pad spacings", o.MinPadSpacing, o.MaxPadSpacing, minSpacingLimit, maxSpacingLimit},
	} {
		if item.low < item.min || item.low > item.high || item.high > item.most {
			return o, fmt.Errorf("%s must satisfy %d <= minimum <= maximum <= %d", item.name, item.min, item.most)
		}
	}
	if o.ConnectorCount < 0 || o.ConnectorCount > maxConnectorCount {
		return o, fmt.Errorf("connector count must be between 0 and %d", maxConnectorCount)
	}
	if o.RingCount < 0 || o.RingCount > maxRingCount {
		return o, fmt.Errorf("ring count must be between 0 and %d", maxRingCount)
	}
	// The negated comparison also rejects NaN.
	if o.Reach != 0 && !(minReach <= o.Reach && o.Reach <= maxReach) {
		return o, fmt.Errorf("reach must be 0 or between %g and %d", minReach, maxReach)
	}
	if o.MaxTraceLines < 1 || o.MaxTraceLines > maxLineLimit {
		return o, fmt.Errorf("maximum trace lines must be between 1 and %d", maxLineLimit)
	}
	for _, item := range []struct {
		name  string
		value float64
	}{
		{"part share", o.PartShare},
		{"wander", o.Wander},
		{"accent share", o.AccentShare},
		{"scatter", o.Scatter},
	} {
		// The negated comparison also rejects NaN.
		if !(0 <= item.value && item.value <= 1) {
			return o, fmt.Errorf("%s must be between 0 and 1", item.name)
		}
	}

	if o.Light, err = o.Light.normalize(); err != nil {
		return o, err
	}

	if o.TraceStrokeWidth/2 >= bracketEnd*o.Pitch*math.Sqrt(3)/2 {
		return o, fmt.Errorf("the traces are too wide for pitch %g; reduce the trace width or increase the pitch", o.Pitch)
	}
	if o.junctionScale(o.MaxTraceLines) > maxJunctionScale {
		return o, fmt.Errorf("a bundle of %d traces is too wide for pitch %g; reduce the trace spacing or width, or increase the pitch", o.MaxTraceLines, o.Pitch)
	}
	return o, nil
}

// junctionScale returns the radius, as a fraction of the pitch, of a component
// that is wide enough for a bundle of the given number of traces.
func (o Options) junctionScale(lines int) float64 {
	halfWidth := (float64(lines-1)*o.TraceSpacing + o.TraceStrokeWidth) / 2
	return max(junctionSize, 1.12*halfWidth/(o.Pitch*math.Sqrt(3)/2))
}
