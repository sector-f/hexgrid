// Package geometry provides low-level inch-based geometry, collision checks, and SVG rendering.
// It intentionally has no dependency on the grid-oriented hexgrid package.
package geometry

import (
	"cmp"
	"encoding/xml"
	"fmt"
	"html"
	"math"
	"strconv"
	"strings"

	svgo "github.com/ajstarks/svgo"
)

const (
	unitsPerInch     = 1000.0
	cssPixelsPerInch = 96.0
	pointsPerInch    = 72.0
	sqrt3            = 1.7320508075688772935
	epsilon          = 1e-9
	vectorEpsilon    = 1e-12
	hexSideCount     = 6
	degreesPerSide   = 60.0

	innerDetailStrokeScale = 0.78
)

// Point is a position in model-space inches.
type Point struct {
	X, Y float64
}

// Rect is an axis-aligned rectangle in model-space inches.
type Rect struct {
	MinX, MinY float64
	MaxX, MaxY float64
}

// TextMetrics describes the glyph's ink bounds relative to its text origin and baseline.
// Its values use model-space inches, matching the rest of the geometry API.
type TextMetrics struct {
	MinX, MinY float64
	MaxX, MaxY float64
}

func (m TextMetrics) Width() float64  { return m.MaxX - m.MinX }
func (m TextMetrics) Height() float64 { return m.MaxY - m.MinY }

// Grid describes the visible hexagonal lattice. Dimensions are in inches. A
// StrokeWidth of zero omits the grid from the output.
type Grid struct {
	Pitch       float64
	Radius      float64
	StrokeWidth float64
	OmitPartial bool
}

// ComponentStyle selects how many concentric hexagons make up a component, or
// whether the component is a filled hexagon.
type ComponentStyle uint8

const (
	ComponentStyleSingle ComponentStyle = iota + 1
	ComponentStyleDouble
	ComponentStyleTriple
	// ComponentStyleFilled draws the outer hexagon filled with the stroke color
	// instead of as an outline. Its outer edge lies where the outer edge of a
	// single outline would lie.
	ComponentStyleFilled
)

// HexagonCount reports the number of hexagons rendered by the style. A filled
// component counts as one hexagon. It returns zero for an invalid style.
func (style ComponentStyle) HexagonCount() int {
	switch style {
	case ComponentStyleSingle, ComponentStyleFilled:
		return 1
	case ComponentStyleDouble:
		return 2
	case ComponentStyleTriple:
		return 3
	default:
		return 0
	}
}

// Component is the visual geometry of one circuit component. Index is an opaque ID
// used to associate labels with components; it need not be sequential. A zero
// Style draws only the outer outline.
type Component struct {
	Index  int
	X, Y   float64
	Radius float64
	Style  ComponentStyle
	// Color is the color of the component. If it is empty, the component has the
	// color of its layer.
	Color string
	// Dimming is how much of its light the component lacks, from 0 to 1. The
	// component's label has the same dimming. Only RenderLight uses it.
	Dimming float64
}

// Trace is one polyline. A scene may contain traces that cross components or each other;
// the renderer draws the provided geometry without applying circuit-validity rules.
// HideTerminal prevents TrimEndpoint from shortening the final point, allowing a
// high-level grid trace to terminate exactly at a component boundary without a pad.
// The renderer draws a trace with round line caps, so each end of the line extends
// half the stroke width past its end point. If FlatEnds is true, the renderer draws
// the trace with flat (butt) line caps instead, so that both ends stop exactly at
// their end points. A flat end is perpendicular to the line, so it does not meet
// a wall that crosses the line at another angle or that turns a corner. EndCaps
// holds polygons that the renderer fills with the trace's color to close the gap
// between such an end and the wall.
//
// If Closed is true, the last point of the trace equals its first point, and the
// renderer draws the trace as a closed outline. The two ends of the trace then
// join at that point in the same way as the segments join at any other corner,
// and the renderer ignores HideTerminal, FlatEnds, EndCaps, and Stops.
type Trace struct {
	Points       []Point
	HideTerminal bool
	FlatEnds     bool
	EndCaps      [][]Point
	Closed       bool
	// Color is the color of the trace. If it is empty, the trace has the color of
	// its layer.
	Color string
	// Stops holds the colors along the trace, in the order of their offsets. If it
	// is not empty, the renderer ignores Color, FlatEnds, and EndCaps.
	Stops []ColorStop
	// StrokeWidth is the width of the trace. If it is zero, the trace has the
	// TraceStrokeWidth of the scene.
	StrokeWidth float64
	// Dimming is how much of its light the trace lacks, from 0 to 1. Only
	// RenderLight uses it.
	Dimming float64
}

// Terminal is a circular trace endpoint. The renderer outlines a circle of the
// given radius with the scene's trace stroke width. If Solid is true, it also
// fills the circle, so the terminal is a disc with the same outer radius. A solid
// terminal with a radius of zero is a disc as wide as a trace, which looks like
// a round line cap.
type Terminal struct {
	X, Y   float64
	Radius float64
	Solid  bool
	// Dimming is how much of its light the terminal lacks, from 0 to 1. Only
	// RenderLight uses it.
	Dimming float64
}

// isDisc reports whether the terminal has no hole when a line of the given width
// draws it.
func (t Terminal) isDisc(strokeWidth float64) bool {
	return t.Solid || t.Radius <= strokeWidth/2
}

// Label is an already placed label. X and Y are the text origin and baseline; Bounds
// is the padded label rectangle used by TryPlaceLabel to keep later labels separated.
// Side is the side of the component that the label sits beside, from 0 to 5. It is
// 0 for a label inside its component.
type Label struct {
	ComponentIndex int
	Text           string
	X, Y           float64
	Anchor         string
	Bounds         Rect
	Inside         bool
	Side           int
}

