package screencmd

import (
	"bytes"
	"image"
	"image/color"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/sector-f/hexgrid/screen"
	"github.com/spf13/pflag"
)

func TestScreenFlags(t *testing.T) {
	flags := pflag.NewFlagSet("screen", pflag.ContinueOnError)
	got := bindScreenFlags(flags)
	if err := flags.Parse(nil); err != nil {
		t.Fatal(err)
	}
	if got.Output != "screen.jpg" || got.Screen != screen.DefaultOptions() {
		t.Errorf("the defaults are %+v", got)
	}

	err := flags.Parse([]string{
		"-o", "a.png", "--dpi=150", "--seed=9", "--aberration=0.01", "--scan-lines=0.02", "--scan-line-pitch=0.03",
		"--blur=0.04", "--glow=0.05", "--spill=0.06", "--lines=0.07", "--exposure=0.08", "--uneven=0.09",
		"--ambient=0.1", "--reflection=0.11", "--grime=0.12", "--grain=0.13",
	})
	if err != nil {
		t.Fatal(err)
	}
	want := screenCLIOptions{Output: "a.png", Screen: screen.Options{
		DPI: 150, Seed: 9, Aberration: 0.01, ScanLines: 0.02, ScanLinePitch: 0.03,
		Blur: 0.04, Glow: 0.05, Spill: 0.06, Lines: 0.07, Exposure: 0.08, Uneven: 0.09,
		Ambient: 0.1, Reflection: 0.11, Grime: 0.12, Grain: 0.13,
	}}
	if *got != want {
		t.Errorf("options = %+v, want %+v", *got, want)
	}
	for i, value := 0, reflect.ValueOf(want.Screen); i < value.NumField(); i++ {
		if value.Field(i).IsZero() {
			t.Errorf("this test sets no flag for %s", value.Type().Field(i).Name)
		}
	}
}

func TestEncoders(t *testing.T) {
	picture := image.NewRGBA(image.Rect(0, 0, 20, 10))
	for i := range picture.Pix {
		picture.Pix[i] = 200
	}
	for name, resolution := range map[string][]byte{
		// The units are pixels per inch.
		"a.jpg":  {'J', 'F', 'I', 'F', 0, 1, 1, 1, 1, 44, 1, 44},
		"a.JPEG": {'J', 'F', 'I', 'F', 0, 1, 1, 1, 1, 44, 1, 44},
		// 300 pixels per inch are 11811 pixels per meter.
		"a.png": {0, 0, 0, 9, 'p', 'H', 'Y', 's', 0, 0, 0x2e, 0x23, 0, 0, 0x2e, 0x23, 1},
	} {
		encode, err := encoderFor(name)
		if err != nil {
			t.Fatal(err)
		}
		data, err := encode(picture, 300)
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Contains(data[:min(len(data), 80)], resolution) {
			t.Errorf("%s does not hold its resolution", name)
		}
		decoded, _, err := image.Decode(bytes.NewReader(data))
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if decoded.Bounds() != picture.Bounds() {
			t.Errorf("%s has the bounds %v, want %v", name, decoded.Bounds(), picture.Bounds())
		}
	}
	if _, err := encoderFor("a.webp"); err == nil {
		t.Error("encoderFor accepted a .webp file")
	}
}

const svgStart = `<svg viewBox="0 0 1000 1000" width="96" height="96" xmlns="http://www.w3.org/2000/svg"><rect width="1000" height="1000" fill="#000"/>`

func TestScreen(t *testing.T) {
	if _, err := exec.LookPath("rsvg-convert"); err != nil {
		t.Skip("rsvg-convert is not installed")
	}
	dir := t.TempDir()
	design, light, output := filepath.Join(dir, "design.svg"), filepath.Join(dir, "light.svg"), filepath.Join(dir, "out.png")
	lamp := `<rect x="300" y="300" width="400" height="400" fill="#f00"/></svg>`
	for _, name := range []string{design, light} {
		if err := os.WriteFile(name, []byte(svgStart+lamp), 0o666); err != nil {
			t.Fatal(err)
		}
	}
	execute := func(args ...string) error {
		cmd := NewCommand()
		cmd.SetArgs(args)
		cmd.SetOut(new(bytes.Buffer))
		cmd.SetErr(new(bytes.Buffer))
		return cmd.Execute()
	}
	if err := execute(design, light, "--dpi=75", "-o", output); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(output)
	if err != nil {
		t.Fatal(err)
	}
	picture, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	if size := picture.Bounds().Size(); size.X != 75 || size.Y != 75 {
		t.Errorf("the picture has a size of %v, want 75x75", size)
	}
	if c := color.RGBAModel.Convert(picture.At(37, 37)).(color.RGBA); c.R < 200 || c.R < c.G {
		t.Errorf("the lamp has the color %v, want a bright red", c)
	}

	for want, args := range map[string][]string{
		"missing.svg":  {design, filepath.Join(dir, "missing.svg"), "-o", output},
		"accepts 2":    {design},
		".jpg or .png": {design, light, "-o", "out.svg"},
		"resolution":   {design, light, "--dpi=80", "-o", output},
	} {
		if err := execute(args...); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%v gave the error %v, want one that contains %q", args, err, want)
		}
	}
}
