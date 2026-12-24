package consolecmd

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/sector-f/hexgrid/generators/console"
	"github.com/sector-f/hexgrid/internal/svgtest"
	"github.com/spf13/pflag"
)

// parseConsoleArgs parses args in the way that the console subcommand does.
func parseConsoleArgs(args []string) (consoleCLIOptions, error) {
	flags := pflag.NewFlagSet("console", pflag.ContinueOnError)
	f := bindConsoleFlags(flags)
	if err := flags.Parse(args); err != nil {
		return consoleCLIOptions{}, err
	}
	return f.options()
}

func TestConsoleOptionsDefaults(t *testing.T) {
	opts, err := parseConsoleArgs(nil)
	if err != nil {
		t.Fatal(err)
	}
	want := console.DefaultOptions()
	if opts.Output != "console.svg" {
		t.Errorf("output = %q, want console.svg", opts.Output)
	}
	if opts.Generator.Seed != nil {
		t.Errorf("seed = %d, want nil for a random seed", *opts.Generator.Seed)
	}
	opts.Generator.Seed = nil
	if !reflect.DeepEqual(opts.Generator, want) {
		t.Errorf("generator options = %+v, want the defaults %+v", opts.Generator, want)
	}
}

func TestConsoleOptionsSupportsEveryOption(t *testing.T) {
	opts, err := parseConsoleArgs([]string{
		"--accent-color=#ff00ff",
		"--accent-glow",
		"--arrangement=cockpit",
		"--panel-count=12",
		"--gap=6",
		"--wiring=none",
		"--ribbon-lines=2",
		"--main-display=scopes",
		"--min-accent-share=0.1",
		"--max-accent-share=0.2",
		"--min-unpowered-share=0.3",
		"--max-unpowered-share=0.4",
		"--button-weight=4",
		"--keypad-weight=5",
		"--lamp-weight=6",
		"--meter-weight=7",
		"--bar-weight=8",
		"--slider-weight=9",
		"--scope-weight=10",
		"--radar-weight=11",
		"--diagram-weight=12",
		"--log-weight=13",
		"--vent-weight=14",
		"--patch-weight=15",
		"--labels=false",
		"--label-font=Arial",
		"--label-font-size=9",
		"--lamp-light=0.5",
		"--connector-light=0.6",
		"--panel-light=0.1",
		"--edge-light=0.2",
		"--line-light=0.3",
		"--unpowered-light=0.4",
		"--pitch=0.3",
		"--show-background-grid",
		"--seed=42",
	})
	if err != nil {
		t.Fatal(err)
	}
	want := console.DefaultOptions()
	want.AccentColor, want.AccentGlow = "#ff00ff", true
	want.Arrangement, want.PanelCount, want.Gap = console.ArrangementCockpit, 12, 6
	want.Wiring, want.RibbonLines, want.MainDisplay = console.WiringNone, 2, console.MainDisplayScopes
	want.MinAccentShare, want.MaxAccentShare = 0.1, 0.2
	want.MinUnpoweredShare, want.MaxUnpoweredShare = 0.3, 0.4
	want.ButtonWeight = 4
	want.KeypadWeight = 5
	want.LampWeight = 6
	want.MeterWeight = 7
	want.BarWeight = 8
	want.SliderWeight = 9
	want.ScopeWeight = 10
	want.RadarWeight = 11
	want.DiagramWeight = 12
	want.LogWeight = 13
	want.VentWeight = 14
	want.PatchWeight = 15
	want.Labels, want.LabelFont, want.LabelFontSize = false, "Arial", 9
	want.Light = console.Light{Lamps: 0.5, Connectors: 0.6, Panels: 0.1, Edges: 0.2, Lines: 0.3, Unpowered: 0.4}
	want.Pitch, want.ShowBackgroundGrid = 0.3, true
	want.Seed = new(int64(42))
	if !reflect.DeepEqual(opts.Generator, want) {
		t.Errorf("generator options = %+v, want %+v", opts.Generator, want)
	}
}

func TestConsoleOptionsRejectsEmptyOutput(t *testing.T) {
	if _, err := parseConsoleArgs([]string{"--output="}); err == nil {
		t.Error("expected an error for an empty output path")
	}
}

// TestConsoleWritesLight checks that --light-output adds a second file and does
// not change the first.
func TestConsoleWritesLight(t *testing.T) {
	dir := t.TempDir()
	run := func(args ...string) error {
		cmd := NewCommand()
		cmd.SilenceErrors, cmd.SilenceUsage = true, true
		cmd.SetArgs(append([]string{"--seed=3"}, args...))
		return cmd.Execute()
	}
	read := func(name string) string {
		t.Helper()
		data, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
	}
	path := func(name string) string { return filepath.Join(dir, name) }
	if err := run("--output=" + path("plain.svg")); err != nil {
		t.Fatal(err)
	}
	if err := run("--output="+path("console.svg"), "--light-output="+path("light.svg")); err != nil {
		t.Fatal(err)
	}
	if read("plain.svg") != read("console.svg") {
		t.Error("--light-output changes the console")
	}
	light := read("light.svg")
	svgtest.CheckWellFormed(t, light)
	if light == read("console.svg") || !strings.Contains(light, "fill:#000;stroke:none") {
		t.Error("the light output does not show the light on black")
	}
	if err := run("--output="+path("same.svg"), "--light-output="+path("same.svg")); err == nil {
		t.Error("expected an error for two outputs with the same path")
	}
}
