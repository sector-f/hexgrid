// Package core generates a processor core on a hexagonal lattice, with a dense
// pattern inside it and a tangle of wires around it. The wires leave the pins of
// the core and run around it in rings before they turn outward.
package core

import (
	"fmt"
	"slices"
	"strings"

	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/generators/genopts"
)

// Auto lets the seed choose the layout, the shape, the fill, or the rim.
const Auto = "auto"

// The layouts.
const (
	// LayoutEmblem puts the core in the middle of the canvas. All wires end at pads,
	// which form a larger shape around the core.
	LayoutEmblem = "emblem"
	// LayoutPage puts the core anywhere on the canvas, and the wires cover the rest
	// of the canvas and run off its edges.
	LayoutPage = "page"
)

// The shapes of the core.
const (
	ShapeHexagon  = "hexagon"
	ShapeTriangle = "triangle"
	ShapeBar      = "bar"
	ShapeDiamond  = "diamond"
	// ShapeRow is two or three hexagons in a row.
	ShapeRow = "row"
	// ShapeTriad is three hexagons around a point.
	ShapeTriad = "triad"
	// ShapeFlower is a hexagon with six others around it.
	ShapeFlower = "flower"
	// ShapeSplit is a hexagon that gaps divide into three or six parts.
	ShapeSplit = "split"
)

// The patterns inside the core.
const (
	// FillHalftone is a field of dots of different sizes.
	FillHalftone = "halftone"
	// FillHoneycomb is a field of outlined cells, some of which are filled.
	FillHoneycomb = "honeycomb"
	// FillParts is a field of larger components.
	FillParts = "parts"
	// FillRings is rings of dots that follow the outline.
	FillRings = "rings"
	// FillSectors divides the core into sectors with stripes.
	FillSectors = "sectors"
	// FillNested is lines inside each other that follow the outline.
	FillNested = "nested"
	// FillMeters is rows of dots that are filled to different levels.
	FillMeters = "meters"
)

// The rims around an emblem.
const (
	RimNone = "none"
	// RimLine is one or two lines.
	RimLine = "line"
	// RimDots is a row of dots.
	RimDots = "dots"
)

// The values that Auto chooses from.
var (
	layouts = []string{LayoutEmblem, LayoutPage}
	shapes  = []string{ShapeHexagon, ShapeTriangle, ShapeBar, ShapeDiamond, ShapeRow, ShapeTriad, ShapeFlower, ShapeSplit}
	fills   = []string{FillHalftone, FillHoneycomb, FillParts, FillRings, FillSectors, FillNested, FillMeters}
	rims    = []string{RimNone, RimLine, RimDots}
)

const (
	minWireSpacingLimit, maxWireSpacingLimit = 2, 12
	// minCoreShare and maxCoreShare bound the sizes of the core.
	minCoreShare, maxCoreShare = 0.1, 0.8
)

// Options contains the settings used to generate a core. All dimensions are
// expressed in inches, except that the distances between the wires are numbers of
// lattice steps.
type Options struct {
	// Canvas holds the canvas size, the hexagon orientation, and the background.
	genopts.Canvas
	// Palette holds the colors and their glow settings. BaseColor draws the wires
	// and most of the core, and AccentColor draws the wires that carry a signal and
	// the brightest parts of the core. A darker shade of BaseColor draws the rest.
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

	// Layout is Auto or one of the Layout constants.
	Layout string
	// Shape is Auto or one of the Shape constants.
	Shape string
	// Fill is Auto or one of the Fill constants. With Auto, the parts of a core can
	// have different patterns.
	Fill string
	// Rim is Auto or one of the Rim constants. A page has no rim.
	Rim string
	// Symmetry is how often the wiring repeats around the core: 1, 2, 3, or 6. With
	// 0, the seed chooses. If the shape does not repeat that often, the generator
	// uses the largest number that fits.
	Symmetry int
	// MinCoreSize and MaxCoreSize set the range of the size of the core, as a share
	// of the size of the emblem, or of the shorter side of a page, from 0.1 to 0.8.
	MinCoreSize, MaxCoreSize float64
	// MinWireSpacing and MaxWireSpacing set the range of the distance between
	// neighboring pins of the core, from 2 to 12 steps.
	MinWireSpacing, MaxWireSpacing int
	// Tangle sets how far the wires run around the core, from 0 to 1. The generator
	// uses less if there is no room for all wires.
	Tangle float64
	// AccentShare is the approximate share of the wires that have the accent color,
	// from 0 to 1.
	AccentShare float64

	// Light sets how bright the parts of the core are in the output of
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
			Width:       10,
			Height:      10,
			Orientation: "pointy",
			Background:  "none",
		},
		Palette: genopts.Palette{
			BaseColor:            "#1FA7C9",
			AccentColor:          "#FF6B2C",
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
		Layout:         Auto,
		Shape:          Auto,
		Fill:           Auto,
		Rim:            Auto,
		MinCoreSize:    0.28,
		MaxCoreSize:    0.48,
		MinWireSpacing: 2,
		MaxWireSpacing: 4,
		Tangle:         0.5,
		AccentShare:    0.25,
		Light:          DefaultLight(),
	}
}

// Validate reports whether the options are acceptable. It returns nil, or the
// error that Generate would return before it starts to lay out the core.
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
		{"layout", o.Layout, layouts},
		{"shape", o.Shape, shapes},
		{"fill", o.Fill, fills},
		{"rim", o.Rim, rims},
	} {
		if item.value != Auto && !slices.Contains(item.known, item.value) {
			return o, fmt.Errorf("%s must be %s, or one of %s", item.name, Auto, strings.Join(item.known, ", "))
		}
	}
	switch o.Symmetry {
	case 0, 1, 2, 3, 6:
	default:
		return o, fmt.Errorf("symmetry must be 0, 1, 2, 3, or 6")
	}
	if o.MinWireSpacing < minWireSpacingLimit || o.MinWireSpacing > o.MaxWireSpacing || o.MaxWireSpacing > maxWireSpacingLimit {
		return o, fmt.Errorf("wire spacings must satisfy %d <= minimum <= maximum <= %d", minWireSpacingLimit, maxWireSpacingLimit)
	}
	// The negated comparisons also reject NaN.
	if !(minCoreShare <= o.MinCoreSize && o.MinCoreSize <= o.MaxCoreSize && o.MaxCoreSize <= maxCoreShare) {
		return o, fmt.Errorf("core sizes must satisfy %g <= minimum <= maximum <= %g", minCoreShare, maxCoreShare)
	}
	if !(0 <= o.Tangle && o.Tangle <= 1) {
		return o, fmt.Errorf("tangle must be between 0 and 1")
	}
	if !(0 <= o.AccentShare && o.AccentShare <= 1) {
		return o, fmt.Errorf("accent share must be between 0 and 1")
	}

	if o.Light, err = o.Light.normalize(); err != nil {
		return o, err
	}

	if o.TraceStrokeWidth/2 >= endSize*o.Pitch*sqrt3/2 {
		return o, fmt.Errorf("the traces are too wide for pitch %g; reduce the trace width or increase the pitch", o.Pitch)
	}
	return o, nil
}
