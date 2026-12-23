package landscapecmd

import (
	"reflect"
	"testing"

	"github.com/sector-f/hexgrid/generators/genopts"
	"github.com/sector-f/hexgrid/generators/landscape"
	"github.com/spf13/pflag"
)

// parseLandscapeArgs parses args in the way that the landscape subcommand
// does.
func parseLandscapeArgs(args []string) (landscapeCLIOptions, error) {
	flags := pflag.NewFlagSet("landscape", pflag.ContinueOnError)
	f := bindLandscapeFlags(flags)
	if err := flags.Parse(args); err != nil {
		return landscapeCLIOptions{}, err
	}
	return f.options()
}

func TestLandscapeOptionsDefaults(t *testing.T) {
	opts, err := parseLandscapeArgs(nil)
	if err != nil {
		t.Fatal(err)
	}
	if opts.Output != "landscape.svg" {
		t.Errorf("output = %q, want landscape.svg", opts.Output)
	}
	if opts.Generator.Seed != nil {
		t.Errorf("seed = %d, want nil for a random seed", *opts.Generator.Seed)
	}
	if want := landscape.DefaultOptions(); !reflect.DeepEqual(opts.Generator, want) {
		t.Errorf("generator options = %+v, want the defaults %+v", opts.Generator, want)
	}
}

func TestLandscapeOptionsSupportsEveryOption(t *testing.T) {
	opts, err := parseLandscapeArgs([]string{
		"-W=8",
		"-H=5",
		"--orientation=flat",
		"--land-color=#00ff00",
		"--water-color=#0000ff",
		"--sky-color=#ff00ff",
		"--sun-color=#ffff00",
		"--background=#000000",
		"--land-glow",
		"--water-glow",
		"--sky-glow",
		"--sun-glow=false",
		"--glow-blur-radius=0.05",
		"--glow-opacity=0.4",
		"--world-width=30",
		"--world-height=20",
		"--feature-size=6",
		"--mountains=2",
		"--warp=0.8",
		"--erosion=3",
		"--relief=1500",
		"--water-fraction=0.4",
		"--island=0.5",
		"--min-lake-area=2",
		"--detail=100",
		"--detail-size=0.5",
		"--waves=0.3",
		"--camera-x=-5",
		"--camera-y=4",
		"--camera-height=200",
		"--camera-heading=45",
		"--camera-tilt=-10",
		"--field-of-view=40",
		"--sun-azimuth=120",
		"--sun-elevation=5",
		"--sun-size=1",
		"--haze-distance=12",
		"--haze-levels=6",
		"--halftone-min-scale=0.2",
		"--samples=2",
		"--pitch=0.08",
		"--grout=0.012",
		"--component-stroke-width=0.004",
		"--seed=42",
	})
	if err != nil {
		t.Fatal(err)
	}
	want := landscape.Options{
		Canvas: genopts.Canvas{
			Width:       8,
			Height:      5,
			Orientation: "flat",
			Background:  "#000000",
		},
		LandColor:            "#00ff00",
		WaterColor:           "#0000ff",
		SkyColor:             "#ff00ff",
		SunColor:             "#ffff00",
		LandGlow:             true,
		WaterGlow:            true,
		SkyGlow:              true,
		SunGlow:              false,
		GlowBlurRadius:       0.05,
		GlowOpacity:          0.4,
		WorldWidth:           30,
		WorldHeight:          20,
		FeatureSize:          6,
		Mountains:            2,
		Warp:                 0.8,
		Erosion:              3,
		Relief:               1500,
		WaterFraction:        0.4,
		Island:               0.5,
		MinLakeArea:          2,
		Detail:               100,
		DetailSize:           0.5,
		Waves:                0.3,
		CameraX:              -5,
		CameraY:              4,
		CameraHeight:         200,
		CameraHeading:        45,
		CameraTilt:           -10,
		FieldOfView:          40,
		SunAzimuth:           120,
		SunElevation:         5,
		SunSize:              1,
		HazeDistance:         12,
		HazeLevels:           6,
		HalftoneMinScale:     0.2,
		Samples:              2,
		Pitch:                0.08,
		Grout:                0.012,
		ComponentStrokeWidth: 0.004,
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

func TestLandscapeOptionsRejectsEmptyOutput(t *testing.T) {
	if _, err := parseLandscapeArgs([]string{"--output="}); err == nil {
		t.Error("expected an error for an empty output path")
	}
}
