package rasterize

import (
	"context"
	"encoding/xml"
	"errors"
	"image"
	"image/color"
	"os/exec"
	"strings"
	"testing"

	"github.com/sector-f/hexgrid/generators/console"
	"github.com/sector-f/hexgrid/generators/genopts"
)

// needRSVG skips the test if rsvg-convert is not installed.
func needRSVG(t *testing.T) {
	t.Helper()
	if _, err := exec.LookPath("rsvg-convert"); err != nil {
		t.Skip("rsvg-convert is not installed")
	}
}

const square = `<?xml version="1.0"?>
<svg viewBox="0 0 2000 1000" width="192" height="96" xmlns="http://www.w3.org/2000/svg">
<rect x="0" y="0" width="1000" height="1000" fill="#ff0000"/>
</svg>`

func TestSVG(t *testing.T) {
	needRSVG(t)
	picture, err := SVG(t.Context(), []byte(square), 75)
	if err != nil {
		t.Fatal(err)
	}
	if size := picture.Bounds().Size(); size.X != 150 || size.Y != 75 {
		t.Errorf("the picture has a size of %v, want 150x75", size)
	}
	if got := color.RGBAModel.Convert(picture.At(30, 30)); got != (color.RGBA{255, 0, 0, 255}) {
		t.Errorf("the square has the color %v, want red", got)
	}
	if _, _, _, alpha := picture.At(120, 30).RGBA(); alpha != 0 {
		t.Errorf("the empty half has an alpha of %d, want 0", alpha)
	}

	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := SVG(ctx, []byte(square), 75); !errors.Is(err, context.Canceled) {
		t.Errorf("SVG returned the error %v after its context was canceled", err)
	}
}

func TestSVGErrors(t *testing.T) {
	for name, svg := range map[string]string{
		"an empty file":      "",
		"another file type":  "<html></html>",
		"no viewBox":         `<svg xmlns="http://www.w3.org/2000/svg"/>`,
		"an invalid viewBox": `<svg viewBox="0 0 a b"/>`,
		"a huge picture":     `<svg viewBox="0 0 9999999 9999999"/>`,
		"an empty picture":   `<svg viewBox="0 0 0 0"/>`,
	} {
		if _, err := SVG(t.Context(), []byte(svg), 300); err == nil {
			t.Errorf("SVG accepted %s", name)
		}
	}
}

func TestCheckSize(t *testing.T) {
	for _, test := range []struct {
		width, height float64
		dpi           int
		fits          bool
	}{
		{10, 14, 600, true},
		{20, 27.7, 600, true},
		{20, 27.8, 600, false},
		{54.6, 2, 600, true},
		{2, 54.7, 600, false},
		{100, 100, 75, true},
	} {
		if err := CheckSize(test.width, test.height, test.dpi); (err == nil) != test.fits {
			t.Errorf("%gx%g inches at %d DPI: error = %v, want fits = %t", test.width, test.height, test.dpi, err, test.fits)
		}
	}
}

func TestMissingProgram(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	if _, err := SVG(t.Context(), []byte(square), 75); err == nil || !strings.Contains(err.Error(), "librsvg") {
		t.Errorf("SVG returned the error %v, want one that names librsvg", err)
	}
}

// TestWithoutGlow checks that WithoutGlow finds every glow of a design.
func TestWithoutGlow(t *testing.T) {
	o := console.DefaultOptions()
	o.Seed = new(int64(4))
	o.BaseGlow, o.AccentGlow, o.BackgroundTiles = true, true, genopts.BackgroundTilesHolo
	svg, err := console.Generate(o)
	if err != nil {
		t.Fatal(err)
	}
	const attribute = ` filter="`
	if count := strings.Count(svg, attribute); count < 3 {
		t.Fatalf("the design has %d glows, want at least 3", count)
	}
	if strings.Contains(string(WithoutGlow([]byte(svg))), attribute) {
		t.Error("WithoutGlow left a glow in the design")
	}
}

