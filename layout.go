package hexgrid

import (
	"cmp"
	"fmt"
	"math"
	"regexp"

	"github.com/sector-f/hexgrid/geometry"
	"github.com/sector-f/hexgrid/internal/gridgeom"
)

const sqrt3 = 1.7320508075688772935

// colorPattern matches the color strings that isValidColor accepts.
var colorPattern = regexp.MustCompile(`^(#[0-9a-fA-F]{3}([0-9a-fA-F]{3})?|[A-Za-z]{1,32})$`)

func sub(a, b geometry.Point) geometry.Point { return geometry.Point{X: a.X - b.X, Y: a.Y - b.Y} }
func isFinite(value float64) bool            { return !math.IsNaN(value) && !math.IsInf(value, 0) }

// overlayNamePattern matches the names that a GridOverlay may have. The renderer
// uses the name as a prefix of SVG IDs.
var overlayNamePattern = regexp.MustCompile(`^[a-z][a-z0-9-]*$`)

// GridOverlay is an additional set of components and traces that is drawn above a
// Scene's base layers with its own color and glow settings. It is validated like the
// base scene, except that each of its traces must start and end at components of the
// same overlay. The other styling comes from the Scene's Options.
type GridOverlay struct {
	// Name identifies the overlay and prefixes its SVG IDs. It must start with a
	// lowercase letter, contain only lowercase letters, digits, and hyphens, and be
	// unique within the Scene.
	Name  string
	Color string
	// GlowEnabled adds a soft neon bloom to this overlay.
	GlowEnabled bool
	// GlowBlurRadius is the Gaussian blur standard deviation, in inches.
	GlowBlurRadius float64
	// GlowOpacity controls the opacity of the blurred glow (0-1).
	GlowOpacity float64
	Components  []GridComponent
	Traces      []GridTrace
}

// GridLabelCandidate is one alternative text value for a label. Candidates are
// tried in order until one can be placed without colliding with the scene. SideOrder
// lists the component's sides, numbered 0 to 5, in the order in which to try them.
// If SideOrder is empty, the sides are tried in numeric order.
type GridLabelCandidate struct {
	Text      string
	SideOrder []int
}

// GridLabelRequest asks the renderer to place a label relative to a component.
// Candidates are tried in order, and each candidate specifies its own side order.
// Numbered appends a per-text 1-based count, incremented only after successful
// placement. InsideFallback permits a centered label after all external candidates
// fail. Distances are measured in inches.
type GridLabelRequest struct {
	Component      GridPosition
	Candidates     []GridLabelCandidate
	Numbered       bool
	InsideFallback bool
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
// glow. A label request cannot name a hidden component.
type GridComponent struct {
	Position    GridPosition
	Style       ComponentStyle
	RadiusScale float64
	Hidden      bool
}

// GridTrace describes a bundle that starts at a component and follows a sequence
// of straight grid-axis segments. Path contains one or more waypoints after Start;
// intermediate cells may be omitted when a segment continues along a single grid
// axis. The final position may identify a component or a free terminal location.
// HideTerminal requires the final position to contain a component and clips each
// track at that component's outer boundary instead of drawing a terminal circle.
type GridTrace struct {
	Start        GridPosition
	Path         []GridPosition
	Lines        int
	HideTerminal bool
}

// Options contains the physical dimensions and styling used to turn a grid layout
// into SVG geometry. All distances are in inches, except the scale factors, which
// are unitless. ComponentRadius is the outer radius for a component before applying
// a GridComponent's optional RadiusScale.
type Options struct {
	Width, Height float64
	Orientation   string
	Color         string
	GridColor     string
	Background    string

	// GlowEnabled adds a soft neon bloom to foreground traces, components, and terminal pads.
	GlowEnabled bool
	// GlowBlurRadius is the Gaussian blur standard deviation, in inches.
	GlowBlurRadius float64
	// GlowOpacity controls the opacity of the blurred glow (0-1).
	GlowOpacity float64

	Grid geometry.Grid

	ComponentRadius             float64
	ComponentStrokeWidth        float64
	ComponentMiddleHexagonScale float64
	ComponentInnerHexagonScale  float64
	TraceStrokeWidth            float64
	// TraceSpacing is the perpendicular centerline distance between bundle lines.
	TraceSpacing float64
	// NodeRadius is the radius of each terminal pad at a trace's destination.
	NodeRadius float64

	LabelColor      string
	LabelFontFamily string
	// LabelFontSize is the label font size in physical points (1/72 inch).
	// DefaultOptions sets it to 8.
	LabelFontSize float64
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
		GlowBlurRadius:              0.05,
		GlowOpacity:                 0.55,
		Grid:                        geometry.Grid{Pitch: 0.62, Radius: 0.33255, StrokeWidth: 0.004},
		ComponentRadius:             0.40,
		ComponentStrokeWidth:        0.012,
		ComponentMiddleHexagonScale: 0.60,
		ComponentInnerHexagonScale:  0.34,
		TraceStrokeWidth:            0.008,
		TraceSpacing:                0.035,
		NodeRadius:                  0.014,
		LabelFontFamily:             "monospace",
		LabelFontSize:               8,
	}
}