// Layer is one set of traces, components, terminal pads, and labels that the
// renderer draws with its own color and glow settings. Every layer uses the
// scene's stroke widths, node radius, inner hexagon scales, and label font.
type Layer struct {
	// Name prefixes the IDs of the layer's SVG elements. It must match
	// ^[a-z][a-z0-9-]*$ and be unique within the scene.
	Name string
	// Color is the color of the layer's traces, components, and terminal pads.
	// If Color is empty, the layer uses the scene's Color.
	Color string
	// GlowEnabled applies a neon glow to the layer's traces, components, and
	// terminal pads.
	GlowEnabled bool
	// GlowStyle selects how the glow looks. It is one of the GlowStyle
	// constants, and an empty value means GlowStyleSoft.
	GlowStyle string
	// GlowBlurRadius is the Gaussian blur standard deviation, in inches.
	GlowBlurRadius float64
	// GlowOpacity controls the opacity of the blurred glow (0-1).
	GlowOpacity float64
	Components  []Component
	Traces      []Trace
	Terminals   []Terminal
	// Labels holds the layer's placed labels. The ComponentIndex of each label
	// matches the Index of one of the layer's components.
	Labels []Label
}

// Scene describes both the geometry to draw and its visual styling. Coordinates
// and dimensions use inches. Color is the default color of the grid, the layers,
// and the labels. If GridColor is empty, the grid uses Color. If LabelColor is
// empty, each layer draws its labels in the layer's color.
//
// The renderer draws the background fill, the tiles, and the grid first. It
// then draws the layers in order, so that each layer appears above the layers
// before it. Within a layer, it draws the traces, the components, the labels,
// and then the terminal pads. A layer whose GlowStyle has white cores draws its
// labels last.
//
// If the scene has a Frame, the renderer draws the tiles, the grid, and the
// layers smaller, inside the frame. The background still fills the canvas.
//
// If Outline does not cover the whole canvas, the renderer fills only the
// outline with the background color, and it clips the grid and the layers to
// the outline, so that lines that run past a slanted side end at that side.
type Scene struct {
	Width, Height float64
	Orientation   string
	Color         string
	GridColor     string
	Background    string
	// Outline is the area that the design fills. Its zero value is the whole
	// canvas.
	Outline Outline

	Grid  Grid
	Tiles Tiles
	// Regions divides cells of the grid among parts of the design. Only the
	// tile styles that color regions draw them.
	Regions []Region
	Layers  []Layer
	// Screens holds the parts of the design that show screens. It is nil if nobody marked them, and
	// it is empty if there are none. Only RenderLight uses it.
	Screens []Screen
	// Frame is the border with text around the design.
	Frame Frame
	// Wear removes parts of the design and of the frame.
	Wear Wear

	ComponentStrokeWidth        float64
	ComponentMiddleHexagonScale float64
	ComponentInnerHexagonScale  float64
	TraceStrokeWidth            float64
	NodeRadius                  float64

	LabelColor      string
	LabelFontFamily string
	// LabelFontSize is the label font size in physical points (1/72 inch).
	LabelFontSize float64

	// Metadata is text that Render stores in a <metadata> element whose ID is
	// MetadataElementID. Render escapes the text. If Metadata is empty, Render
	// omits the element.
	Metadata string

	// lightOnly makes Render draw what RenderLight describes.
	lightOnly bool
}

// LabelRequest describes one attempt to place text beside a component or inside it.
// Layer is the index in Scene.Layers of the layer that holds the component, and
// ComponentIndex matches the component's Index. Side is 0..5 for external
// placement; it is ignored when Inside is true. Metrics are the measured glyph
// bounds relative to the text origin and baseline. A label cannot be placed inside
// a filled component.
type LabelRequest struct {
	Layer          int
	ComponentIndex int
	Text           string
	Metrics        TextMetrics
	Side           int
	Inside         bool
	Gap            float64
	Padding        float64
	ObjectGap      float64
}

// TryPlaceLabel calculates and validates one label placement. It returns an error when
// the requested position does not fit on the canvas or intersects occupied geometry.
// It does not mutate the scene. After a successful placement, the caller appends
// the returned label to the Labels of the request's layer.
func TryPlaceLabel(scene Scene, request LabelRequest) (Label, error) {
	owner, err := findComponent(scene, request.Layer, request.ComponentIndex)
	if err != nil {
		return Label{}, err
	}
	for _, value := range []float64{
		request.Metrics.MinX, request.Metrics.MinY, request.Metrics.MaxX, request.Metrics.MaxY,
		request.Gap, request.Padding, request.ObjectGap,
	} {
		if math.IsNaN(value) || math.IsInf(value, 0) {
			return Label{}, fmt.Errorf("label placement measurements and gaps must be finite")
		}
	}
	if request.Metrics.Width() < 0 || request.Metrics.Height() < 0 || request.Gap < 0 || request.Padding < 0 || request.ObjectGap < 0 {
		return Label{}, fmt.Errorf("label dimensions and gaps must be non-negative")
	}
	if !request.Inside && (request.Side < 0 || request.Side >= hexSideCount) {
		return Label{}, fmt.Errorf("label side %d is outside the valid range 0..5", request.Side)
	}
	if request.Inside && owner.Style == ComponentStyleFilled {
		return Label{}, fmt.Errorf("label %q cannot be placed inside a filled component", request.Text)
	}

	width := request.Metrics.Width() + 2*request.Padding
	height := request.Metrics.Height() + 2*request.Padding
	bounds := Rect{}
	if request.Inside {
		bounds = Rect{
			MinX: owner.X - width/2,
			MinY: owner.Y - height/2,
			MaxX: owner.X + width/2,
			MaxY: owner.Y + height/2,
		}
	} else {
		candidate := externalLabelCandidate(owner, request.Text, request.Metrics, width, height, request.Gap, OrientationBaseAngle(scene.Orientation), request.Padding, request.Side)
		bounds = candidate.Bounds
	}

	label := Label{
		ComponentIndex: owner.Index,
		Text:           request.Text,
		X:              bounds.MinX + request.Padding - request.Metrics.MinX,
		Y:              bounds.MinY + request.Padding - request.Metrics.MinY,
		Anchor:         "start",
		Bounds:         bounds,
		Inside:         request.Inside,
	}
	if !request.Inside {
		label.Side = request.Side
	}
	if err := labelFits(scene, request.Layer, owner, label, request); err != nil {
		return Label{}, fmt.Errorf("label %q does not fit: %w", request.Text, err)
	}
	return label, nil
}

