package hexgrid

import (
	"cmp"
	"errors"
	"fmt"
	"math"
	"regexp"
	"slices"

	"github.com/sector-f/hexgrid/geometry"
	"github.com/sector-f/hexgrid/internal/gridgeom"
)

const (
	sqrt3 = 1.7320508075688772935
	// epsilon absorbs the rounding errors of comparisons between lengths.
	epsilon = 1e-9
)

// colorPattern matches the color strings that isValidColor accepts.
var colorPattern = regexp.MustCompile(`^(#[0-9a-fA-F]{3}([0-9a-fA-F]{3})?|[A-Za-z]{1,32})$`)

func sub(a, b geometry.Point) geometry.Point { return geometry.Point{X: a.X - b.X, Y: a.Y - b.Y} }
func isFinite(value float64) bool            { return !math.IsNaN(value) && !math.IsInf(value, 0) }

// layerNamePattern matches the names that a Layer may have. The renderer uses
// the name as a prefix of SVG IDs.
var layerNamePattern = regexp.MustCompile(`^[a-z][a-z0-9-]*$`)

const (
	// DefaultGlowBlurRadius is a useful value for Layer.GlowBlurRadius, in inches.
	DefaultGlowBlurRadius = 0.05
	// DefaultGlowOpacity is a useful value for Layer.GlowOpacity.
	DefaultGlowOpacity = 0.55
)

// These constants are the values of Layer.GlowStyle.
const (
	// GlowStyleSoft draws the layer in its own color, with a blurred copy
	// behind it.
	GlowStyleSoft = geometry.GlowStyleSoft
	// GlowStyleLaser draws every line with a white core, an edge in the
	// layer's color, and a halo. The white core needs a dark background.
	GlowStyleLaser = geometry.GlowStyleLaser
	// GlowStyleCrisp is GlowStyleLaser without the halo. It uses no blur, so
	// GlowBlurRadius and GlowOpacity have no effect.
	GlowStyleCrisp = geometry.GlowStyleCrisp
)

// Layer is one set of components, traces, and labels that Render draws with its
// own color and glow settings. Render validates each layer on its own, so a trace
// that hides its terminal must end at a component of the same layer, and a label
// request must name a component of the same layer. The other styling comes from
// the Scene's Options. Traces of different layers that share a side of a
// component form one bundle, as described for GridTrace.
type Layer struct {
	// Name identifies the layer and prefixes its SVG IDs. It must start with a
	// lowercase letter, contain only lowercase letters, digits, and hyphens, and be
	// unique within the Scene.
	Name string
	// Color is the color of the layer's components, traces, and terminal pads.
	// If Color is empty, the layer uses Options.Color.
	Color string
	// GlowEnabled adds a neon glow to this layer. If GlowEnabled is true,
	// GlowBlurRadius and GlowOpacity must be greater than zero.
	GlowEnabled bool
	// GlowStyle selects how the glow looks. It is one of the GlowStyle
	// constants. If it is empty, the glow is soft.
	GlowStyle string
	// GlowBlurRadius is the Gaussian blur standard deviation, in inches.
	GlowBlurRadius float64
	// GlowOpacity controls the opacity of the blurred glow (0-1).
	GlowOpacity float64
	Components  []GridComponent
	Traces      []GridTrace
	// FreeTraces and FreeComponents hold parts that do not follow the lattice, such
	// as arcs. Render draws the free traces above Traces, and the free components
	// above Components.
	FreeTraces     []FreeTrace
	FreeComponents []FreeComponent
	// Labels asks Render to place labels beside or inside the layer's components.
	Labels []GridLabelRequest
}

// GridLabelCandidate is one alternative text value for a label. Candidates are
// tried in order until one can be placed without colliding with the scene. SideOrder
// lists the component's sides, numbered 0 to 5, in the order in which to try them.
// If SideOrder is empty, the sides are tried in numeric order.
type GridLabelCandidate struct {
	Text      string
	SideOrder []int
}

// GridLabelRequest asks the renderer to place a label relative to a component of
// the layer that holds the request. Candidates are tried in order, and each
// candidate specifies its own side order. Numbered appends a per-text 1-based
// count, incremented only after successful placement. All layers share the count
// for each text. InsideFallback permits a centered label after all external
// candidates fail. Inside permits only a centered label, and it ignores the
// candidates' side orders. Distances are measured in inches.
type GridLabelRequest struct {
	Component      GridPosition
	Candidates     []GridLabelCandidate
	Numbered       bool
	InsideFallback bool
	Inside         bool
	Gap            float64
	Padding        float64
	ObjectGap      float64
}

// GridComponent places a component on one lattice cell. RadiusScale multiplies
// Options.ComponentRadius; a zero value means 1 (the configured base radius).
//
// If Hidden is true, Render does not draw the component, but the traces of the
// same layer can still start and end at it, and Render clips them at its
// outline. A hidden component lets a layer connect traces to a component that
// another layer draws, so that only one layer draws each component and its
// glow. If a lower layer draws the component, the trace would cover that
// layer's wall, so Render stops the trace flush with the outside of the wall
// instead. A label request cannot name a hidden component.
type GridComponent struct {
	Position    GridPosition
	Style       ComponentStyle
	RadiusScale float64
	Hidden      bool
	// Dimming is how much of its light the component lacks, from 0 for a fully
	// lit component to 1 for a dark one. The labels of the component have the
	// same dimming. Only RenderLight uses it.
	Dimming float64
}

// GridTrace describes a bundle that starts at Start and follows a sequence of
// straight grid-axis segments. Path contains one or more waypoints after Start;
// intermediate cells may be omitted when a segment continues along a single grid
// axis. Start and the final position may each identify a component of the trace's
// layer or a free cell, which holds no component of that layer. Render clips each
// track at the outer boundary of a component at the trace's start, and it draws a
// terminal pad at a free start. Render also draws a terminal pad at the trace's
// end, unless HideTerminal is true. HideTerminal requires the final position to
// contain a component, and Render then clips each track at that component's outer
// boundary instead of drawing a terminal pad. HideTerminal does not affect the
// start of the trace. If the component at the final position is filled, Render
// clips the tracks at its boundary whatever the value of HideTerminal, because the
// fill would cover a terminal pad.
//
// A trace whose final position equals Start, at a free cell, is a closed loop.
// HideTerminal must be true for a closed loop, and Render returns an error if it
// is false. Render draws each line of a closed loop without terminal pads, and
// it joins the line's last segment to its first segment at the start cell in
// the same way as it joins two segments at any other turn. The last segment of
// the loop must not point in the direction exactly opposite to the first
// segment. A closed loop has no bundle at its start cell, and it stays centered
// on the lattice line there. Render therefore returns an error if another trace
// starts or ends at that free cell. Render also returns an error if the loop
// joins a bundle where it passes the free end of another trace, and the loop
// shares every cell between that bundle and its start cell with the other trace,
// so that the loop has no room to move back to the center. A trace that starts
// and ends at the same component is not a closed loop, because it leaves the
// component and enters it again.
//
// Several traces, including traces of different layers, can leave or enter the
// same side of a component. Their lines then form one bundle that is centered on
// that side. The renderer orders the traces within the bundle by where they go:
// where two traces separate, the trace that turns further left takes the lines on
// the left. A trace that ends at a free terminal before it separates from the
// others counts as continuing straight ahead, and traces that never separate keep
// the order in which the scene lists them. Traces that start or end at the same
// free cell, and that leave or enter it in the same direction, also form a bundle,
// so that their lines and terminal pads stay apart. A trace's position in the
// bundle at its start can differ from its position in the bundle at its end. The
// trace moves between the two positions at a turn if it can, or with a short jog
// along a neighboring grid axis if it cannot. Render returns an error if the trace
// has no room to move because it shares every cell of its path with other traces
// of those bundles. If one end of a trace is a free cell that no other trace
// shares, the trace has no bundle at that end, so it keeps its position from the
// bundle at its other end.
//
// A trace can pass through a free cell where another trace starts or ends, in
// the direction in which the other trace leaves or enters that cell. If the two
// traces do not already share a bundle, the passing trace joins the bundle at
// that cell, so that it runs beside the other trace instead of on top of it.
// After the other trace ends, or before it starts, the passing trace moves back
// to its own position at a turn or with a jog, so that it still reaches the
// center of its destination. If the other trace leaves or enters the free cell
// along a different grid axis, such as at a turn of the passing trace, the
// passing trace moves aside at that cell, away from the other trace, so that it
// clears the other trace's terminal pads. The passing trace stays where it is if
// free ends lie on both of its sides at the same cell.
type GridTrace struct {
	Start        GridPosition
	Path         []GridPosition
	Lines        int
	HideTerminal bool
	// Dimming is how much of its light the trace lacks, from 0 for a fully lit
	// trace to 1 for a dark one. The terminal pads of the trace have the same
	// dimming. Only RenderLight uses it.
	Dimming float64
}

