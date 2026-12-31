// Package void generates a circuit board whose traces come in from the edges of the
// canvas and stop around an empty area, or start there. Something is in that area, or nothing is.
package void

import (
	"errors"
	"fmt"
	"math"

	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/generators/genopts"
)

// The kinds of things that can be in the void.
const (
	// KindAuto lets the seed choose the kind.
	KindAuto = "auto"
	// KindEclipse is a dark disc with a crescent of thin arcs around it.
	KindEclipse = "eclipse"
	// KindRift is a long tear between two bundles of traces.
	KindRift = "rift"
	// KindNothing is an empty area. Only the ends of the traces show its shape.
	KindNothing = "nothing"
	// KindFull is a board without a void. The seed never chooses it.
	KindFull = "full"
)

// The shapes of the empty area of KindNothing.
const (
	// ShapeAuto lets the seed choose the shape.
	ShapeAuto = "auto"
	// ShapeRectangle is a tall slab, or a wide one if the canvas is wider than it is tall.
	ShapeRectangle = "rectangle"
	ShapeSquare    = "square"
	ShapeCircle    = "circle"
	ShapeHexagon   = "hexagon"
	ShapeTriangle  = "triangle"
)

// The ways in which the traces end at the empty area of KindNothing.
const (
	// EndingStop ends every trace at a pad before it reaches the area.
	EndingStop = "stop"
	// EndingCut lets the traces run through the area and erases what is inside.
	EndingCut = "cut"
)

// The places where the void can be.
const (
	// PositionAuto lets the seed choose between the middle and the two sides that are
	// farthest apart.
	PositionAuto   = "auto"
	PositionCenter = "center"
	PositionLeft   = "left"
	PositionRight  = "right"
	PositionTop    = "top"
	PositionBottom = "bottom"
)

// The places from which the traces come.
const (
	// FromEdges lets the traces come from all edges and end around the void.
	FromEdges = "edges"
	// FromVoid lets the traces start at the void and end all over the canvas.
	FromVoid = "void"
	// With the other constants, the traces run across the canvas from one edge or corner, and the
	// void breaks the ones in its way.
	FromTop         = "top"
	FromBottom      = "bottom"
	FromLeft        = "left"
	FromRight       = "right"
	FromTopLeft     = "top-left"
	FromTopRight    = "top-right"
	FromBottomLeft  = "bottom-left"
	FromBottomRight = "bottom-right"
)

// The places from which Drain measures its distance.
const (
	// DrainFromVoid takes the power from the traces that come close to the void.
	DrainFromVoid = "void"
	// DrainFromEdge takes the power from the traces that have come far from where they start.
	DrainFromEdge = "edge"
)

const (
	// MaxBreaches is the largest number of breaches, one for each direction of the lattice.
	MaxBreaches = 6
)