// findComponent returns the component whose Index is index in the layer of the
// scene with the given index in Scene.Layers.
func findComponent(scene Scene, layer, index int) (Component, error) {
	if layer < 0 || layer >= len(scene.Layers) {
		return Component{}, fmt.Errorf("layer index %d does not exist in the scene", layer)
	}
	for _, component := range scene.Layers[layer].Components {
		if component.Index == index {
			return component, nil
		}
	}
	return Component{}, fmt.Errorf("component index %d does not exist in layer %q", index, scene.Layers[layer].Name)
}

// ExternalLabelCandidates returns the six unvalidated placements for a text rectangle.
// width and height include any requested text padding; padding is used to calculate
// the SVG text origin from measured glyph metrics. This is useful when a caller wants
// to inspect or order candidate positions before checking each one with TryPlaceLabel.
func ExternalLabelCandidates(component Component, text string, metrics TextMetrics, width, height, gap, baseAngle, padding float64) []Label {
	positions := make([]Label, 0, hexSideCount)
	for side := 0; side < hexSideCount; side++ {
		positions = append(positions, externalLabelCandidate(component, text, metrics, width, height, gap, baseAngle, padding, side))
	}
	return positions
}

func externalLabelCandidate(component Component, text string, metrics TextMetrics, width, height, gap, baseAngle, padding float64, side int) Label {
	theta := baseAngle + (degreesPerSide*float64(side))*math.Pi/180.0
	normal := Point{X: math.Cos(theta), Y: math.Sin(theta)}
	apothem := component.Radius * sqrt3 / 2
	sidePoint := Point{X: component.X + apothem*normal.X, Y: component.Y + apothem*normal.Y}
	centerX := sidePoint.X + normal.X*gap + AxisSign(normal.X)*width/2
	centerY := sidePoint.Y + normal.Y*gap + AxisSign(normal.Y)*height/2
	bounds := Rect{
		MinX: centerX - width/2,
		MinY: centerY - height/2,
		MaxX: centerX + width/2,
		MaxY: centerY + height/2,
	}
	return Label{
		ComponentIndex: component.Index,
		Text:           text,
		X:              bounds.MinX + padding - metrics.MinX,
		Y:              bounds.MinY + padding - metrics.MinY,
		Anchor:         "start",
		Bounds:         bounds,
		Side:           side,
	}
}

// AxisSign returns -1, 0, or 1, treating floating-point residues near zero as zero.
func AxisSign(value float64) float64 { return axisSign(value) }

// labelFits reports an error if candidate, a label of the component owner in the
// layer with the index ownerLayer, leaves the canvas or comes too close to the
// geometry or the labels of any layer.
func labelFits(scene Scene, ownerLayer int, owner Component, candidate Label, request LabelRequest) error {
	bounds := candidate.Bounds
	for _, value := range []float64{bounds.MinX, bounds.MinY, bounds.MaxX, bounds.MaxY} {
		if math.IsNaN(value) || math.IsInf(value, 0) {
			return fmt.Errorf("label bounds are not finite")
		}
	}
	if bounds.MinX < request.ObjectGap || bounds.MinY < request.ObjectGap ||
		bounds.MaxX > scene.Width-request.ObjectGap || bounds.MaxY > scene.Height-request.ObjectGap {
		return fmt.Errorf("label extends beyond the canvas")
	}
	// The outline is convex, so the label lies inside it if its corners do.
	for _, corner := range rectCorners(bounds) {
		if !scene.Outline.Contains(corner, scene.Width, scene.Height, request.ObjectGap) {
			return fmt.Errorf("label extends beyond the outline")
		}
	}

	baseAngle := OrientationBaseAngle(scene.Orientation)
	if candidate.Inside {
		inset := math.Max(request.Gap, scene.ComponentStrokeWidth/2+request.ObjectGap)
		if !rectFitsInsideHex(bounds, owner, baseAngle, inset) {
			return fmt.Errorf("label does not fit inside its component")
		}
	}

	// Treat the entire component polygon as occupied, not just its thin outline.
	componentCheck := expandRect(bounds, request.ObjectGap)
	// An external label sits Gap away from its owner, so Gap alone controls that
	// distance. Checking the owner without the ObjectGap expansion prevents a Gap
	// that is not larger than ObjectGap from rejecting every external label.
	ownerCheck := expandRect(bounds, -epsilon)
	for l, layer := range scene.Layers {
		for _, component := range layer.Components {
			isOwner := l == ownerLayer && component.Index == owner.Index
			if candidate.Inside && isOwner {
				continue
			}
			// A component of another layer at the owner's position is part of
			// the same visual object as the owner, so an external label treats it
			// like the owner.
			check := componentCheck
			if isOwner || (!candidate.Inside && component.X == owner.X && component.Y == owner.Y) {
				check = ownerCheck
			}
			if rectIntersectsPolygon(check, HexVertices(component.X, component.Y, component.Radius, scene.Orientation)) {
				return fmt.Errorf("label intersects component %d of layer %q", component.Index, layer.Name)
			}
		}

		for _, existing := range layer.Labels {
			if rectsOverlap(expandRect(bounds, request.ObjectGap), existing.Bounds) {
				return fmt.Errorf("label overlaps an existing label of layer %q", layer.Name)
			}
		}

		if err := checkLabelAgainstPaths(scene, bounds, request.ObjectGap, layer.Traces, layer.Terminals); err != nil {
			return fmt.Errorf("layer %q: %w", layer.Name, err)
		}
	}
	return nil
}

