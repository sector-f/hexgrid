package drainagecmd

import (
	"reflect"
	"testing"

	"github.com/sector-f/hexgrid/generators/drainage"
	"github.com/spf13/pflag"
)

// parseDrainageArgs parses args in the way that the drainage subcommand does.
func parseDrainageArgs(args []string) (drainageCLIOptions, error) {
	flags := pflag.NewFlagSet("drainage", pflag.ContinueOnError)
	f := bindDrainageFlags(flags)
	if err := flags.Parse(args); err != nil {
		return drainageCLIOptions{}, err
	}
	return f.options()
}

func TestDrainageOptionsDefaults(t *testing.T) {
	opts, err := parseDrainageArgs(nil)
	if err != nil {
		t.Fatal(err)
	}
	if opts.Output != "drainage.svg" {
		t.Errorf("output = %q, want drainage.svg", opts.Output)
	}
	if opts.Generator.Seed != nil {
		t.Errorf("seed = %d, want nil for a random seed", *opts.Generator.Seed)
	}
	if want := drainage.DefaultOptions(); !reflect.DeepEqual(opts.Generator, want) {
		t.Errorf("generator options = %+v, want the defaults %+v", opts.Generator, want)
	}
}

func TestDrainageOptionsSupportsEveryOption(t *testing.T) {
	opts, err := parseDrainageArgs([]string{
		"--orientation=flat",
		"--accent-color=#ff00ff",
		"--accent-glow",
		"--outlet-count=5",
		"--outlet-edge=bottom",
		"--channel-step=3",
		"--channel-threshold=7",
		"--roughness=0.8",
		"--max-lines=2",
		"--accent-rivers=4",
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
	if g.OutletCount != 5 || g.OutletEdge != "bottom" {
		t.Errorf("outlet options = (%d, %q), want (5, bottom)", g.OutletCount, g.OutletEdge)
	}
	if g.ChannelStep != 3 || g.ChannelThreshold != 7 || g.Roughness != 0.8 {
		t.Errorf("channel options = (%d, %d, %g), want (3, 7, 0.8)", g.ChannelStep, g.ChannelThreshold, g.Roughness)
	}
	if g.MaxLines != 2 || g.AccentRivers != 4 {
		t.Errorf("drawing options = (%d, %d), want (2, 4)", g.MaxLines, g.AccentRivers)
	}
	if g.Pitch != 0.2 || !g.ShowBackgroundGrid {
		t.Errorf("grid options = (%g, %v), want (0.2, true)", g.Pitch, g.ShowBackgroundGrid)
	}
	if g.Seed == nil || *g.Seed != 42 {
		t.Errorf("seed = %v, want a pointer to 42", g.Seed)
	}
}

func TestDrainageOptionsRejectsEmptyOutput(t *testing.T) {
	if _, err := parseDrainageArgs([]string{"--output="}); err == nil {
		t.Error("expected an error for an empty output path")
	}
}
