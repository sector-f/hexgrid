package geometry

import (
	"math"
	"reflect"
	"regexp"
	"strings"
	"testing"
)

// TestStyleLengthsHaveUnits checks that every length in a style attribute has a
// unit. CSS requires a unit on a nonzero length, and Firefox ignores a
// declaration without one, although Chromium accepts it. The scene contains a
// double component, whose inner outline sets its own stroke width, and a label,
// which sets its font size.
func TestStyleLengthsHaveUnits(t *testing.T) {
	scene := Scene{
		Width:                       2,
		Height:                      2,
		Orientation:                 "pointy",
		Color:                       "#ffffff",
		ComponentStrokeWidth:        0.012,
		ComponentMiddleHexagonScale: 0.6,
		LabelFontFamily:             "monospace",
		LabelFontSize:               8,
		Layers: []Layer{{
			Name:       "base",
			Components: []Component{{Index: 0, X: 1, Y: 1, Radius: 0.4, Style: ComponentStyleDouble}},
			Labels:     []Label{{ComponentIndex: 0, Text: "H", X: 0.2, Y: 0.2, Anchor: "start"}},
		}},
	}
	svg := Render(scene)

	length := regexp.MustCompile(`(font-size|stroke-width):([0-9.]+)([a-z%]*)`)
	matches := length.FindAllStringSubmatch(svg, -1)
	found := make(map[string]bool)
	for _, match := range matches {
		found[match[1]] = true
		if match[3] == "" {
			t.Errorf("style declaration %q has no unit", match[0])
		}
	}
	for _, property := range []string{"font-size", "stroke-width"} {
		if !found[property] {
			t.Errorf("rendered SVG contains no %s style declaration: %s", property, svg)
		}
	}
}

func TestHexVertices(t *testing.T) {
	const radius = 2.0
	tests := []struct {
		name        string
		orientation string
		firstWant   Point
	}{
		{name: "pointy has a top vertex", orientation: "pointy", firstWant: Point{X: 0, Y: -radius}},
		{name: "flat has a right vertex", orientation: "flat", firstWant: Point{X: radius, Y: 0}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			vertices := HexVertices(0, 0, radius, tt.orientation)
			if len(vertices) != 6 {
				t.Fatalf("got %d vertices, want 6", len(vertices))
			}
			if math.Hypot(vertices[0].X-tt.firstWant.X, vertices[0].Y-tt.firstWant.Y) > 1e-9 {
				t.Errorf("first vertex is %v, want %v", vertices[0], tt.firstWant)
			}
			for i, vertex := range vertices {
				if got := math.Hypot(vertex.X, vertex.Y); math.Abs(got-radius) > 1e-9 {
					t.Errorf("vertex %d is %.12f from the center, want radius %.12f", i, got, radius)
				}
				next := vertices[(i+1)%len(vertices)]
				if got := math.Hypot(vertex.X-next.X, vertex.Y-next.Y); math.Abs(got-radius) > 1e-9 {
					t.Errorf("side %d has length %.12f, want %.12f", i, got, radius)
				}
			}
		})
	}
}

func TestOffsetClosedPolylineMitersTheClosingPoint(t *testing.T) {
	// A left-hand offset of this clockwise square moves every corner, including
	// the closing corner, diagonally into the square.
	square := []Point{{X: 0, Y: 0}, {X: 1, Y: 0}, {X: 1, Y: 1}, {X: 0, Y: 1}, {X: 0, Y: 0}}
	got := OffsetClosedPolyline(square, 0.1)
	want := []Point{{X: 0.1, Y: 0.1}, {X: 0.9, Y: 0.1}, {X: 0.9, Y: 0.9}, {X: 0.1, Y: 0.9}, {X: 0.1, Y: 0.1}}
	if len(got) != len(want) {
		t.Fatalf("got %d points, want %d", len(got), len(want))
	}
	for i := range want {
		if math.Abs(got[i].X-want[i].X) > 1e-9 || math.Abs(got[i].Y-want[i].Y) > 1e-9 {
			t.Errorf("point %d = %+v, want %+v", i, got[i], want[i])
		}
	}
}

