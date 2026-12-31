package voidcmd

import (
	"reflect"
	"testing"

	"github.com/sector-f/hexgrid/generators/void"
	"github.com/spf13/pflag"
)

// parseVoidArgs parses args in the way that the void subcommand does.
func parseVoidArgs(args []string) (voidCLIOptions, error) {
	flags := pflag.NewFlagSet("void", pflag.ContinueOnError)
	f := bindVoidFlags(flags)
	if err := flags.Parse(args); err != nil {
		return voidCLIOptions{}, err
	}
	return f.options()
}

func TestVoidOptionsDefaults(t *testing.T) {
	opts, err := parseVoidArgs(nil)
	if err != nil {
		t.Fatal(err)
	}
	want := void.DefaultOptions()
	if opts.Output != "void.svg" {
		t.Errorf("output = %q, want void.svg", opts.Output)
	}
	if opts.Generator.Seed != nil {
		t.Errorf("seed = %d, want nil for a random seed", *opts.Generator.Seed)
	}
	opts.Generator.Seed = nil
	if !reflect.DeepEqual(opts.Generator, want) {
		t.Errorf("generator options = %+v, want the defaults %+v", opts.Generator, want)
	}
}

func TestVoidOptionsSupportsEveryOption(t *testing.T) {
	opts, err := parseVoidArgs([]string{
		"--accent-color=#ff00ff",
		"--accent-glow",
		"--kind=nothing",
		"--shape=hexagon",
		"--ending=cut",
		"--from=bottom-left",
		"--sides=false",
		"--fill=0.4",
		"--breaches=2",
		"--position=left",
		"--size=0.6",
		"--moat=5",
		"--spill=9.5",
		"--drain=20",
		"--drain-from=edge",
		"--dead-color=#8a93a6",
		"--pad-spacing=4",
		"--max-bundle=3",
		"--wander=1.5",
		"--object-light=0.3",
		"--pitch=0.3",
		"--show-background-grid",
		"--seed=42",
	})
	if err != nil {
		t.Fatal(err)
	}
	want := void.DefaultOptions()
	want.AccentColor, want.AccentGlow = "#ff00ff", true
	want.Kind, want.Shape, want.Ending = void.KindNothing, void.ShapeHexagon, void.EndingCut
	want.From, want.Sides = void.FromBottomLeft, false
	want.Fill = 0.4
	want.DrainFrom, want.DeadColor = void.DrainFromEdge, "#8a93a6"
	want.Breaches, want.Position, want.Size = 2, void.PositionLeft, 0.6
	want.Moat, want.Spill, want.Drain = 5, 9.5, 20
	want.PadSpacing, want.MaxBundle, want.Wander = 4, 3, 1.5
	want.Light.Object = 0.3
	want.Pitch, want.ShowBackgroundGrid = 0.3, true
	want.Seed = new(int64(42))
	if !reflect.DeepEqual(opts.Generator, want) {
		t.Errorf("generator options = %+v, want %+v", opts.Generator, want)
	}
}

func TestVoidOptionsRejectsEmptyOutput(t *testing.T) {
	if _, err := parseVoidArgs([]string{"--output="}); err == nil {
		t.Error("expected an error for an empty output path")
	}
}