// Scene is the high-level, manually-authored representation of a hexagonal
// illustration. Components, traces, and labels belong to the grid-oriented API.
type Scene struct {
	Options    Options
	Components []GridComponent
	Traces     []GridTrace
	Labels     []GridLabelRequest
	// Overlays are drawn above the base layers, in order.
	Overlays []GridOverlay
	// Metadata is text that Render stores in the SVG's <metadata> element. Render
	// escapes the text, and omits the element if Metadata is empty. The generators
	// store a JSON-encoded GenerationMetadata here.
	Metadata string
}

// buildGeometryScene converts a grid-oriented scene into its private low-level representation.
// It validates grid positions, component styles, trace paths, and bundle dimensions.
func buildGeometryScene(layout Scene) (geometry.Scene, error) {
	o := layout.Options
	if err := validateOptions(o); err != nil {
		return geometry.Scene{}, err
	}

	visual := geometry.Scene{
		Width:                       o.Width,
		Height:                      o.Height,
		Orientation:                 o.Orientation,
		Color:                       o.Color,
		GridColor:                   o.GridColor,
		Background:                  o.Background,
		GlowEnabled:                 o.GlowEnabled,
		GlowBlurRadius:              o.GlowBlurRadius,
		GlowOpacity:                 o.GlowOpacity,
		Grid:                        o.Grid,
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

	var err error
	visual.Components, visual.Traces, visual.Terminals, err = buildLayer(o, layout.Components, layout.Traces)
	if err != nil {
		return geometry.Scene{}, err
	}

	names := make(map[string]bool, len(layout.Overlays))
	for i, overlay := range layout.Overlays {
		if !overlayNamePattern.MatchString(overlay.Name) {
			return geometry.Scene{}, fmt.Errorf("overlay %d name %q must start with a lowercase letter and contain only lowercase letters, digits, and hyphens", i, overlay.Name)
		}
		if names[overlay.Name] {
			return geometry.Scene{}, fmt.Errorf("multiple overlays are named %q", overlay.Name)
		}
		names[overlay.Name] = true

		rendered, err := buildOverlay(o, overlay)
		if err != nil {
			return geometry.Scene{}, fmt.Errorf("overlay %q: %w", overlay.Name, err)
		}
		visual.Overlays = append(visual.Overlays, rendered)
	}

	return visual, nil
}

// buildOverlay validates one overlay and converts it to physical geometry.
func buildOverlay(o Options, overlay GridOverlay) (geometry.Overlay, error) {
	if !isValidColor(overlay.Color) {
		return geometry.Overlay{}, fmt.Errorf("color %q must be a #RGB or #RRGGBB hex color or a color name of 1 to 32 ASCII letters", overlay.Color)
	}
	if err := validateGlow(overlay.GlowEnabled, overlay.GlowBlurRadius, overlay.GlowOpacity); err != nil {
		return geometry.Overlay{}, err
	}
	components, traces, terminals, err := buildLayer(o, overlay.Components, overlay.Traces)
	if err != nil {
		return geometry.Overlay{}, err
	}
	// Unlike a base trace, an overlay trace cannot end at an empty cell.
	occupied := make(map[GridPosition]bool, len(overlay.Components))
	for _, component := range overlay.Components {
		occupied[component.Position] = true
	}
	for i, trace := range overlay.Traces {
		end := trace.Path[len(trace.Path)-1]
		if !occupied[end] {
			return geometry.Overlay{}, fmt.Errorf("trace %d ends at grid position (%d, %d), which has no component in this overlay", i, end.Q, end.R)
		}
	}
	return geometry.Overlay{
		Name:           overlay.Name,
		Color:          overlay.Color,
		GlowEnabled:    overlay.GlowEnabled,
		GlowBlurRadius: overlay.GlowBlurRadius,
		GlowOpacity:    overlay.GlowOpacity,
		Components:     components,
		Traces:         traces,
		Terminals:      terminals,
	}, nil
}

// buildLayer validates one set of components and traces and converts it to physical
// geometry. A trace must start at a component of the same set, and a trace that
// hides its terminal must also end at one.
func buildLayer(o Options, gridComponents []GridComponent, gridTraces []GridTrace) (
	[]geometry.Component, []geometry.Trace, []geometry.Terminal, error,
) {
	baseAngle := geometry.OrientationBaseAngle(o.Orientation)
	var components []geometry.Component
	var traces []geometry.Trace
	var terminals []geometry.Terminal
	fail := func(format string, args ...any) ([]geometry.Component, []geometry.Trace, []geometry.Terminal, error) {
		return nil, nil, nil, fmt.Errorf(format, args...)
	}

	componentsByPosition := make(map[GridPosition]geometry.Component, len(gridComponents))
	for i, component := range gridComponents {
		geometryStyle, validStyle := geometryComponentStyle(component.Style)
		if !validStyle {
			return fail("component %d has invalid style %d", i, component.Style)
		}
		radiusScale := component.RadiusScale
		if radiusScale == 0 {
			radiusScale = 1
		}
		if !isFinite(radiusScale) || radiusScale <= 0 {
			return fail("component %d radius scale must be finite and greater than zero", i)
		}
		if _, exists := componentsByPosition[component.Position]; exists {
			return fail("multiple components occupy grid position (%d, %d)", component.Position.Q, component.Position.R)
		}

		center := gridgeom.PositionToPoint(component.Position.Q, component.Position.R, o.Width, o.Height, o.Grid.Pitch, o.Orientation)
		rendered := geometry.Component{
			Index:  i,
			X:      center.X,
			Y:      center.Y,
			Radius: o.ComponentRadius * radiusScale,
			Style:  geometryStyle,
		}
		componentsByPosition[component.Position] = rendered
		if !component.Hidden {
			components = append(components, rendered)
		}
	}

	for traceIndex, trace := range gridTraces {
		if trace.Lines < 1 {
			return fail("trace %d must contain at least one line", traceIndex)
		}
		if trace.Lines > 1 && o.TraceSpacing == 0 {
			return fail("trace %d has multiple lines but trace spacing is zero", traceIndex)
		}
		if len(trace.Path) == 0 {
			return fail("trace %d must contain at least one path position", traceIndex)
		}
		source, found := componentsByPosition[trace.Start]
		if !found {
			return fail("trace %d starts at grid position (%d, %d), which has no component", traceIndex, trace.Start.Q, trace.Start.R)
		}
		destinationPosition := trace.Path[len(trace.Path)-1]
		destination, destinationFound := componentsByPosition[destinationPosition]
		if trace.HideTerminal && !destinationFound {
			return fail("trace %d hides its terminal but ends at grid position (%d, %d), which has no component", traceIndex, destinationPosition.Q, destinationPosition.R)
		}

		positions := make([]GridPosition, 1, len(trace.Path)+1)
		positions[0] = trace.Start
		positions = append(positions, trace.Path...)
		points := make([]geometry.Point, len(positions))
		for i, position := range positions {
			if i > 0 && !areOnSameGridAxis(positions[i-1], position) {
				return fail("trace %d path positions %d and %d do not lie on the same straight grid axis", traceIndex, i-1, i)
			}
			if i > 1 && reversesDirection(positions[i-2], positions[i-1], position) {
				return fail("trace %d reverses direction at path position %d", traceIndex, i-1)
			}
			points[i] = gridgeom.PositionToPoint(position.Q, position.R, o.Width, o.Height, o.Grid.Pitch, o.Orientation)
		}
		if len(points) < 2 {
			return fail("trace %d must connect at least two grid positions", traceIndex)
		}

		maxOffset := float64(trace.Lines-1) * o.TraceSpacing / 2
		if maxOffset+o.TraceStrokeWidth/2 >= source.Radius*sqrt3/2 {
			return fail("trace %d bundle does not fit inside its source component", traceIndex)
		}
		if destinationFound {
			destinationMargin := o.NodeRadius
			if trace.HideTerminal {
				destinationMargin = 0
			}
			if maxOffset+destinationMargin+o.TraceStrokeWidth/2 >= destination.Radius*sqrt3/2 {
				return fail("trace %d bundle does not fit inside its destination component", traceIndex)
			}
		}

		for line := 0; line < trace.Lines; line++ {
			offset := (float64(line) - float64(trace.Lines-1)/2) * o.TraceSpacing
			track := geometry.OffsetPolyline(points, offset)
			// Clip the source end at the source boundary. The SVG stroke extends
			// across that boundary by half its width, keeping the line connected.
			track, err := clipTrackStartToComponent(track, source, baseAngle, 0)
			if err != nil {
				return fail("trace %d line %d: %w", traceIndex, line+1, err)
			}

			if trace.HideTerminal {
				track, err = clipTrackEndToComponent(track, destination, baseAngle, 0)
				if err != nil {
					return fail("trace %d line %d: %w", traceIndex, line+1, err)
				}
			} else if destinationFound {
				endpoint := track[len(track)-1]
				if !geometry.PointInsideHexWithMargin(endpoint, geometry.Point{X: destination.X, Y: destination.Y}, destination.Radius, baseAngle, o.NodeRadius+o.TraceStrokeWidth/2) {
					return fail("trace %d line %d terminal does not fit inside its destination component", traceIndex, line+1)
				}
			}

			endpoint := track[len(track)-1]
			traces = append(traces, geometry.Trace{Points: track, HideTerminal: trace.HideTerminal})
			if !trace.HideTerminal {
				terminals = append(terminals, geometry.Terminal{
					X:      endpoint.X,
					Y:      endpoint.Y,
					Radius: o.NodeRadius,
				})
			}
		}
	}

	return components, traces, terminals, nil
}

// Render validates, converts, places grid-oriented labels, and renders a scene as SVG.
func Render(scene Scene) (string, error) {
	visual, err := BuildGeometry(scene)
	if err != nil {
		return "", err
	}
	return geometry.Render(visual), nil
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

	componentIndices := make(map[GridPosition]int, len(scene.Components))
	for index, component := range scene.Components {
		componentIndices[component.Position] = index
	}
	groups := make([]geometry.LabelGroupRequest, 0, len(scene.Labels))
	for labelIndex, request := range scene.Labels {
		if len(request.Candidates) == 0 {
			continue
		}
		componentIndex, exists := componentIndices[request.Component]
		if !exists {
			return geometry.Scene{}, fmt.Errorf("label %d refers to grid position (%d, %d), which has no component", labelIndex, request.Component.Q, request.Component.R)
		}
		if scene.Components[componentIndex].Hidden {
			return geometry.Scene{}, fmt.Errorf("label %d refers to grid position (%d, %d), which has a hidden component", labelIndex, request.Component.Q, request.Component.R)
		}
		candidates := make([]geometry.LabelCandidate, len(request.Candidates))
		for i, candidate := range request.Candidates {
			candidates[i] = geometry.LabelCandidate{
				Text:      candidate.Text,
				SideOrder: append([]int(nil), candidate.SideOrder...),
			}
		}
		groups = append(groups, geometry.LabelGroupRequest{
			ComponentIndex: componentIndex,
			Candidates:     candidates,
			Numbered:       request.Numbered,
			InsideFallback: request.InsideFallback,
			Gap:            request.Gap,
			Padding:        request.Padding,
			ObjectGap:      request.ObjectGap,
		})
	}

	placedLabels, err := geometry.PlaceLabelGroups(&visual, groups)
	if err != nil {
		return geometry.Scene{}, err
	}
	// An internal label occupies the component's center. Suppress nested outlines
	// beneath that label without requiring callers to know its eventual placement.
	// The rendered components omit the hidden ones, so the label's component is
	// found by its Index rather than by its position in the list.
	for _, label := range placedLabels {
		if !label.Inside {
			continue
		}
		for i := range visual.Components {
			if visual.Components[i].Index == label.ComponentIndex {
				visual.Components[i].Style = geometry.ComponentStyleSingle
			}
		}
	}
	return visual, nil
}

func geometryComponentStyle(style ComponentStyle) (geometry.ComponentStyle, bool) {
	switch style {
	case ComponentStyleSingle:
		return geometry.ComponentStyleSingle, true
	case ComponentStyleDouble:
		return geometry.ComponentStyleDouble, true
	case ComponentStyleTriple:
		return geometry.ComponentStyleTriple, true
	default:
		return 0, false
	}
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
	if !isFinite(o.Grid.StrokeWidth) || o.Grid.StrokeWidth < 0 {
		return fmt.Errorf("grid stroke width must be finite and greater than or equal to zero")
	}
	if err := validateGlow(o.GlowEnabled, o.GlowBlurRadius, o.GlowOpacity); err != nil {
		return err
	}
	if o.Orientation != "pointy" && o.Orientation != "flat" {
		return fmt.Errorf("orientation must be either %q or %q", "pointy", "flat")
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
		return fmt.Errorf("stroke color cannot be empty")
	}
	colors := []struct {
		name  string
		value string
	}{
		{"stroke color", o.Color},
		{"grid color", o.GridColor},
		{"background", o.Background},
		{"label color", o.LabelColor},
	}
	for _, color := range colors {
		// The optional colors may be empty. An empty stroke color is rejected above.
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
