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
	picture, err := Render(t.Context(), Pictures{Design: design, Light: light}, o)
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
		"glow reach":    {func(o *Options) { o.GlowReach = 0.9 }, 1.2, 1, true},
		"black depth":   {func(o *Options) { o.BlackDepth = 0 }, 1.2, 1, true},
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

// TestGlowSaturation checks that the setting makes the glow more colorful and that it does
// not change the brightness of the glow.
func TestGlowSaturation(t *testing.T) {
	const dpi = 150
	draws := func(saturation float64) color.RGBA {
		o := plainOptions(dpi)
		o.Ambient, o.Reflection, o.GlowSaturation = 0, 0, saturation
		return pixel(render(t, o), dpi, 0.83, 1)
	}
	plain, colorful := draws(0), draws(1)
	if colorful.R+5 >= plain.R {
		t.Errorf("the glow changes from %v to %v, want less red", plain, colorful)
	}
	if d := brightnessOf(plain) - brightnessOf(colorful); max(d, -d) > 2 {
		t.Errorf("the glow changes from %v to %v, want the same brightness", plain, colorful)
	}
}

// TestGlowHasNoBands checks that the end of the glow has no visible steps. The averages of
// small areas follow the light of the glow, even though each pixel has a whole value.
func TestGlowHasNoBands(t *testing.T) {
	const dpi, size = 300, 10
	o := plainOptions(dpi)
	o.Ambient, o.Reflection = 0, 0
	picture := render(t, o)
	average := func(x int) float64 {
		var sum float64
		for i := range size * size * 4 {
			sum += float64(picture.RGBAAt(x+i%size, 280+i/size).B)
		}
		return sum / (size * size * 4)
	}
	// The glow of the lamp at the left gets weaker toward the right.
	steps, between := 0, 0
	last := average(330)
	for x := 330 + size; x < 560; x += size {
		v := average(x)
		if v > last+0.15 || v < last-3 {
			t.Errorf("the brightness changes from %.2f to %.2f at x = %d, want a slow fade", last, v, x)
		}
		if _, fraction := math.Modf(v); fraction > 0.1 && fraction < 0.9 {
			between++
		}
		steps, last = steps+1, v
	}
	if between < steps/2 {
		t.Errorf("%d of %d areas have an average between two values, want at least half", between, steps)
	}
}

// TestAmbientBesideLamp checks that a part without power is as visible beside a lamp as far
// away from it, and that the light of the room does not change the lamp.
func TestAmbientBesideLamp(t *testing.T) {
	const dpi = 150
	beside, far, inLamp := image.Rect(122, 140, 128, 160), image.Rect(250, 250, 256, 270), image.Pt(90, 150)
	draws := func(ambient float64) *image.RGBA {
		o := plainOptions(dpi)
		o.Glow, o.Reflection, o.Blur, o.Ambient = 0, 0, 0, ambient
		design, light := testPictures(dpi)
		draw.Draw(design, beside, image.NewUniform(gray), image.Point{}, draw.Src)
		draw.Draw(design, far, image.NewUniform(gray), image.Point{}, draw.Src)
		picture, err := Render(t.Context(), Pictures{Design: design, Light: light}, o)
		if err != nil {
			t.Fatal(err)
		}
		return picture
	}
	dark, bright := draws(0), draws(4)
	added := func(p image.Point) float64 {
		return float64(linear[brightnessOf(bright.RGBAAt(p.X, p.Y))] - linear[brightnessOf(dark.RGBAAt(p.X, p.Y))])
	}
	if near, away := added(beside.Min.Add(image.Pt(3, 10))), added(far.Min.Add(image.Pt(3, 10))); away <= 0 || math.Abs(near-away) > 0.2*away {
		t.Errorf("the room adds %.4f to a part beside the lamp and %.4f to one far away, want the same", near, away)
	}
	if got, want := bright.RGBAAt(inLamp.X, inLamp.Y), dark.RGBAAt(inLamp.X, inLamp.Y); got != want {
		t.Errorf("the light of the room changes the lamp from %v to %v", want, got)
	}
}

// onBackground returns the design of testPictures on a green background, its light, and its
// parts without the background.
func onBackground(dpi int) Pictures {
	design, light := testPictures(dpi)
	parts := image.NewRGBA(design.Rect)
	for i := 0; i < len(design.Pix); i += 4 {
		if design.Pix[i]|design.Pix[i+1]|design.Pix[i+2] == 0 {
			copy(design.Pix[i:], []uint8{6, 69, 43, 255})
		} else {
			copy(parts.Pix[i:i+4], design.Pix[i:])
		}
	}
	return Pictures{Design: design, Light: light, Parts: parts}
}