// FreeTrace is a single line that does not have to follow the lattice. Render draws
// it exactly through its points, without terminal pads. It does not join bundles,
// and it does not stop at components.
type FreeTrace struct {
	// Points holds two or more points. Their coordinates are multiples of
	// Options.Grid.Pitch, measured from the center of the canvas, where X grows to
	// the right and Y grows downward.
	Points []geometry.Point
	// Color is the color of the trace. If it is empty, the trace has the color of
	// its layer.
	Color string
	// Stops holds the colors along the trace, in the order of their offsets, for a
	// trace whose color changes along the way. A trace with Stops must not have a
	// Color.
	Stops []geometry.ColorStop
	// WidthScale multiplies Options.TraceStrokeWidth. A zero value means 1.
	WidthScale float64
	// Dimming is like GridTrace.Dimming.
	Dimming float64
}

// FreeComponent is a component whose center does not have to be a cell of the
// lattice. Traces do not stop at it, and it cannot have a label.
type FreeComponent struct {
	// Center has the same units as the points of a FreeTrace.
	Center geometry.Point
	Style  ComponentStyle
	// RadiusScale is like GridComponent.RadiusScale.
	RadiusScale float64
	// Color is the color of the component. If it is empty, the component has the
	// color of its layer.
	Color string
	// Dimming is like GridComponent.Dimming.
	Dimming float64
}

// Options contains the physical dimensions and styling used to turn a grid layout
// into SVG geometry. All distances are in inches, except the scale factors, which
// are unitless. ComponentRadius is the outer radius for a component before applying
// a GridComponent's optional RadiusScale.
type Options struct {
	Width, Height float64
	Orientation   string
	// Color is the default color of the layers, the background grid, and the
	// labels. It must not be empty.
	Color string
	// GridColor is the color of the background grid. If GridColor is empty, the
	// grid uses Color.
	GridColor  string
	Background string
	// Outline is the area that the design fills: a trapezoid that spans the
	// full height of the canvas and is centered horizontally. Its zero value
	// is the whole canvas. If the outline is narrower than the canvas, Render
	// fills only the outline with Background, it clips the grid and the layers
	// to the outline, and it places labels only inside the outline.
	Outline geometry.Outline

	Grid geometry.Grid
	// Tiles fills the cells of the grid with tiles, behind the lines of the
	// grid. Its zero value draws no tiles.
	Tiles geometry.Tiles

	ComponentRadius             float64
	ComponentStrokeWidth        float64
	ComponentMiddleHexagonScale float64
	ComponentInnerHexagonScale  float64
	TraceStrokeWidth            float64
	// TraceSpacing is the perpendicular centerline distance between bundle lines.
	TraceSpacing float64
	// NodeRadius is the radius of each terminal pad, which marks an end of a
	// trace that does not stop at a component's outline.
	NodeRadius float64
	// TerminalStyle selects how the terminal pads look. It is one of the
	// TerminalStyle constants. If it is empty, the pads are hollow.
	TerminalStyle string

	// LabelColor is the color of every label. If LabelColor is empty, each
	// layer draws its labels in the layer's color.
	LabelColor      string
	LabelFontFamily string
	// LabelFontSize is the label font size in physical points (1/72 inch).
	// DefaultOptions sets it to 8.
	LabelFontSize float64
}

// These constants are the values of Options.TerminalStyle.
const (
	// TerminalStyleHollow draws each terminal pad as a ring. A pad whose radius
	// is at most half the trace stroke width has no room for a hole, so it
	// looks solid.
	TerminalStyleHollow = "hollow"
	// TerminalStyleSolid draws each terminal pad as a filled disc that is as
	// large as the ring.
	TerminalStyleSolid = "solid"
	// TerminalStyleNone draws no terminal pads. The traces run to the points
	// where the centers of the pads would be, and they have round ends there.
	TerminalStyleNone = "none"
)

// NormalizeTerminalStyle returns style, or TerminalStyleHollow if style is
// empty. It returns an error if style is not one of the TerminalStyle constants.
func NormalizeTerminalStyle(style string) (string, error) {
	switch style {
	case "":
		return TerminalStyleHollow, nil
	case TerminalStyleHollow, TerminalStyleSolid, TerminalStyleNone:
		return style, nil
	default:
		return style, fmt.Errorf("terminal style must be %q, %q, or %q", TerminalStyleHollow, TerminalStyleSolid, TerminalStyleNone)
	}
}

// padRadius returns the radius of the terminal pads, which is zero if the style
// draws none.
func (o Options) padRadius() float64 {
	if o.TerminalStyle == TerminalStyleNone {
		return 0
	}
	return o.NodeRadius
}

// DefaultOptions returns a useful starting configuration for a manually-authored
// grid layout. Callers can change any dimension without changing layout coordinates.
func DefaultOptions() Options {
	return Options{
		Width:                       10,
		Height:                      8,
		Orientation:                 "pointy",
		Color:                       "#C7834A",
		Background:                  "none",
		Grid:                        geometry.Grid{Pitch: 0.62, Radius: 0.33255, StrokeWidth: 0.004},
		ComponentRadius:             0.40,
		ComponentStrokeWidth:        0.012,
		ComponentMiddleHexagonScale: 0.60,
		ComponentInnerHexagonScale:  0.34,
		TraceStrokeWidth:            0.008,
		TraceSpacing:                0.035,
		NodeRadius:                  0.014,
		TerminalStyle:               TerminalStyleHollow,
		LabelFontFamily:             "monospace",
		LabelFontSize:               8,
	}
}

