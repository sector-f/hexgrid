package screen

import (
	"context"
	"errors"
	"image"
	"image/color"
	"image/draw"
	"math"
	"slices"
	"testing"
)

var (
	teal = color.RGBA{43, 217, 230, 255}
	gray = color.RGBA{90, 90, 90, 255}
)

// testPictures returns a design of 2 by 2 inches and its light. A teal lamp is at
// the left, a thin teal line crosses the top, and a gray part without power is at
// the bottom right.
func testPictures(dpi int) (design, light *image.RGBA) {
	at := func(x1, y1, x2, y2 float64) image.Rectangle {
		scaled := func(v float64) int { return int(math.Round(v * float64(dpi))) }
		return image.Rect(scaled(x1), scaled(y1), scaled(x2), scaled(y2))
	}
	design, light = image.NewRGBA(at(0, 0, 2, 2)), image.NewRGBA(at(0, 0, 2, 2))
	for _, picture := range []*image.RGBA{design, light} {
		draw.Draw(picture, picture.Rect, image.Black, image.Point{}, draw.Src)
		draw.Draw(picture, at(0.4, 0.8, 0.8, 1.2), image.NewUniform(teal), image.Point{}, draw.Src)
		draw.Draw(picture, at(0.2, 0.2, 1.8, 0.2133), image.NewUniform(teal), image.Point{}, draw.Src)
	}
	draw.Draw(design, at(1.6, 1.6, 1.8, 1.8), image.NewUniform(gray), image.Point{}, draw.Src)
	return design, light
}

// plainOptions returns options without anything random.
func plainOptions(dpi int) Options {
	o := DefaultOptions()
	o.DPI, o.Uneven, o.Grime, o.Grain = dpi, 0, 0, 0
	return o
}

func render(t *testing.T, o Options) *image.RGBA {
	t.Helper()
	design, light := testPictures(o.DPI)
	picture, err := Render(t.Context(), design, light, o)
	if err != nil {
		t.Fatal(err)
	}
	if picture.Rect != design.Rect || !picture.Opaque() {
		t.Fatalf("the picture has the bounds %v and opacity %t, want %v and an opaque picture", picture.Rect, picture.Opaque(), design.Rect)
	}
	return picture
}

// pixel returns the pixel at a position in inches.
func pixel(picture *image.RGBA, dpi int, x, y float64) color.RGBA {
	return picture.RGBAAt(int(x*float64(dpi)), int(y*float64(dpi)))
}

func brightnessOf(c color.RGBA) int {
	return int(max(c.R, c.G, c.B))
}

func TestRender(t *testing.T) {
	picture := render(t, plainOptions(150))
	at := func(x, y float64) int { return brightnessOf(pixel(picture, 150, x, y)) }
	lamp, beside, far, unlit := at(0.6, 1), at(0.83, 1), at(1.6, 1.1), at(1.7, 1.7)
	if lamp < 240 {
		t.Errorf("the lamp has a brightness of %d, want at least 240", lamp)
	}
	if beside <= 2*far || beside >= lamp {
		t.Errorf("the brightness is %d beside the lamp, %d far from it, and %d on it, want a glow that fades", beside, far, lamp)
	}
	if unlit <= far || unlit > 80 {
		t.Errorf("the part without power has a brightness of %d, want it visible but dark; its background has %d", unlit, far)
	}
	if edge := pixel(picture, 150, 0.83, 1); edge.B <= 2*edge.R {
		t.Errorf("the glow beside the teal lamp has the color %v, want teal", edge)
	}
}

