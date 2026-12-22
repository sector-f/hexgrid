// Package drainage generates artwork that resembles the channel network of a
// drainage basin on a hexagonal lattice. The generator builds a random terrain,
// lets every part of the canvas drain downhill to a few outlets on the canvas
// edge, and draws the channels that collect the most flow. Each channel's
// number of parallel traces follows its Strahler stream order, so small
// tributaries merge into thicker trunks.
package drainage

import (
	"fmt"
	"math"

	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/generators/genopts"
)

// The values that Options.OutletEdge accepts.
const (
	OutletEdgeAny    = "any"
	OutletEdgeTop    = "top"
	OutletEdgeBottom = "bottom"
	OutletEdgeLeft   = "left"
	OutletEdgeRight  = "right"
)

// Options contains the settings used to generate a drainage network. All
// dimensions are expressed in inches.
type Options struct {
	// Canvas holds the canvas size, the hexagon orientation, and the
	// background.
	genopts.Canvas
	// Palette holds the colors and their glow settings. BaseColor draws most
	// channels and their components, and AccentColor draws the channels with
	// the highest stream orders.
	genopts.Palette
	// Lattice holds the pitch and the sizes of the components and traces. The
	// sizes of the components scale with the pitch.
	genopts.Lattice
	// BackgroundGrid controls the background hexagon grid.
	genopts.BackgroundGrid

	// OutletCount is the number of outlets on the canvas edge (1-12). Every
	// part of the canvas drains to one of them.
	OutletCount int
	// OutletEdge selects the canvas edge that holds the outlets. It is "any",
	// "top", "bottom", "left", or "right".
	OutletEdge string
	// ChannelStep is the number of lattice steps between two places where a
	// channel can turn or branch (1-4).
	ChannelStep int
	// ChannelThreshold is the number of drainage cells that must drain through
	// a cell before the generator draws a channel there (1-1000). A drainage
	// cell is a lattice position whose coordinates are multiples of
	// ChannelStep. A smaller threshold draws more and shorter tributaries.
	ChannelThreshold int
	// Roughness is the weight of the random part of the terrain, from 0 to 1.
	// The rest of the terrain slopes smoothly down to the outlets. Rough
	// terrain makes the channels wind more.
	Roughness float64
	// MaxLines is the number of parallel traces in the channels of the
	// highest stream order (1-3). Each lower order has one trace fewer, down
	// to one trace.
	MaxLines int
	// AccentRivers is the number of basins whose main stem uses AccentColor
	// (0-12). The generator picks the basins that drain the most cells. The
	// main stem of a basin starts at its outlet and follows the tributary that
	// carries the most flow at each confluence, until it reaches a source.
	AccentRivers int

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
			BaseColor:            "#4C9BE8",
			AccentColor:          "#E8E04C",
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
			BackgroundTiles: genopts.BackgroundTilesNone,
			TileColor:       genopts.DefaultTileColor,
			TileVariation:   genopts.DefaultTileVariation,
			TileScale:       genopts.DefaultTileScale,
			TileOpacity:     genopts.DefaultTileOpacity,
		},
		OutletCount:      3,
		OutletEdge:       OutletEdgeAny,
		ChannelStep:      2,
		ChannelThreshold: 4,
		Roughness:        0.5,
		MaxLines:         3,
		AccentRivers:     3,
	}
}

// Validate reports whether the options are acceptable. It returns nil, or the
// error that Generate would return before it starts to lay out the network.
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
	if o.BackgroundGrid, err = o.BackgroundGrid.NormalizeWithRegions(); err != nil {
		return o, err
	}

	if o.OutletEdge == "" {
		o.OutletEdge = OutletEdgeAny
	}
	switch o.OutletEdge {
	case OutletEdgeAny, OutletEdgeTop, OutletEdgeBottom, OutletEdgeLeft, OutletEdgeRight:
	default:
		return o, fmt.Errorf("outlet edge must be %q, %q, %q, %q, or %q",
			OutletEdgeAny, OutletEdgeTop, OutletEdgeBottom, OutletEdgeLeft, OutletEdgeRight)
	}

	if o.OutletCount < 1 || o.OutletCount > 12 {
		return o, fmt.Errorf("outlet count must be from 1 to 12")
	}
	if o.ChannelStep < 1 || o.ChannelStep > 4 {
		return o, fmt.Errorf("channel step must be from 1 to 4")
	}
	if o.ChannelThreshold < 1 || o.ChannelThreshold > 1000 {
		return o, fmt.Errorf("channel threshold must be from 1 to 1000")
	}
	if !isFinite(o.Roughness) || o.Roughness < 0 || o.Roughness > 1 {
		return o, fmt.Errorf("roughness must be between 0 and 1")
	}
	if o.MaxLines < 1 || o.MaxLines > 3 {
		return o, fmt.Errorf("maximum line count must be from 1 to 3")
	}
	if o.AccentRivers < 0 || o.AccentRivers > 12 {
		return o, fmt.Errorf("accent river count must be from 0 to 12")
	}

	// The widest bundle must fit inside the components at the confluences, and
	// it must leave a visible gap to a channel on the nearest parallel lattice
	// line, which is ChannelStep lines away.
	bundleWidth := float64(o.MaxLines-1)*o.TraceSpacing + o.TraceStrokeWidth
	if bundleWidth/2 >= confluenceRadiusScale*o.Pitch*sqrt3/2 {
		return o, fmt.Errorf("a bundle of %d traces is too wide for the components at pitch %g; reduce the trace spacing or the maximum line count, or increase the pitch", o.MaxLines, o.Pitch)
	}
	if err := o.CheckPads(); err != nil {
		return o, err
	}
	return o, nil
}

func isFinite(value float64) bool {
	return !math.IsNaN(value) && !math.IsInf(value, 0)
}