// Scene is the high-level, manually-authored representation of a hexagonal
// illustration. Components, traces, and labels belong to the grid-oriented API.
type Scene struct {
	Options Options
	// Layers holds the scene's components, traces, and labels. Render draws the
	// layers in order, so that each layer appears above the layers before it.
	// Render returns an error if the scene has no layers.
	Layers []Layer
	// Regions divides cells of the grid among parts of the design. Only the tile
	// styles that color regions, which Options.Tiles selects, draw them.
	Regions []Region
	// Screens holds the parts of the design that show screens, such as the displays of a
	// console. Their coordinates have the same units as the points of a FreeTrace. Only
	// RenderLight uses them. A generator that marks its screens sets an empty slice, not
	// nil, for a design without any.
	Screens []geometry.Screen
	// Frame is a border with text around the design.
	Frame Frame
	// Wear removes parts of the design and of the frame, as if the ink of a print
	// had chipped off. Its zero value removes nothing.
	Wear geometry.Wear
	// Metadata is text that Render stores in the SVG's <metadata> element. Render
	// escapes the text, and omits the element if Metadata is empty. The generators
	// store a JSON-encoded GenerationMetadata here.
	Metadata string
}

// TraceError reports a problem with one trace of a Scene. Layer is the name of
// the layer that holds the trace, and Trace is the index of the trace within that
// layer's Traces. Err describes the problem without naming the trace.
type TraceError struct {
	Layer string
	Trace int
	Err   error
}

func (e *TraceError) Error() string {
	return fmt.Sprintf("layer %q: trace %d %v", e.Layer, e.Trace, e.Err)
}

func (e *TraceError) Unwrap() error { return e.Err }

// traceErrorf returns a *TraceError for the trace with the given index. The
// caller uses inLayer to add the name of the layer that holds the trace.
func traceErrorf(trace int, format string, args ...any) error {
	return &TraceError{Trace: trace, Err: fmt.Errorf(format, args...)}
}

// LayerError reports a problem with one layer of a Scene that does not concern a
// single trace. Layer is the name of the layer, and Err describes the problem
// without naming the layer.
type LayerError struct {
	Layer string
	Err   error
}

func (e *LayerError) Error() string { return fmt.Sprintf("layer %q: %v", e.Layer, e.Err) }

func (e *LayerError) Unwrap() error { return e.Err }

// inLayer attributes an error to the layer with the given name. It sets the
// layer of a *TraceError, and it wraps any other error in a *LayerError.
func inLayer(name string, err error) error {
	if err == nil {
		return nil
	}
	if traceErr, ok := errors.AsType[*TraceError](err); ok {
		traceErr.Layer = name
		return traceErr
	}
	return &LayerError{Layer: name, Err: err}
}

// preparedLayer holds the validated components and traces of one layer of a
// Scene.
type preparedLayer struct {
	name string
	// components holds every component of the layer, including the hidden
	// ones. visible holds only the components that the layer draws, in the
	// order of the layer's components, and drawn holds the same components by
	// position.
	components map[GridPosition]geometry.Component
	visible    []geometry.Component
	drawn      map[GridPosition]geometry.Component
	traces     []GridTrace
	// positions holds the start and path of the trace with the same index.
	positions [][]GridPosition
	// walls holds the components whose walls the layer's traces would cover,
	// as lowerWalls returns them.
	walls map[GridPosition]geometry.Component
	// hollow holds the positions of the layer's components whose outlines the
	// layer or a higher layer draws, on top of the layer's traces, without a
	// fill. Such a component shows the part of a trace that lies inside it.
	hollow map[GridPosition]bool
}

// wallAt returns the component at whose wall a line of the layer stops when the
// line stops at the layer's component at position. That is the component that a
// lower layer draws if the layer's traces would cover its wall, and the layer's
// own component otherwise. onLowerWall reports whether it is a lower layer's
// component.
func (layer preparedLayer) wallAt(position GridPosition) (wall geometry.Component, onLowerWall bool) {
	if wall, found := layer.walls[position]; found {
		return wall, true
	}
	return layer.components[position], false
}

// closes reports whether the trace with the given index is a closed loop. A
// trace is a closed loop if it starts and ends at the same free cell, which holds
// no component of the layer. A trace that starts and ends at the same component
// is not a closed loop, because it leaves the component and enters it again.
func (layer preparedLayer) closes(trace int) bool {
	t := layer.traces[trace]
	if t.Start != t.Path[len(t.Path)-1] {
		return false
	}
	_, found := layer.components[t.Start]
	return !found
}

// endsAtBorder reports whether the trace with the given index stops at the
// boundary of its destination component instead of ending in a terminal pad. The
// trace stops there if it hides its terminal, or if the component at whose wall
// it would stop is filled. The fill would cover a terminal pad, so stopping at
// the boundary keeps the image the same whether or not the trace hides its
// terminal.
func (layer preparedLayer) endsAtBorder(trace int) bool {
	t := layer.traces[trace]
	if t.HideTerminal {
		return true
	}
	destination := t.Path[len(t.Path)-1]
	if _, found := layer.components[destination]; !found {
		return false
	}
	wall, _ := layer.wallAt(destination)
	return wall.Style == geometry.ComponentStyleFilled
}

// buildGeometryScene converts a grid-oriented scene into its private low-level representation.
// It validates grid positions, component styles, trace paths, and bundle dimensions.
//
// Traces of different layers can share a side of a component, so the layers
// are converted in three stages. The first stage validates each layer on its
// own. The second stage places the traces of all layers within the bundles at
// the component sides. The last stage draws each layer's traces.
func buildGeometryScene(layout Scene) (geometry.Scene, error) {
	layers, plans, err := planScene(layout)
	if err != nil {
		return geometry.Scene{}, err
	}

	o := layout.Options
	visual := geometry.Scene{
		Width:                       o.Width,
		Height:                      o.Height,
		Orientation:                 o.Orientation,
		Color:                       o.Color,
		GridColor:                   o.GridColor,
		Background:                  o.Background,
		Outline:                     o.Outline,
		Grid:                        o.Grid,
		Tiles:                       o.Tiles,
		ComponentStrokeWidth:        o.ComponentStrokeWidth,
		ComponentMiddleHexagonScale: o.ComponentMiddleHexagonScale,
		ComponentInnerHexagonScale:  o.ComponentInnerHexagonScale,
		TraceStrokeWidth:            o.TraceStrokeWidth,
		NodeRadius:                  o.NodeRadius,
		LabelColor:                  o.LabelColor,
		LabelFontFamily:             o.LabelFontFamily,
		LabelFontSize:               o.LabelFontSize,
		Metadata:                    layout.Metadata,
	}

	if visual.Regions, err = buildRegions(layout); err != nil {
		return geometry.Scene{}, err
	}

	if visual.Screens, err = buildScreens(layout); err != nil {
		return geometry.Scene{}, err
	}

	for i, gridLayer := range layout.Layers {
		layer := layers[i]
		traces, terminals, err := drawLayer(o, layer, plans[i])
		if err != nil {
			return geometry.Scene{}, inLayer(layer.name, err)
		}
		freeTraces, freeComponents, err := buildFreeParts(o, gridLayer)
		if err != nil {
			return geometry.Scene{}, inLayer(layer.name, err)
		}
		visual.Layers = append(visual.Layers, geometry.Layer{
			Name:           gridLayer.Name,
			Color:          gridLayer.Color,
			GlowEnabled:    gridLayer.GlowEnabled,
			GlowStyle:      gridLayer.GlowStyle,
			GlowBlurRadius: gridLayer.GlowBlurRadius,
			GlowOpacity:    gridLayer.GlowOpacity,
			Components:     append(layer.visible, freeComponents...),
			Traces:         append(traces, freeTraces...),
			Terminals:      terminals,
		})
	}

	return visual, nil
}

// onCanvas converts a position in the units of a FreeTrace to inches from the upper left
// corner of the canvas.
func (o Options) onCanvas(p geometry.Point) geometry.Point {
	return geometry.Point{X: o.Width/2 + p.X*o.Grid.Pitch, Y: o.Height/2 + p.Y*o.Grid.Pitch}
}

