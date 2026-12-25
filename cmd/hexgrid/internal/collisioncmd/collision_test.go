package collisioncmd

import (
	"reflect"
	"testing"

	"github.com/sector-f/hexgrid/generators/collision"
	"github.com/spf13/pflag"
)

// parseCollisionArgs parses args in the way that the collision subcommand does.
func parseCollisionArgs(args []string) (collisionCLIOptions, error) {
	flags := pflag.NewFlagSet("collision", pflag.ContinueOnError)
	f := bindCollisionFlags(flags)
	if err := flags.Parse(args); err != nil {
		return collisionCLIOptions{}, err
	}
	return f.options()
}

func TestCollisionOptionsDefaults(t *testing.T) {
	opts, err := parseCollisionArgs(nil)
	if err != nil {
		t.Fatal(err)
	}
	want := collision.DefaultOptions()
	if opts.Output != "collision.svg" {
		t.Errorf("output = %q, want collision.svg", opts.Output)
	}
	if opts.Generator.Seed != nil {
		t.Errorf("seed = %d, want nil for a random seed", *opts.Generator.Seed)
	}
	opts.Generator.Seed = nil
	if !reflect.DeepEqual(opts.Generator, want) {
		t.Errorf("generator options = %+v, want the defaults %+v", opts.Generator, want)
	}
}

func TestCollisionOptionsSupportsEveryOption(t *testing.T) {
	opts, err := parseCollisionArgs([]string{
		"--accent-color=#ff00ff",
		"--accent-glow",
		"--orientation=pointy",
		"--second-color=gold",
		"--size=0.6",
		"--jets=2",
		"--tracks=0.8",
		"--bar-height=0.1",
		"--curl=false",
		"--chambers=1",
		"--hot-track-light=0.3",
		"--pitch=0.3",
		"--show-background-grid",
		"--seed=42",
	})
	if err != nil {
		t.Fatal(err)
	}
	want := collision.DefaultOptions()
	want.AccentColor, want.AccentGlow = "#ff00ff", true
	want.Orientation = "pointy"
	want.SecondColor = "gold"
	want.Size, want.Jets = 0.6, 2
	want.Tracks, want.BarHeight = 0.8, 0.1
	want.Curl, want.Chambers = false, 1
	want.Light.HotTracks = 0.3
	want.Pitch, want.ShowBackgroundGrid = 0.3, true
	want.Seed = new(int64(42))
	if !reflect.DeepEqual(opts.Generator, want) {
		t.Errorf("generator options = %+v, want %+v", opts.Generator, want)
	}
}

func TestCollisionOptionsRejectsEmptyOutput(t *testing.T) {
	if _, err := parseCollisionArgs([]string{"--output="}); err == nil {
		t.Error("expected an error for an empty output path")
	}
}
