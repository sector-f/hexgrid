package faultcmd

import (
	"testing"

	"github.com/sector-f/hexgrid/generators/fault"
	"github.com/spf13/pflag"
)

// parseFaultArgs parses args in the way that the fault subcommand does.
func parseFaultArgs(args []string) (faultCLIOptions, error) {
	flags := pflag.NewFlagSet("fault", pflag.ContinueOnError)
	f := bindFaultFlags(flags)
	if err := flags.Parse(args); err != nil {
		return faultCLIOptions{}, err
	}
	return f.options()
}

func TestFaultOptionsDefaults(t *testing.T) {
	opts, err := parseFaultArgs(nil)
	if err != nil {
		t.Fatal(err)
	}
	if opts.Output != "fault.svg" {
		t.Errorf("output = %q, want fault.svg", opts.Output)
	}
	if opts.Generator.Seed != nil {
		t.Errorf("seed = %d, want nil for a random seed", *opts.Generator.Seed)
	}
	if want := fault.DefaultOptions(); opts.Generator != want {
		t.Errorf("generator options = %+v, want the defaults %+v", opts.Generator, want)
	}
}

func TestFaultOptionsSupportsEveryOption(t *testing.T) {
	opts, err := parseFaultArgs([]string{
		"--orientation=flat",
		"--accent-color=#ff00ff",
		"--accent-glow=false",
		"--base-glow",
		"--substrate-spacing=5",
		"--substrate-axes=3",
		"--impacts=7",
		"--min-rays=2",
		"--max-rays=6",
		"--crack-length=90",
		"--turn-probability=0.4",
		"--bend-probability=0.3",
		"--fork-probability=0.1",
		"--trunk-lines=3",
		"--component-damage=buckle",
		"--pitch=0.2",
		"--show-background-grid",
		"--seed=42",
	})
	if err != nil {
		t.Fatal(err)
	}
	g := opts.Generator
	if g.Orientation != "flat" || g.AccentColor != "#ff00ff" || g.AccentGlow || !g.BaseGlow {
		t.Errorf("style options = (%q, %q, %v, %v), want (flat, #ff00ff, false, true)", g.Orientation, g.AccentColor, g.AccentGlow, g.BaseGlow)
	}
	if g.SubstrateSpacing != 5 || g.SubstrateAxes != 3 {
		t.Errorf("substrate options = (%d, %d), want (5, 3)", g.SubstrateSpacing, g.SubstrateAxes)
	}
	if g.Impacts != 7 || g.MinRays != 2 || g.MaxRays != 6 || g.CrackLength != 90 || g.TrunkLines != 3 {
		t.Errorf("fracture counts = (%d, %d, %d, %d, %d), want (7, 2, 6, 90, 3)", g.Impacts, g.MinRays, g.MaxRays, g.CrackLength, g.TrunkLines)
	}
	if g.ComponentDamage != fault.DamageBuckle {
		t.Errorf("component damage = %q, want %q", g.ComponentDamage, fault.DamageBuckle)
	}
	if g.TurnProbability != 0.4 || g.BendProbability != 0.3 || g.ForkProbability != 0.1 {
		t.Errorf("fracture probabilities = (%g, %g, %g), want (0.4, 0.3, 0.1)", g.TurnProbability, g.BendProbability, g.ForkProbability)
	}
	if g.Pitch != 0.2 || !g.ShowBackgroundGrid {
		t.Errorf("grid options = (%g, %v), want (0.2, true)", g.Pitch, g.ShowBackgroundGrid)
	}
	if g.Seed == nil || *g.Seed != 42 {
		t.Errorf("seed = %v, want a pointer to 42", g.Seed)
	}
}

func TestFaultOptionsRejectsEmptyOutput(t *testing.T) {
	if _, err := parseFaultArgs([]string{"--output="}); err == nil {
		t.Error("expected an error for an empty output path")
	}
}
