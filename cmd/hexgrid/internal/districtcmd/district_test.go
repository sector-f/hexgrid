package districtcmd

import (
	"reflect"
	"testing"

	"github.com/sector-f/hexgrid/generators/district"
	"github.com/spf13/pflag"
)

// parseDistrictArgs parses args in the way that the district subcommand does.
func parseDistrictArgs(args []string) (districtCLIOptions, error) {
	flags := pflag.NewFlagSet("district", pflag.ContinueOnError)
	f := bindDistrictFlags(flags)
	if err := flags.Parse(args); err != nil {
		return districtCLIOptions{}, err
	}
	return f.options()
}

func TestDistrictOptionsDefaults(t *testing.T) {
	opts, err := parseDistrictArgs(nil)
	if err != nil {
		t.Fatal(err)
	}
	want := district.DefaultOptions()
	if opts.Output != "district.svg" {
		t.Errorf("output = %q, want district.svg", opts.Output)
	}
	if opts.Generator.Seed != nil {
		t.Errorf("seed = %d, want nil for a random seed", *opts.Generator.Seed)
	}
	opts.Generator.Seed = nil
	if !reflect.DeepEqual(opts.Generator, want) {
		t.Errorf("generator options = %+v, want the defaults %+v", opts.Generator, want)
	}
}

func TestDistrictOptionsSupportsEveryOption(t *testing.T) {
	opts, err := parseDistrictArgs([]string{
		"--orientation=flat",
		"--accent-color=#ff00ff",
		"--accent-glow",
		"--district-count=12",
		"--border-lines=3",
		"--border-step=2",
		"--grid-weight=1",
		"--hub-weight=5",
		"--industrial-weight=0",
		"--park-weight=2",
		"--building-density=0.3",
		"--min-street-spacing=3",
		"--max-street-spacing=6",
		"--street-light=0.2",
		"--light-output=light.svg",
		"--pitch=0.3",
		"--show-background-grid",
		"--seed=42",
	})
	if err != nil {
		t.Fatal(err)
	}
	g := opts.Generator
	if g.Orientation != "flat" || g.AccentColor != "#ff00ff" || !g.AccentGlow {
		t.Errorf("style options = (%q, %q, %v), want (flat, #ff00ff, true)", g.Orientation, g.AccentColor, g.AccentGlow)
	}
	if g.DistrictCount != 12 || g.BorderLines != 3 || g.BorderStep != 2 {
		t.Errorf("district options = (%d, %d, %d), want (12, 3, 2)", g.DistrictCount, g.BorderLines, g.BorderStep)
	}
	if g.GridWeight != 1 || g.HubWeight != 5 || g.IndustrialWeight != 0 || g.ParkWeight != 2 {
		t.Errorf("style weights = (%d, %d, %d, %d), want (1, 5, 0, 2)", g.GridWeight, g.HubWeight, g.IndustrialWeight, g.ParkWeight)
	}
	if g.BuildingDensity != 0.3 || g.MinStreetSpacing != 3 || g.MaxStreetSpacing != 6 {
		t.Errorf("street options = (%g, %d, %d), want (0.3, 3, 6)", g.BuildingDensity, g.MinStreetSpacing, g.MaxStreetSpacing)
	}
	if g.Light.Streets != 0.2 || opts.LightOutput != "light.svg" {
		t.Errorf("light options = (%g, %q), want (0.2, light.svg)", g.Light.Streets, opts.LightOutput)
	}
	if g.Pitch != 0.3 || !g.ShowBackgroundGrid {
		t.Errorf("grid options = (%g, %v), want (0.3, true)", g.Pitch, g.ShowBackgroundGrid)
	}
	if g.Seed == nil || *g.Seed != 42 {
		t.Errorf("seed = %v, want a pointer to 42", g.Seed)
	}
}

func TestDistrictOptionsRejectsEmptyOutput(t *testing.T) {
	if _, err := parseDistrictArgs([]string{"--output="}); err == nil {
		t.Error("expected an error for an empty output path")
	}
}