// TestSettings checks that each setting changes the picture in its own way.
func TestSettings(t *testing.T) {
	const dpi = 150
	base := render(t, plainOptions(dpi))
	for name, test := range map[string]struct {
		change func(o *Options)
		// brighter reports whether the pixel at x, y must be brighter than before,
		// or darker if it is false.
		x, y     float64
		brighter bool
	}{
		"glow":          {func(o *Options) { o.Glow = 0 }, 0.85, 1, false},
		"spill":         {func(o *Options) { o.Spill = 0 }, 1.2, 1, false},
		"lines":         {func(o *Options) { o.Lines = 0 }, 1, 0.207, false},
		"exposure up":   {func(o *Options) { o.Exposure = 3 }, 0.83, 1, true},
		"exposure down": {func(o *Options) { o.Exposure = 0.2 }, 0.6, 1, false},
		"ambient":       {func(o *Options) { o.Ambient = 5 }, 1.7, 1.7, true},
		"reflection":    {func(o *Options) { o.Reflection = 20 }, 0.1, 0.1, true},
		"blur":          {func(o *Options) { o.Blur = 0.03 }, 1, 0.207, false},
	} {
		o := plainOptions(dpi)
		test.change(&o)
		before, after := brightnessOf(pixel(base, dpi, test.x, test.y)), brightnessOf(pixel(render(t, o), dpi, test.x, test.y))
		if test.brighter && after <= before || !test.brighter && after >= before {
			t.Errorf("%s: the brightness changes from %d to %d", name, before, after)
		}
	}
	for name, change := range map[string]func(o *Options){
		"uneven": func(o *Options) { o.Uneven = 1 },
		"grime":  func(o *Options) { o.Grime = 1 },
		"grain":  func(o *Options) { o.Grain = 1 },
	} {
		o := plainOptions(dpi)
		change(&o)
		first := render(t, o)
		if slices.Equal(first.Pix, base.Pix) {
			t.Errorf("%s has no effect", name)
		}
		if !slices.Equal(first.Pix, render(t, o).Pix) {
			t.Errorf("%s: the same seed gives two different pictures", name)
		}
		o.Seed++
		if slices.Equal(first.Pix, render(t, o).Pix) {
			t.Errorf("%s ignores the seed", name)
		}
	}
}

// TestMatchSmall checks that the setting makes a small shape that stands alone even,
// and that it changes neither a large shape nor a group of small ones.
func TestMatchSmall(t *testing.T) {
	const dpi = 300
	orange := color.RGBA{255, 90, 42, 255}
	picture := image.NewRGBA(image.Rect(0, 0, 2*dpi, 2*dpi))
	draw.Draw(picture, picture.Rect, image.Black, image.Point{}, draw.Src)
	square := func(x, y, size int) {
		draw.Draw(picture, image.Rect(x-size/2, y-size/2, x+size/2, y+size/2), image.NewUniform(orange), image.Point{}, draw.Src)
	}
	square(150, 150, 26)
	square(450, 150, 120)
	for i := range 81 {
		square(300+30*(i%9-4), 440+30*(i/9-4), 26)
	}
	// paleness returns how much white the middle and the side of a square have.
	paleness := func(match float64, x, y, size int) (middle, side int) {
		o := plainOptions(dpi)
		o.MatchSmall, o.Reflection = match, 0
		result, err := Render(t.Context(), picture, picture, o)
		if err != nil {
			t.Fatal(err)
		}
		return int(result.RGBAAt(x, y).B), int(result.RGBAAt(x-size/2+3, y).B)
	}
	if middle, side := paleness(0, 150, 150, 26); middle >= side-10 {
		t.Errorf("without the setting, the middle has %d and the side %d, want a darker middle", middle, side)
	}
	if middle, side := paleness(1, 150, 150, 26); middle < side-5 {
		t.Errorf("with the setting, the middle has %d and the side %d, want an even color", middle, side)
	}
	for name, at := range map[string][3]int{"large shape": {450, 150, 120}, "shape in a group": {300, 440, 26}} {
		middle0, side0 := paleness(0, at[0], at[1], at[2])
		middle1, side1 := paleness(1, at[0], at[1], at[2])
		if max(middle0-middle1, middle1-middle0, side0-side1, side1-side0) > 3 {
			t.Errorf("the setting changes a %s from %d and %d to %d and %d", name, middle0, side0, middle1, side1)
		}
	}
}