// checkLabelAgainstPaths reports an error if bounds comes too close to a trace or
// a terminal pad.
func checkLabelAgainstPaths(scene Scene, bounds Rect, objectGap float64, traces []Trace, terminals []Terminal) error {
	traceClearance := scene.TraceStrokeWidth/2 + objectGap
	for _, trace := range traces {
		if trackIntersectsRect(trace.Points, bounds, traceClearance) {
			return fmt.Errorf("label intersects a trace")
		}
	}
	for _, terminal := range terminals {
		padClearance := terminal.Radius + scene.TraceStrokeWidth/2 + objectGap
		if pointRectDistance(Point{X: terminal.X, Y: terminal.Y}, bounds) <= padClearance {
			return fmt.Errorf("label intersects a terminal")
		}
	}
	return nil
}

// Render serializes a complete scene to SVG. It intentionally does not enforce
// topology or collision constraints; every provided component, trace and terminal is
// drawn in order, even when the geometry overlaps.
func Render(scene Scene) string {
	viewWidth := scene.Width * unitsPerInch
	viewHeight := scene.Height * unitsPerInch

	var out strings.Builder
	canvas := svgo.New(&out)
	canvas.Startraw(
		fmt.Sprintf(`viewBox="0 0 %.3f %.3f"`, viewWidth, viewHeight),
		fmt.Sprintf(`width="%.3f"`, scene.Width*cssPixelsPerInch),
		fmt.Sprintf(`height="%.3f"`, scene.Height*cssPixelsPerInch),
	)

	outlined := !scene.Outline.IsRectangle(scene.Width)
	if bg := strings.ToLower(strings.TrimSpace(scene.Background)); bg != "none" &&
		bg != "transparent" && bg != "" {
		fill := fmt.Sprintf("fill:%s;stroke:none", html.EscapeString(scene.Background))
		canvas.Group(`id="background-fill"`)
		if outlined && !scene.lightOnly {
			drawPolygon(canvas, scene.Outline.Polygon(scene.Width, scene.Height), fill)
		} else {
			canvas.Rect(0, 0, int(math.Round(viewWidth)), int(math.Round(viewHeight)), fill)
		}
		canvas.Gend()
	}

	if scene.Wear.Amount > 0 {
		canvas.Group(fmt.Sprintf(`mask="url(#%s)"`, wearMaskID))
	}
	framed := scene.Frame.Style != ""
	if framed {
		canvas.Group(frameTransform(scene)...)
	}

	// The viewport crops whatever runs past the edges of the canvas. If the
	// outline is narrower than the canvas, a clip path crops whatever runs past
	// the outline in the same way.
	if outlined {
		canvas.Group(fmt.Sprintf(`clip-path="url(#%s)"`, outlineClipPathID))
	}

	drawTiles(canvas, scene)

	// Layer 1: continue grid hexagons beyond the canvas edge unless configured otherwise.
	drawBackgroundGrid(canvas, scene)

	// Each layer follows, with its own color and glow filter. Callers must supply
	// valid names; escaping them keeps the document well formed if they do not.
	for _, layer := range scene.Layers {
		drawLayer(canvas, scene, layer)
	}

	if outlined {
		canvas.Gend()
	}
	if framed {
		canvas.Gend()
		if !scene.lightOnly {
			drawFrame(canvas, scene)
		}
	}
	if scene.Wear.Amount > 0 {
		canvas.Gend()
	}
	canvas.End()
	return insertAfterRootTag(out.String(), metadataElement(scene.Metadata)+screenMapElement(scene)+glowDefinitions(scene)+tileDefinitions(scene)+outlineDefinitions(scene)+frameDefinitions(scene)+wearDefinitions(scene))
}

// layerColor returns the color in which the renderer draws the layer's traces,
// components, and terminal pads.
func layerColor(scene Scene, layer Layer) string {
	if layer.Color == "" {
		return scene.Color
	}
	return layer.Color
}

// drawLayer draws the traces, the components, the labels, and the terminal pads
// of one layer. It draws the hollow terminal pads after the labels to keep their
// outlines visible, except in a glow style with white cores, which draws the
// labels last.
func drawLayer(canvas *svgo.SVG, scene Scene, layer Layer) {
	prefix := html.EscapeString(layer.Name) + "-"
	color := layerColor(scene, layer)
	if layer.hasCore() {
		drawCoredShapes(canvas, scene, prefix, color, layer)
		drawLabels(canvas, scene, prefix, color, layer)
		return
	}
	filter := ""
	if layer.hasBlur() {
		filter = prefix + glowFilterID
	}
	drawTraces(canvas, scene, prefix+"traces", color, filter, layer.Traces)
	drawComponents(canvas, scene, prefix+"components", color, filter, layer.Components)
	drawLabels(canvas, scene, prefix, color, layer)
	drawTerminals(canvas, scene, prefix+"terminal-pads", color, filter, layer.Terminals)
}

// drawLabels draws the labels of one layer, in the color of the layer unless
// the scene has a label color.
func drawLabels(canvas *svgo.SVG, scene Scene, prefix, color string, layer Layer) {
	labelColor := scene.LabelColor
	if labelColor == "" {
		labelColor = color
	}
	canvas.Group(
		fmt.Sprintf(`id="%scomponent-labels"`, prefix),
		fmt.Sprintf(`fill="%s"`, html.EscapeString(labelColor)),
		`stroke="none"`,
	)
	dimming := layer.labelDimming(scene)
	for _, label := range layer.Labels {
		style := fmt.Sprintf(
			"font-family:%s;font-size:%spx;font-kerning:normal;font-variant-ligatures:none;text-anchor:%s",
			cssFontFamily(scene.LabelFontFamily), formatFloat(scene.LabelFontSize*unitsPerInch/pointsPerInch), label.Anchor,
		)
		if paint, dimmed := scene.dimmed(labelColor, dimming[label.ComponentIndex]); dimmed {
			style += ";fill:" + paint
		}
		canvas.Text(userUnits(label.X), userUnits(label.Y), label.Text, html.EscapeString(style))
	}
	canvas.Gend()
}

