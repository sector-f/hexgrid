package screen

import (
	"image"
	"image/draw"
	"math"
	"testing"
)

// crop returns the pixels of an area with bounds that start at 0, as a caller of
// RenderPart passes them.
func crop(picture image.Image, area image.Rectangle) *image.RGBA {
	result := image.NewRGBA(image.Rectangle{Max: area.Size()})
	draw.Draw(result, result.Rect, picture, area.Min, draw.Src)
	return result
}

// difference returns the mean and the largest difference between the colors of two
// pictures in the bounds of the first one.
func difference(part, whole *image.RGBA) (mean float64, largest int) {
	b := part.Bounds()
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			p, w := part.RGBAAt(x, y), whole.RGBAAt(x, y)
			for _, d := range []int{int(p.R) - int(w.R), int(p.G) - int(w.G), int(p.B) - int(w.B)} {
				d = max(d, -d)
				mean += float64(d)
				largest = max(largest, d)
			}
		}
	}
	return mean / float64(3*b.Dx()*b.Dy()), largest
}

// TestRenderPart checks that a part looks like the same part of the whole picture, with
// the surroundings from the same resolution and from a lower one.
func TestRenderPart(t *testing.T) {
	for name, change := range map[string]func(o *Options){
		"default":    func(*Options) {},
		"background": func(o *Options) { o.Background = 0.6 },
		"faults": func(o *Options) {
			o.Aberration, o.ScanLines, o.ScanLinePitch, o.Blur, o.LineSize = 0.06, 0.6, 0.04, 0.01, 0
		},
		"glass": func(o *Options) {
			o.Seed, o.Grime, o.Uneven, o.Reflection, o.ReflectionAngle, o.ReflectionDistance = 9, 2, 2, 5, 200, 0.3
		},
		"screens": func(o *Options) {
			o.TubeArea, o.GlassArea = AreaScreens, AreaScreens
			o.Aberration, o.ScanLines, o.ScanLinePitch, o.Blur, o.Grime, o.Reflection, o.ReflectionDistance = 0.05, 0.6, 0.04, 0.01, 2, 5, 0.2
		},
	} {
		for _, dpi := range []int{225, 300, 600} {
			o := DefaultOptions()
			change(&o)
			o.DPI = dpi
			pictures := onBackground(dpi)
			pictures.Screens = twoScreens()
			whole, exact, err := RenderWhole(t.Context(), pictures, o)
			if err != nil {
				t.Fatal(err)
			}
			o.DPI = 150
			low := onBackground(150)
			low.Screens = twoScreens()
			_, coarse, err := RenderWhole(t.Context(), low, o)
			if err != nil {
				t.Fatal(err)
			}
			inches := func(x1, y1, x2, y2 float64) image.Rectangle {
				at := func(v float64) int { return int(v * float64(dpi)) }
				return image.Rect(at(x1), at(y1), at(x2), at(y2))
			}
			for _, bounds := range []image.Rectangle{
				// The lamp, the line at the edge, and the part without power.
				inches(0.61, 0.83, 1.02, 1.13), inches(0, 0.1, 0.4, 0.3), inches(1.513, 1.507, 2, 2),
			} {
				part := Part{DPI: dpi, Whole: whole.Rect.Size(), Bounds: bounds}
				for from, test := range map[string]struct {
					around *Surroundings
					mean   float64
					most   int
				}{"the same": {exact, 0.01, 2}, "a lower": {coarse, 1.5, 255}} {
					area := test.around.Area(part)
					picture, err := test.around.RenderPart(t.Context(), Pictures{Design: crop(pictures.Design, area), Light: crop(pictures.Light, area), Parts: crop(pictures.Parts, area)}, part)
					if err != nil {
						t.Fatal(err)
					}
					if picture.Rect != bounds {
						t.Fatalf("the part has the bounds %v, want %v", picture.Rect, bounds)
					}
					if mean, largest := difference(picture, whole); mean > test.mean || largest > test.most || math.IsNaN(mean) {
						t.Errorf("%s, %d DPI, %v, surroundings from %s resolution: the colors differ by %.3f on average and by up to %d", name, dpi, bounds, from, mean, largest)
					}
				}
			}
		}
	}
}

func TestRenderPartErrors(t *testing.T) {
	o := DefaultOptions()
	o.DPI = 75
	design, light := testPictures(75)
	_, around, err := RenderWhole(t.Context(), Pictures{Design: design, Light: light}, o)
	if err != nil {
		t.Fatal(err)
	}
	whole := image.Pt(300, 300)
	for name, part := range map[string]Part{
		"an empty part":               {150, whole, image.Rect(10, 10, 10, 20)},
		"a part outside":              {150, whole, image.Rect(290, 290, 310, 300)},
		"an invalid resolution":       {160, whole, image.Rect(0, 0, 300, 300)},
		"a picture of the wrong size": {150, whole, image.Rect(100, 100, 110, 110)},
	} {
		if _, err := around.RenderPart(t.Context(), Pictures{Design: design, Light: light}, part); err == nil {
			t.Errorf("RenderPart accepted %s", name)
		}
	}
}