// buildScreens validates the screens of a scene and converts them to physical geometry.
func buildScreens(layout Scene) ([]geometry.Screen, error) {
	if layout.Screens == nil {
		return nil, nil
	}
	placed := func(points []geometry.Point) []geometry.Point {
		points = slices.Clone(points)
		for i, p := range points {
			points[i] = layout.Options.onCanvas(p)
		}
		return points
	}
	screens := []geometry.Screen{}
	for i, s := range layout.Screens {
		if err := s.Validate(); err != nil {
			return nil, fmt.Errorf("screen %d: %w", i, err)
		}
		screen := geometry.Screen{Outline: placed(s.Outline)}
		for _, cover := range s.Covers {
			screen.Covers = append(screen.Covers, placed(cover))
		}
		screens = append(screens, screen)
	}
	return screens, nil
}

// buildFreeParts validates the free traces and the free components of a layer and
// converts them to physical geometry.
func buildFreeParts(o Options, layer Layer) ([]geometry.Trace, []geometry.Component, error) {
	checkLook := func(color string, dimming float64) error {
		if color != "" && !isValidColor(color) {
			return fmt.Errorf("color %q must be a #RGB or #RRGGBB hex color or a color name of 1 to 32 ASCII letters", color)
		}
		return validateDimming(dimming)
	}
	var traces []geometry.Trace
	for i, free := range layer.FreeTraces {
		if len(free.Points) < 2 {
			return nil, nil, fmt.Errorf("free trace %d needs at least two points", i)
		}
		if err := checkLook(free.Color, free.Dimming); err != nil {
			return nil, nil, fmt.Errorf("free trace %d: %w", i, err)
		}
		if free.Color != "" && len(free.Stops) > 0 {
			return nil, nil, fmt.Errorf("free trace %d has both a color and color stops; use only one of them", i)
		}
		if err := geometry.ValidateColorStops(free.Stops); err != nil {
			return nil, nil, fmt.Errorf("free trace %d: %w", i, err)
		}
		if !isFinite(free.WidthScale) || free.WidthScale < 0 {
			return nil, nil, fmt.Errorf("free trace %d needs a positive width scale", i)
		}
		trace := geometry.Trace{HideTerminal: true, Color: free.Color, Stops: free.Stops, Dimming: free.Dimming}
		if free.WidthScale != 0 && free.WidthScale != 1 {
			trace.StrokeWidth = free.WidthScale * o.TraceStrokeWidth
		}
		for _, p := range free.Points {
			if !isFinite(p.X) || !isFinite(p.Y) {
				return nil, nil, fmt.Errorf("free trace %d has a point that is not finite", i)
			}
			trace.Points = append(trace.Points, o.onCanvas(p))
		}
		traces = append(traces, trace)
	}
	var components []geometry.Component
	for i, free := range layer.FreeComponents {
		style, ok := geometryComponentStyle(free.Style)
		if !ok {
			return nil, nil, fmt.Errorf("free component %d has an unknown style", i)
		}
		scale := cmp.Or(free.RadiusScale, 1)
		if !isFinite(scale) || scale < 0 || !isFinite(free.Center.X) || !isFinite(free.Center.Y) {
			return nil, nil, fmt.Errorf("free component %d needs a finite center and a positive radius scale", i)
		}
		if err := checkLook(free.Color, free.Dimming); err != nil {
			return nil, nil, fmt.Errorf("free component %d: %w", i, err)
		}
		center := o.onCanvas(free.Center)
		components = append(components, geometry.Component{
			// Labels find their components by Index, so a free one needs an index of its own.
			Index: len(layer.Components) + i,
			X:     center.X, Y: center.Y, Radius: scale * o.ComponentRadius,
			Style: style, Color: free.Color, Dimming: free.Dimming,
		})
	}
	return traces, components, nil
}

// planScene runs the first two stages of buildGeometryScene. It validates the
// options and each layer of the scene, and it places the traces of all layers
// within the bundles at the component sides. layers holds one prepared layer for
// each layer of the scene, in the same order, and plans holds one plan for each
// trace, indexed in the same way.
func planScene(layout Scene) (layers []preparedLayer, plans [][]tracePlan, err error) {
	o := layout.Options
	if err := validateOptions(o); err != nil {
		return nil, nil, err
	}
	if len(layout.Layers) == 0 {
		return nil, nil, fmt.Errorf("scene must contain at least one layer")
	}
	names := make(map[string]bool, len(layout.Layers))
	for i, gridLayer := range layout.Layers {
		if !layerNamePattern.MatchString(gridLayer.Name) {
			return nil, nil, fmt.Errorf("layer %d name %q must start with a lowercase letter and contain only lowercase letters, digits, and hyphens", i, gridLayer.Name)
		}
		if names[gridLayer.Name] {
			return nil, nil, fmt.Errorf("multiple layers are named %q", gridLayer.Name)
		}
		names[gridLayer.Name] = true
		// An empty color selects Options.Color.
		if gridLayer.Color != "" && !isValidColor(gridLayer.Color) {
			return nil, nil, inLayer(gridLayer.Name, fmt.Errorf("color %q must be a #RGB or #RRGGBB hex color or a color name of 1 to 32 ASCII letters", gridLayer.Color))
		}
		if err := validateGlow(gridLayer.GlowEnabled, gridLayer.GlowBlurRadius, gridLayer.GlowOpacity); err != nil {
			return nil, nil, inLayer(gridLayer.Name, err)
		}
		if err := geometry.ValidateGlowStyle(gridLayer.GlowStyle); err != nil {
			return nil, nil, inLayer(gridLayer.Name, err)
		}
		layer, err := prepareLayer(o, gridLayer.Components, gridLayer.Traces)
		if err != nil {
			return nil, nil, inLayer(gridLayer.Name, err)
		}
		layer.name = gridLayer.Name
		layers = append(layers, layer)
	}

	for l, walls := range lowerWalls(o, layers) {
		layers[l].walls = walls
		layers[l].hollow = make(map[GridPosition]bool)
		for position, component := range layers[l].components {
			for _, layer := range layers[l:] {
				above, drawn := layer.drawn[position]
				if drawn && above.Style != geometry.ComponentStyleFilled && math.Abs(above.Radius-component.Radius) < epsilon {
					layers[l].hollow[position] = true
				}
			}
		}
	}
	plans, err = planBundles(o, layers)
	if err != nil {
		return nil, nil, err
	}
	return layers, plans, nil
}

// TraceCenterlines returns the path that the center of each trace's lines
// follows when Render draws scene. The result holds one list for each layer of
// scene.Layers, in the same order, and each list holds one path for each of the
// layer's traces, in the same order. The lines of a trace run parallel to its
// path, Options.TraceSpacing apart. A trace that shares a component side with
// other traces, or that passes a free cell where another trace starts or ends,
// runs beside the lattice line rather than on it, so its path can differ from
// the line through the centers of its cells.
//
// Each path runs from the cell where its trace starts to the cell where it
// ends, so a path reaches into the components at its ends, where Render clips
// the lines. The path of a closed loop ends at the point where it starts, which
// is the center of the loop's start cell. TraceCenterlines returns the errors
// that Render reports while it validates the scene and places its traces within
// their bundles. It does not draw the lines, so it misses the few errors that
// Render finds only then.
func TraceCenterlines(scene Scene) ([][][]geometry.Point, error) {
	_, plans, err := planScene(scene)
	if err != nil {
		return nil, err
	}
	centerlines := make([][][]geometry.Point, len(plans))
	for l, layer := range plans {
		centerlines[l] = make([][]geometry.Point, len(layer))
		for i, plan := range layer {
			centerlines[l][i] = slices.Clone(plan.centerline)
		}
	}
	return centerlines, nil
}

