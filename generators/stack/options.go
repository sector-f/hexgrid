// Package stack generates an exploded view of a machine on a hexagonal lattice:
// circuit layers that float above each other, with chips on them and vertical
// links between them. Traces along the three lattice directions draw the edges of
// the layers, as in an isometric drawing. Nothing is filled in: a layer hides what
// is behind it because the generator leaves those parts out.
package stack

import (
	"fmt"

	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/generators/genopts"
)

const (
	// StructureAuto lets the seed choose one of the other structures.
	StructureAuto = "auto"
	// StructureTower is a tower of layers that lie straight above each other.
	StructureTower = "tower"
	// StructureTiles is a tower in which every other layer is split into four
	// tiles that move apart.
	StructureTiles = "tiles"
	// StructureStairs moves each layer to the side of the layer below it.
	StructureStairs = "stairs"
	// StructurePyramid makes each layer smaller than the layer below it.
	StructurePyramid = "pyramid"
	// StructurePair puts two smaller stacks side by side on one large layer.
	StructurePair = "pair"
	// StructureSlabs crosses long, narrow layers.
	StructureSlabs = "slabs"
)

// structures lists the structures that StructureAuto chooses from.
var structures = []string{StructureTower, StructureTiles, StructureStairs, StructurePyramid, StructurePair, StructureSlabs}

const (
	// maxWeight is the largest weight of a kind of layer. The limit keeps the sum
	// of the weights from overflowing.
	maxWeight = 1000
	// maxLayerCount is the largest number of layers.
	maxLayerCount = 12
	// maxLinkCount is the largest number of links above each plate.
	maxLinkCount = 100
)

// Options contains the settings used to generate a stack. All dimensions are
// expressed in inches.
type Options struct {
	// Canvas holds the canvas size, the hexagon orientation, and the background.
	// The orientation must be "flat", because only then do lattice lines run
	// vertically.
	genopts.Canvas
	// Palette holds the colors and their glow settings. BaseColor draws the
	// layers, and AccentColor draws the links, the processors, and the hottest
	// parts. A darker shade of BaseColor draws the fine details.
	genopts.Palette
	// Lattice holds the pitch and the sizes of the components and traces. The
	// sizes of the components scale with the pitch. The generator draws no bundles
	// and no terminal pads, so TraceSpacing, NodeRadius, and TerminalStyle have no
	// effect.
	genopts.Lattice
	// BackgroundGrid controls the background hexagon grid.
	genopts.BackgroundGrid
	// FrameOptions holds the frame around the design and the wear of the print.
	genopts.FrameOptions

	// Structure is one of the Structure constants.
	Structure string
	// LayerCount is the number of layers, from 2 to 12. The generator draws fewer
	// if they do not fit on the canvas.
	LayerCount int
	// LinkCount is the number of vertical links that the generator tries to draw
	// from each layer, or from each tile of a layer, to the one above. It must be
	// from 0 to 100.
	LinkCount int

	// The weights set how often each kind of layer appears, relative to the
	// others. The kinds take turns, so a kind repeats only after the others have
	// appeared. Each weight must be from 0 to 1000, and at least one must be
	// positive.
	//
	// ProcessorWeight is for a chip in the middle that traces fan out from.
	ProcessorWeight int
	// MemoryWeight is for rows of long, narrow blocks.
	MemoryWeight int
	// BlockWeight is for blocks of many sizes.
	BlockWeight int
	// HeatWeight is for a flat halftone with hot spots.
	HeatWeight int
	// RibbonWeight is for flat ribbons of traces that turn a corner.
	RibbonWeight int
	// MeshWeight is for a flat grid of connected components.
	MeshWeight int
	// RoutingWeight is for flat, winding traces.
	RoutingWeight int

	// Light sets how bright the parts of the stack are in the output of
	// hexgrid.RenderLight. It has no effect on the output of hexgrid.Render. The
	// zero Light means DefaultLight. Normalization replaces DefaultLight with the
	// zero Light, and JSON leaves that out, so the metadata of an SVG with the
	// default light does not change.
	Light Light `json:",omitzero"`

	// Seed makes generation reproducible. If it is nil, the generator chooses a
	// new seed for each generation.
	Seed *int64
}

