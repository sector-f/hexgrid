package citycmd

import (
	"reflect"
	"testing"

	"github.com/sector-f/hexgrid/generators/city"
	"github.com/spf13/pflag"
)

// parseCityArgs parses args in the way that the city subcommand does.
func parseCityArgs(args []string) (cityCLIOptions, error) {
	flags := pflag.NewFlagSet("city", pflag.ContinueOnError)
	f := bindCityFlags(flags)
	if err := flags.Parse(args); err != nil {
		return cityCLIOptions{}, err
	}
	return f.options()
}

func TestCityOptionsDefaults(t *testing.T) {
	opts, err := parseCityArgs(nil)
	if err != nil {
		t.Fatal(err)
	}
	want := city.DefaultOptions()
	if opts.Output != "city.svg" {
		t.Errorf("output = %q, want city.svg", opts.Output)
	}
	if opts.Generator.Seed != nil {
		t.Errorf("seed = %d, want nil for a random seed", *opts.Generator.Seed)
	}
	opts.Generator.Seed = nil
	if !reflect.DeepEqual(opts.Generator, want) {
		t.Errorf("generator options = %+v, want the defaults %+v", opts.Generator, want)
	}
}

func TestCityOptionsSupportsEveryOption(t *testing.T) {
	opts, err := parseCityArgs([]string{
		"--accent-color=#ff00ff",
		"--accent-glow",
		"--layout=block",
		"--district-count=12",
		"--downtown-weight=5",
		"--housing-weight=4",
		"--industrial-weight=0",
		"--data-weight=2",
		"--park-weight=7",
		"--min-buildings=3",
		"--max-buildings=9",
		"--min-height=5",
		"--max-height=44",
		"--street-width=4",
		"--window-density=0.3",
		"--outline-lines=3",
		"--highway-lines=1",
		"--pitch=0.3",
		"--show-background-grid",
		"--seed=42",
	})
	if err != nil {
		t.Fatal(err)
	}
	want := city.DefaultOptions()
	want.AccentColor, want.AccentGlow = "#ff00ff", true
	want.Layout, want.DistrictCount = city.LayoutBlock, 12
	want.DowntownWeight, want.HousingWeight, want.IndustrialWeight, want.DataWeight, want.ParkWeight = 5, 4, 0, 2, 7
	want.MinBuildings, want.MaxBuildings = 3, 9
	want.MinHeight, want.MaxHeight = 5, 44
	want.StreetWidth, want.WindowDensity = 4, 0.3
	want.OutlineLines, want.HighwayLines = 3, 1
	want.Pitch, want.ShowBackgroundGrid = 0.3, true
	want.Seed = new(int64(42))
	if !reflect.DeepEqual(opts.Generator, want) {
		t.Errorf("generator options = %+v, want %+v", opts.Generator, want)
	}
}

func TestCityOptionsRejectsEmptyOutput(t *testing.T) {
	if _, err := parseCityArgs([]string{"--output="}); err == nil {
		t.Error("expected an error for an empty output path")
	}
}