func TestBackground(t *testing.T) {
	const dpi = 150
	pictures := onBackground(dpi)
	draws := func(background, ambient float64) *image.RGBA {
		o := plainOptions(dpi)
		o.Background, o.Ambient, o.Reflection, o.Blur = background, ambient, 0, 0
		picture, err := Render(t.Context(), pictures, o)
		if err != nil {
			t.Fatal(err)
		}
		return picture
	}
	dark, half, full := draws(0, 0), draws(0.5, 0), draws(1, 0)
	at := func(p *image.RGBA, x, y float64) color.RGBA { return pixel(p, dpi, x, y) }
	if a, b, c := at(dark, 1.3, 1.5).G, at(half, 1.3, 1.5).G, at(full, 1.3, 1.5).G; a >= b || b >= c {
		t.Errorf("the background has the green values %d, %d, and %d at 0, 0.5, and 1, want them to rise", a, b, c)
	}
	if got := at(half, 1.3, 1.5); max(int(got.G)-69, 69-int(got.G)) > 15 {
		t.Errorf("the background has the color %v at 0.5, want a green value near 69", got)
	}
	// The lamp and the part without power cover the background.
	for name, p := range map[string][2]float64{"lamp": {0.6, 1}, "part without power": {1.7, 1.7}} {
		if got, want := at(full, p[0], p[1]), at(dark, p[0], p[1]); got != want {
			t.Errorf("the light of the background changes the %s from %v to %v", name, want, got)
		}
	}
	// A background that is fully lit reflects nothing.
	if got, want := at(draws(1, 5), 1.3, 1.5), at(full, 1.3, 1.5); got != want {
		t.Errorf("the light of the room changes the fully lit background from %v to %v", want, got)
	}

	o := plainOptions(dpi)
	o.Background = 0.5
	pictures.Parts = nil
	if _, err := Render(t.Context(), pictures, o); err == nil {
		t.Error("Render accepted a lit background without a picture of the parts")
	}
	pictures.Parts = image.NewRGBA(image.Rect(0, 0, 10, 10))
	if _, err := Render(t.Context(), pictures, o); err == nil {
		t.Error("Render accepted a picture of the parts with another size")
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
			with, err := Render(t.Context(), Pictures{Design: design, Light: light}, o)
			if err != nil {
				t.Fatal(err)
			}
			// The reflections of the room depend on the strength, so the picture to
			// compare with has the reflection of the screen outside the picture.
			o.ReflectionDistance = 5
			without, err := Render(t.Context(), Pictures{Design: design, Light: light}, o)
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
	picture, err := Render(t.Context(), Pictures{Design: design, Light: light}, o)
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
	if _, err := Render(t.Context(), Pictures{Design: design, Light: image.NewRGBA(image.Rect(0, 0, 10, 10))}, o); err == nil {
		t.Error("Render accepted pictures of different sizes")
	}
	if _, err := Render(t.Context(), Pictures{Design: image.NewRGBA(image.Rectangle{}), Light: image.NewRGBA(image.Rectangle{})}, o); err == nil {
		t.Error("Render accepted empty pictures")
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := Render(ctx, Pictures{Design: design, Light: light}, o); !errors.Is(err, context.Canceled) {
		t.Errorf("Render returned the error %v after its context was canceled", err)
	}
	// A transparent, tiny picture must not fail.
	if _, err := Render(t.Context(), Pictures{Design: image.NewNRGBA(image.Rect(0, 0, 3, 1)), Light: image.NewNRGBA(image.Rect(0, 0, 3, 1))}, o); err != nil {
		t.Errorf("a tiny picture: %v", err)
	}
}

func TestValidate(t *testing.T) {
	for name, change := range map[string]func(o *Options){
		"DPI of 0":       func(o *Options) { o.DPI = 0 },
		"DPI of 100":     func(o *Options) { o.DPI = 100 },
		"DPI of 675":     func(o *Options) { o.DPI = 675 },
		"negative glow":  func(o *Options) { o.Glow = -1 },
		"NaN blur":       func(o *Options) { o.Blur = math.NaN() },
		"size of 101":    func(o *Options) { o.LineSize = 101 },
		"background 2":   func(o *Options) { o.Background = 2 },
		"negative reach": func(o *Options) { o.GlowReach = -1 },
		"angle of 361":   func(o *Options) { o.ReflectionAngle = 361 },
		"tube area":      func(o *Options) { o.TubeArea = "left" },
		"glass area":     func(o *Options) { o.GlassArea = "left" },
		"narrow pitch":   func(o *Options) { o.ScanLines, o.ScanLinePitch = 0.5, 0.001 },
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
