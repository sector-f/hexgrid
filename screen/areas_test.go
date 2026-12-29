package screen

import (
	"image"
	"image/color"
	"image/draw"
	"math"
	"testing"

	"github.com/sector-f/hexgrid/geometry"
)

func rectangle(x1, y1, x2, y2 float64) []geometry.Point {
	return []geometry.Point{{X: x1, Y: y1}, {X: x2, Y: y1}, {X: x2, Y: y2}, {X: x1, Y: y2}}
}

// twoScreens returns the places of two screens in the test pictures. A shape covers the lower part of
// the second one.
func twoScreens() geometry.ScreenMap {
	return geometry.ScreenMap{Design: rectangle(0, 0, 2, 2), Screens: []geometry.Screen{
		{Outline: rectangle(0.1, 0.5, 0.9, 1.5)},
		{Outline: rectangle(1.1, 0.5, 1.9, 1.9), Covers: [][]geometry.Point{rectangle(1, 1.5, 2, 2)}},
	}}
}

// stripes returns a picture of vertical white lines.
func stripes(dpi int, at ...float64) Pictures {
	picture := image.NewRGBA(image.Rect(0, 0, 2*dpi, 2*dpi))
	draw.Draw(picture, picture.Rect, image.Black, image.Point{}, draw.Src)
	for _, x := range at {
		left := int(math.Round(x * float64(dpi)))
		draw.Draw(picture, image.Rect(left, 0, left+2, 2*dpi), image.White, image.Point{}, draw.Src)
	}
	return Pictures{Design: picture, Light: picture, Screens: twoScreens()}
}

// TestPaneRow checks the edges of the screens to a fraction of a pixel.
func TestPaneRow(t *testing.T) {
	const w = 40
	r := &renderer{w: w, h: w, area: image.Rect(0, 0, w, w), designArea: rectangle(0, 0, 30, w)}
	r.panes = panesOf(geometry.ScreenMap{Screens: []geometry.Screen{
		{Outline: rectangle(2.25, 5, 10.5, 9.5)},
		{Outline: rectangle(20, 5, 50, 9), Covers: [][]geometry.Point{rectangle(24, 0, 26.5, 40)}},
	}}, 1)
	row := newPaneRow(w)
	for _, test := range []struct {
		x, y  int
		shown float32
		pane  int32
	}{
		{1, 6, 0, 0}, {2, 6, 0.75, 0}, {5, 6, 1, 0}, {10, 6, 0.5, 0}, {11, 6, 0, 0}, {5, 4, 0, 0}, {5, 9, 0.5, 0}, {5, 10, 0, 0},
		{20, 6, 1, 1}, {24, 6, 0, 0}, {26, 6, 0.5, 1}, {29, 8, 1, 1}, {30, 8, 0, 0}, {29, 9, 0, 0},
	} {
		r.readPanes(test.y, row)
		if got := row.shown[test.x]; math.Abs(float64(got-test.shown)) > 1e-5 || got > 0 && row.pane[test.x] != test.pane {
			t.Errorf("screen %d covers %g of the pixel at (%d, %d), want screen %d and %g", row.pane[test.x], got, test.x, test.y, test.pane, test.shown)
		}
	}
}

// TestTubeArea checks that the colors separate around the middle of each screen, and nowhere else.
func TestTubeArea(t *testing.T) {
	const dpi = 300
	o := plainOptions(dpi)
	o.TubeArea, o.Aberration, o.Blur, o.Glow, o.Reflection, o.Ambient, o.Exposure = AreaScreens, 0.03, 0, 0, 0, 0, 0.1
	// The lines are near the left side, in the middle, and near the right side of each screen.
	lines := []float64{0.15, 0.5, 0.85, 1.15, 1.5, 1.85}
	picture, err := Render(t.Context(), stripes(dpi, lines...), o)
	if err != nil {
		t.Fatal(err)
	}
	// apart returns how far red is to the right of blue, in pixels.
	apart := func(x, y float64) float64 {
		left := int(math.Round(x * dpi))
		center := func(c int) float64 {
			var sum, moment float64
			for i := left - 13; i < left+15; i++ {
				v := float64(linear[picture.Pix[picture.PixOffset(i, int(y*dpi))+c]])
				sum, moment = sum+v, moment+v*float64(i)
			}
			return moment / sum
		}
		return center(0) - center(2)
	}
	// 0.35 of the 0.4 inches from the middle to the side.
	const most = 2 * 0.03 * dpi * 0.35 / 0.4
	for i, x := range lines {
		want := []float64{-most, 0, most}[i%3]
		if got := apart(x, 1); math.Abs(got-want) > 0.7 {
			t.Errorf("at x = %g, red is %.2f pixels to the right of blue, want %.2f", x, got, want)
		}
		if got := apart(x, 0.3); math.Abs(got) > 0.05 {
			t.Errorf("above the screens at x = %g, red is %.2f pixels to the right of blue, want 0", x, got)
		}
	}
	if got := apart(1.85, 1.7); math.Abs(got) > 0.05 {
		t.Errorf("on the shape in front of a screen, red is %.2f pixels to the right of blue, want 0", got)
	}
}

