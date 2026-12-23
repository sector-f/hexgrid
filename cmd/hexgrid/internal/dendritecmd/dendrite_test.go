package dendritecmd

import (
	"reflect"
	"testing"

	"github.com/sector-f/hexgrid/generators/dendrite"
	"github.com/spf13/pflag"
)

// parseDendriteArgs parses args in the way that the dendrite subcommand does.
func parseDendriteArgs(args []string) (dendriteCLIOptions, error) {
	flags := pflag.NewFlagSet("dendrite", pflag.ContinueOnError)
	f := bindDendriteFlags(flags)
	if err := flags.Parse(args); err != nil {
		return dendriteCLIOptions{}, err
	}
	return f.options()
}

func TestDendriteOptionsDefaults(t *testing.T) {
	opts, err := parseDendriteArgs(nil)
	if err != nil {
		t.Fatal(err)
	}
	if opts.Output != "dendrite.svg" {
		t.Errorf("output = %q, want dendrite.svg", opts.Output)
	}
	if opts.Generator.Seed != nil {
		t.Errorf("seed = %d, want nil for a random seed", *opts.Generator.Seed)
	}
	if want := dendrite.DefaultOptions(); !reflect.DeepEqual(opts.Generator, want) {
		t.Errorf("generator options = %+v, want the defaults %+v", opts.Generator, want)
	}
}

func TestDendriteOptionsSupportsEveryOption(t *testing.T) {
	opts, err := parseDendriteArgs([]string{
		"--orientation=flat",
		"--accent-color=#ff00ff",
		"--accent-glow",
		"--growth=colonization",
		"--root-count=5",
		"--root-placement=bottom",
		"--growth-step=3",
		"--density=0.2",
		"--stickiness=0.4",
		"--reach=9",
		"--branch-threshold=7",
		"--max-lines=2",
		"--accent-trees=4",
		"--pitch=0.2",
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
	if g.Growth != "colonization" || g.RootCount != 5 || g.RootPlacement != "bottom" {
		t.Errorf("root options = (%q, %d, %q), want (colonization, 5, bottom)", g.Growth, g.RootCount, g.RootPlacement)
	}
	if g.GrowthStep != 3 || g.Density != 0.2 || g.Stickiness != 0.4 || g.Reach != 9 {
		t.Errorf("growth options = (%d, %g, %g, %d), want (3, 0.2, 0.4, 9)", g.GrowthStep, g.Density, g.Stickiness, g.Reach)
	}
	if g.BranchThreshold != 7 || g.MaxLines != 2 || g.AccentTrees != 4 {
		t.Errorf("drawing options = (%d, %d, %d), want (7, 2, 4)", g.BranchThreshold, g.MaxLines, g.AccentTrees)
	}
	if g.Pitch != 0.2 || !g.ShowBackgroundGrid {
		t.Errorf("grid options = (%g, %v), want (0.2, true)", g.Pitch, g.ShowBackgroundGrid)
	}
	if g.Seed == nil || *g.Seed != 42 {
		t.Errorf("seed = %v, want a pointer to 42", g.Seed)
	}
}

func TestDendriteOptionsRejectsEmptyOutput(t *testing.T) {
	if _, err := parseDendriteArgs([]string{"--output="}); err == nil {
		t.Error("expected an error for an empty output path")
	}
}
