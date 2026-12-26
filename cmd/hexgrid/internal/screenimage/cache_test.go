package screenimage

import (
	"image"
	"image/color"
	"testing"
)

func TestCache(t *testing.T) {
	calls := 0
	convert := func([]byte) (image.Image, error) {
		calls++
		return image.NewRGBA(image.Rect(0, 0, 10, 10)), nil
	}
	c := &Cache{MaxBytes: 1000}
	draw := func(svg, what string, want int) {
		t.Helper()
		before := calls
		if _, err := c.draw([]byte(svg), what, convert); err != nil {
			t.Fatal(err)
		}
		if got := calls - before; got != want {
			t.Errorf("%s at %s was drawn %d times, want %d", svg, what, got, want)
		}
	}
	draw("<svg><metadata id=\"a\">1</metadata><path/></svg>", "75", 1)
	// The metadata does not change the picture.
	draw("<svg><metadata id=\"a\">2</metadata><path/></svg>", "75", 0)
	draw("<svg><path/></svg>", "150", 1)
	draw("<svg><path/></svg>", "75", 0)
	// The cache holds two pictures of 400 bytes, so it forgets the one at 150.
	draw("<svg><circle/></svg>", "75", 1)
	draw("<svg><path/></svg>", "75", 0)
	draw("<svg><path/></svg>", "150", 1)
	c = nil
	draw("<svg/>", "75", 1)
	draw("<svg/>", "75", 1)
}

// TestShrink checks that a smaller picture has the same light as the original.
func TestShrink(t *testing.T) {
	picture := image.NewRGBA(image.Rect(0, 0, 300, 200))
	for y := range 200 {
		for x := range 300 {
			c := color.RGBA{20, 20, 40, 255}
			if x%10 < 2 {
				c = color.RGBA{255, 200, 60, 255}
			}
			picture.SetRGBA(x, y, c)
		}
	}
	light := func(p *image.RGBA) (sum [3]float64) {
		for i := 0; i < len(p.Pix); i += 4 {
			for c := range 3 {
				sum[c] += float64(linear[p.Pix[i+c]])
			}
		}
		for c := range 3 {
			sum[c] /= float64(len(p.Pix) / 4)
		}
		return sum
	}
	want := light(picture)
	for _, size := range []image.Point{{240, 160}, {151, 101}, {300, 200}} {
		small := Shrink(picture, size)
		if small.Bounds().Size() != size {
			t.Fatalf("the size is %v, want %v", small.Bounds().Size(), size)
		}
		got := light(small)
		for c := range 3 {
			if ratio := got[c] / want[c]; ratio < 0.97 || ratio > 1.03 {
				t.Errorf("%v: color %d has %.3f times the light", size, c, ratio)
			}
		}
	}
	even := image.NewRGBA(image.Rect(0, 0, 90, 70))
	for i := range even.Pix {
		even.Pix[i] = 77
	}
	for i, v := range Shrink(even, image.Pt(61, 47)).Pix {
		if i%4 != 3 && v != 77 {
			t.Fatalf("an even picture has the value %d after shrinking, want 77", v)
		}
	}
}
