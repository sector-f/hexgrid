package geometry

import (
	"math"
	"strings"
	"testing"
)

func TestOutlineValidate(t *testing.T) {
	for _, outline := range []Outline{{}, {TopWidth: 10}, {TopWidth: 4, BottomWidth: 0.5}} {
		if err := outline.Validate(10); err != nil {
			t.Errorf("Validate(%+v) = %v, want nil", outline, err)
		}
	}
	for _, outline := range []Outline{
		{TopWidth: -1},
		{BottomWidth: 10.5},
		{TopWidth: math.NaN()},
		{BottomWidth: math.Inf(1)},
	} {
		if err := outline.Validate(10); err == nil {
			t.Errorf("Validate(%+v) = nil, want an error", outline)
		}
	}
}

func TestOutlineIsRectangle(t *testing.T) {
	for _, test := range []struct {
		outline Outline
		want    bool
	}{
		{Outline{}, true},
		{Outline{TopWidth: 10, BottomWidth: 10}, true},
		{Outline{TopWidth: 10}, true},
		{Outline{BottomWidth: 6}, false},
		{Outline{TopWidth: 6, BottomWidth: 10}, false},
	} {
		if got := test.outline.IsRectangle(10); got != test.want {
			t.Errorf("IsRectangle(%+v) = %v, want %v", test.outline, got, test.want)
		}
	}
}

func TestOutlinePolygon(t *testing.T) {
	got := Outline{TopWidth: 6, BottomWidth: 4}.Polygon(10, 8)
	want := []Point{{X: 2, Y: 0}, {X: 8, Y: 0}, {X: 7, Y: 8}, {X: 3, Y: 8}}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("Polygon() = %v, want %v", got, want)
			break
		}
	}
}

func TestOutlineContains(t *testing.T) {
	// The left side of the wider-top outline runs from (0, 0) to (2, 8), and
	// the left side of the wider-bottom outline runs from (2, 0) to (0, 8).
	// At y = 4, a point lies 0.5 inches from the left side of the wider-top
	// outline if it lies 0.5*sqrt(68)/8, or about 0.5154 inches, to the right
	// of that side.
	widerTop := Outline{BottomWidth: 6}
	widerBottom := Outline{TopWidth: 6}
	for _, test := range []struct {
		name    string
		outline Outline
		point   Point
		margin  float64
		want    bool
	}{
		{"wider top, center", widerTop, Point{X: 5, Y: 4}, 0, true},
		{"wider top, top corner", widerTop, Point{X: 0.1, Y: 0.1}, 0, true},
		{"wider top, cut bottom corner", widerTop, Point{X: 1, Y: 7.5}, 0, false},
		{"wider top, right of the slanted margin", widerTop, Point{X: 1.52, Y: 4}, 0.5, true},
		{"wider top, left of the slanted margin", widerTop, Point{X: 1.51, Y: 4}, 0.5, false},
		{"wider top, negative margin", widerTop, Point{X: 0.8, Y: 4}, -0.5, true},
		{"wider bottom, bottom corner", widerBottom, Point{X: 0.5, Y: 7}, 0, true},
		{"wider bottom, cut top corner", widerBottom, Point{X: 0.5, Y: 1}, 0, false},
		{"rectangle, on the margin", Outline{}, Point{X: 0.5, Y: 0.5}, 0.5, true},
		{"rectangle, inside the margin", Outline{}, Point{X: 0.49, Y: 4}, 0.5, false},
		{"rectangle, outside with a negative margin", Outline{}, Point{X: -0.5, Y: 8.5}, -0.5, true},
	} {
		if got := test.outline.Contains(test.point, 10, 8, test.margin); got != test.want {
			t.Errorf("%s: Contains(%v, margin %v) = %v, want %v", test.name, test.point, test.margin, got, test.want)
		}
	}
}

func TestOutlineEdgeDistances(t *testing.T) {
	// The left side of the wider-top outline runs from (0, 0) to (2, 8), so a
	// point at (2, 4) lies 1*8/sqrt(68) inches from it.
	slanted := 8 / math.Sqrt(68)
	for _, test := range []struct {
		name                     string
		outline                  Outline
		point                    Point
		top, right, bottom, left float64
	}{
		{"rectangle", Outline{}, Point{X: 3, Y: 2}, 2, 7, 6, 3},
		{"wider top", Outline{BottomWidth: 6}, Point{X: 2, Y: 4}, 4, 7 * slanted, 4, slanted},
		{"wider top, outside the left side", Outline{BottomWidth: 6}, Point{X: 0, Y: 4}, 4, 9 * slanted, 4, -slanted},
	} {
		top, right, bottom, left := test.outline.EdgeDistances(test.point, 10, 8)
		got := []float64{top, right, bottom, left}
		want := []float64{test.top, test.right, test.bottom, test.left}
		for i := range want {
			if math.Abs(got[i]-want[i]) > 1e-12 {
				t.Errorf("%s: EdgeDistances(%v) = %v, want %v", test.name, test.point, got, want)
				break
			}
		}
	}
}

