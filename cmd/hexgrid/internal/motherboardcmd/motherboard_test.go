package motherboardcmd

import (
	"reflect"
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
	if want := motherboard.DefaultOptions(); !reflect.DeepEqual(opts.Generator, want) {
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
		"--component-min-size=0.5",
		"--component-max-size=0.7",
		"--power-source-size=1.4",
		"--cluster-hue-variation=25",
		"--grid-scale=0.8",
		"--filler-density=0.6",
		"--filler-max-lines=2",
		"--filler-via-size=0.3",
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
	if g.ComponentMinSize != 0.5 || g.ComponentMaxSize != 0.7 || g.PowerSourceSize != 1.4 || g.GridScale != 0.8 {
		t.Errorf("sizes = (%g, %g, %g, %g), want (0.5, 0.7, 1.4, 0.8)", g.ComponentMinSize, g.ComponentMaxSize, g.PowerSourceSize, g.GridScale)
	}
	if g.ClusterHueVariation != 25 {
		t.Errorf("cluster hue variation = %g, want 25", g.ClusterHueVariation)
	}
	if g.FillerDensity != 0.6 || g.FillerMaxLines != 2 || g.FillerViaSize != 0.3 || g.FillerColor != "#00ff88" || g.FillerHueVariation != 20 {
		t.Errorf("filler options = (%g, %d, %g, %q, %g), want (0.6, 2, 0.3, #00ff88, 20)", g.FillerDensity, g.FillerMaxLines, g.FillerViaSize, g.FillerColor, g.FillerHueVariation)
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