// TestReflection checks that the reflection of a lamp lies where the angle and the
// distance put it, at every resolution.
func TestReflection(t *testing.T) {
	for _, dpi := range []int{75, 300} {
		o := plainOptions(dpi)
		o.Glow, o.Ambient, o.Reflection = 0, 0, 8
		for _, test := range []struct{ angle, distance float64 }{
			{0, 0.5}, {55, 0.105}, {90, 0.31}, {135, 0.333}, {180, 0.25}, {270, 0.4}, {360, 0.2}, {30, 0},
		} {
			o.ReflectionAngle, o.ReflectionDistance = test.angle, test.distance
			design, light := testPictures(dpi)
			for _, picture := range []*image.RGBA{design, light} {
				draw.Draw(picture, picture.Rect, image.Black, image.Point{}, draw.Src)
				lamp := image.Rect(dpi*9/10, dpi*9/10, dpi*11/10, dpi*11/10)
				draw.Draw(picture, lamp, image.NewUniform(gray), image.Point{}, draw.Src)
			}
			with, err := Render(t.Context(), design, light, o)
			if err != nil {
				t.Fatal(err)
			}
			// The reflections of the room depend on the strength, so the picture to
			// compare with has the reflection of the screen outside the picture.
			o.ReflectionDistance = 5
			without, err := Render(t.Context(), design, light, o)
			if err != nil {
				t.Fatal(err)
			}
			var sum, x, y float64
			for i := 0; i < len(with.Pix); i += 4 {
				v := float64(linear[with.Pix[i+2]] - linear[without.Pix[i+2]])
				sum += v
				x += v * float64(i%with.Stride/4)
				y += v * float64(i/with.Stride)
			}
			if sum <= 0 {
				t.Errorf("%d DPI, angle %g, distance %g: there is no reflection", dpi, test.angle, test.distance)
				continue
			}
			sin, cos := math.Sincos(test.angle * math.Pi / 180)
			gotX, gotY := x/sum/float64(dpi)-1, y/sum/float64(dpi)-1
			if math.Hypot(gotX-test.distance*cos, gotY-test.distance*sin) > 0.02 {
				t.Errorf("%d DPI, angle %g, distance %g: the reflection is at %.3f, %.3f, want %.3f, %.3f", dpi, test.angle, test.distance, gotX, gotY, test.distance*cos, test.distance*sin)
			}
		}
	}
}

func TestAberration(t *testing.T) {
	const dpi = 150
	o := plainOptions(dpi)
	// Bright lines turn white, which would hide their colors.
	o.Aberration, o.Glow, o.Reflection, o.Exposure = 0.03, 0, 0, 0.1
	design, light := testPictures(dpi)
	for _, picture := range []*image.RGBA{design, light} {
		draw.Draw(picture, picture.Rect, image.Black, image.Point{}, draw.Src)
		for _, x := range []int{15, 149, 285} {
			draw.Draw(picture, image.Rect(x, 100, x+2, 200), image.White, image.Point{}, draw.Src)
		}
	}
	picture, err := Render(t.Context(), design, light, o)
	if err != nil {
		t.Fatal(err)
	}
	// center returns the middle of the light of one channel around a line.
	center := func(c, x int) float64 {
		var sum, moment float64
		for i := x - 10; i < x+12; i++ {
			v := float64(linear[picture.Pix[picture.PixOffset(i, 150)+c]])
			sum, moment = sum+v, moment+v*float64(i)
		}
		return moment / sum
	}
	for _, test := range []struct {
		x    int
		want float64
	}{{15, -8.2}, {149, 0}, {285, 8.2}} {
		if got := center(0, test.x) - center(2, test.x); math.Abs(got-test.want) > 0.5 {
			t.Errorf("at x = %d, red is %.2f pixels to the right of blue, want %.1f", test.x, got, test.want)
		}
	}
}

