package kowlooncmd

import (
	"reflect"
	"testing"

	"github.com/sector-f/hexgrid/generators/kowloon"
	"github.com/spf13/pflag"
)

// parseKowloonArgs parses args in the way that the kowloon subcommand does.
func parseKowloonArgs(args []string) (kowloonCLIOptions, error) {
	flags := pflag.NewFlagSet("kowloon", pflag.ContinueOnError)
	f := bindKowloonFlags(flags)
	if err := flags.Parse(args); err != nil {
		return kowloonCLIOptions{}, err
	}
	return f.options()
}

func TestKowloonOptionsDefaults(t *testing.T) {
	opts, err := parseKowloonArgs(nil)
	if err != nil {
		t.Fatal(err)
	}
	want := kowloon.DefaultOptions()
	if opts.Output != "kowloon.svg" {
		t.Errorf("output = %q, want kowloon.svg", opts.Output)
	}
	if opts.Generator.Seed != nil {
		t.Errorf("seed = %d, want nil for a random seed", *opts.Generator.Seed)
	}
	opts.Generator.Seed = nil
	if !reflect.DeepEqual(opts.Generator, want) {
		t.Errorf("generator options = %+v, want the defaults %+v", opts.Generator, want)
	}
}

func TestKowloonOptionsSupportsEveryOption(t *testing.T) {
	opts, err := parseKowloonArgs([]string{
		"--accent-color=#ff00ff",
		"--accent-glow",
		"--second-color=#00ff00",
		"--third-color=gold",
		"--lamp-color=#ffffff",
		"--place=canal",
		"--sign-count=20",
		"--busyness=0.3",
		"--reflections=none",
		"--words=TEA,BAR",
		"--words=HOTEL",
		"--sign-light=0.9",
		"--window-light=0.8",
		"--shop-light=0.7",
		"--lamp-light=0.65",
		"--scenery-light=0.55",
		"--edge-light=0.45",
		"--detail-light=0.35",
		"--ground-light=0.3",
		"--reflection-light=0.2",
		"--tile-light=0.1",
		"--pitch=0.3",
		"--show-background-grid",
		"--seed=42",
	})
	if err != nil {
		t.Fatal(err)
	}
	want := kowloon.DefaultOptions()
	want.AccentColor, want.AccentGlow = "#ff00ff", true
	want.SecondColor, want.ThirdColor, want.LampColor = "#00ff00", "gold", "#ffffff"
	want.Place, want.SignCount, want.Busyness = kowloon.PlaceCanal, 20, 0.3
	want.Reflections, want.Words = kowloon.ReflectionsNone, []string{"TEA", "BAR", "HOTEL"}
	want.Light = kowloon.Light{Signs: 0.9, Windows: 0.8, Shops: 0.7, Lamps: 0.65, Scenery: 0.55, Edges: 0.45, Details: 0.35, Ground: 0.3, Reflections: 0.2, Tiles: 0.1}
	want.Pitch, want.ShowBackgroundGrid = 0.3, true
	want.Seed = new(int64(42))
	if !reflect.DeepEqual(opts.Generator, want) {
		t.Errorf("generator options = %+v, want %+v", opts.Generator, want)
	}
}

func TestKowloonOptionsRejectsEmptyOutput(t *testing.T) {
	if _, err := parseKowloonArgs([]string{"--output="}); err == nil {
		t.Error("expected an error for an empty output path")
	}
}
