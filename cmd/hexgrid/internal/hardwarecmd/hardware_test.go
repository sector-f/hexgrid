package hardwarecmd

import (
	"reflect"
	"testing"

	"github.com/sector-f/hexgrid/generators/hardware"
	"github.com/spf13/pflag"
)

// parseHardwareArgs parses args in the way that the hardware subcommand does.
func parseHardwareArgs(args []string) (hardwareCLIOptions, error) {
	flags := pflag.NewFlagSet("hardware", pflag.ContinueOnError)
	f := bindHardwareFlags(flags)
	if err := flags.Parse(args); err != nil {
		return hardwareCLIOptions{}, err
	}
	return f.options()
}

func TestHardwareOptionsDefaults(t *testing.T) {
	opts, err := parseHardwareArgs(nil)
	if err != nil {
		t.Fatal(err)
	}
	want := hardware.DefaultOptions()
	if opts.Output != "hardware.svg" {
		t.Errorf("output = %q, want hardware.svg", opts.Output)
	}
	if opts.Generator.Seed != nil {
		t.Errorf("seed = %d, want nil for a random seed", *opts.Generator.Seed)
	}
	opts.Generator.Seed = nil
	if !reflect.DeepEqual(opts.Generator, want) {
		t.Errorf("generator options = %+v, want the defaults %+v", opts.Generator, want)
	}
}

func TestHardwareOptionsSupportsEveryOption(t *testing.T) {
	opts, err := parseHardwareArgs([]string{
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
	want := hardware.DefaultOptions()
	want.AccentColor, want.AccentGlow = "#ff00ff", true
	want.SecondColor, want.ThirdColor, want.FourthColor = "#00ff00", "#0000ff", "#ffff00"
	want.Image, want.Position = hardware.ImageProcessor, hardware.PositionTopLeft
	want.Lit, want.ImageShare, want.Metal = 0.6, 0.7, 0.4
	want.Light = hardware.Light{Metal: 0.2, Displays: 0.7, Tiles: 0.1}
	want.Pitch, want.ShowBackgroundGrid = 0.3, true
	want.Seed = new(int64(42))
	if !reflect.DeepEqual(opts.Generator, want) {
		t.Errorf("generator options = %+v, want %+v", opts.Generator, want)
	}
}

func TestHardwareOptionsRejectsEmptyOutput(t *testing.T) {
	if _, err := parseHardwareArgs([]string{"--output="}); err == nil {
		t.Error("expected an error for an empty output path")
	}
}
