package rupturecmd

import (
	"reflect"
	"testing"

	"github.com/sector-f/hexgrid/generators/rupture"
	"github.com/spf13/pflag"
)

// parseRuptureArgs parses args in the way that the rupture subcommand does.
func parseRuptureArgs(args []string) (ruptureCLIOptions, error) {
	flags := pflag.NewFlagSet("rupture", pflag.ContinueOnError)
	f := bindRuptureFlags(flags)
	if err := flags.Parse(args); err != nil {
		return ruptureCLIOptions{}, err
	}
	return f.options()
}

func TestRuptureOptionsDefaults(t *testing.T) {
	opts, err := parseRuptureArgs(nil)
	if err != nil {
		t.Fatal(err)
	}
	want := rupture.DefaultOptions()
	if opts.Output != "rupture.svg" {
		t.Errorf("output = %q, want rupture.svg", opts.Output)
	}
	if opts.Generator.Seed != nil {
		t.Errorf("seed = %d, want nil for a random seed", *opts.Generator.Seed)
	}
	opts.Generator.Seed = nil
	if !reflect.DeepEqual(opts.Generator, want) {
		t.Errorf("generator options = %+v, want the defaults %+v", opts.Generator, want)
	}
}

func TestRuptureOptionsSupportsEveryOption(t *testing.T) {
	opts, err := parseRuptureArgs([]string{
		"--accent-color=#ff00ff",
		"--accent-glow",
		"--orientation=pointy",
		"--second-color=gold",
		"--kind=tear",
		"--count=3",
		"--size=0.6",
		"--min-line-spacing=4",
		"--max-line-spacing=9",
		"--second-share=0.8",
		"--splinters=0.1",
		"--core-light=0.3",
		"--pitch=0.3",
		"--show-background-grid",
		"--seed=42",
	})
	if err != nil {
		t.Fatal(err)
	}
	want := rupture.DefaultOptions()
	want.AccentColor, want.AccentGlow = "#ff00ff", true
	want.Orientation = "pointy"
	want.SecondColor = "gold"
	want.Kind, want.Count, want.Size = rupture.KindTear, 3, 0.6
	want.MinLineSpacing, want.MaxLineSpacing = 4, 9
	want.SecondShare, want.Splinters = 0.8, 0.1
	want.Light.Cores = 0.3
	want.Pitch, want.ShowBackgroundGrid = 0.3, true
	want.Seed = new(int64(42))
	if !reflect.DeepEqual(opts.Generator, want) {
		t.Errorf("generator options = %+v, want %+v", opts.Generator, want)
	}
}

func TestRuptureOptionsRejectsEmptyOutput(t *testing.T) {
	if _, err := parseRuptureArgs([]string{"--output="}); err == nil {
		t.Error("expected an error for an empty output path")
	}
}
