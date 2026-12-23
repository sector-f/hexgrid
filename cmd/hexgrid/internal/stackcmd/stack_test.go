package stackcmd

import (
	"reflect"
	"testing"

	"github.com/sector-f/hexgrid/generators/stack"
	"github.com/spf13/pflag"
)

// parseStackArgs parses args in the way that the stack subcommand does.
func parseStackArgs(args []string) (stackCLIOptions, error) {
	flags := pflag.NewFlagSet("stack", pflag.ContinueOnError)
	f := bindStackFlags(flags)
	if err := flags.Parse(args); err != nil {
		return stackCLIOptions{}, err
	}
	return f.options()
}

func TestStackOptionsDefaults(t *testing.T) {
	opts, err := parseStackArgs(nil)
	if err != nil {
		t.Fatal(err)
	}
	want := stack.DefaultOptions()
	if opts.Output != "stack.svg" {
		t.Errorf("output = %q, want stack.svg", opts.Output)
	}
	if opts.Generator.Seed != nil {
		t.Errorf("seed = %d, want nil for a random seed", *opts.Generator.Seed)
	}
	opts.Generator.Seed = nil
	if !reflect.DeepEqual(opts.Generator, want) {
		t.Errorf("generator options = %+v, want the defaults %+v", opts.Generator, want)
	}
}

func TestStackOptionsSupportsEveryOption(t *testing.T) {
	opts, err := parseStackArgs([]string{
		"--accent-color=#ff00ff",
		"--accent-glow",
		"--structure=pair",
		"--layer-count=7",
		"--link-count=3",
		"--processor-weight=9",
		"--memory-weight=8",
		"--block-weight=7",
		"--heat-weight=6",
		"--ribbon-weight=5",
		"--mesh-weight=4",
		"--routing-weight=0",
		"--pitch=0.3",
		"--show-background-grid",
		"--seed=42",
	})
	if err != nil {
		t.Fatal(err)
	}
	want := stack.DefaultOptions()
	want.AccentColor, want.AccentGlow = "#ff00ff", true
	want.Structure, want.LayerCount, want.LinkCount = stack.StructurePair, 7, 3
	want.ProcessorWeight, want.MemoryWeight, want.BlockWeight = 9, 8, 7
	want.HeatWeight, want.RibbonWeight, want.MeshWeight, want.RoutingWeight = 6, 5, 4, 0
	want.Pitch, want.ShowBackgroundGrid = 0.3, true
	want.Seed = new(int64(42))
	if !reflect.DeepEqual(opts.Generator, want) {
		t.Errorf("generator options = %+v, want %+v", opts.Generator, want)
	}
}

func TestStackOptionsRejectsEmptyOutput(t *testing.T) {
	if _, err := parseStackArgs([]string{"--output="}); err == nil {
		t.Error("expected an error for an empty output path")
	}
}