func TestOffsetPolylineMiterAtRightAngle(t *testing.T) {
	// A left-hand offset of this L-shaped path should keep a square miter at the bend.
	path := []Point{
		{X: 0, Y: 0},
		{X: 1, Y: 0},
		{X: 1, Y: 1},
	}

	got := OffsetPolyline(path, 0.1)
	want := []Point{
		{X: 0, Y: 0.1},
		{X: 0.9, Y: 0.1},
		{X: 0.9, Y: 1},
	}

	if len(got) != len(want) {
		t.Fatalf("got %d points, want %d", len(got), len(want))
	}
	for i := range want {
		if math.Hypot(got[i].X-want[i].X, got[i].Y-want[i].Y) > 1e-9 {
			t.Errorf("point %d = %v, want %v", i, got[i], want[i])
		}
	}
}

func TestSegmentsIntersect(t *testing.T) {
	tests := []struct {
		name string
		a, b Point
		c, d Point
		want bool
	}{
		{
			name: "crossing segments",
			a:    Point{X: 0, Y: 0}, b: Point{X: 2, Y: 0},
			c: Point{X: 1, Y: -1}, d: Point{X: 1, Y: 1}, want: true,
		},
		{
			name: "segments touch at an endpoint",
			a:    Point{X: 0, Y: 0}, b: Point{X: 1, Y: 0},
			c: Point{X: 1, Y: 0}, d: Point{X: 1, Y: 1}, want: true,
		},
		{
			name: "collinear segments overlap",
			a:    Point{X: 0, Y: 0}, b: Point{X: 3, Y: 0},
			c: Point{X: 2, Y: 0}, d: Point{X: 4, Y: 0}, want: true,
		},
		{
			name: "parallel segments do not touch",
			a:    Point{X: 0, Y: 0}, b: Point{X: 2, Y: 0},
			c: Point{X: 0, Y: 1}, d: Point{X: 2, Y: 1}, want: false,
		},
		{
			name: "separate collinear segments",
			a:    Point{X: 0, Y: 0}, b: Point{X: 1, Y: 0},
			c: Point{X: 2, Y: 0}, d: Point{X: 3, Y: 0}, want: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := SegmentsIntersect(tt.a, tt.b, tt.c, tt.d); got != tt.want {
				t.Errorf("SegmentsIntersect() = %t, want %t", got, tt.want)
			}
		})
	}
}

func TestTrimEndpointDoesNotMutateInput(t *testing.T) {
	track := []Point{{X: 0, Y: 0}, {X: 2, Y: 0}}
	original := append([]Point(nil), track...)

	trimmed := TrimEndpoint(track, 0.5)
	wantTrimmed := []Point{{X: 0, Y: 0}, {X: 1.5, Y: 0}}
	if !reflect.DeepEqual(trimmed, wantTrimmed) {
		t.Fatalf("TrimEndpoint() = %v, want %v", trimmed, wantTrimmed)
	}
	if !reflect.DeepEqual(track, original) {
		t.Fatalf("TrimEndpoint() changed the input: got %v, want original %v", track, original)
	}

	trimmed[0].X = 99
	if !reflect.DeepEqual(track, original) {
		t.Fatalf("modifying the result changed the input: got %v, want original %v", track, original)
	}
}

func TestExternalLabelCandidatesAnchorFacingCornerToSide(t *testing.T) {
	component := Component{
		Index:  7,
		Radius: 0.4,
		X:      5,
		Y:      4,
	}
	const (
		width   = 3.5
		height  = 0.8
		gap     = 0.025
		padding = 0.005
	)
	baseAngle := -math.Pi / 3
	positions := ExternalLabelCandidates(component, "Example 1", TextMetrics{}, width, height, gap, baseAngle, padding)
	if len(positions) != 6 {
		t.Fatalf("got %d candidates, want 6", len(positions))
	}

	apothem := component.Radius * math.Sqrt(3) / 2
	for side, candidate := range positions {
		theta := baseAngle + float64(side)*math.Pi/3
		normal := Point{X: math.Cos(theta), Y: math.Sin(theta)}
		facePoint := Point{
			X: component.X + apothem*normal.X,
			Y: component.Y + apothem*normal.Y,
		}
		facingCorner := Point{
			X: midpointFacingAxis(candidate.Bounds.MinX, candidate.Bounds.MaxX, normal.X),
			Y: midpointFacingAxis(candidate.Bounds.MinY, candidate.Bounds.MaxY, normal.Y),
		}
		want := Point{X: facePoint.X + normal.X*gap, Y: facePoint.Y + normal.Y*gap}
		if got := math.Hypot(facingCorner.X-want.X, facingCorner.Y-want.Y); got > 1e-9 {
			t.Errorf("side %d: facing corner is %.9f inches from target, want <= 1e-9", side, got)
		}
	}
}