// prepareLayer validates one set of components and traces and converts the
// components to physical geometry. A trace that hides its terminal must end at a
// component of the same set.
func prepareLayer(o Options, gridComponents []GridComponent, gridTraces []GridTrace) (preparedLayer, error) {
	layer := preparedLayer{
		components: make(map[GridPosition]geometry.Component, len(gridComponents)),
		drawn:      make(map[GridPosition]geometry.Component, len(gridComponents)),
		traces:     gridTraces,
		positions:  make([][]GridPosition, len(gridTraces)),
	}
	for i, component := range gridComponents {
		geometryStyle, validStyle := geometryComponentStyle(component.Style)
		if !validStyle {
			return preparedLayer{}, fmt.Errorf("component %d has invalid style %d", i, component.Style)
		}
		radiusScale := component.RadiusScale
		if radiusScale == 0 {
			radiusScale = 1
		}
		if !isFinite(radiusScale) || radiusScale <= 0 {
			return preparedLayer{}, fmt.Errorf("component %d radius scale must be finite and greater than zero", i)
		}
		if err := validateDimming(component.Dimming); err != nil {
			return preparedLayer{}, fmt.Errorf("component %d %w", i, err)
		}
		if _, exists := layer.components[component.Position]; exists {
			return preparedLayer{}, fmt.Errorf("multiple components occupy grid position (%d, %d)", component.Position.Q, component.Position.R)
		}

		center := gridgeom.PositionToPoint(component.Position.Q, component.Position.R, o.Width, o.Height, o.Grid.Pitch, o.Orientation)
		rendered := geometry.Component{
			Index:   i,
			X:       center.X,
			Y:       center.Y,
			Radius:  o.ComponentRadius * radiusScale,
			Style:   geometryStyle,
			Dimming: component.Dimming,
		}
		layer.components[component.Position] = rendered
		if !component.Hidden {
			layer.visible = append(layer.visible, rendered)
			layer.drawn[component.Position] = rendered
		}
	}

	for traceIndex, trace := range gridTraces {
		if trace.Lines < 1 {
			return preparedLayer{}, traceErrorf(traceIndex, "must contain at least one line")
		}
		if trace.Lines > 1 && o.TraceSpacing == 0 {
			return preparedLayer{}, traceErrorf(traceIndex, "has multiple lines but trace spacing is zero")
		}
		if len(trace.Path) == 0 {
			return preparedLayer{}, traceErrorf(traceIndex, "must contain at least one path position")
		}
		if err := validateDimming(trace.Dimming); err != nil {
			return preparedLayer{}, traceErrorf(traceIndex, "%w", err)
		}
		destination := trace.Path[len(trace.Path)-1]
		closed := layer.closes(traceIndex)
		if closed && !trace.HideTerminal {
			return preparedLayer{}, traceErrorf(traceIndex, "starts and ends at the free grid position (%d, %d), which makes it a closed loop, but it does not hide its terminal", destination.Q, destination.R)
		}
		if _, found := layer.components[destination]; trace.HideTerminal && !found && !closed {
			return preparedLayer{}, traceErrorf(traceIndex, "hides its terminal but ends at grid position (%d, %d), which has no component", destination.Q, destination.R)
		}

		positions := make([]GridPosition, 1, len(trace.Path)+1)
		positions[0] = trace.Start
		positions = append(positions, trace.Path...)
		for i := range positions {
			if i > 0 && !areOnSameGridAxis(positions[i-1], positions[i]) {
				return preparedLayer{}, traceErrorf(traceIndex, "path positions %d and %d do not lie on the same straight grid axis", i-1, i)
			}
			if i > 1 && reversesDirection(positions[i-2], positions[i-1], positions[i]) {
				return preparedLayer{}, traceErrorf(traceIndex, "reverses direction at path position %d", i-1)
			}
		}
		// A closed loop also turns where it closes, from its last segment to its
		// first segment.
		last := len(positions) - 1
		if closed && reversesDirection(positions[last-1], positions[0], positions[1]) {
			return preparedLayer{}, traceErrorf(traceIndex, "is a closed loop that reverses direction where it closes")
		}
		layer.positions[traceIndex] = positions
	}
	return layer, nil
}

// lowerWalls returns, for each layer, the components whose walls the layer's
// traces would cover. Those are the components that a lower layer draws at
// positions where the layer itself draws none and no higher layer draws one of
// at least the same size. A smaller component of a higher layer lies inside the
// wall, so it does not hide a trace that covers the wall. If several lower
// layers draw a component at a position, the largest of them has the outermost
// wall, which a trace reaches first. The exception is a component that surrounds a
// whole trace, such as a large ring, because the trace never reaches its wall. The
// traces then stop at the component that has the size of the layer's own hidden one.
func lowerWalls(o Options, layers []preparedLayer) []map[GridPosition]geometry.Component {
	result := make([]map[GridPosition]geometry.Component, len(layers))
	below := make(map[GridPosition][]geometry.Component)
	for l, layer := range layers {
		walls := make(map[GridPosition]geometry.Component)
		// ends holds the traces that start or end at each position.
		ends := make(map[GridPosition][]int)
		for i, positions := range layer.positions {
			for _, end := range []GridPosition{positions[0], positions[len(positions)-1]} {
				ends[end] = append(ends[end], i)
			}
		}
		for position, components := range below {
			component := components[0]
			for _, lower := range components[1:] {
				if lower.Radius >= component.Radius-epsilon {
					component = lower
				}
			}
			if own, exists := layer.components[position]; exists && len(components) > 1 && surroundsTrace(o, layer, ends[position], component) {
				for _, lower := range components {
					if math.Abs(lower.Radius-own.Radius) < epsilon {
						component = lower
					}
				}
			}
			_, covered := layer.drawn[position]
			for _, higher := range layers[l+1:] {
				if above, drawn := higher.drawn[position]; drawn && above.Radius >= component.Radius-epsilon {
					covered = true
					break
				}
			}
			if !covered {
				walls[position] = component
			}
		}
		result[l] = walls
		for position, component := range layer.drawn {
			below[position] = append(below[position], component)
		}
	}
	return result
}

// surroundsTrace reports whether one of the given traces of layer lies inside
// component, at a distance from its wall.
func surroundsTrace(o Options, layer preparedLayer, traces []int, component geometry.Component) bool {
	center := geometry.Point{X: component.X, Y: component.Y}
	return slices.ContainsFunc(traces, func(i int) bool {
		// The lines of the trace lie on both sides of its path.
		margin := o.Grid.Pitch + float64(layer.traces[i].Lines-1)/2*o.TraceSpacing
		return !slices.ContainsFunc(layer.positions[i], func(p GridPosition) bool {
			point := gridgeom.PositionToPoint(p.Q, p.R, o.Width, o.Height, o.Grid.Pitch, o.Orientation)
			return !geometry.PointInsideHexWithMargin(point, center, component.Radius, geometry.OrientationBaseAngle(o.Orientation), margin)
		})
	})
}

