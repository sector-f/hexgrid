package viruscmd

import (
	"reflect"
	"testing"

	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/generators/genopts"
	"github.com/sector-f/hexgrid/generators/virus"
	"github.com/spf13/pflag"
)

// parseVirusArgs parses args in the way that the virus subcommand does.
func parseVirusArgs(args []string) (virusCLIOptions, error) {
	flags := pflag.NewFlagSet("virus", pflag.ContinueOnError)
	f := bindVirusFlags(flags)
	if err := flags.Parse(args); err != nil {
		return virusCLIOptions{}, err
	}
	return f.options()
}

func TestVirusOptionsDefaults(t *testing.T) {
	opts, err := parseVirusArgs(nil)
	if err != nil {
		t.Fatal(err)
	}
	if opts.Output != "virus.svg" {
		t.Errorf("output = %q, want virus.svg", opts.Output)
	}
	if opts.Generator.Seed != nil {
		t.Errorf("seed = %d, want nil for a random seed", *opts.Generator.Seed)
	}
	if want := virus.DefaultOptions(); !reflect.DeepEqual(opts.Generator, want) {
		t.Errorf("generator options = %+v, want the defaults %+v", opts.Generator, want)
	}
}

func TestVirusOptionsSupportsEveryOption(t *testing.T) {
	opts, err := parseVirusArgs([]string{
		"--orientation=flat",
		"--accent-color=#ff00ff",
		"--accent-glow=false",
		"--base-glow",
		"--subnets=7",
		"--grow-from-center",
		"--min-devices=12",
		"--max-devices=24",
		"--iot-reduction=0.25",
		"--device-spacing=0.12",
		"--steps=65",
		"--virulence=1.5",
		"--age-rings=false",
		"--flow-lines=false",
		"--packets=false",
		"--heat=false",
		"--subnet-labels=false",
		"--host-labels",
		"--origin-label=PATIENT ZERO",
		"--label-font=DejaVu Sans Mono",
		"--label-font-size=6.5",
		"--pitch=0.2",
		"--show-background-grid",
		"--grid-color=#123456",
		"--seed=42",
	})
	if err != nil {
		t.Fatal(err)
	}
	g := opts.Generator
	if g.Orientation != "flat" || g.AccentColor != "#ff00ff" || g.AccentGlow || !g.BaseGlow {
		t.Errorf("style options = (%q, %q, %v, %v), want (flat, #ff00ff, false, true)", g.Orientation, g.AccentColor, g.AccentGlow, g.BaseGlow)
	}
	if g.Subnets != 7 || !g.GrowFromCenter || g.IoTReduction != 0.25 || g.DeviceSpacing != 0.12 {
		t.Errorf("network options = (%d, %v, %g, %g), want (7, true, 0.25, 0.12)", g.Subnets, g.GrowFromCenter, g.IoTReduction, g.DeviceSpacing)
	}
	if g.MinDevices != 12 || g.MaxDevices != 24 {
		t.Errorf("device counts = (%d, %d), want (12, 24)", g.MinDevices, g.MaxDevices)
	}
	if g.Steps != 65 || g.Virulence != 1.5 {
		t.Errorf("outbreak options = (%d, %g), want (65, 1.5)", g.Steps, g.Virulence)
	}
	if g.AgeRings || g.FlowLines || g.Packets || g.Heat {
		t.Errorf("drawing options = (%v, %v, %v, %v), want all false", g.AgeRings, g.FlowLines, g.Packets, g.Heat)
	}
	if g.SubnetLabels || !g.HostLabels || g.OriginLabel != "PATIENT ZERO" || g.LabelFont != "DejaVu Sans Mono" || g.LabelFontSize != 6.5 {
		t.Errorf("label options = (%v, %v, %q, %q, %g), want (false, true, PATIENT ZERO, DejaVu Sans Mono, 6.5)", g.SubnetLabels, g.HostLabels, g.OriginLabel, g.LabelFont, g.LabelFontSize)
	}
	if g.Pitch != 0.2 || !g.ShowBackgroundGrid || g.GridColor != "#123456" {
		t.Errorf("grid options = (%g, %v, %q), want (0.2, true, #123456)", g.Pitch, g.ShowBackgroundGrid, g.GridColor)
	}
	if g.Seed == nil || *g.Seed != 42 {
		t.Errorf("seed = %v, want a pointer to 42", g.Seed)
	}
}

func TestVirusOptionsRejectsEmptyOutput(t *testing.T) {
	if _, err := parseVirusArgs([]string{"--output="}); err == nil {
		t.Error("expected an error for an empty output path")
	}
}

func TestFrameFlags(t *testing.T) {
	opts, err := parseVirusArgs([]string{
		"--frame=schematic", "--frame-title=Zero Day", "--frame-subtitle=", "--frame-label", "hosts=a=b",
		"--frame-label", "Client=Acme", "--frame-label", "HOSTS=many", "--wear=0.3",
	})
	if err != nil {
		t.Fatal(err)
	}
	want := genopts.FrameOptions{Frame: "schematic", Wear: 0.3, FrameLabels: []hexgrid.FrameLabel{
		{Name: "TITLE", Text: "Zero Day"}, {Name: "SUBTITLE"}, {Name: "HOSTS", Text: "many"}, {Name: "CLIENT", Text: "Acme"},
	}}
	if !reflect.DeepEqual(opts.Generator.FrameOptions, want) {
		t.Errorf("frame options = %+v, want %+v", opts.Generator.FrameOptions, want)
	}
	if _, err := parseVirusArgs([]string{"--frame-label", "HOSTS"}); err == nil {
		t.Error("a label without a text is valid")
	}
}