// DefaultOptions returns the default settings for SVG generation.
func DefaultOptions() Options {
	return Options{
		Canvas: genopts.Canvas{
			Width:       8,
			Height:      12,
			Orientation: "flat",
			Background:  "none",
		},
		Palette: genopts.Palette{
			BaseColor:            "#7B5CF0",
			AccentColor:          "#2FD6A3",
			BaseGlowBlurRadius:   0.02,
			BaseGlowOpacity:      0.4,
			BaseGlowStyle:        hexgrid.GlowStyleSoft,
			AccentGlowBlurRadius: 0.04,
			AccentGlowOpacity:    0.6,
			AccentGlowStyle:      hexgrid.GlowStyleSoft,
		},
		Lattice: genopts.Lattice{
			Pitch:                       0.1,
			ComponentStrokeWidth:        0.012,
			ComponentMiddleHexagonScale: 0.60,
			ComponentInnerHexagonScale:  0.34,
			TraceStrokeWidth:            0.013,
			TraceSpacing:                0.02,
			NodeRadius:                  0.012,
			TerminalStyle:               hexgrid.TerminalStyleHollow,
		},
		BackgroundGrid: genopts.BackgroundGrid{
			GridStrokeWidth: 0.003,
			GridScale:       0.92,
			TileOptions:     genopts.DefaultTileOptions(),
		},
		Structure:       StructureAuto,
		LayerCount:      5,
		LinkCount:       7,
		ProcessorWeight: 2,
		MemoryWeight:    2,
		BlockWeight:     3,
		HeatWeight:      2,
		RibbonWeight:    2,
		MeshWeight:      2,
		RoutingWeight:   2,
		Light:           DefaultLight(),
	}
}

// Validate reports whether the options are acceptable. It returns nil, or the
// error that Generate would return before it starts to lay out the stack.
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
		return o, fmt.Errorf("a stack needs the flat orientation, because its links follow vertical lattice lines")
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

	known := o.Structure == StructureAuto
	for _, s := range structures {
		known = known || o.Structure == s
	}
	if !known {
		return o, fmt.Errorf("structure must be %q, %q, %q, %q, %q, %q, or %q", StructureAuto,
			StructureTower, StructureTiles, StructureStairs, StructurePyramid, StructurePair, StructureSlabs)
	}
	if o.LayerCount < 2 || o.LayerCount > maxLayerCount {
		return o, fmt.Errorf("layer count must be between 2 and %d", maxLayerCount)
	}
	if o.LinkCount < 0 || o.LinkCount > maxLinkCount {
		return o, fmt.Errorf("link count must be between 0 and %d", maxLinkCount)
	}
	total := 0
	for _, weight := range o.weights() {
		if weight < 0 || weight > maxWeight {
			return o, fmt.Errorf("layer weights must be between 0 and %d", maxWeight)
		}
		total += weight
	}
	if total == 0 {
		return o, fmt.Errorf("at least one layer weight must be positive")
	}

	if o.Light, err = o.Light.normalize(); err != nil {
		return o, err
	}

	// Every trace ends at a component, and the corners are the smallest ones.
	if o.TraceStrokeWidth/2 >= cornerScale*o.Pitch*sqrt3/2 {
		return o, fmt.Errorf("the traces are too wide for pitch %g; reduce the trace width or increase the pitch", o.Pitch)
	}
	return o, nil
}

// weights returns the weight of each kind of plate, in the order of the kind
// constants.
func (o Options) weights() [kindCount]int {
	return [kindCount]int{
		processor: o.ProcessorWeight,
		memory:    o.MemoryWeight,
		blocks:    o.BlockWeight,
		heat:      o.HeatWeight,
		ribbons:   o.RibbonWeight,
		mesh:      o.MeshWeight,
		routing:   o.RoutingWeight,
	}
}
