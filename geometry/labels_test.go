package geometry

import (
	"math"
	"regexp"
	"strconv"
	"testing"
)

// TestLabelFontSizeIsPhysicalPoints checks that LabelFontSize measures physical
// points. One SVG user unit is 1/1000 inch, so 8 pt (8/72 inch) is 111.11 user
// units, and the measured label height must match the same physical size.
func TestLabelFontSizeIsPhysicalPoints(t *testing.T) {
	const points = 8.0

	scene := Scene{
		Width:           10,
		Height:          8,
		Orientation:     "pointy",
		Color:           "#ffffff",
		Components:      []Component{{Index: 0, X: 5, Y: 4, Radius: 0.4, Style: ComponentStyleSingle}},
		LabelFontFamily: "DejaVu Sans Mono",
		LabelFontSize:   points,
	}
	// A capital H has no ascender above or descender below its cap height, so the
	// label bounds equal the cap height when Padding is zero.
	placed, err := PlaceLabelGroups(&scene, []LabelGroupRequest{{
		ComponentIndex: 0,
		Candidates:     []LabelCandidate{{Text: "H", SideOrder: []int{0}}},
		Gap:            0.05,
		ObjectGap:      0.006,
	}})
	if err != nil {
		t.Fatalf("PlaceLabelGroups() error = %v", err)
	}
	if len(placed) != 1 {
		t.Fatalf("PlaceLabelGroups() placed %d labels, want 1", len(placed))
	}

	svg := Render(scene)
	match := regexp.MustCompile(`font-size:([0-9.]+)([a-z]*)[;"]`).FindStringSubmatch(svg)
	if match == nil {
		t.Fatalf("rendered SVG contains no font-size declaration: %s", svg)
	}
	// CSS requires a unit on a nonzero length, and a browser ignores a
	// font-size declaration without one. In SVG, one px is one user unit.
	if match[2] != "px" {
		t.Errorf("font-size has the unit %q, want px, which is one user unit", match[2])
	}
	gotSize, err := strconv.ParseFloat(match[1], 64)
	if err != nil {
		t.Fatalf("parse font-size %q: %v", match[1], err)
	}
	wantSize := points * 1000 / 72
	if math.Abs(gotSize-wantSize) > 0.01 {
		t.Errorf("font-size = %v user units, want %v", gotSize, wantSize)
	}

	// The cap height of DejaVu Sans Mono is about 0.73 em.
	wantHeight := points / 72 * 0.7
	gotHeight := placed[0].Bounds.MaxY - placed[0].Bounds.MinY
	if gotHeight < wantHeight*0.85 || gotHeight > wantHeight*1.25 {
		t.Errorf("label height = %.4f inch, want about %.4f inch", gotHeight, wantHeight)
	}
}

func TestTryPlaceLabelAvoidsOverlayGeometry(t *testing.T) {
	scene := Scene{
		Width: 10, Height: 8, Orientation: "pointy",
		Components:       []Component{{Index: 0, X: 5, Y: 4, Radius: 0.4, Style: ComponentStyleSingle}},
		TraceStrokeWidth: 0.01,
	}
	request := LabelRequest{
		ComponentIndex: 0, Text: "CPU", Gap: 0.1,
		Metrics: TextMetrics{MinY: -0.1, MaxX: 0.4},
	}
	label, err := TryPlaceLabel(scene, request)
	if err != nil {
		t.Fatalf("label does not fit in the empty scene: %v", err)
	}
	center := Point{
		X: (label.Bounds.MinX + label.Bounds.MaxX) / 2,
		Y: (label.Bounds.MinY + label.Bounds.MaxY) / 2,
	}

	tests := map[string]Overlay{
		"component": {Components: []Component{{X: center.X, Y: center.Y, Radius: 0.1}}},
		"trace":     {Traces: []Trace{{Points: []Point{{X: center.X - 1, Y: center.Y}, {X: center.X + 1, Y: center.Y}}}}},
		"terminal":  {Terminals: []Terminal{{X: center.X, Y: center.Y, Radius: 0.05}}},
	}
	for name, overlay := range tests {
		t.Run(name, func(t *testing.T) {
			withOverlay := scene
			withOverlay.Overlays = []Overlay{overlay}
			if _, err := TryPlaceLabel(withOverlay, request); err == nil {
				t.Error("the label was placed on top of the overlay")
			}
		})
	}
}
