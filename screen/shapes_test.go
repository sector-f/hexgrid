package screen

import (
	"context"
	"image"
	"image/color"
	"math"
	"slices"
	"testing"
)

// hexagon is a pointy hexagon. Its lengths are in inches, and its size is the distance
// from its center to a corner.
type hexagon struct{ x, y, size float64 }

func (h hexagon) contains(x, y float64) bool {
	x, y = math.Abs(x-h.x), math.Abs(y-h.y)
	inner := h.size * math.Sqrt(3) / 2
	return x <= inner && x/2+y*math.Sqrt(3)/2 <= inner
}

// drawHexagons returns a picture with smooth edges of hexagons on black.
func drawHexagons(dpi int, width, height float64, c color.RGBA, hexagons ...hexagon) *image.RGBA {
	const samples = 4
	size := image.Pt(int(width*float64(dpi)), int(height*float64(dpi)))
	picture := image.NewRGBA(image.Rectangle{Max: size})
	for i := 3; i < len(picture.Pix); i += 4 {
		picture.Pix[i] = 255
	}
	for _, h := range hexagons {
		at := func(v float64) int { return int(math.Floor(v * float64(dpi))) }
		for y := at(h.y - h.size); y <= at(h.y+h.size); y++ {
			for x := at(h.x - h.size); x <= at(h.x+h.size); x++ {
				count := 0
				for i := range samples * samples {
					px, py := float64(x)+(float64(i%samples)+0.5)/samples, float64(y)+(float64(i/samples)+0.5)/samples
					if h.contains(px/float64(dpi), py/float64(dpi)) {
						count++
					}
				}
				if count > 0 && image.Pt(x, y).In(picture.Rect) {
					share := func(v uint8) uint8 { return uint8(int(v) * count / (samples * samples)) }
					picture.SetRGBA(x, y, color.RGBA{share(c.R), share(c.G), share(c.B), 255})
				}
			}
		}
	}
	return picture
}

// isLarge reports whether the effect treats a part of the picture as a large shape.
func isLarge(o Options, light *image.RGBA) bool {
	r := &renderer{workspace: workspace{context.Background()}, o: o, w: light.Rect.Dx(), h: light.Rect.Dy(), coarse: o.DPI / coarseDPI}
	for c := range 3 {
		r.light[c] = channel(light, c)
	}
	return slices.Max(r.largeShapes().pix) > 0
}

// TestLineSize checks that the limit has the same meaning at every resolution and at
// every position of a shape.
func TestLineSize(t *testing.T) {
	for _, limit := range []float64{0.06, 0.125, 0.5} {
		for _, dpi := range []int{75, 150, 300} {
			for _, share := range []float64{0.93, 1.1} {
				for shift := range 4 {
					o := plainOptions(dpi)
					o.LineSize = limit
					size := limit * share
					side := 2*size + 0.3
					// The center lies at different places in a coarse pixel.
					h := hexagon{side/2 + float64(shift%2)*0.5/coarseDPI, side/2 + float64(shift/2)*0.5/coarseDPI, size}
					if got := isLarge(o, drawHexagons(dpi, side, side, teal, h)); got != (share > 1) {
						t.Errorf("at %d DPI, a hexagon with %g of the size %g is large: %t", dpi, share, limit, got)
					}
				}
			}
		}
	}
}

// TestLineSizeOfGroups checks that the cells of a solid area count as one shape, and that
// separate hexagons and parallel lines do not.
func TestLineSizeOfGroups(t *testing.T) {
	cells := func(size float64) (result []hexagon) {
		const pitch = 0.1
		for i := range 100 {
			result = append(result, hexagon{0.1 + pitch*(float64(i%10)+0.5*float64(i/10%2)), 0.1 + pitch*math.Sqrt(3)/2*float64(i/10), size})
		}
		return result
	}
	const touching = 0.1 / 1.7320508
	for _, dpi := range []int{75, 150, 300} {
		o := plainOptions(dpi)
		if !isLarge(o, drawHexagons(dpi, 1.2, 1.1, teal, cells(0.95*touching)...)) {
			t.Errorf("at %d DPI, the cells of a solid area are small shapes", dpi)
		}
		if isLarge(o, drawHexagons(dpi, 1.2, 1.1, teal, cells(0.7*touching)...)) {
			t.Errorf("at %d DPI, separate hexagons are a large shape", dpi)
		}
	}
}

// TestEvenShapes checks that a shape below the limit has the same color everywhere, even if
// it is nearly as large as the limit, and that a larger one keeps its color.
func TestEvenShapes(t *testing.T) {
	const dpi = 150
	orange := color.RGBA{255, 90, 42, 255}
	// paleness returns how much white the middle and the side of a hexagon have.
	paleness := func(size float64, change func(o *Options)) (middle, side int) {
		o := plainOptions(dpi)
		o.Reflection, o.Blur = 0, 0
		change(&o)
		picture := drawHexagons(dpi, 1.5, 1.5, orange, hexagon{0.75, 0.75, size})
		result, err := Render(t.Context(), Pictures{Design: picture, Light: picture}, o)
		if err != nil {
			t.Fatal(err)
		}
		return int(pixel(result, dpi, 0.75, 0.75).B), int(pixel(result, dpi, 0.75+size*math.Sqrt(3)/2-0.015, 0.75).B)
	}
	for _, size := range []float64{0.04, 0.06, 0.08, 0.1, 0.118} {
		if middle, side := paleness(size, func(*Options) {}); max(middle-side, side-middle) > 8 {
			t.Errorf("a hexagon of the size %g has %d in the middle and %d at the side, want an even color", size, middle, side)
		}
	}
	if middle, side := paleness(0.06, func(o *Options) { o.LineSize = 0 }); middle >= side-10 {
		t.Errorf("without a limit, the middle has %d and the side %d, want a darker middle", middle, side)
	}
	_, lamp := paleness(0.16, func(*Options) {})
	for name, change := range map[string]func(o *Options){
		"a high limit": func(o *Options) { o.LineSize = 100 },
		"AllLines":     func(o *Options) { o.AllLines, o.LineSize = true, 0 },
	} {
		if middle, side := paleness(0.16, change); side < lamp+20 || max(middle-side, side-middle) > 8 {
			t.Errorf("with %s, a large hexagon has %d in the middle and %d at the side, want an even color that is paler than the %d at the side of a lamp", name, middle, side, lamp)
		}
	}
}
