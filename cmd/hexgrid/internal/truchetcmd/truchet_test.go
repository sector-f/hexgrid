package truchetcmd

import (
	"reflect"
	"testing"

	"github.com/sector-f/hexgrid/generators/truchet"
	"github.com/spf13/pflag"
)

// parseTruchetArgs parses args in the way that the truchet subcommand does.
func parseTruchetArgs(args []string) (truchetCLIOptions, error) {
	flags := pflag.NewFlagSet("truchet", pflag.ContinueOnError)
	f := bindTruchetFlags(flags)
	if err := flags.Parse(args); err != nil {
		return truchetCLIOptions{}, err
	}
	return f.options()
}

func TestTruchetOptionsDefaults(t *testing.T) {
	opts, err := parseTruchetArgs(nil)
	if err != nil {
		t.Fatal(err)
	}
	if opts.Output != "truchet.svg" {
		t.Errorf("output = %q, want truchet.svg", opts.Output)
	}
	if opts.Generator.Seed != nil {
		t.Errorf("seed = %d, want nil for a random seed", *opts.Generator.Seed)
	}
	if want := truchet.DefaultOptions(); !reflect.DeepEqual(opts.Generator, want) {
		t.Errorf("generator options = %+v, want the defaults %+v", opts.Generator, want)
	}
}

func TestTruchetOptionsSupportsEveryOption(t *testing.T) {
	opts, err := parseTruchetArgs([]string{
		"--orientation=flat",
		"--accent-color=#ff00ff",
		"--accent-glow",
		"--straight-probability=0.5",
		"--outer-arc-probability=0.6",
		"--empty-tile-probability=0.1",
		"--min-lines=2",
		"--max-lines=3",
		"--accent-loop-probability=0.7",
		"--via-probability=0.2",
		"--center-probability=0.9",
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
	if g.StraightProbability != 0.5 || g.OuterArcProbability != 0.6 || g.EmptyTileProbability != 0.1 {
		t.Errorf("tile probabilities = (%g, %g, %g), want (0.5, 0.6, 0.1)", g.StraightProbability, g.OuterArcProbability, g.EmptyTileProbability)
	}
	if g.MinLines != 2 || g.MaxLines != 3 {
		t.Errorf("line counts = (%d, %d), want (2, 3)", g.MinLines, g.MaxLines)
	}
	if g.AccentLoopProbability != 0.7 || g.ViaProbability != 0.2 || g.CenterProbability != 0.9 {
		t.Errorf("decoration probabilities = (%g, %g, %g), want (0.7, 0.2, 0.9)", g.AccentLoopProbability, g.ViaProbability, g.CenterProbability)
	}
	if g.Pitch != 0.2 || !g.ShowBackgroundGrid {
		t.Errorf("grid options = (%g, %v), want (0.2, true)", g.Pitch, g.ShowBackgroundGrid)
	}
	if g.Seed == nil || *g.Seed != 42 {
		t.Errorf("seed = %v, want a pointer to 42", g.Seed)
	}
}

func TestTruchetOptionsRejectsEmptyOutput(t *testing.T) {
	if _, err := parseTruchetArgs([]string{"--output="}); err == nil {
		t.Error("expected an error for an empty output path")
	}
}