func midpointFacingAxis(min, max, normal float64) float64 {
	switch AxisSign(normal) {
	case 1:
		return min
	case -1:
		return max
	default:
		return (min + max) / 2
	}
}

func TestRenderOmitsInvisibleBackgroundGrid(t *testing.T) {
	base := Scene{
		Width: 2, Height: 2, Orientation: "pointy", Color: "#396CF8",
		Grid: Grid{Pitch: 0.5, Radius: 0.26, StrokeWidth: 0.004},
	}
	tests := []struct {
		name string
		edit func(*Scene)
		want bool
	}{
		{"visible grid", func(*Scene) {}, true},
		{"zero stroke width", func(s *Scene) { s.Grid.StrokeWidth = 0 }, false},
		{"grid color none", func(s *Scene) { s.GridColor = "none" }, false},
		{"grid color transparent", func(s *Scene) { s.GridColor = " Transparent " }, false},
		{"fallback color none", func(s *Scene) { s.Color = "none" }, false},
		{"grid color overrides invisible color", func(s *Scene) { s.Color, s.GridColor = "none", "red" }, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			scene := base
			tt.edit(&scene)
			svg := Render(scene)
			if got := strings.Contains(svg, `id="background-grid"`); got != tt.want {
				t.Errorf("background grid present = %t, want %t", got, tt.want)
			}
			if got := strings.Contains(svg, "<polygon"); got != tt.want {
				t.Errorf("grid polygons present = %t, want %t", got, tt.want)
			}
		})
	}
}

// TestRenderDrawsFlatEndsWithButtCaps checks that a trace with flat ends
// overrides the round line caps of its group, and that other traces keep them.
func TestRenderDrawsFlatEndsWithButtCaps(t *testing.T) {
	line := []Point{{X: 0.5, Y: 1}, {X: 1.5, Y: 1}}
	scene := Scene{
		Width: 2, Height: 2, Orientation: "pointy", Color: "#396CF8", TraceStrokeWidth: 0.008,
		Layers: []Layer{{
			Name: "base",
			Traces: []Trace{
				{Points: line, HideTerminal: true},
				{Points: line, HideTerminal: true, FlatEnds: true},
			},
		}},
	}
	svg := Render(scene)
	polylines := regexp.MustCompile(`<polyline [^>]*>`).FindAllString(svg, -1)
	if len(polylines) != 2 {
		t.Fatalf("got %d polylines, want 2: %s", len(polylines), svg)
	}
	if strings.Contains(polylines[0], "linecap") {
		t.Errorf("the trace without flat ends sets its own line cap: %s", polylines[0])
	}
	if !strings.Contains(polylines[1], `style="stroke-linecap:butt"`) {
		t.Errorf("the trace with flat ends does not use butt caps: %s", polylines[1])
	}
}

// TestRenderFillsFilledComponents checks that a filled component is drawn as one
// hexagon that is filled and stroked with the group's color, with no inner
// outlines, and that the other styles stay unfilled.
func TestRenderFillsFilledComponents(t *testing.T) {
	scene := Scene{
		Width: 3, Height: 2, Orientation: "pointy", Color: "#396CF8",
		ComponentStrokeWidth: 0.012, ComponentMiddleHexagonScale: 0.6, ComponentInnerHexagonScale: 0.34,
		Layers: []Layer{{
			Name: "base",
			Components: []Component{
				{Index: 0, X: 1, Y: 1, Radius: 0.4, Style: ComponentStyleTriple},
				{Index: 1, X: 2, Y: 1, Radius: 0.4, Style: ComponentStyleFilled},
			},
		}},
	}
	svg := Render(scene)
	polygons := regexp.MustCompile(`<polygon [^>]*>`).FindAllString(svg, -1)
	if len(polygons) != 4 {
		t.Fatalf("got %d polygons, want 3 for the triple component and 1 for the filled one: %s", len(polygons), svg)
	}
	for i, polygon := range polygons[:3] {
		if strings.Contains(polygon, "fill:") {
			t.Errorf("outline %d of the triple component is filled: %s", i, polygon)
		}
	}
	if !strings.Contains(polygons[3], `style="fill:#396CF8"`) {
		t.Errorf("the filled component is not filled with the group's color: %s", polygons[3])
	}
	if got := ComponentStyleFilled.HexagonCount(); got != 1 {
		t.Errorf("ComponentStyleFilled.HexagonCount() = %d, want 1", got)
	}
}