// groupAttributes returns the attributes of one stroked foreground group. An empty
// filterID leaves the group unfiltered.
func groupAttributes(id, color string, strokeWidth float64, filterID string, extra ...string) []string {
	attributes := []string{
		fmt.Sprintf(`id="%s"`, id),
		`fill="none"`,
		fmt.Sprintf(`stroke="%s"`, html.EscapeString(color)),
		fmt.Sprintf(`stroke-width="%d"`, userUnits(strokeWidth)),
	}
	attributes = append(attributes, extra...)
	if filterID != "" {
		attributes = append(attributes, fmt.Sprintf(`filter="url(#%s)"`, filterID))
	}
	return attributes
}

// drawTraces draws one trace group. It shortens trace ends so that each trace
// stops at the edge of its terminal pad.
func drawTraces(canvas *svgo.SVG, scene Scene, id, color, filterID string, traces []Trace) {
	canvas.Group(groupAttributes(id, color, scene.TraceStrokeWidth, filterID, `stroke-linecap="round"`, `stroke-linejoin="round"`)...)
	for i, trace := range traces {
		points := trace.Points
		paint, dimmed := scene.dimmed(cmp.Or(trace.Color, color), trace.Dimming)
		style := ""
		if dimmed || trace.Color != "" {
			style = "stroke:" + html.EscapeString(paint)
		}
		width := ""
		if trace.StrokeWidth > 0 {
			width = fmt.Sprintf("stroke-width:%dpx", userUnits(trace.StrokeWidth))
			style = joinStyles(width, style)
		}
		if trace.Closed {
			// A polygon repeats its first point implicitly.
			drawPolygon(canvas, points[:len(points)-1], style)
			continue
		}
		if !trace.HideTerminal {
			points = TrimEndpoint(points, scene.NodeRadius)
		}
		if len(trace.Stops) > 0 {
			drawGradientTrace(canvas, scene, fmt.Sprintf("%s-gradient-%d", id, i), points, trace, width)
			continue
		}
		if trace.FlatEnds {
			style = joinStyles("stroke-linecap:butt", style)
		}
		drawPolyline(canvas, points, style)
		for _, endCap := range trace.EndCaps {
			drawPolygon(canvas, endCap, "fill:"+html.EscapeString(paint)+";stroke:none")
		}
	}
	canvas.Gend()
}

// drawComponents draws one group of component outlines and their internal details.
// It fills a filled component with the group's color and also strokes its outline,
// so that its outer edge matches the outer edge of the other styles.
func drawComponents(canvas *svgo.SVG, scene Scene, id, color, filterID string, components []Component) {
	canvas.Group(groupAttributes(id, color, scene.ComponentStrokeWidth, filterID, `stroke-linejoin="round"`)...)
	for _, component := range components {
		outline := HexVertices(component.X, component.Y, component.Radius, scene.Orientation)
		paint, dimmed := scene.dimmed(cmp.Or(component.Color, color), component.Dimming)
		stroke := ""
		if dimmed || component.Color != "" {
			stroke = "stroke:" + html.EscapeString(paint)
		}
		if component.Style == ComponentStyleFilled {
			drawPolygon(canvas, outline, joinStyles("fill:"+html.EscapeString(paint), stroke))
			continue
		}
		drawPolygon(canvas, outline, stroke)
		for _, scale := range componentInnerScales(scene, component) {
			inner := HexVertices(component.X, component.Y, component.Radius*scale, scene.Orientation)
			width := fmt.Sprintf("stroke-width:%dpx", userUnits(scene.ComponentStrokeWidth*innerDetailStrokeScale))
			drawPolygon(canvas, inner, joinStyles(width, stroke))
		}
	}
	canvas.Gend()
}

// drawTerminals draws one group of terminal pads. A pad is a hollow ring, unless
// it is solid or its outline is so wide that it leaves no hole. drawTerminals
// also draws a pad without a hole as a disc, because some SVG renderers leave a gap in the middle of a circle
// whose stroke is wider than its diameter.
func drawTerminals(canvas *svgo.SVG, scene Scene, id, color, filterID string, terminals []Terminal) {
	canvas.Group(groupAttributes(id, color, scene.TraceStrokeWidth, filterID)...)
	for _, terminal := range terminals {
		paint, dimmed := scene.dimmed(color, terminal.Dimming)
		if terminal.isDisc(scene.TraceStrokeWidth) {
			canvas.Circle(userUnits(terminal.X), userUnits(terminal.Y), userUnits(terminal.Radius+scene.TraceStrokeWidth/2),
				fmt.Sprintf("fill:%s;stroke:none", html.EscapeString(paint)))
			continue
		}
		if dimmed {
			canvas.Circle(userUnits(terminal.X), userUnits(terminal.Y), userUnits(terminal.Radius), "stroke:"+paint)
			continue
		}
		canvas.Circle(userUnits(terminal.X), userUnits(terminal.Y), userUnits(terminal.Radius))
	}
	canvas.Gend()
}

func drawBackgroundGrid(canvas *svgo.SVG, scene Scene) {
	gridColor := strings.TrimSpace(scene.GridColor)
	if gridColor == "" {
		gridColor = scene.Color
	}
	if scene.Grid.StrokeWidth == 0 || isNoPaint(gridColor) {
		return
	}
	canvas.Group(
		`id="background-grid"`,
		`fill="none"`,
		fmt.Sprintf(`stroke="%s"`, html.EscapeString(gridColor)),
		fmt.Sprintf(`stroke-width="%d"`, userUnits(scene.Grid.StrokeWidth)),
		`stroke-linejoin="round"`,
	)
	for _, cell := range gridCells(scene.Width, scene.Height, scene.Grid.Pitch, scene.Orientation, -scene.Grid.Radius) {
		center := cell.center
		// The clip path hides a hexagon that lies wholly outside the outline,
		// so the renderer leaves it out.
		if !scene.Outline.Contains(center, scene.Width, scene.Height, -scene.Grid.Radius) {
			continue
		}
		if scene.Grid.OmitPartial && !hexagonFullyInsideOutline(
			center.X, center.Y, scene.Grid.Radius, scene.Grid.StrokeWidth,
			scene.Width, scene.Height, scene.Orientation, scene.Outline,
		) {
			continue
		}
		drawPolygon(canvas, HexVertices(center.X, center.Y, scene.Grid.Radius, scene.Orientation), "")
	}
	canvas.Gend()
}

