package contourcmd

import (
	"reflect"
	"testing"

	"github.com/sector-f/hexgrid/generators/contour"
	"github.com/sector-f/hexgrid/generators/genopts"
	"github.com/spf13/pflag"
)

// parseContourArgs parses args in the way that the contour subcommand does.
func parseContourArgs(args []string) (contourCLIOptions, error) {
	flags := pflag.NewFlagSet("contour", pflag.ContinueOnError)
	f := bindContourFlags(flags)
	if err := flags.Parse(args); err != nil {
		return contourCLIOptions{}, err
	}
	return f.options()
}

func TestContourOptionsDefaults(t *testing.T) {
	opts, err := parseContourArgs(nil)
	if err != nil {
		t.Fatal(err)
	}
	if opts.Output != "contour.svg" {
		t.Errorf("output = %q, want contour.svg", opts.Output)
	}
	if opts.Generator.Seed != nil {
		t.Errorf("seed = %d, want nil for a random seed", *opts.Generator.Seed)
	}
	if want := contour.DefaultOptions(); !reflect.DeepEqual(opts.Generator, want) {
		t.Errorf("generator options = %+v, want the defaults %+v", opts.Generator, want)
	}
}

func TestContourOptionsSupportsEveryOption(t *testing.T) {
	opts, err := parseContourArgs([]string{
		"--orientation=flat",
		"--base-color=#00ff00",
		"--accent-color=#ff00ff",
		"--background=#000000",
		"--base-glow",
		"--base-glow-blur-radius=0.05",
		"--base-glow-opacity=0.4",
		"--base-glow-style=laser",
		"--accent-glow=false",
		"--accent-glow-blur-radius=0.06",
		"--accent-glow-opacity=0.5",
		"--accent-glow-style=crisp",
		"--feature-size=6",
		"--mountains=2",
		"--warp=0.8",
		"--erosion=3",
		"--water-fraction=0.4",
		"--min-lake-area=0.5",
		"--river-area=2",
		"--land-style=contours",
		"--water-style=rings",
		"--river-style=traces",
		"--contour-levels=20",
		"--index-every=4",
		"--contour-lines=2",
		"--index-lines=3",
		"--water-interval=0.5",
		"--water-lines=5",
		"--halftone-levels=6",
		"--halftone-min-scale=0.4",
		"--hillshade-relief=30",
		"--pitch=0.2",
		"--grout=0.02",
		"--component-stroke-width=0.01",
		"--trace-stroke-width=0.008",
		"--trace-spacing=0.02",
		"--seed=42",
	})
	if err != nil {
		t.Fatal(err)
	}
	want := contour.Options{
		Canvas: genopts.Canvas{
			Width:       10,
			Height:      8,
			Orientation: "flat",
			Background:  "#000000",
		},
		Palette: genopts.Palette{
			BaseColor:            "#00ff00",
			AccentColor:          "#ff00ff",
			BaseGlow:             true,
			BaseGlowBlurRadius:   0.05,
			BaseGlowOpacity:      0.4,
			BaseGlowStyle:        "laser",
			AccentGlow:           false,
			AccentGlowBlurRadius: 0.06,
			AccentGlowOpacity:    0.5,
			AccentGlowStyle:      "crisp",
		},
		FeatureSize:          6,
		Mountains:            2,
		Warp:                 0.8,
		Erosion:              3,
		WaterFraction:        0.4,
		MinLakeArea:          0.5,
		RiverArea:            2,
		LandStyle:            "contours",
		WaterStyle:           "rings",
		RiverStyle:           "traces",
		ContourLevels:        20,
		IndexEvery:           4,
		ContourLines:         2,
		IndexLines:           3,
		WaterInterval:        0.5,
		WaterLines:           5,
		HalftoneLevels:       6,
		HalftoneMinScale:     0.4,
		HillshadeRelief:      30,
		Pitch:                0.2,
		Grout:                0.02,
		ComponentStrokeWidth: 0.01,
		TraceStrokeWidth:     0.008,
		TraceSpacing:         0.02,
		TileOptions:          genopts.DefaultTileOptions(),
	}
	got := opts.Generator
	if got.Seed == nil || *got.Seed != 42 {
		t.Errorf("seed = %v, want a pointer to 42", got.Seed)
	}
	got.Seed = nil
	if !reflect.DeepEqual(got, want) {
		t.Errorf("generator options = %+v, want %+v", got, want)
	}
}

func TestContourOptionsRejectsEmptyOutput(t *testing.T) {
	if _, err := parseContourArgs([]string{"--output="}); err == nil {
		t.Error("expected an error for an empty output path")
	}
}