// TestTryPlaceLabelRejectsInsideFilledComponent checks that a label cannot be
// placed inside a filled component, although it fits inside an outlined one.
func TestTryPlaceLabelRejectsInsideFilledComponent(t *testing.T) {
	for _, style := range []ComponentStyle{ComponentStyleSingle, ComponentStyleFilled} {
		scene := Scene{
			Width: 2, Height: 2, Orientation: "pointy", ComponentStrokeWidth: 0.012,
			Layers: []Layer{{
				Name:       "base",
				Components: []Component{{Index: 0, X: 1, Y: 1, Radius: 0.4, Style: style}},
			}},
		}
		_, err := TryPlaceLabel(scene, LabelRequest{
			ComponentIndex: 0,
			Text:           "A",
			Metrics:        TextMetrics{MinX: 0, MinY: -0.08, MaxX: 0.06, MaxY: 0},
			Inside:         true,
			Gap:            0.01,
		})
		if style == ComponentStyleFilled && err == nil {
			t.Error("TryPlaceLabel placed a label inside a filled component")
		}
		if style == ComponentStyleSingle && err != nil {
			t.Errorf("TryPlaceLabel rejected a label inside a single component: %v", err)
		}
	}
}

// TestRenderDrawsSmallPadsAsDiscs checks that a terminal pad whose outline
// leaves no hole, or that is solid, is drawn as a filled disc of the same outer
// radius, and that a larger hollow pad stays a ring.
func TestRenderDrawsSmallPadsAsDiscs(t *testing.T) {
	scene := Scene{
		Width: 2, Height: 2, Orientation: "pointy", Color: "#396CF8", TraceStrokeWidth: 0.05,
		Layers: []Layer{{
			Name:      "base",
			Terminals: []Terminal{{X: 0.5, Y: 1, Radius: 0.02}, {X: 1.5, Y: 1, Radius: 0.03}, {X: 1, Y: 1, Radius: 0.03, Solid: true}},
		}},
	}
	circles := regexp.MustCompile(`<circle [^>]*>`).FindAllString(Render(scene), -1)
	if len(circles) != 3 {
		t.Fatalf("got %d circles, want 3: %v", len(circles), circles)
	}
	if !strings.Contains(circles[0], `r="45"`) || !strings.Contains(circles[0], "fill:#396CF8;stroke:none") {
		t.Errorf("the small pad is not a disc of radius 45: %s", circles[0])
	}
	if !strings.Contains(circles[1], `r="30"`) || strings.Contains(circles[1], "style") {
		t.Errorf("the large pad is not a plain ring of radius 30: %s", circles[1])
	}
	if !strings.Contains(circles[2], `r="55"`) || !strings.Contains(circles[2], "fill:#396CF8;stroke:none") {
		t.Errorf("the solid pad is not a disc of radius 55: %s", circles[2])
	}
}

// TestRenderFillsEndCaps checks that the end caps of a trace are polygons that
// are filled with the layer's color.
func TestRenderFillsEndCaps(t *testing.T) {
	scene := Scene{
		Width: 2, Height: 2, Orientation: "pointy", Color: "#396CF8", TraceStrokeWidth: 0.05,
		Layers: []Layer{{
			Name: "base",
			Traces: []Trace{{
				Points: []Point{{X: 0.5, Y: 1}, {X: 1.5, Y: 1}}, HideTerminal: true, FlatEnds: true,
				EndCaps: [][]Point{{{X: 1.5, Y: 0.975}, {X: 1.6, Y: 1}, {X: 1.5, Y: 1.025}}},
			}},
		}},
	}
	polygons := regexp.MustCompile(`<polygon [^>]*>`).FindAllString(Render(scene), -1)
	if len(polygons) != 1 || !strings.Contains(polygons[0], `points="1500,975 1600,1000 1500,1025"`) ||
		!strings.Contains(polygons[0], "fill:#396CF8;stroke:none") {
		t.Errorf("polygons = %v, want one filled end cap", polygons)
	}
}