// isNoPaint reports whether an SVG paint value draws nothing.
func isNoPaint(paint string) bool {
	paint = strings.TrimSpace(paint)
	return strings.EqualFold(paint, "none") || strings.EqualFold(paint, "transparent")
}

// glowFilterID is the suffix of the ID of each layer's glow filter. A layer's
// filter ID is this suffix with the layer's name and a hyphen in front of it.
const glowFilterID = "hexgrid-neon-glow"

// MetadataElementID is the ID of the <metadata> element that holds Scene.Metadata.
const MetadataElementID = "hexgrid-generation"

// metadataElement returns the <metadata> element that holds metadata, or an empty
// string if metadata is empty.
func metadataElement(metadata string) string {
	if metadata == "" {
		return ""
	}
	var content strings.Builder
	// EscapeText fails only if the writer fails, and a strings.Builder never does.
	_ = xml.EscapeText(&content, []byte(metadata))
	return fmt.Sprintf(`<metadata id="%s">%s</metadata>`, MetadataElementID, content.String())
}

// insertAfterRootTag inserts content immediately after the opening <svg> tag.
func insertAfterRootTag(svg, content string) string {
	rootStart := strings.Index(svg, "<svg")
	if rootStart < 0 {
		return svg
	}
	rootEnd := strings.Index(svg[rootStart:], ">")
	if rootEnd < 0 {
		return svg
	}
	insertAt := rootStart + rootEnd + 1
	return svg[:insertAt] + content + svg[insertAt:]
}

// glowDefinitions returns one <defs> element, which holds a filter for each layer
// that glows with a blur. It returns an empty string if no layer does. The
// filter region uses SVG user coordinates with a generous margin so blurred
// strokes are not clipped.
func glowDefinitions(scene Scene) string {
	var filters strings.Builder
	for _, layer := range scene.Layers {
		if layer.hasBlur() {
			id := html.EscapeString(layer.Name) + "-" + glowFilterID
			filters.WriteString(glowFilter(scene, id, layer))
		}
	}
	if filters.Len() == 0 {
		return ""
	}
	return "<defs>" + filters.String() + "</defs>"
}

// glowFilter returns the glow filter definition of one layer. The filter of
// GlowStyleSoft blurs the lines and draws the lines themselves above the blur.
// The filter of GlowStyleLaser only blurs, because the layer draws its halo
// apart from its lines.
func glowFilter(scene Scene, id string, layer Layer) string {
	blurRadius, opacity := layer.GlowBlurRadius, layer.GlowOpacity
	margin := blurRadius * unitsPerInch * 4
	merge := `<feMerge><feMergeNode in="glow"/><feMergeNode in="SourceGraphic"/></feMerge>`
	if layer.hasCore() {
		merge = ""
	}
	format := func(value float64) string {
		return strconv.FormatFloat(value, 'f', 3, 64)
	}
	return fmt.Sprintf(
		`<filter id="%s" x="%s" y="%s" width="%s" height="%s" filterUnits="userSpaceOnUse" primitiveUnits="userSpaceOnUse" color-interpolation-filters="sRGB"><feGaussianBlur in="SourceGraphic" stdDeviation="%s" result="blur"/><feComponentTransfer in="blur" result="glow"><feFuncA type="linear" slope="%s"/></feComponentTransfer>%s</filter>`,
		id, format(-margin), format(-margin),
		format(scene.Width*unitsPerInch+2*margin), format(scene.Height*unitsPerInch+2*margin),
		format(blurRadius*unitsPerInch), format(opacity), merge,
	)
}

func componentInnerScales(scene Scene, component Component) []float64 {
	switch component.Style {
	case ComponentStyleDouble:
		return []float64{scene.ComponentMiddleHexagonScale}
	case ComponentStyleTriple:
		return []float64{scene.ComponentMiddleHexagonScale, scene.ComponentInnerHexagonScale}
	default:
		return nil
	}
}

// OffsetPolyline returns a copy of points shifted sideways by offset inches. At each
// bend it intersects the two shifted segments to form a miter, so that the result
// stays parallel to the input. It returns an unshifted copy if offset is zero or if
// the polyline has fewer than two points or a zero-length segment.
func OffsetPolyline(points []Point, offset float64) []Point {
	if len(points) < 2 || math.Abs(offset) < vectorEpsilon {
		return append([]Point(nil), points...)
	}
	directions := make([]Point, len(points)-1)
	normals := make([]Point, len(points)-1)
	for i := 0; i < len(points)-1; i++ {
		delta := sub(points[i+1], points[i])
		length := math.Hypot(delta.X, delta.Y)
		if length < vectorEpsilon {
			return append([]Point(nil), points...)
		}
		directions[i] = Point{X: delta.X / length, Y: delta.Y / length}
		normals[i] = Point{X: -directions[i].Y, Y: directions[i].X}
	}
	result := make([]Point, 0, len(points))
	result = append(result, addPoint(points[0], scalePoint(normals[0], offset)))
	for i := 1; i < len(points)-1; i++ {
		p := points[i]
		line1 := addPoint(p, scalePoint(normals[i-1], offset))
		line2 := addPoint(p, scalePoint(normals[i], offset))
		denominator := cross(directions[i-1], directions[i])
		if math.Abs(denominator) < epsilon {
			result = append(result, line1)
			continue
		}
		t := cross(sub(line2, line1), directions[i]) / denominator
		result = append(result, addPoint(line1, scalePoint(directions[i-1], t)))
	}
	last := len(points) - 1
	result = append(result, addPoint(points[last], scalePoint(normals[last-1], offset)))
	return result
}