// drawLayer converts the traces of a prepared layer to physical geometry. Each
// element of plans describes the trace with the same index.
//
// A layer draws its traces beneath its own components, so a component's wall
// covers the end of a line that stops at the component. The line stops at the
// middle of the wall, and the wall hides the line's round cap, so the line
// appears to end flush with the outside of the wall. The cap reaches half the
// line's width into the component, so the wall of a hollow component does not
// hide it if the wall is thinner than the line, and drawLayer then gives the
// line flat ends. A line that stops at a hidden component that no layer draws
// keeps its round caps, because there is no wall for it to meet.
//
// If a lower layer draws the component instead, the line would cover the wall.
// The line then stops at the outside of the wall, and drawLayer gives the line
// flat ends so that it stops flush there. fitFlatEnd shapes a flat end to the
// wall.
func drawLayer(o Options, layer preparedLayer, plans []tracePlan) ([]geometry.Trace, []geometry.Terminal, error) {
	baseAngle := geometry.OrientationBaseAngle(o.Orientation)
	// boundary returns the outline at which a line stops at the component at
	// position, the margin to pass to the clipping functions, and whether the
	// line needs flat ends.
	boundary := func(position GridPosition) (wall geometry.Component, margin float64, flatEnds bool) {
		wall, onLowerWall := layer.wallAt(position)
		if onLowerWall {
			return wall, -o.ComponentStrokeWidth / 2, true
		}
		return wall, 0, layer.hollow[position] && o.TraceStrokeWidth > o.ComponentStrokeWidth
	}
	hasPads := o.TerminalStyle != TerminalStyleNone
	terminal := func(point geometry.Point, dimming float64) geometry.Terminal {
		return geometry.Terminal{X: point.X, Y: point.Y, Radius: o.padRadius(), Solid: o.TerminalStyle != TerminalStyleHollow && o.TerminalStyle != "", Dimming: dimming}
	}
	var traces []geometry.Trace
	var terminals []geometry.Terminal
	for traceIndex, trace := range layer.traces {
		plan := plans[traceIndex]
		if layer.closes(traceIndex) {
			// A closed loop has no ends to clip and no terminal pads. Each
			// line closes at the corner where its offset lines meet.
			for line := 0; line < trace.Lines; line++ {
				offset := (float64(line) - float64(trace.Lines-1)/2) * o.TraceSpacing
				track := geometry.OffsetClosedPolyline(plan.centerline, offset)
				traces = append(traces, geometry.Trace{Points: track, Closed: true, Dimming: trace.Dimming})
			}
			continue
		}
		end := trace.Path[len(trace.Path)-1]
		_, sourceFound := layer.components[trace.Start]
		destination, destinationFound := layer.components[end]
		atBorder := layer.endsAtBorder(traceIndex)

		for line := 0; line < trace.Lines; line++ {
			offset := (float64(line) - float64(trace.Lines-1)/2) * o.TraceSpacing
			track := geometry.OffsetPolyline(plan.centerline, offset)
			flatEnds := false
			var endCaps [][]geometry.Point
			// free holds the ends of the line that do not stop at a component's
			// outline.
			var free []geometry.Point
			if sourceFound {
				// Clip the source end at the source boundary. The SVG stroke
				// extends across that boundary by half its width, keeping the
				// line connected.
				sourceWall, sourceMargin, flatEnd := boundary(trace.Start)
				flatEnds = flatEnd
				var err error
				track, err = clipTrackStartToComponent(track, sourceWall, baseAngle, sourceMargin)
				if err != nil {
					return nil, nil, traceErrorf(traceIndex, "line %d: %w", line+1, err)
				}
				if flatEnd {
					slices.Reverse(track)
					var endCap []geometry.Point
					track, endCap = fitFlatEnd(track, sourceWall, baseAngle, sourceMargin, o.TraceStrokeWidth)
					slices.Reverse(track)
					if endCap != nil {
						endCaps = append(endCaps, endCap)
					}
				}
			} else {
				// A line that starts at a free cell starts in a terminal pad,
				// and it begins at the edge of the pad.
				free = append(free, track[0])
				track = trimStart(track, o.padRadius())
			}

			if atBorder {
				destinationWall, destinationMargin, flatEnd := boundary(end)
				flatEnds = flatEnds || flatEnd
				var err error
				track, err = clipTrackEndToComponent(track, destinationWall, baseAngle, destinationMargin)
				if err != nil {
					return nil, nil, traceErrorf(traceIndex, "line %d: %w", line+1, err)
				}
				if flatEnd {
					var endCap []geometry.Point
					track, endCap = fitFlatEnd(track, destinationWall, baseAngle, destinationMargin, o.TraceStrokeWidth)
					if endCap != nil {
						endCaps = append(endCaps, endCap)
					}
				}
			} else if destinationFound {
				endpoint := track[len(track)-1]
				if !geometry.PointInsideHexWithMargin(endpoint, geometry.Point{X: destination.X, Y: destination.Y}, destination.Radius, baseAngle, o.padRadius()+o.TraceStrokeWidth/2) {
					return nil, nil, traceErrorf(traceIndex, "line %d terminal does not fit inside its destination component", line+1)
				}
			}

			// Flat caps also suit the line's other end. A terminal pad's ring
			// covers the end of a line that meets the pad, and the layer's
			// own component covers the end of a line that stops at its wall.
			traces = append(traces, geometry.Trace{Points: track, HideTerminal: atBorder || !hasPads, FlatEnds: flatEnds, EndCaps: endCaps, Dimming: trace.Dimming})
			if !atBorder {
				free = append(free, track[len(track)-1])
			}
			// Without pads, a line's own caps round its free ends. The caps
			// are flat if the line's other end needs them to be, and a disc as
			// wide as the line then rounds the free end.
			if hasPads || flatEnds {
				for _, point := range free {
					terminals = append(terminals, terminal(point, trace.Dimming))
				}
			}
		}
	}
	return traces, terminals, nil
}

// trimStart returns a copy of track that is shortened at its first point by
// radius, so that the track meets the edge of a terminal pad there instead of
// running beneath it. It is the counterpart of geometry.TrimEndpoint, which the
// renderer applies to the last point of a track.
func trimStart(track []geometry.Point, radius float64) []geometry.Point {
	reversed := slices.Clone(track)
	slices.Reverse(reversed)
	trimmed := geometry.TrimEndpoint(reversed, radius)
	slices.Reverse(trimmed)
	return trimmed
}

// Render validates, converts, places grid-oriented labels, and renders a scene as SVG.
func Render(scene Scene) (string, error) {
	visual, err := BuildGeometry(scene)
	if err != nil {
		return "", err
	}
	return geometry.Render(visual), nil
}

// RenderLight renders the light that the parts of a scene give off, as an SVG that
// is as large as the one that Render returns. Every part is in the same place in
// both. The canvas is black, and each trace, component, terminal pad, and label
// has its own color, scaled by 1 minus its Dimming in linear light. The region
// tiles that show light, geometry.TileStyleShield and geometry.TileStyleHolo, are
// scaled by the Dimming of their Region.
//
// RenderLight draws no glow and no white cores, and it omits what gives off no
// light: the background, the grid, the other tiles, and the frame. It also omits
// the metadata.
//
// A program can combine the two SVGs into a picture of the design as a lit object,
// such as a screen behind glass.
func RenderLight(scene Scene) (string, error) {
	visual, err := BuildGeometry(scene)
	if err != nil {
		return "", err
	}
	return geometry.RenderLight(visual), nil
}

