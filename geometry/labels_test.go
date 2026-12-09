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
	if match[2] != "" {
		t.Errorf("font-size has the unit %q, want a unitless value in user units", match[2])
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