// OffsetClosedPolyline returns a copy of a closed polyline shifted sideways by
// offset inches. The last point of a closed polyline equals its first point.
// OffsetClosedPolyline forms a miter at every bend in the same way as
// OffsetPolyline, and it also forms a miter at the closing point between the
// last segment and the first segment, so that the result is closed as well.
func OffsetClosedPolyline(points []Point, offset float64) []Point {
	n := len(points)
	if n < 3 {
		return OffsetPolyline(points, offset)
	}
	// Surround the polyline with the segments that meet it at the closing
	// point. OffsetPolyline then treats the closing point like any other bend
	// at both ends of the polyline.
	extended := make([]Point, 0, n+2)
	extended = append(extended, points[n-2])
	extended = append(extended, points...)
	extended = append(extended, points[1])
	shifted := OffsetPolyline(extended, offset)
	return shifted[1 : len(shifted)-1]
}

func addPoint(a, b Point) Point { return Point{X: a.X + b.X, Y: a.Y + b.Y} }
func scalePoint(point Point, scale float64) Point {
	return Point{X: point.X * scale, Y: point.Y * scale}
}

// OrientationBaseAngle returns the angle, in radians, of the outward normal of a
// hexagon's side 0. It is 30 degrees for flat orientation and -60 degrees otherwise.
func OrientationBaseAngle(orientation string) float64 {
	if orientation == "flat" {
		return 30 * math.Pi / 180
	}
	return -60 * math.Pi / 180
}

// HexVertices returns the six corners of a regular hexagon. Pointy orientation starts
// at the top; flat orientation starts at the right.
func HexVertices(cx, cy, radius float64, orientation string) []Point {
	start := -90.0
	if orientation == "flat" {
		start = 0
	}
	vertices := make([]Point, hexSideCount)
	for i := range vertices {
		a := (start + degreesPerSide*float64(i)) * math.Pi / 180
		vertices[i] = Point{X: cx + radius*math.Cos(a), Y: cy + radius*math.Sin(a)}
	}
	return vertices
}

// PointInsideHexWithMargin checks whether a point is within a regular hexagon's
// six half-planes after insetting every side by margin.
func PointInsideHexWithMargin(point Point, center Point, radius, baseAngle, margin float64) bool {
	allowed := radius*sqrt3/2 - margin
	if allowed <= 0 {
		return false
	}
	delta := Point{X: point.X - center.X, Y: point.Y - center.Y}
	for side := 0; side < hexSideCount; side++ {
		theta := baseAngle + (degreesPerSide*float64(side))*math.Pi/180.0
		normal := Point{X: math.Cos(theta), Y: math.Sin(theta)}
		if dot(delta, normal) > allowed+epsilon {
			return false
		}
	}
	return true
}

// PointInPolygon reports whether point lies inside a simple polygon using ray casting.
func PointInPolygon(point Point, polygon []Point) bool {
	x, y := point.X, point.Y
	inside := false
	j := len(polygon) - 1
	for i := 0; i < len(polygon); i++ {
		xi, yi, xj, yj := polygon[i].X, polygon[i].Y, polygon[j].X, polygon[j].Y
		if (yi > y) != (yj > y) {
			xIntersect := (xj-xi)*(y-yi)/(yj-yi) + xi
			if x < xIntersect {
				inside = !inside
			}
		}
		j = i
	}
	return inside
}

// SegmentsIntersect treats touching endpoints and collinear overlap as intersections.
func SegmentsIntersect(a, b, c, d Point) bool {
	ab, cd, ac := sub(b, a), sub(d, c), sub(c, a)
	denominator := cross(ab, cd)
	if math.Abs(denominator) < epsilon {
		if math.Abs(cross(ac, ab)) > epsilon {
			return false
		}
		axis := 0
		if math.Abs(ab.Y) > math.Abs(ab.X) {
			axis = 1
		}
		var aa, bb, cc, dd float64
		if axis == 0 {
			aa, bb, cc, dd = a.X, b.X, c.X, d.X
		} else {
			aa, bb, cc, dd = a.Y, b.Y, c.Y, d.Y
		}
		if aa > bb {
			aa, bb = bb, aa
		}
		if cc > dd {
			cc, dd = dd, cc
		}
		return math.Max(aa, cc) <= math.Min(bb, dd)+epsilon
	}
	t := cross(ac, cd) / denominator
	u := cross(ac, ab) / denominator
	return t >= -epsilon && t <= 1+epsilon && u >= -epsilon && u <= 1+epsilon
}

// gridCell is one cell of the background grid: its axial position and its
// physical center.
type gridCell struct {
	q, r   int
	center Point
}

// gridCells returns the cells of the background grid whose centers lie on the
// canvas, at least margin inches from its edges.
// Iteration order and floating-point operation order match the historical grid scan.
func gridCells(width, height, pitch float64, orientation string, margin float64) []gridCell {
	if pitch <= 0 || math.IsNaN(pitch) || math.IsInf(pitch, 0) ||
		width < 0 || height < 0 || math.IsNaN(width) || math.IsNaN(height) ||
		math.IsInf(width, 0) || math.IsInf(height, 0) {
		return nil
	}
	limit := int(math.Ceil((width+height)/pitch)) + 3
	result := make([]gridCell, 0)
	baseAngle := OrientationBaseAngle(orientation)
	theta1 := baseAngle + math.Pi/3
	cosBase, sinBase := math.Cos(baseAngle), math.Sin(baseAngle)
	cosNext, sinNext := math.Cos(theta1), math.Sin(theta1)
	for q := -limit; q <= limit; q++ {
		for r := -limit; r <= limit; r++ {
			center := Point{
				X: width/2 + pitch*(float64(q)*cosBase+float64(r)*cosNext),
				Y: height/2 + pitch*(float64(q)*sinBase+float64(r)*sinNext),
			}
			if margin <= center.X && center.X <= width-margin && margin <= center.Y && center.Y <= height-margin {
				result = append(result, gridCell{q: q, r: r, center: center})
			}
		}
	}
	return result
}