// Options contains the settings used to generate a void. All dimensions are expressed in
// inches, unless a field says otherwise.
type Options struct {
	// Canvas holds the canvas size, the hexagon orientation, and the background.
	genopts.Canvas
	// Palette holds the two colors and their glow settings. BaseColor draws the
	// traces, and AccentColor draws the thing in the void. The traces near the void
	// turn from BaseColor to AccentColor.
	genopts.Palette
	// Lattice holds the pitch and the sizes of the components and traces.
	// TraceSpacing is the distance between the traces of a bundle. The sizes of the
	// pads scale with the pitch. The drawing has no terminal pads of the shared kind
	// and no double or triple components, so NodeRadius, TerminalStyle, and the scales
	// of the inner hexagons have no effect.
	genopts.Lattice
	// BackgroundGrid controls the background hexagon grid.
	genopts.BackgroundGrid
	// FrameOptions holds the frame around the design and the wear of the print.
	genopts.FrameOptions

	// Kind is one of the Kind constants.
	Kind string
	// Shape is one of the Shape constants. Only KindNothing uses it.
	Shape string
	// Ending is one of the Ending constants. Only KindNothing uses it.
	Ending string
	// From is one of the From constants.
	From string
	// Sides adds traces from the edges beside From. They fill the part of the canvas that is far
	// from it, and with DrainFromEdge, they have no power. FromEdges ignores Sides.
	Sides bool
	// Fill is how full the board is with FromVoid, from 0 to 1. At 0, it has only the traces that
	// start at the void. Higher values add more and more traces that branch off from the others. The
	// other From constants ignore Fill.
	Fill float64
	// Breaches is the number of bundles that have reached the eclipse, from 0 to 6. Only
	// KindEclipse uses it. FromVoid ignores it.
	Breaches int
	// Position is one of the Position constants.
	Position string
	// Size is about how much of the shorter side of the canvas the void spans, greater
	// than 0 and at most 1. The seed makes it up to a tenth larger or smaller. A rift
	// always spans most of the canvas, and Size sets how wide it opens.
	Size float64
	// Moat is the distance between the traces and the thing in the void, in steps of the
	// lattice. If it is 0, the generator chooses a distance that suits the kind.
	// KindNothing ignores it if the traces have a direction or if they are cut off, because they
	// then end at the edge of the shape. FromVoid ignores it for every kind.
	Moat int
	// Spill is how far the accent color reaches into the traces, in steps of the lattice.
	// At 0, all traces have the base color, except for those of a breach.
	Spill float64
	// Drain is about how far from the void, or from the edge, the traces lose their power, in
	// steps of the lattice. They turn to the accent color and then go dark, except for those of
	// a breach. At 0, all traces keep their power.
	Drain float64 `json:",omitzero"`
	// DrainFrom is one of the DrainFrom constants. With DrainFromVoid, Spill has no effect on a
	// picture with a Drain. FromVoid ignores DrainFrom: the traces then lose their power about Drain
	// steps away from the void.
	DrainFrom string
	// DeadColor is the color of the traces without power, which are faint. If it is empty, they
	// have the base color.
	DeadColor string
	// PadSpacing is the smallest distance between two pads, in steps of the lattice.
	PadSpacing int
	// MaxBundle is the largest number of traces that run side by side. The bundles of a
	// breach can have a few more.
	MaxBundle int
	// Wander is how much the traces wander from the straightest way, 0 or greater.
	Wander float64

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
			BaseColor:            "#6468C8",
			AccentColor:          "#FFC070",
			BaseGlowBlurRadius:   0.02,
			BaseGlowOpacity:      0.4,
			BaseGlowStyle:        hexgrid.GlowStyleSoft,
			AccentGlowBlurRadius: 0.05,
			AccentGlowOpacity:    0.6,
			AccentGlowStyle:      hexgrid.GlowStyleSoft,
		},
		Lattice: genopts.Lattice{
			Pitch:                       0.085,
			ComponentStrokeWidth:        0.009,
			ComponentMiddleHexagonScale: 0.60,
			ComponentInnerHexagonScale:  0.34,
			TraceStrokeWidth:            0.008,
			TraceSpacing:                0.017,
			NodeRadius:                  0.007,
			TerminalStyle:               hexgrid.TerminalStyleHollow,
		},
		BackgroundGrid: genopts.BackgroundGrid{
			GridStrokeWidth: 0.003,
			GridScale:       0.92,
			TileOptions:     genopts.DefaultTileOptions(),
		},
		Kind:       KindEclipse,
		Shape:      ShapeRectangle,
		Ending:     EndingStop,
		From:       FromEdges,
		Sides:      true,
		Fill:       1,
		Position:   PositionAuto,
		Size:       0.46,
		Spill:      7,
		DrainFrom:  DrainFromVoid,
		PadSpacing: 3,
		MaxBundle:  14,
		Wander:     0.35,
		Light:      DefaultLight(),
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

	switch o.Kind {
	case KindAuto, KindEclipse, KindRift, KindNothing, KindFull:
	default:
		return o, fmt.Errorf("kind must be %s, %s, %s, %s, or %s", KindAuto, KindEclipse, KindRift, KindNothing, KindFull)
	}
	switch o.From {
	case FromEdges, FromVoid, FromTop, FromBottom, FromLeft, FromRight, FromTopLeft, FromTopRight, FromBottomLeft, FromBottomRight:
	default:
		return o, fmt.Errorf("from must be %s, %s, %s, %s, %s, %s, %s, %s, %s, or %s", FromEdges, FromVoid, FromTop, FromBottom, FromLeft, FromRight, FromTopLeft, FromTopRight, FromBottomLeft, FromBottomRight)
	}
	if o.From == FromVoid && o.Kind == KindFull {
		return o, fmt.Errorf("the traces cannot come from the void if there is none; choose another kind than %s, or another place for the traces to come from", KindFull)
	}
	if !(o.Fill >= 0 && o.Fill <= 1) {
		return o, errors.New("fill must be between 0 and 1")
	}
	switch o.DrainFrom {
	case DrainFromVoid, DrainFromEdge:
	default:
		return o, fmt.Errorf("drain from must be %s or %s", DrainFromVoid, DrainFromEdge)
	}
	switch o.Shape {
	case ShapeAuto, ShapeRectangle, ShapeSquare, ShapeCircle, ShapeHexagon, ShapeTriangle:
	default:
		return o, fmt.Errorf("shape must be %s, %s, %s, %s, %s, or %s", ShapeAuto, ShapeRectangle, ShapeSquare, ShapeCircle, ShapeHexagon, ShapeTriangle)
	}
	switch o.Ending {
	case EndingStop, EndingCut:
	default:
		return o, fmt.Errorf("ending must be %s or %s", EndingStop, EndingCut)
	}
	switch o.Position {
	case PositionAuto, PositionCenter, PositionLeft, PositionRight, PositionTop, PositionBottom:
	default:
		return o, fmt.Errorf("position must be %s, %s, %s, %s, %s, or %s", PositionAuto, PositionCenter, PositionLeft, PositionRight, PositionTop, PositionBottom)
	}
	if o.Breaches < 0 || o.Breaches > MaxBreaches {
		return o, fmt.Errorf("breaches must be between 0 and %d", MaxBreaches)
	}
	// The negated comparisons also reject NaN.
	if !(o.Size > 0 && o.Size <= 1) {
		return o, fmt.Errorf("size must be greater than 0 and at most 1")
	}
	if o.Moat < 0 {
		return o, fmt.Errorf("moat must be 0 or greater")
	}
	if !(o.Spill >= 0) || math.IsInf(o.Spill, 0) {
		return o, fmt.Errorf("spill must be finite and 0 or greater")
	}
	if !(o.Drain >= 0) || math.IsInf(o.Drain, 0) {
		return o, fmt.Errorf("drain must be finite and 0 or greater")
	}
	if o.PadSpacing < 2 {
		return o, errors.New("pad spacing must be at least 2")
	}
	if o.MaxBundle < 1 {
		return o, errors.New("largest bundle must be at least 1")
	}
	if !(o.Wander >= 0) || math.IsInf(o.Wander, 0) {
		return o, fmt.Errorf("wander must be finite and 0 or greater")
	}
	if o.TraceSpacing <= o.TraceStrokeWidth {
		return o, fmt.Errorf("the traces of a bundle would merge; make the trace spacing larger than the trace stroke width")
	}
	// The traces have mixtures of the colors, so all colors must be known.
	if _, err := newInks(o); err != nil {
		return o, err
	}
	if o.Light, err = o.Light.normalize(); err != nil {
		return o, err
	}
	return o, nil
}
