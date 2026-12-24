package rasterize

import (
	"context"
	"errors"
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
