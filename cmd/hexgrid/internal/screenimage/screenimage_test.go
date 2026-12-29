package screenimage

import (
	"bytes"
	"image"
	"os/exec"
	"strings"
	"testing"

	"github.com/sector-f/hexgrid/screen"
)

func TestEncoders(t *testing.T) {
	picture := image.NewRGBA(image.Rect(0, 0, 20, 10))
	for name, test := range map[string]struct {
		encode     func(image.Image, float64) ([]byte, error)
		resolution []byte
	}{
		// The units are pixels per inch.
		"jpeg": {EncodeJPEG, []byte{'J', 'F', 'I', 'F', 0, 1, 1, 1, 1, 44, 1, 44}},
		// 300 pixels per inch are 11811 pixels per meter.
		"png": {EncodePNG, []byte{0, 0, 0, 9, 'p', 'H', 'Y', 's', 0, 0, 0x2e, 0x23, 0, 0, 0x2e, 0x23, 1}},
	} {
		data, err := test.encode(picture, 300)
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Contains(data[:min(len(data), 80)], test.resolution) {
			t.Errorf("the %s file does not hold its resolution", name)
		}
		decoded, format, err := image.Decode(bytes.NewReader(data))
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if format != name || decoded.Bounds() != picture.Bounds() {
			t.Errorf("the %s file has the format %s and the bounds %v, want %v", name, format, decoded.Bounds(), picture.Bounds())
		}
	}
}

func TestRender(t *testing.T) {
	if _, err := exec.LookPath("rsvg-convert"); err != nil {
		t.Skip("rsvg-convert is not installed")
	}
	const start = `<svg viewBox="0 0 1000 2000" width="96" height="192" xmlns="http://www.w3.org/2000/svg">`
	design, light := []byte(start+`<rect width="1000" height="2000" fill="#333"/></svg>`), []byte(start+`</svg>`)
	o := screen.DefaultOptions()
	o.DPI = 75
	picture, err := Render(t.Context(), design, light, o)
	if err != nil {
		t.Fatal(err)
	}
	if size := picture.Bounds().Size(); size.X != 75 || size.Y != 150 {
		t.Errorf("the picture has a size of %v, want 75x150", size)
	}
	if _, err := Render(t.Context(), design, []byte("text"), o); err == nil || !strings.Contains(err.Error(), "draw the light") {
		t.Errorf("a broken light gave the error %v, want one that names the light", err)
	}
	// The rectangle is the background of a design in this SVG, so it can give off light.
	lit := o
	lit.Background = 1
	design = []byte(start + `<g id="background-fill" ><rect width="1000" height="2000" fill="#333"/></g></svg>`)
	brighter, err := Render(t.Context(), design, light, lit)
	if err != nil {
		t.Fatal(err)
	}
	if before, after := picture.RGBAAt(37, 75).G, brighter.RGBAAt(37, 75).G; after <= before {
		t.Errorf("the light of the background changes the brightness from %d to %d", before, after)
	}
	o.GlassArea = screen.AreaScreens
	if _, err := Render(t.Context(), design, light, o); err == nil || !strings.Contains(err.Error(), "generate it again") {
		t.Errorf("a light without screens gave the error %v, want one that tells what to do", err)
	}
	marked := []byte(start + `<metadata id="hexgrid-screens">{"design":[{"X":0,"Y":0},{"X":1,"Y":0},{"X":1,"Y":2},{"X":0,"Y":2}],"screens":[]}</metadata></svg>`)
	if _, err := Render(t.Context(), design, marked, o); err != nil {
		t.Errorf("a design without screens: %v", err)
	}
	o.DPI = 80
	if _, err := Render(t.Context(), design, light, o); err == nil {
		t.Error("Render accepted invalid options")
	}
}

func TestRenderWithoutRSVG(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	svg := []byte(`<svg viewBox="0 0 1000 1000" xmlns="http://www.w3.org/2000/svg"></svg>`)
	o := screen.DefaultOptions()
	o.DPI = 75
	_, err := Render(t.Context(), svg, svg, o)
	if err == nil {
		t.Fatal("Render worked without rsvg-convert")
	}
	if message := err.Error(); strings.Count(message, "not installed") != 1 || strings.Contains(message, "draw the") {
		t.Errorf("the error is %q, want one that says once that rsvg-convert is not installed", message)
	}
}
