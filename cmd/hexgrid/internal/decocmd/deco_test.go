package decocmd

import (
	"reflect"
	"testing"

	"github.com/sector-f/hexgrid/generators/deco"
	"github.com/spf13/pflag"
)

// parseDecoArgs parses args in the way that the deco subcommand does.
func parseDecoArgs(args []string) (decoCLIOptions, error) {
	flags := pflag.NewFlagSet("deco", pflag.ContinueOnError)
	f := bindDecoFlags(flags)
	if err := flags.Parse(args); err != nil {
		return decoCLIOptions{}, err
	}
	return f.options()
}

func TestDecoOptionsDefaults(t *testing.T) {
	opts, err := parseDecoArgs(nil)
	if err != nil {
		t.Fatal(err)
	}
	want := deco.DefaultOptions()
	if opts.Output != "deco.svg" {
		t.Errorf("output = %q, want deco.svg", opts.Output)
	}
	if opts.Generator.Seed != nil {
		t.Errorf("seed = %d, want nil for a random seed", *opts.Generator.Seed)
	}
	opts.Generator.Seed = nil
	if !reflect.DeepEqual(opts.Generator, want) {
		t.Errorf("generator options = %+v, want the defaults %+v", opts.Generator, want)
	}
}

func TestDecoOptionsSupportsEveryOption(t *testing.T) {
	opts, err := parseDecoArgs([]string{
		"--accent-color=#ff00ff",
		"--accent-glow",
		"--second-color=#00ff00",
		"--third-color=#0000ff",
		"--fourth-color=#ffff00",
		"--image=processor",
		"--position=top-left",
		"--lit=0.6",
		"--image-share=0.7",
		"--metal=0.4",
		"--metal-pattern=rings",
		"--metal-light=0.2",
		"--display-light=0.7",
		"--tile-light=0.1",
		"--pitch=0.3",
		"--show-background-grid",
		"--seed=42",
	})
	if err != nil {
		t.Fatal(err)
	}
	want := deco.DefaultOptions()
	want.AccentColor, want.AccentGlow = "#ff00ff", true
	want.SecondColor, want.ThirdColor, want.FourthColor = "#00ff00", "#0000ff", "#ffff00"
	want.Image, want.Position = deco.ImageProcessor, deco.PositionTopLeft
	want.Lit, want.ImageShare, want.Metal = 0.6, 0.7, 0.4
	want.MetalPattern = deco.MetalPatternRings
	want.Light = deco.Light{Metal: 0.2, Displays: 0.7, Tiles: 0.1}
	want.Pitch, want.ShowBackgroundGrid = 0.3, true
	want.Seed = new(int64(42))
	if !reflect.DeepEqual(opts.Generator, want) {
		t.Errorf("generator options = %+v, want %+v", opts.Generator, want)
	}
}

func TestDecoOptionsRejectsEmptyOutput(t *testing.T) {
	if _, err := parseDecoArgs([]string{"--output="}); err == nil {
		t.Error("expected an error for an empty output path")
	}
}
