package hivecmd

import (
	"reflect"
	"testing"

	"github.com/sector-f/hexgrid/generators/hive"
	"github.com/spf13/pflag"
)

// parseHiveArgs parses args in the way that the hive subcommand does.
func parseHiveArgs(args []string) (hiveCLIOptions, error) {
	flags := pflag.NewFlagSet("hive", pflag.ContinueOnError)
	f := bindHiveFlags(flags)
	if err := flags.Parse(args); err != nil {
		return hiveCLIOptions{}, err
	}
	return f.options()
}

func TestHiveOptionsDefaults(t *testing.T) {
	opts, err := parseHiveArgs(nil)
	if err != nil {
		t.Fatal(err)
	}
	if opts.Output != "hive.svg" {
		t.Errorf("output = %q, want hive.svg", opts.Output)
	}
	if opts.Generator.Seed != nil {
		t.Errorf("seed = %d, want nil for a random seed", *opts.Generator.Seed)
	}
	if want := hive.DefaultOptions(); !reflect.DeepEqual(opts.Generator, want) {
		t.Errorf("generator options = %+v, want the defaults %+v", opts.Generator, want)
	}
}

func TestHiveOptionsSupportsEveryOption(t *testing.T) {
	opts, err := parseHiveArgs([]string{
		"--orientation=flat",
		"--accent-color=#ff00ff",
		"--accent-glow=false",
		"--base-glow",
		"--cluster-count=12",
		"--large-clusters=3",
		"--min-large-cluster-cells=100",
		"--max-large-cluster-cells=200",
		"--min-cluster-cells=10",
		"--max-cluster-cells=30",
		"--honey-weight=3",
		"--halftone-weight=0",
		"--halftone-min-scale=0.5",
		"--honey-fill=0.6",
		"--fringe-rings=0",
		"--infected-clusters=2",
		"--infection-fraction=0.5",
		"--traces=false",
		"--ribbon-traces=6",
		"--ribbon-lines=1",
		"--loop-fill=0.4",
		"--loop-lines=2",
		"--pitch=0.2",
		"--grout=0.02",
		"--seed=42",
	})
	if err != nil {
		t.Fatal(err)
	}
	g := opts.Generator
	if g.Orientation != "flat" || g.AccentColor != "#ff00ff" || g.AccentGlow || !g.BaseGlow {
		t.Errorf("style options = (%q, %q, %v, %v), want (flat, #ff00ff, false, true)", g.Orientation, g.AccentColor, g.AccentGlow, g.BaseGlow)
	}
	if g.ClusterCount != 12 || g.LargeClusters != 3 || g.MinLargeClusterCells != 100 || g.MaxLargeClusterCells != 200 || g.MinClusterCells != 10 || g.MaxClusterCells != 30 {
		t.Errorf("cluster options = (%d, %d, %d, %d, %d, %d), want (12, 3, 100, 200, 10, 30)",
			g.ClusterCount, g.LargeClusters, g.MinLargeClusterCells, g.MaxLargeClusterCells, g.MinClusterCells, g.MaxClusterCells)
	}
	if g.HoneyWeight != 3 || g.HalftoneWeight != 0 || g.HalftoneMinScale != 0.5 || g.HoneyFill != 0.6 || g.FringeRings != 0 {
		t.Errorf("style options = (%d, %d, %g, %g, %d), want (3, 0, 0.5, 0.6, 0)", g.HoneyWeight, g.HalftoneWeight, g.HalftoneMinScale, g.HoneyFill, g.FringeRings)
	}
	if g.InfectedClusters != 2 || g.InfectionFraction != 0.5 {
		t.Errorf("infection options = (%d, %g), want (2, 0.5)", g.InfectedClusters, g.InfectionFraction)
	}
	if g.Traces || g.RibbonTraces != 6 || g.RibbonLines != 1 {
		t.Errorf("trace options = (%v, %d, %d), want (false, 6, 1)", g.Traces, g.RibbonTraces, g.RibbonLines)
	}
	if g.LoopFill != 0.4 || g.LoopLines != 2 {
		t.Errorf("loop options = (%g, %d), want (0.4, 2)", g.LoopFill, g.LoopLines)
	}
	if g.Pitch != 0.2 || g.Grout != 0.02 {
		t.Errorf("grid options = (%g, %g), want (0.2, 0.02)", g.Pitch, g.Grout)
	}
	if g.Seed == nil || *g.Seed != 42 {
		t.Errorf("seed = %v, want a pointer to 42", g.Seed)
	}
}

func TestHiveOptionsRejectsEmptyOutput(t *testing.T) {
	if _, err := parseHiveArgs([]string{"--output="}); err == nil {
		t.Error("expected an error for an empty output path")
	}
}