// BuildGeometry validates a scene, converts it to physical geometry, and places
// its labels. It returns the geometry.Scene that Render draws, so that callers
// and tests can inspect the components, traces, terminal pads, and placed labels
// without parsing SVG.
func BuildGeometry(scene Scene) (geometry.Scene, error) {
	visual, err := buildGeometryScene(scene)
	if err != nil {
		return geometry.Scene{}, err
	}

	// Render places the labels one layer at a time, in the order of the layers.
	var groups []geometry.LabelGroupRequest
	for l, layer := range scene.Layers {
		requests, err := labelGroupRequests(l, layer)
		if err != nil {
			return geometry.Scene{}, inLayer(layer.Name, err)
		}
		groups = append(groups, requests...)
	}
	if _, err := geometry.PlaceLabelGroups(&visual, groups); err != nil {
		return geometry.Scene{}, err
	}

	if err := scene.Wear.Validate(); err != nil {
		return geometry.Scene{}, err
	}
	visual.Wear = scene.Wear
	frame, err := buildFrame(scene, visual)
	if err != nil {
		return geometry.Scene{}, err
	}
	visual.Frame = frame

	// An internal label occupies the component's center. Suppress nested outlines
	// beneath that label without requiring callers to know its eventual placement.
	// The rendered components omit the hidden ones, so the label's component is
	// found by its Index rather than by its position in the list.
	for l := range visual.Layers {
		layer := &visual.Layers[l]
		for _, label := range layer.Labels {
			if !label.Inside {
				continue
			}
			for i := range layer.Components {
				if layer.Components[i].Index == label.ComponentIndex {
					layer.Components[i].Style = geometry.ComponentStyleSingle
				}
			}
		}
	}
	return visual, nil
}

// labelGroupRequests converts the label requests of the layer with the given
// index in Scene.Layers into requests for geometry.PlaceLabelGroups. It skips
// requests that have no candidates.
func labelGroupRequests(l int, layer Layer) ([]geometry.LabelGroupRequest, error) {
	componentIndices := make(map[GridPosition]int, len(layer.Components))
	for index, component := range layer.Components {
		componentIndices[component.Position] = index
	}
	groups := make([]geometry.LabelGroupRequest, 0, len(layer.Labels))
	for labelIndex, request := range layer.Labels {
		if len(request.Candidates) == 0 {
			continue
		}
		componentIndex, exists := componentIndices[request.Component]
		if !exists {
			return nil, fmt.Errorf("label %d refers to grid position (%d, %d), which has no component", labelIndex, request.Component.Q, request.Component.R)
		}
		if layer.Components[componentIndex].Hidden {
			return nil, fmt.Errorf("label %d refers to grid position (%d, %d), which has a hidden component", labelIndex, request.Component.Q, request.Component.R)
		}
		candidates := make([]geometry.LabelCandidate, len(request.Candidates))
		for i, candidate := range request.Candidates {
			candidates[i] = geometry.LabelCandidate{
				Text:      candidate.Text,
				SideOrder: append([]int(nil), candidate.SideOrder...),
			}
		}
		groups = append(groups, geometry.LabelGroupRequest{
			Layer:          l,
			ComponentIndex: componentIndex,
			Candidates:     candidates,
			Numbered:       request.Numbered,
			InsideFallback: request.InsideFallback,
			Inside:         request.Inside,
			Gap:            request.Gap,
			Padding:        request.Padding,
			ObjectGap:      request.ObjectGap,
		})
	}
	return groups, nil
}

func geometryComponentStyle(style ComponentStyle) (geometry.ComponentStyle, bool) {
	switch style {
	case ComponentStyleSingle:
		return geometry.ComponentStyleSingle, true
	case ComponentStyleDouble:
		return geometry.ComponentStyleDouble, true
	case ComponentStyleTriple:
		return geometry.ComponentStyleTriple, true
	case ComponentStyleFilled:
		return geometry.ComponentStyleFilled, true
	default:
		return 0, false
	}
}

// validateDimming returns an error if dimming is not between 0 and 1.
func validateDimming(dimming float64) error {
	if math.IsNaN(dimming) || dimming < 0 || dimming > 1 {
		return fmt.Errorf("dimming must be between 0 and 1")
	}
	return nil
}

func validateGlow(enabled bool, blurRadius, opacity float64) error {
	if !isFinite(blurRadius) || blurRadius < 0 {
		return fmt.Errorf("glow blur radius must be finite and greater than or equal to zero")
	}
	if !isFinite(opacity) || opacity < 0 || opacity > 1 {
		return fmt.Errorf("glow opacity must be between 0 and 1")
	}
	if enabled && (blurRadius == 0 || opacity == 0) {
		return fmt.Errorf("enabled glow requires a positive blur radius and opacity")
	}
	return nil
}

func validateOptions(o Options) error {
	positive := []struct {
		name  string
		value float64
	}{
		{"canvas width", o.Width},
		{"canvas height", o.Height},
		{"grid pitch", o.Grid.Pitch},
		{"grid radius", o.Grid.Radius},
		{"component radius", o.ComponentRadius},
		{"component stroke width", o.ComponentStrokeWidth},
		{"trace stroke width", o.TraceStrokeWidth},
		{"terminal radius", o.NodeRadius},
	}
	for _, item := range positive {
		if !isFinite(item.value) || item.value <= 0 {
			return fmt.Errorf("%s must be finite and greater than zero", item.name)
		}
	}
	if _, err := NormalizeTerminalStyle(o.TerminalStyle); err != nil {
		return err
	}
	if !isFinite(o.Grid.StrokeWidth) || o.Grid.StrokeWidth < 0 {
		return fmt.Errorf("grid stroke width must be finite and greater than or equal to zero")
	}
	if err := o.Tiles.Validate(); err != nil {
		return err
	}
	if o.Orientation != "pointy" && o.Orientation != "flat" {
		return fmt.Errorf("orientation must be either %q or %q", "pointy", "flat")
	}
	if err := o.Outline.Validate(o.Width); err != nil {
		return err
	}
	if o.TraceSpacing < 0 || !isFinite(o.TraceSpacing) {
		return fmt.Errorf("trace spacing must be finite and greater than or equal to zero")
	}
	if !isFinite(o.ComponentMiddleHexagonScale) || !isFinite(o.ComponentInnerHexagonScale) ||
		o.ComponentMiddleHexagonScale <= 0 || o.ComponentMiddleHexagonScale >= 1 ||
		o.ComponentInnerHexagonScale <= 0 || o.ComponentInnerHexagonScale >= o.ComponentMiddleHexagonScale {
		return fmt.Errorf("component inner scales must satisfy 0 < inner-inner < inner < 1")
	}
	if o.Color == "" {
		return fmt.Errorf("color cannot be empty")
	}
	colors := []struct {
		name  string
		value string
	}{
		{"color", o.Color},
		{"grid color", o.GridColor},
		{"background", o.Background},
		{"label color", o.LabelColor},
	}
	for _, color := range colors {
		// The optional colors may be empty. An empty Color is rejected above.
		if color.value != "" && !isValidColor(color.value) {
			return fmt.Errorf("%s %q must be a #RGB or #RRGGBB hex color or a color name of 1 to 32 ASCII letters", color.name, color.value)
		}
	}
	return nil
}

// isValidColor reports whether color is a 3- or 6-digit hex color or a name of 1
// to 32 ASCII letters, such as "rebeccapurple", "none", or "transparent". It does
// not check that a name is a real CSS color. The allow list prevents a color from
// escaping the style declaration or attribute that holds it.
func isValidColor(color string) bool {
	return colorPattern.MatchString(color)
}

