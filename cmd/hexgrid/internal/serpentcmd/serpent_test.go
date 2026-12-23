package serpentcmd

import (
	"reflect"
	"testing"

	"github.com/sector-f/hexgrid/generators/serpent"
	"github.com/spf13/pflag"
)

// parseSerpentArgs parses args in the way that the serpent subcommand does.
func parseSerpentArgs(args []string) (serpentCLIOptions, error) {
	flags := pflag.NewFlagSet("serpent", pflag.ContinueOnError)
	f := bindSerpentFlags(flags)
	if err := flags.Parse(args); err != nil {
		return serpentCLIOptions{}, err
	}
	return f.options()
}

func TestSerpentOptionsDefaults(t *testing.T) {
	opts, err := parseSerpentArgs(nil)
	if err != nil {
		t.Fatal(err)
	}
	want := serpent.DefaultOptions()
	if opts.Output != "serpent.svg" {
		t.Errorf("output = %q, want serpent.svg", opts.Output)
	}
	if opts.Generator.Seed != nil {
		t.Errorf("seed = %d, want nil for a random seed", *opts.Generator.Seed)
	}
	opts.Generator.Seed = nil
	if !reflect.DeepEqual(opts.Generator, want) {
		t.Errorf("generator options = %+v, want the defaults %+v", opts.Generator, want)
	}
}

func TestSerpentOptionsSupportsEveryOption(t *testing.T) {
	opts, err := parseSerpentArgs([]string{
		"--accent-color=#ff00ff",
		"--accent-glow",
		"--orientation=flat",
		"--pose=loop",
		"--head=wyrm",
		"--skin=lights",
		"--legs=6",
		"--pearl=false",
		"--cloud-cover=0.3",
		"--cloud-style=stripes",
		"--pitch=0.3",
		"--show-background-grid",
		"--seed=42",
	})
	if err != nil {
		t.Fatal(err)
	}
	want := serpent.DefaultOptions()
	want.AccentColor, want.AccentGlow = "#ff00ff", true
	want.Orientation = "flat"
	want.Pose, want.Head, want.Skin = serpent.PoseLoop, serpent.HeadWyrm, serpent.SkinLights
	want.Legs, want.Pearl = 6, false
	want.CloudCover, want.CloudStyle = 0.3, serpent.CloudStripes
	want.Pitch, want.ShowBackgroundGrid = 0.3, true
	want.Seed = new(int64(42))
	if !reflect.DeepEqual(opts.Generator, want) {
		t.Errorf("generator options = %+v, want %+v", opts.Generator, want)
	}
}

func TestSerpentOptionsRejectsEmptyOutput(t *testing.T) {
	if _, err := parseSerpentArgs([]string{"--output="}); err == nil {
		t.Error("expected an error for an empty output path")
	}
}
