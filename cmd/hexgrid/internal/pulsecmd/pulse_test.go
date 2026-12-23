package pulsecmd

import (
	"reflect"
	"testing"

	"github.com/sector-f/hexgrid/generators/pulse"
	"github.com/spf13/pflag"
)

// parsePulseArgs parses args in the way that the pulse subcommand does.
func parsePulseArgs(args []string) (pulseCLIOptions, error) {
	flags := pflag.NewFlagSet("pulse", pflag.ContinueOnError)
	f := bindPulseFlags(flags)
	if err := flags.Parse(args); err != nil {
		return pulseCLIOptions{}, err
	}
	return f.options()
}

func TestPulseOptionsDefaults(t *testing.T) {
	opts, err := parsePulseArgs(nil)
	if err != nil {
		t.Fatal(err)
	}
	if opts.Output != "pulse.svg" {
		t.Errorf("output = %q, want pulse.svg", opts.Output)
	}
	if opts.Generator.Seed != nil {
		t.Errorf("seed = %d, want nil for a random seed", *opts.Generator.Seed)
	}
	if want := pulse.DefaultOptions(); !reflect.DeepEqual(opts.Generator, want) {
		t.Errorf("generator options = %+v, want the defaults %+v", opts.Generator, want)
	}
}

func TestPulseOptionsSupportsEveryOption(t *testing.T) {
	opts, err := parsePulseArgs([]string{
		"--orientation=flat",
		"--accent-color=#ff00ff",
		"--accent-glow=false",
		"--base-glow",
		"--emitters=7",
		"--ring-spacing=4",
		"--min-rings=2",
		"--max-rings=20",
		"--accent-rings=30",
		"--base-lines=2",
		"--accent-lines=3",
		"--gap-margin=2",
		"--align",
		"--pitch=0.2",
		"--junction-scale=0.42",
		"--show-background-grid",
		"--grid-color=#123456",
		"--seed=42",
	})
	if err != nil {
		t.Fatal(err)
	}
	g := opts.Generator
	if g.Orientation != "flat" || g.AccentColor != "#ff00ff" || g.AccentGlow || !g.BaseGlow {
		t.Errorf("style options = (%q, %q, %v, %v), want (flat, #ff00ff, false, true)", g.Orientation, g.AccentColor, g.AccentGlow, g.BaseGlow)
	}
	if g.Emitters != 7 || g.RingSpacing != 4 || g.MinRings != 2 || g.MaxRings != 20 || g.AccentRings != 30 {
		t.Errorf("ring counts = (%d, %d, %d, %d, %d), want (7, 4, 2, 20, 30)", g.Emitters, g.RingSpacing, g.MinRings, g.MaxRings, g.AccentRings)
	}
	if g.BaseLines != 2 || g.AccentLines != 3 || g.GapMargin != 2 || !g.Align {
		t.Errorf("interference options = (%d, %d, %d, %v), want (2, 3, 2, true)", g.BaseLines, g.AccentLines, g.GapMargin, g.Align)
	}
	if g.Pitch != 0.2 || !g.ShowBackgroundGrid || g.GridColor != "#123456" {
		t.Errorf("grid options = (%g, %v, %q), want (0.2, true, #123456)", g.Pitch, g.ShowBackgroundGrid, g.GridColor)
	}
	if g.JunctionScale != 0.42 {
		t.Errorf("junction scale = %g, want 0.42", g.JunctionScale)
	}
	if g.Seed == nil || *g.Seed != 42 {
		t.Errorf("seed = %v, want a pointer to 42", g.Seed)
	}
}

func TestPulseOptionsRejectsEmptyOutput(t *testing.T) {
	if _, err := parsePulseArgs([]string{"--output="}); err == nil {
		t.Error("expected an error for an empty output path")
	}
}
