package sigilcmd

import (
	"reflect"
	"testing"

	"github.com/sector-f/hexgrid/generators/sigil"
	"github.com/spf13/pflag"
)

// parseSigilArgs parses args in the way that the sigil subcommand does.
func parseSigilArgs(args []string) (sigilCLIOptions, error) {
	flags := pflag.NewFlagSet("sigil", pflag.ContinueOnError)
	f := bindSigilFlags(flags)
	if err := flags.Parse(args); err != nil {
		return sigilCLIOptions{}, err
	}
	return f.options()
}

func TestSigilOptionsDefaults(t *testing.T) {
	opts, err := parseSigilArgs(nil)
	if err != nil {
		t.Fatal(err)
	}
	if opts.Output != "sigil.svg" {
		t.Errorf("output = %q, want sigil.svg", opts.Output)
	}
	if opts.Generator.Seed != nil {
		t.Errorf("seed = %d, want nil for a random seed", *opts.Generator.Seed)
	}
	if want := sigil.DefaultOptions(); !reflect.DeepEqual(opts.Generator, want) {
		t.Errorf("generator options = %+v, want the defaults %+v", opts.Generator, want)
	}
}

func TestSigilOptionsSupportsEveryOption(t *testing.T) {
	opts, err := parseSigilArgs([]string{
		"--orientation=flat",
		"--accent-color=#ff00ff",
		"--accent-glow",
		"--symmetry=mirror",
		"--component-groups=12",
		"--center-radius=3",
		"--min-component-radius=0.5",
		"--max-component-radius=2",
		"--extra-connections=4",
		"--min-lines=2",
		"--max-lines=3",
		"--ray-probability=0.7",
		"--accent-probability=0.5",
		"--accent-center=false",
		"--corruption=0.2",
		"--breaches=3",
		"--component-branch-groups=3",
		"--pad-branch-groups=4",
		"--overgrowth=0.25",
		"--breach-color=#00ff00",
		"--breach-glow",
		"--breach-glow-style=crisp",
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
	if g.Symmetry != "mirror" || g.ComponentGroups != 12 || g.ExtraConnections != 4 {
		t.Errorf("layout options = (%q, %d, %d), want (mirror, 12, 4)", g.Symmetry, g.ComponentGroups, g.ExtraConnections)
	}
	if g.CenterRadius != 3 || g.MinComponentRadius != 0.5 || g.MaxComponentRadius != 2 {
		t.Errorf("radii = (%g, %g, %g), want (3, 0.5, 2)", g.CenterRadius, g.MinComponentRadius, g.MaxComponentRadius)
	}
	if g.MinLines != 2 || g.MaxLines != 3 {
		t.Errorf("line counts = (%d, %d), want (2, 3)", g.MinLines, g.MaxLines)
	}
	if g.RayProbability != 0.7 || g.AccentProbability != 0.5 || g.AccentCenter {
		t.Errorf("decoration options = (%g, %g, %v), want (0.7, 0.5, false)", g.RayProbability, g.AccentProbability, g.AccentCenter)
	}
	if g.BreachGlowStyle != "crisp" {
		t.Errorf("breach glow style = %q, want crisp", g.BreachGlowStyle)
	}
	if g.Corruption != 0.2 || g.Breaches != 3 || g.BreachColor != "#00ff00" || !g.BreachGlow {
		t.Errorf("chaos options = (%g, %d, %q, %v), want (0.2, 3, #00ff00, true)", g.Corruption, g.Breaches, g.BreachColor, g.BreachGlow)
	}
	if g.ComponentBranchGroups != 3 || g.PadBranchGroups != 4 || g.Overgrowth != 0.25 {
		t.Errorf("branch options = (%d, %d, %g), want (3, 4, 0.25)", g.ComponentBranchGroups, g.PadBranchGroups, g.Overgrowth)
	}
	if g.Pitch != 0.2 || !g.ShowBackgroundGrid {
		t.Errorf("grid options = (%g, %v), want (0.2, true)", g.Pitch, g.ShowBackgroundGrid)
	}
	if g.Seed == nil || *g.Seed != 42 {
		t.Errorf("seed = %v, want a pointer to 42", g.Seed)
	}
}

func TestSigilOptionsRejectsEmptyOutput(t *testing.T) {
	if _, err := parseSigilArgs([]string{"--output="}); err == nil {
		t.Error("expected an error for an empty output path")
	}
}