func TestScanLines(t *testing.T) {
	const dpi = 150
	o := plainOptions(dpi)
	o.ScanLines, o.ScanLinePitch, o.Glow, o.Exposure = 0.8, 0.08, 0, 0.3
	picture := render(t, o)
	// The pitch is 12 pixels. A row is bright at a multiple of it and dark halfway
	// between two.
	for y := 132; y < 168; y += 12 {
		bright, dark := brightnessOf(picture.RGBAAt(90, y)), brightnessOf(picture.RGBAAt(90, y+6))
		if bright < dark+30 {
			t.Errorf("the scan line at y = %d has a brightness of %d and the gap below has %d", y, bright, dark)
		}
	}
}

// TestResolution checks that a preview looks like the full picture.
func TestResolution(t *testing.T) {
	average := func(dpi int, x, y float64) float64 {
		o := DefaultOptions()
		o.DPI = dpi
		picture := render(t, o)
		var sum float64
		n := dpi / 5
		for i := range n * n {
			sum += float64(brightnessOf(picture.RGBAAt(int(x*float64(dpi))+i%n, int(y*float64(dpi))+i/n)))
		}
		return sum / float64(n*n)
	}
	for _, at := range [][2]float64{{0.5, 0.9}, {0.85, 0.9}, {1.4, 1}, {1, 0.12}, {1.6, 1.6}} {
		full := average(300, at[0], at[1])
		for _, dpi := range []int{75, 150} {
			if got := average(dpi, at[0], at[1]); math.Abs(got-full) > 8 {
				t.Errorf("the area at %v has a brightness of %.1f at %d DPI, but %.1f at 300 DPI", at, got, dpi, full)
			}
		}
	}
}

func TestRenderErrors(t *testing.T) {
	design, light := testPictures(75)
	o := DefaultOptions()
	o.DPI = 75
	if _, err := Render(t.Context(), design, image.NewRGBA(image.Rect(0, 0, 10, 10)), o); err == nil {
		t.Error("Render accepted pictures of different sizes")
	}
	if _, err := Render(t.Context(), image.NewRGBA(image.Rectangle{}), image.NewRGBA(image.Rectangle{}), o); err == nil {
		t.Error("Render accepted empty pictures")
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := Render(ctx, design, light, o); !errors.Is(err, context.Canceled) {
		t.Errorf("Render returned the error %v after its context was canceled", err)
	}
	// A transparent, tiny picture must not fail.
	if _, err := Render(t.Context(), image.NewNRGBA(image.Rect(0, 0, 3, 1)), image.NewNRGBA(image.Rect(0, 0, 3, 1)), o); err != nil {
		t.Errorf("a tiny picture: %v", err)
	}
}

func TestValidate(t *testing.T) {
	for name, change := range map[string]func(o *Options){
		"DPI of 0":      func(o *Options) { o.DPI = 0 },
		"DPI of 100":    func(o *Options) { o.DPI = 100 },
		"DPI of 675":    func(o *Options) { o.DPI = 675 },
		"negative glow": func(o *Options) { o.Glow = -1 },
		"NaN blur":      func(o *Options) { o.Blur = math.NaN() },
		"match of 2":    func(o *Options) { o.MatchSmall = 2 },
		"spill of 2":    func(o *Options) { o.Spill = 2 },
		"angle of 361":  func(o *Options) { o.ReflectionAngle = 361 },
		"narrow pitch":  func(o *Options) { o.ScanLines, o.ScanLinePitch = 0.5, 0.001 },
	} {
		o := DefaultOptions()
		change(&o)
		if o.Validate() == nil {
			t.Errorf("Validate accepted a %s", name)
		}
	}
	if err := DefaultOptions().Validate(); err != nil {
		t.Errorf("the default options: %v", err)
	}
}
