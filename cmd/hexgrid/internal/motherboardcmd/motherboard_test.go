package motherboardcmd

import (
	"testing"

	"github.com/sector-f/hexgrid/generators/motherboard"
	"github.com/spf13/pflag"
)

// parseMotherboardArgs parses args in the way that the motherboard subcommand
// does.
func parseMotherboardArgs(args []string) (motherboardCLIOptions, error) {
	flags := pflag.NewFlagSet("motherboard", pflag.ContinueOnError)
	f := bindMotherboardFlags(flags)
	if err := flags.Parse(args); err != nil {
		return motherboardCLIOptions{}, err
	}
	return f.options()
}

func TestMotherboardOptionsDefaults(t *testing.T) {
	opts, err := parseMotherboardArgs(nil)
	if err != nil {
		t.Fatal(err)
	}
	if opts.Output != "motherboard.svg" {
		t.Errorf("output = %q, want motherboard.svg", opts.Output)
	}
	if opts.Generator.Seed != nil {
		t.Errorf("seed = %d, want nil for a random seed", *opts.Generator.Seed)
	}
	if want := motherboard.DefaultOptions(); opts.Generator != want {
		t.Errorf("generator options = %+v, want the defaults %+v", opts.Generator, want)
	}
}

func TestMotherboardOptionsSupportsEveryOption(t *testing.T) {
	opts, err := parseMotherboardArgs([]string{
		"--bottom-width=6",
		"--accent-color=#ff00ff",
		"--accent-glow",
		"--cluster-count=9",
		"--min-components-per-cluster=4",
		"--max-components-per-cluster=7",
		"--min-power-sources-per-cluster=0",
		"--max-power-sources-per-cluster=2",
		"--top-power-source-count=8",
		"--bottom-power-source-count=5",
		"--separate-power-sources=false",
		"--connections=20",
		"--inter-cluster-traces=6",
		"--max-parallel=2",
		"--component-min-radius=0.12",
		"--component-max-radius=0.18",
		"--power-source-radius=0.4",
		"--cluster-hue-variation=25",
		"--grid-radius=0.3",
		"--filler-density=0.6",
		"--filler-max-lines=2",
		"--filler-via-radius=0.07",
		"--filler-color=#00ff88",
		"--filler-hue-variation=20",
		"--seed=42",
	})
	if err != nil {
		t.Fatal(err)
	}
	g := opts.Generator
	if g.BottomWidth != 6 || g.AccentColor != "#ff00ff" || !g.AccentGlow {
		t.Errorf("canvas and style options = (%g, %q, %v), want (6, #ff00ff, true)", g.BottomWidth, g.AccentColor, g.AccentGlow)
	}
	if g.ClusterCount != 9 || g.MinComponentsPerCluster != 4 || g.MaxComponentsPerCluster != 7 {
		t.Errorf("cluster options = (%d, %d, %d), want (9, 4, 7)", g.ClusterCount, g.MinComponentsPerCluster, g.MaxComponentsPerCluster)
	}
	if g.MinPowerSourcesPerCluster != 0 || g.MaxPowerSourcesPerCluster != 2 || g.TopPowerSourceCount != 8 || g.BottomPowerSourceCount != 5 || g.SeparatePowerSources {
		t.Errorf("power options = (%d, %d, %d, %d, %v), want (0, 2, 8, 5, false)", g.MinPowerSourcesPerCluster, g.MaxPowerSourcesPerCluster, g.TopPowerSourceCount, g.BottomPowerSourceCount, g.SeparatePowerSources)
	}
	if g.Connections != 20 || g.InterClusterTraces != 6 || g.MaxParallel != 2 {
		t.Errorf("trace options = (%d, %d, %d), want (20, 6, 2)", g.Connections, g.InterClusterTraces, g.MaxParallel)
	}
	if g.ComponentMinRadius != 0.12 || g.ComponentMaxRadius != 0.18 || g.PowerSourceRadius != 0.4 || g.GridRadius != 0.3 {
		t.Errorf("radii = (%g, %g, %g, %g), want (0.12, 0.18, 0.4, 0.3)", g.ComponentMinRadius, g.ComponentMaxRadius, g.PowerSourceRadius, g.GridRadius)
	}
	if g.ClusterHueVariation != 25 {
		t.Errorf("cluster hue variation = %g, want 25", g.ClusterHueVariation)
	}
	if g.FillerDensity != 0.6 || g.FillerMaxLines != 2 || g.FillerViaRadius != 0.07 || g.FillerColor != "#00ff88" || g.FillerHueVariation != 20 {
		t.Errorf("filler options = (%g, %d, %g, %q, %g), want (0.6, 2, 0.07, #00ff88, 20)", g.FillerDensity, g.FillerMaxLines, g.FillerViaRadius, g.FillerColor, g.FillerHueVariation)
	}
	if g.Seed == nil || *g.Seed != 42 {
		t.Errorf("seed = %v, want a pointer to 42", g.Seed)
	}
}

func TestMotherboardOptionsRejectsEmptyOutput(t *testing.T) {
	if _, err := parseMotherboardArgs([]string{"--output="}); err == nil {
		t.Error("expected an error for an empty output path")
	}
}
