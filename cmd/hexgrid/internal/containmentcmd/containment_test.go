package containmentcmd

import (
	"reflect"
	"testing"

	"github.com/sector-f/hexgrid/generators/containment"
	"github.com/spf13/pflag"
)

// parseContainmentArgs parses args in the way that the containment subcommand does.
func parseContainmentArgs(args []string) (containmentCLIOptions, error) {
	flags := pflag.NewFlagSet("containment", pflag.ContinueOnError)
	f := bindContainmentFlags(flags)
	if err := flags.Parse(args); err != nil {
		return containmentCLIOptions{}, err
	}
	return f.options()
}

func TestContainmentOptionsDefaults(t *testing.T) {
	opts, err := parseContainmentArgs(nil)
	if err != nil {
		t.Fatal(err)
	}
	want := containment.DefaultOptions()
	if opts.Output != "containment.svg" {
		t.Errorf("output = %q, want containment.svg", opts.Output)
	}
	if opts.Generator.Seed != nil {
		t.Errorf("seed = %d, want nil for a random seed", *opts.Generator.Seed)
	}
	opts.Generator.Seed = nil
	if !reflect.DeepEqual(opts.Generator, want) {
		t.Errorf("generator options = %+v, want the defaults %+v", opts.Generator, want)
	}
}

func TestContainmentOptionsSupportsEveryOption(t *testing.T) {
	opts, err := parseContainmentArgs([]string{
		"--accent-color=#ff00ff",
		"--accent-glow",
		"--second-color=gold",
		"--specimen=crystal",
		"--size=0.6",
		"--magnets=corners",
		"--cables=false",
		"--damaged=2",
		"--min-line-spacing=4",
		"--max-line-spacing=7",
		"--body-light=0.3",
		"--pitch=0.3",
		"--show-background-grid",
		"--seed=42",
	})
	if err != nil {
		t.Fatal(err)
	}
	want := containment.DefaultOptions()
	want.AccentColor, want.AccentGlow = "#ff00ff", true
	want.SecondColor = "gold"
	want.Specimen, want.Size = containment.SpecimenCrystal, 0.6
	want.Magnets, want.Cables, want.Damaged = containment.MagnetsCorners, false, 2
	want.MinLineSpacing, want.MaxLineSpacing = 4, 7
	want.Light.Body = 0.3
	want.Pitch, want.ShowBackgroundGrid = 0.3, true
	want.Seed = new(int64(42))
	if !reflect.DeepEqual(opts.Generator, want) {
		t.Errorf("generator options = %+v, want %+v", opts.Generator, want)
	}
}

func TestContainmentOptionsRejectsEmptyOutput(t *testing.T) {
	if _, err := parseContainmentArgs([]string{"--output="}); err == nil {
		t.Error("expected an error for an empty output path")
	}
}