// hexagonFullyInsideOutline reports whether the stroked outline of a hexagon
// lies wholly inside the outline of a canvas of the given size.
func hexagonFullyInsideOutline(cx, cy, radius, strokeWidth, width, height float64, orientation string, outline Outline) bool {
	margin := strokeWidth / 2
	for _, vertex := range HexVertices(cx, cy, radius, orientation) {
		if !outline.Contains(vertex, width, height, margin) {
			return false
		}
	}
	return true
}

// TrimEndpoint returns a copy of a trace shortened at its final point by radius.
// The original trace is never modified.
func TrimEndpoint(track []Point, radius float64) []Point {
	trimmed := append([]Point(nil), track...)
	if len(trimmed) < 2 {
		return trimmed
	}
	end := trimmed[len(trimmed)-1]
	prev := trimmed[len(trimmed)-2]
	dx, dy := end.X-prev.X, end.Y-prev.Y
	segmentLength := math.Hypot(dx, dy)
	if segmentLength <= radius {
		return trimmed[:len(trimmed)-1]
	}
	trimmed[len(trimmed)-1] = Point{
		X: end.X - dx/segmentLength*radius,
		Y: end.Y - dy/segmentLength*radius,
	}
	return trimmed
}

func drawPolygon(canvas *svgo.SVG, points []Point, style string) {
	x, y := make([]int, len(points)), make([]int, len(points))
	for i, point := range points {
		x[i], y[i] = userUnits(point.X), userUnits(point.Y)
	}
	if style == "" {
		canvas.Polygon(x, y)
	} else {
		canvas.Polygon(x, y, style)
	}
}

func drawPolyline(canvas *svgo.SVG, points []Point, style string) {
	x, y := make([]int, len(points)), make([]int, len(points))
	for i, point := range points {
		x[i], y[i] = userUnits(point.X), userUnits(point.Y)
	}
	if style == "" {
		canvas.Polyline(x, y)
	} else {
		canvas.Polyline(x, y, style)
	}
}

func userUnits(inches float64) int { return int(math.Round(inches * unitsPerInch)) }
func formatFloat(v float64) string { return strconv.FormatFloat(v, 'f', -1, 64) }

func cssFontFamily(name string) string {
	name = strings.TrimSpace(name)
	lower := strings.ToLower(name)
	switch lower {
	case "serif", "sans-serif", "monospace", "cursive", "fantasy", "system-ui",
		"ui-serif", "ui-sans-serif", "ui-monospace", "ui-rounded", "emoji", "math", "fangsong":
		return lower
	}
	quoted := strings.NewReplacer(
		`\`, `\\`,
		`'`, `\'`,
		"\n", " ",
		"\r", " ",
		"\t", " ",
	).Replace(name)
	return "'" + quoted + "'"
}

func axisSign(value float64) float64 {
	if value > epsilon {
		return 1
	}
	if value < -epsilon {
		return -1
	}
	return 0
}

func rectFitsInsideHex(rect Rect, component Component, baseAngle, margin float64) bool {
	for _, corner := range rectCorners(rect) {
		if !PointInsideHexWithMargin(corner, Point{X: component.X, Y: component.Y}, component.Radius, baseAngle, margin) {
			return false
		}
	}
	return true
}

func rectIntersectsPolygon(rect Rect, polygon []Point) bool {
	corners := rectCorners(rect)
	for _, corner := range corners {
		if PointInPolygon(corner, polygon) {
			return true
		}
	}
	for _, vertex := range polygon {
		if pointInRect(vertex, rect) {
			return true
		}
	}
	rectEdges := rectEdgePairs(rect)
	for i, vertex := range polygon {
		next := polygon[(i+1)%len(polygon)]
		for _, edge := range rectEdges {
			if SegmentsIntersect(vertex, next, edge[0], edge[1]) {
				return true
			}
		}
	}
	return false
}

func trackIntersectsRect(track []Point, rect Rect, clearance float64) bool {
	checked := expandRect(rect, clearance)
	for i := 0; i+1 < len(track); i++ {
		a, b := track[i], track[i+1]
		if pointInRect(a, checked) || pointInRect(b, checked) {
			return true
		}
		for _, edge := range rectEdgePairs(checked) {
			if SegmentsIntersect(a, b, edge[0], edge[1]) {
				return true
			}
		}
	}
	return false
}

func pointRectDistance(point Point, rect Rect) float64 {
	closest := Point{
		X: math.Max(rect.MinX, math.Min(rect.MaxX, point.X)),
		Y: math.Max(rect.MinY, math.Min(rect.MaxY, point.Y)),
	}
	return math.Hypot(point.X-closest.X, point.Y-closest.Y)
}

func pointInRect(point Point, rect Rect) bool {
	return point.X >= rect.MinX && point.X <= rect.MaxX &&
		point.Y >= rect.MinY && point.Y <= rect.MaxY
}

func rectsOverlap(a, b Rect) bool {
	return a.MinX < b.MaxX && a.MaxX > b.MinX &&
		a.MinY < b.MaxY && a.MaxY > b.MinY
}

func expandRect(rect Rect, amount float64) Rect {
	return Rect{MinX: rect.MinX - amount, MinY: rect.MinY - amount, MaxX: rect.MaxX + amount, MaxY: rect.MaxY + amount}
}

func rectCorners(rect Rect) []Point {
	return []Point{
		{X: rect.MinX, Y: rect.MinY},
		{X: rect.MaxX, Y: rect.MinY},
		{X: rect.MaxX, Y: rect.MaxY},
		{X: rect.MinX, Y: rect.MaxY},
	}
}

func rectEdgePairs(rect Rect) [][2]Point {
	corners := rectCorners(rect)
	return [][2]Point{
		{corners[0], corners[1]},
		{corners[1], corners[2]},
		{corners[2], corners[3]},
		{corners[3], corners[0]},
	}
}

func dot(a, b Point) float64   { return a.X*b.X + a.Y*b.Y }
func cross(a, b Point) float64 { return a.X*b.Y - a.Y*b.X }
func sub(a, b Point) Point     { return Point{X: a.X - b.X, Y: a.Y - b.Y} }