// TestAreasLeaveTheRest checks that only the screens differ from a picture without the effects.
func TestAreasLeaveTheRest(t *testing.T) {
	const dpi = 150
	pictures := stripes(dpi, 0.2, 0.6, 1.02, 1.3, 1.7)
	base := plainOptions(dpi)
	base.Reflection, base.Blur = 0, 0
	plain, err := Render(t.Context(), pictures, base)
	if err != nil {
		t.Fatal(err)
	}
	for name, change := range map[string]func(*Options){
		"tube": func(o *Options) {
			o.TubeArea, o.Blur, o.Aberration, o.ScanLines, o.ScanLinePitch = AreaScreens, 0.02, 0.02, 1, 0.05
		},
		"glass": func(o *Options) {
			o.GlassArea, o.Reflection, o.ReflectionDistance, o.Grime = AreaScreens, 20, 0.12, 2
		},
	} {
		o := base
		change(&o)
		picture, err := Render(t.Context(), pictures, o)
		if err != nil {
			t.Fatal(err)
		}
		largest := func(x1, y1, x2, y2 float64) int {
			at := func(v float64) int { return int(v * dpi) }
			_, largest := difference(picture.SubImage(image.Rect(at(x1), at(y1), at(x2), at(y2))).(*image.RGBA), plain)
			return largest
		}
		for place, bounds := range map[string][4]float64{"above": {0, 0, 2, 0.48}, "between": {0.92, 0, 1.08, 2}, "covered": {1.1, 1.52, 1.9, 2}} {
			// The rounding of the colors is random, so they can differ a little.
			if d := largest(bounds[0], bounds[1], bounds[2], bounds[3]); d > 2 {
				t.Errorf("%s: the colors %s the screens differ by up to %d", name, place, d)
			}
		}
		for i, bounds := range [][4]float64{{0.12, 0.52, 0.88, 1.48}, {1.12, 0.52, 1.88, 1.48}} {
			if d := largest(bounds[0], bounds[1], bounds[2], bounds[3]); d < 20 {
				t.Errorf("%s: the colors in screen %d differ only by up to %d", name, i, d)
			}
		}
	}
}

// TestReflectionStaysInItsScreen checks that a screen does not reflect the light of another one or of
// the parts between them.
func TestReflectionStaysInItsScreen(t *testing.T) {
	const dpi = 150
	o := plainOptions(dpi)
	o.GlassArea, o.Reflection, o.ReflectionAngle, o.ReflectionDistance, o.Glow, o.Blur, o.Ambient = AreaScreens, 30, 0, 0.3, 0, 0, 0
	picture, err := Render(t.Context(), stripes(dpi, 0.4, 0.95), o)
	if err != nil {
		t.Fatal(err)
	}
	if inside, outside := brightnessOf(pixel(picture, dpi, 0.705, 1)), brightnessOf(pixel(picture, dpi, 1.255, 1)); inside < outside+40 {
		t.Errorf("the reflection of a line on the same screen has a brightness of %d, and that of a line outside has %d", inside, outside)
	}
}

// TestEmptyArea checks a design that has no screens.
func TestEmptyArea(t *testing.T) {
	o := plainOptions(75)
	o.TubeArea, o.GlassArea, o.Aberration, o.Reflection = AreaScreens, AreaScreens, 0.05, 20
	pictures := stripes(75, 0.3, 1.8)
	pictures.Screens.Screens = nil
	picture, err := Render(t.Context(), pictures, o)
	if err != nil {
		t.Fatal(err)
	}
	if c := pixel(picture, 75, 1, 1); c == (color.RGBA{}) || brightnessOf(c) > 40 {
		t.Errorf("the empty middle has the color %v", c)
	}
}
