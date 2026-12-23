package corecmd

import (
	"reflect"
	"testing"

	"github.com/sector-f/hexgrid/generators/core"
	"github.com/spf13/pflag"
)

// parseCoreArgs parses args in the way that the core subcommand does.
func parseCoreArgs(args []string) (coreCLIOptions, error) {
	flags := pflag.NewFlagSet("core", pflag.ContinueOnError)
	f := bindCoreFlags(flags)
	if err := flags.Parse(args); err != nil {
		return coreCLIOptions{}, err
	}
	return f.options()
}

func TestCoreOptionsDefaults(t *testing.T) {
	opts, err := parseCoreArgs(nil)
	if err != nil {
		t.Fatal(err)
	}
	want := core.DefaultOptions()
	if opts.Output != "core.svg" {
		t.Errorf("output = %q, want core.svg", opts.Output)
	}
	if opts.Generator.Seed != nil {
		t.Errorf("seed = %d, want nil for a random seed", *opts.Generator.Seed)
	}
	opts.Generator.Seed = nil
	if !reflect.DeepEqual(opts.Generator, want) {
		t.Errorf("generator options = %+v, want the defaults %+v", opts.Generator, want)
	}
}

func TestCoreOptionsSupportsEveryOption(t *testing.T) {
	opts, err := parseCoreArgs([]string{
		"--accent-color=#ff00ff",
		"--accent-glow",
		"--orientation=flat",
		"--layout=page",
		"--shape=triad",
		"--fill=meters",
		"--rim=dots",
		"--symmetry=3",
		"--min-core-size=0.2",
		"--max-core-size=0.7",
		"--min-wire-spacing=4",
		"--max-wire-spacing=9",
		"--tangle=0.8",
		"--accent-share=0.6",
		"--pitch=0.3",
		"--show-background-grid",
		"--seed=42",
	})
	if err != nil {
		t.Fatal(err)
	}
	want := core.DefaultOptions()
	want.AccentColor, want.AccentGlow = "#ff00ff", true
	want.Orientation = "flat"
	want.Layout, want.Shape, want.Fill, want.Rim = core.LayoutPage, core.ShapeTriad, core.FillMeters, core.RimDots
	want.Symmetry = 3
	want.MinCoreSize, want.MaxCoreSize = 0.2, 0.7
	want.MinWireSpacing, want.MaxWireSpacing = 4, 9
	want.Tangle, want.AccentShare = 0.8, 0.6
	want.Pitch, want.ShowBackgroundGrid = 0.3, true
	want.Seed = new(int64(42))
	if !reflect.DeepEqual(opts.Generator, want) {
		t.Errorf("generator options = %+v, want %+v", opts.Generator, want)
	}
}

func TestCoreOptionsRejectsEmptyOutput(t *testing.T) {
	if _, err := parseCoreArgs([]string{"--output="}); err == nil {
		t.Error("expected an error for an empty output path")
	}
}