// TestWithoutBackground checks that WithoutBackground removes the background, the grid, and
// the opaque tiles of a design, and that it keeps the tiles that are light.
func TestWithoutBackground(t *testing.T) {
	const fill, grid, tiles = `id="background-fill"`, `id="background-grid"`, `id="background-tiles"`
	for style, keepsTiles := range map[string]bool{
		genopts.BackgroundTilesMosaic: false, genopts.BackgroundTilesRegions: false,
		genopts.BackgroundTilesShield: true, genopts.BackgroundTilesHolo: true,
	} {
		o := console.DefaultOptions()
		o.Seed = new(int64(4))
		o.Background, o.BackgroundTiles, o.ShowBackgroundGrid, o.GridColor = "#06452b", style, true, "#1f7a48"
		svg, err := console.Generate(o)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(svg, fill) || !strings.Contains(svg, grid) || !strings.Contains(svg, tiles) {
			t.Fatalf("%s: the design has no background, no grid, or no tiles", style)
		}
		rest := string(WithoutBackground([]byte(svg)))
		if strings.Contains(rest, grid) {
			t.Errorf("%s: the result has a grid", style)
		}
		if strings.Contains(rest, fill) || strings.Contains(rest, tiles) != keepsTiles {
			t.Errorf("%s: the result has a background: %t, and it has tiles: %t, want tiles: %t", style, strings.Contains(rest, fill), strings.Contains(rest, tiles), keepsTiles)
		}
		if err := xml.Unmarshal([]byte(rest), new(struct{})); err != nil {
			t.Errorf("%s: the result is not valid XML: %v", style, err)
		}
	}
}

// TestArea checks that an area shows the same pixels as the whole picture. The smooth edges
// of the shapes can differ slightly, because rsvg-convert rounds their coordinates.
func TestArea(t *testing.T) {
	needRSVG(t)
	svg := []byte(`<?xml version="1.0"?><svg viewBox="0 0 2000 1000" width="192" height="96" xmlns="http://www.w3.org/2000/svg">` +
		`<rect width="2000" height="1000" fill="#102030"/><circle cx="900" cy="500" r="333" fill="#f80"/><path d="M0 0L2000 1000" stroke="#0ff" stroke-width="20"/></svg>`)
	const dpi = 150
	whole, err := SVG(t.Context(), svg, dpi)
	if err != nil {
		t.Fatal(err)
	}
	size := Size(2, 1, dpi)
	if whole.Bounds().Size() != size {
		t.Fatalf("Size returned %v, but the picture has %v", size, whole.Bounds().Size())
	}
	for _, area := range []image.Rectangle{image.Rect(80, 33, 201, 100), image.Rect(0, 0, 300, 150), image.Rect(290, 140, 300, 150)} {
		part, err := Area(t.Context(), svg, size, area)
		if err != nil {
			t.Fatal(err)
		}
		if part.Bounds().Size() != area.Size() {
			t.Fatalf("the area %v has the size %v", area, part.Bounds().Size())
		}
		for y := range area.Dy() {
			for x := range area.Dx() {
				r1, g1, b1, _ := part.At(x, y).RGBA()
				r2, g2, b2, _ := whole.At(area.Min.X+x, area.Min.Y+y).RGBA()
				for _, d := range []int{int(r1) - int(r2), int(g1) - int(g2), int(b1) - int(b2)} {
					if max(d, -d) > 15*257 {
						t.Fatalf("area %v: the pixel %d, %d differs from the whole picture", area, x, y)
					}
				}
			}
		}
	}
	for _, area := range []image.Rectangle{{}, image.Rect(-1, 0, 10, 10), image.Rect(290, 0, 301, 10)} {
		if _, err := Area(t.Context(), svg, size, area); err == nil {
			t.Errorf("Area accepted %v", area)
		}
	}
}
