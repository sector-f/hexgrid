package breakoutcmd

import (
	"reflect"
	"testing"

	"github.com/sector-f/hexgrid/generators/breakout"
	"github.com/spf13/pflag"
)

// parseBreakoutArgs parses args in the way that the breakout subcommand does.
func parseBreakoutArgs(args []string) (breakoutCLIOptions, error) {
	flags := pflag.NewFlagSet("breakout", pflag.ContinueOnError)
	f := bindBreakoutFlags(flags)
	if err := flags.Parse(args); err != nil {
		return breakoutCLIOptions{}, err
	}
	return f.options()
}

func TestBreakoutOptionsDefaults(t *testing.T) {
	opts, err := parseBreakoutArgs(nil)
	if err != nil {
		t.Fatal(err)
	}
	want := breakout.DefaultOptions()
	if opts.Output != "breakout.svg" {
		t.Errorf("output = %q, want breakout.svg", opts.Output)
	}
	if opts.Generator.Seed != nil {
		t.Errorf("seed = %d, want nil for a random seed", *opts.Generator.Seed)
	}
	opts.Generator.Seed = nil
	if !reflect.DeepEqual(opts.Generator, want) {
		t.Errorf("generator options = %+v, want the defaults %+v", opts.Generator, want)
	}
}

func TestBreakoutOptionsSupportsEveryOption(t *testing.T) {
	opts, err := parseBreakoutArgs([]string{
		"--accent-color=#ff00ff",
		"--accent-glow",
		"--orientation=flat",
		"--min-chips=3",
		"--max-chips=9",
		"--min-chip-size=4",
		"--max-chip-size=5",
		"--connector-count=6",
		"--min-pad-spacing=4",
		"--max-pad-spacing=7",
		"--part-share=0.3",
		"--wander=0.9",
		"--max-trace-lines=2",
		"--accent-share=0.6",
		"--reach=1.4",
		"--center-chip",
		"--filled-chips",
		"--ring-count=5",
		"--scatter=0.7",
		"--ring-light=0.2",
		"--pitch=0.3",
		"--show-background-grid",
		"--seed=42",
	})
	if err != nil {
		t.Fatal(err)
	}
	want := breakout.DefaultOptions()
	want.AccentColor, want.AccentGlow = "#ff00ff", true
	want.Orientation = "flat"
	want.MinChips, want.MaxChips, want.MinChipSize, want.MaxChipSize = 3, 9, 4, 5
	want.ConnectorCount, want.MinPadSpacing, want.MaxPadSpacing = 6, 4, 7
	want.PartShare, want.Wander, want.AccentShare = 0.3, 0.9, 0.6
	want.MaxTraceLines = 2
	want.Reach, want.CenterChip, want.FilledChips, want.RingCount, want.Scatter = 1.4, true, true, 5, 0.7
	want.Light.Rings = 0.2
	want.Pitch, want.ShowBackgroundGrid = 0.3, true
	want.Seed = new(int64(42))
	if !reflect.DeepEqual(opts.Generator, want) {
		t.Errorf("generator options = %+v, want %+v", opts.Generator, want)
	}
}

func TestBreakoutOptionsRejectsEmptyOutput(t *testing.T) {
	if _, err := parseBreakoutArgs([]string{"--output="}); err == nil {
		t.Error("expected an error for an empty output path")
	}
}