func TestOutlineCenterRadius(t *testing.T) {
	if got := (Outline{}).CenterRadius(10, 8); got != 4 {
		t.Errorf("CenterRadius of a 10 by 8 rectangle = %v, want 4", got)
	}
	// At the height of the center, the outline is 8 inches wide, and its
	// sides lean 2 inches over the 8-inch height.
	want := 4 * 8 / math.Sqrt(68)
	if got := (Outline{BottomWidth: 6}).CenterRadius(10, 8); math.Abs(got-want) > 1e-12 {
		t.Errorf("CenterRadius with a 6-inch bottom = %v, want %v", got, want)
	}
}

// outlineTestScene returns a scene with a background, a visible grid that
// omits partial hexagons, and a layer whose trace crosses the whole canvas.
func outlineTestScene(outline Outline) Scene {
	return Scene{
		Width: 10, Height: 8, Orientation: "pointy", Color: "#ffffff", Background: "#000000",
		Outline:              outline,
		Grid:                 Grid{Pitch: 1, Radius: 0.5, StrokeWidth: 0.01, OmitPartial: true},
		ComponentStrokeWidth: 0.01, TraceStrokeWidth: 0.01, NodeRadius: 0.02,
		Layers: []Layer{{
			Name:   "base",
			Traces: []Trace{{Points: []Point{{X: 0, Y: 7.5}, {X: 10, Y: 7.5}}}},
		}},
	}
}

func TestRenderClipsToANarrowerOutline(t *testing.T) {
	svg := Render(outlineTestScene(Outline{BottomWidth: 6}))
	for _, want := range []string{
		`<clipPath id="` + outlineClipPathID + `"><polygon points="0.000,0.000 10000.000,0.000 8000.000,8000.000 2000.000,8000.000"/></clipPath>`,
		`clip-path="url(#` + outlineClipPathID + `)"`,
		`<polygon points="0,0 10000,0 8000,8000 2000,8000" style="fill:#000000;stroke:none"`,
	} {
		if !strings.Contains(svg, want) {
			t.Errorf("the SVG does not contain %s", want)
		}
	}
	// The clip group holds the grid and the layer.
	clip := strings.Index(svg, `clip-path="url(#`)
	if grid := strings.Index(svg, `id="background-grid"`); grid < clip {
		t.Error("the background grid is outside the clip group")
	}
	if layer := strings.Index(svg, `id="base-traces"`); layer < clip {
		t.Error("the layer is outside the clip group")
	}
}

func TestRenderWithoutOutlineAddsNoClipPath(t *testing.T) {
	for _, outline := range []Outline{{}, {TopWidth: 10, BottomWidth: 10}} {
		svg := Render(outlineTestScene(outline))
		if strings.Contains(svg, "clipPath") || strings.Contains(svg, "clip-path") {
			t.Errorf("outline %+v: the SVG has a clip path", outline)
		}
		if !strings.Contains(svg, `<rect x="0" y="0" width="10000" height="8000" style="fill:#000000;stroke:none"`) {
			t.Errorf("outline %+v: the SVG does not fill the whole canvas", outline)
		}
	}
}

func TestRenderOmitsGridHexagonsOutsideTheOutline(t *testing.T) {
	full := strings.Count(Render(outlineTestScene(Outline{})), "<polygon")
	narrow := strings.Count(Render(outlineTestScene(Outline{BottomWidth: 6})), "<polygon")
	// The narrow scene also draws the background as a polygon.
	if narrow-1 >= full {
		t.Errorf("the narrower outline draws %d grid hexagons, want fewer than the %d of the full canvas", narrow-1, full)
	}
}

func TestLabelFitsOnlyInsideTheOutline(t *testing.T) {
	scene := outlineTestScene(Outline{BottomWidth: 6})
	scene.Layers[0].Traces = nil
	owner := Component{X: 5, Y: 4, Radius: 0.3}
	request := LabelRequest{ObjectGap: 0.05}
	inside := Label{Bounds: Rect{MinX: 4, MinY: 6, MaxX: 6, MaxY: 6.5}}
	if err := labelFits(scene, 0, owner, inside, request); err != nil {
		t.Errorf("a label inside the outline does not fit: %v", err)
	}
	// This label lies on the canvas but in the cut corner at the bottom left.
	outside := Label{Bounds: Rect{MinX: 0.5, MinY: 7, MaxX: 2, MaxY: 7.5}}
	if err := labelFits(scene, 0, owner, outside, request); err == nil || !strings.Contains(err.Error(), "outline") {
		t.Errorf("labelFits() = %v, want an error about the outline", err)
	}
}