// areOnSameGridAxis reports whether two distinct axial coordinates are collinear
// along one of the six legal hex-grid directions. The distance may span multiple cells.
func areOnSameGridAxis(a, b GridPosition) bool {
	dq, dr := b.Q-a.Q, b.R-a.R
	if dq == 0 && dr == 0 {
		return false
	}
	return dq == 0 || dr == 0 || dq+dr == 0
}

// reversesDirection reports whether the segment from b to c points in the
// direction exactly opposite to the segment from a to b. Both segments must lie
// on grid axes, so that the signs of their (dq, dr) vectors identify their
// directions.
func reversesDirection(a, b, c GridPosition) bool {
	return cmp.Compare(b.Q-a.Q, 0) == -cmp.Compare(c.Q-b.Q, 0) &&
		cmp.Compare(b.R-a.R, 0) == -cmp.Compare(c.R-b.R, 0)
}

func clipTrackStartToComponent(track []geometry.Point, component geometry.Component, baseAngle, margin float64) ([]geometry.Point, error) {
	if len(track) < 2 {
		return nil, fmt.Errorf("trace path must contain at least two points")
	}
	center := geometry.Point{X: component.X, Y: component.Y}
	inside := func(point geometry.Point) bool {
		return geometry.PointInsideHexWithMargin(point, center, component.Radius, baseAngle, margin)
	}
	if !inside(track[0]) {
		return nil, fmt.Errorf("starting line does not fit inside its source component")
	}
	for i := 1; i < len(track); i++ {
		if inside(track[i]) {
			continue
		}
		low, high := 0.0, 1.0
		start, delta := track[i-1], sub(track[i], track[i-1])
		for iteration := 0; iteration < 60; iteration++ {
			middle := (low + high) / 2
			candidate := geometry.Point{X: start.X + delta.X*middle, Y: start.Y + delta.Y*middle}
			if inside(candidate) {
				low = middle
			} else {
				high = middle
			}
		}
		boundary := geometry.Point{X: start.X + delta.X*high, Y: start.Y + delta.Y*high}
		result := make([]geometry.Point, 0, len(track)-i+1)
		result = append(result, boundary)
		result = append(result, track[i:]...)
		return result, nil
	}
	return nil, fmt.Errorf("trace path never exits its source component")
}

// clipTrackEndToComponent trims a track at the first point where it enters the
// destination component. Unlike a terminal-terminated trace, the returned endpoint
// lies on the component's outer hexagonal boundary.
func clipTrackEndToComponent(track []geometry.Point, component geometry.Component, baseAngle, margin float64) ([]geometry.Point, error) {
	if len(track) < 2 {
		return nil, fmt.Errorf("trace path must contain at least two points")
	}
	center := geometry.Point{X: component.X, Y: component.Y}
	inside := func(point geometry.Point) bool {
		return geometry.PointInsideHexWithMargin(point, center, component.Radius, baseAngle, margin)
	}
	if !inside(track[len(track)-1]) {
		return nil, fmt.Errorf("ending line does not fit inside its destination component")
	}

	for i := len(track) - 2; i >= 0; i-- {
		if inside(track[i]) {
			continue
		}
		outside, delta := track[i], sub(track[i+1], track[i])
		low, high := 0.0, 1.0 // low is outside; high is inside.
		for iteration := 0; iteration < 60; iteration++ {
			middle := (low + high) / 2
			candidate := geometry.Point{X: outside.X + delta.X*middle, Y: outside.Y + delta.Y*middle}
			if inside(candidate) {
				high = middle
			} else {
				low = middle
			}
		}
		boundary := geometry.Point{X: outside.X + delta.X*high, Y: outside.Y + delta.Y*high}
		result := append([]geometry.Point(nil), track[:i+1]...)
		result = append(result, boundary)
		return result, nil
	}
	return nil, fmt.Errorf("trace path never enters its destination component from outside")
}

// fitFlatEnd shapes the flat end of a line to the wall of the component at which
// the line stops. The track's last point lies on the component's outline, which
// margin insets as in PointInsideHexWithMargin, and width is the width of the
// line.
//
// If the outline crosses the whole width of the line at a right angle, the flat
// end already meets it, and fitFlatEnd returns the track unchanged and no
// polygon. Otherwise it shortens the track so that no corner of the flat end
// lies inside the outline, and it returns the polygon that fills the gap between
// the end and the outline.
func fitFlatEnd(track []geometry.Point, component geometry.Component, baseAngle, margin, width float64) ([]geometry.Point, []geometry.Point) {
	last := len(track) - 1
	end, delta := track[last], sub(track[last], track[last-1])
	length := math.Hypot(delta.X, delta.Y)
	if length < epsilon {
		return track, nil
	}
	along := geometry.Point{X: delta.X / length, Y: delta.Y / length}
	at := func(x, y float64) geometry.Point {
		return geometry.Point{X: end.X + x*along.X - y*along.Y, Y: end.Y + x*along.Y + y*along.X}
	}

	// The corners of the outline, with X measured along the line from its end
	// and Y measured across the line.
	radius := component.Radius - margin*2/sqrt3
	corners := make([]geometry.Point, 6)
	for i := range corners {
		angle := baseAngle + math.Pi/6 + float64(i)*math.Pi/3
		corner := sub(geometry.Point{X: component.X + radius*math.Cos(angle), Y: component.Y + radius*math.Sin(angle)}, end)
		corners[i] = geometry.Point{X: corner.X*along.X + corner.Y*along.Y, Y: corner.Y*along.X - corner.X*along.Y}
	}
	// entry returns the X at which the outline begins at a given Y. A line can
	// be wider than the outline, and beyond the outline, entry returns the X of
	// the nearest corner.
	entry := func(y float64) float64 {
		nearest := slices.MinFunc(corners, func(a, b geometry.Point) int {
			return cmp.Compare(math.Abs(a.Y-y), math.Abs(b.Y-y))
		})
		x, found := nearest.X, false
		for i, a := range corners {
			b := corners[(i+1)%len(corners)]
			if math.Abs(a.Y-b.Y) < epsilon || y < min(a.Y, b.Y) || y > max(a.Y, b.Y) {
				continue
			}
			crossing := a.X + (b.X-a.X)*(y-a.Y)/(b.Y-a.Y)
			if !found || crossing < x {
				x, found = crossing, true
			}
		}
		return x
	}

	half := width / 2
	wall := []geometry.Point{{X: entry(-half), Y: -half}, {X: entry(half), Y: half}}
	for _, corner := range corners {
		if math.Abs(corner.Y) < half && corner.X <= entry(corner.Y)+epsilon {
			wall = append(wall, corner)
		}
	}
	slices.SortFunc(wall, func(a, b geometry.Point) int { return cmp.Compare(a.Y, b.Y) })
	near, far := wall[0].X, wall[0].X
	for _, point := range wall {
		near, far = min(near, point.X), max(far, point.X)
	}
	// The renderer rounds coordinates to a thousandth of an inch, so a smaller
	// gap is not visible. A line that turns too close to the wall has no room to
	// be shortened, so it keeps its end.
	if far-near < 0.0005 || length+near < epsilon {
		return track, nil
	}

	// The polygon overlaps the line, so that no seam shows between them.
	overlap := min(half, (length+near)/2)
	endCap := []geometry.Point{at(near-overlap, -half)}
	for _, point := range wall {
		endCap = append(endCap, at(point.X, point.Y))
	}
	endCap = append(endCap, at(near-overlap, half))
	shortened := slices.Clone(track)
	shortened[last] = at(near, 0)
	return shortened, endCap
}
