package optflags

import (
	"reflect"
	"strings"
	"testing"

	"github.com/sector-f/hexgrid/generators/genopts"
	"github.com/sector-f/hexgrid/skyline"
	"github.com/sector-f/hexgrid/view"
	"github.com/spf13/pflag"
)

func TestFlagsWriteIntoSharedOptions(t *testing.T) {
	var (
		canvas  = genopts.Canvas{Width: 10, Height: 8}
		palette genopts.Palette
		lattice genopts.Lattice
		grid    genopts.BackgroundGrid
	)
	flags := pflag.NewFlagSet("test", pflag.ContinueOnError)
	BindCanvas(flags, &canvas)
	BindPalette(flags, &palette, "base usage", "accent usage")
	BindLattice(flags, &lattice)
	BindBackgroundGrid(flags, &grid)

	if got := flags.Lookup("width").DefValue; got != "10" {
		t.Errorf("--width default = %q, want the current value 10", got)
	}
	if got := flags.Lookup("base-color").Usage; got != "base usage" {
		t.Errorf("--base-color usage = %q, want the caller's text", got)
	}

	err := flags.Parse([]string{
		"-W", "4", "-H", "3", "--orientation=flat", "--background=#000",
		"--base-color=#111", "--accent-color=#222",
		"--base-glow", "--base-glow-blur-radius=0.1", "--base-glow-opacity=0.2",
		"--accent-glow", "--accent-glow-blur-radius=0.3", "--accent-glow-opacity=0.4",
		"--pitch=0.5", "--component-stroke-width=0.01",
		"--component-middle-hexagon-scale=0.7", "--component-inner-hexagon-scale=0.2",
		"--trace-stroke-width=0.02", "--trace-spacing=0.03", "--node-radius=0.04", "--terminal-style=solid",
		"--show-background-grid", "--grid-color=#333", "--grid-stroke-width=0.005", "--grid-scale=0.9",
	})
	if err != nil {
		t.Fatal(err)
	}

	if want := (genopts.Canvas{Width: 4, Height: 3, Orientation: "flat", Background: "#000"}); canvas != want {
		t.Errorf("canvas = %+v, want %+v", canvas, want)
	}
	wantPalette := genopts.Palette{
		BaseColor: "#111", AccentColor: "#222",
		BaseGlow: true, BaseGlowBlurRadius: 0.1, BaseGlowOpacity: 0.2,
		AccentGlow: true, AccentGlowBlurRadius: 0.3, AccentGlowOpacity: 0.4,
	}
	if palette != wantPalette {
		t.Errorf("palette = %+v, want %+v", palette, wantPalette)
	}
	wantLattice := genopts.Lattice{
		Pitch: 0.5, ComponentStrokeWidth: 0.01,
		ComponentMiddleHexagonScale: 0.7, ComponentInnerHexagonScale: 0.2,
		TraceStrokeWidth: 0.02, TraceSpacing: 0.03, NodeRadius: 0.04, TerminalStyle: "solid",
	}
	if lattice != wantLattice {
		t.Errorf("lattice = %+v, want %+v", lattice, wantLattice)
	}
	if want := (genopts.BackgroundGrid{ShowBackgroundGrid: true, GridColor: "#333", GridStrokeWidth: 0.005, GridScale: 0.9}); grid != want {
		t.Errorf("background grid = %+v, want %+v", grid, want)
	}
}

func TestOutlineFlagsWriteIntoTheCanvas(t *testing.T) {
	canvas := genopts.Canvas{Width: 10, Height: 8}
	flags := pflag.NewFlagSet("test", pflag.ContinueOnError)
	BindOutline(flags, &canvas)
	if err := flags.Parse([]string{"--top-width=9", "--bottom-width=6.5"}); err != nil {
		t.Fatal(err)
	}
	if canvas.TopWidth != 9 || canvas.BottomWidth != 6.5 {
		t.Errorf("outline widths = (%g, %g), want (9, 6.5)", canvas.TopWidth, canvas.BottomWidth)
	}
}

// parseView parses args with the flags that BindView defines.
func parseView(t *testing.T, args ...string) (view.Options, error) {
	t.Helper()
	flags := pflag.NewFlagSet("test", pflag.ContinueOnError)
	v := BindView(flags)
	if err := flags.Parse(args); err != nil {
		t.Fatal(err)
	}
	return v.Options()
}

func TestViewFlagsUseTheDefaultsOfTheChosenView(t *testing.T) {
	for _, name := range []string{view.Tilted, view.City} {
		got, err := parseView(t, "--view="+name)
		if err != nil {
			t.Fatal(err)
		}
		want, err := view.DefaultOptions(name).Normalize()
		if err != nil {
			t.Fatal(err)
		}
		if got != want {
			t.Errorf("--view=%s gives %+v, want %+v", name, got, want)
		}
	}
	// A flag that repeats the default of the city view still counts as set.
	got, err := parseView(t, "--view=tilted", "--view-horizon=0.5", "--view-shadows=false", "--view-sky=night")
	if err != nil {
		t.Fatal(err)
	}
	if got.Horizon != 0.5 || got.Shadows || got.Sky != "night" || got.CameraHeight != 62 {
		t.Errorf("options = %+v, want the flags and the other defaults of the tilted view", got)
	}
}

func TestViewFlagsCoverEveryOption(t *testing.T) {
	v := BindView(pflag.NewFlagSet("test", pflag.ContinueOnError))
	bound := map[string]bool{"Seed": true} // The generator's seed selects it.
	for _, field := range v.fields {
		bound[field] = true
	}
	for _, field := range reflect.VisibleFields(reflect.TypeFor[skyline.Options]()) {
		if !bound[field.Name] {
			t.Errorf("no flag sets %s", field.Name)
		}
	}
}

func TestViewFlagsNeedAView(t *testing.T) {
	if _, err := parseView(t, "--view-fog=0.2"); err == nil || !strings.Contains(err.Error(), "--view-fog") {
		t.Errorf("error = %v, want one that names --view-fog", err)
	}
	if _, err := parseView(t, "--view=sideways"); err == nil {
		t.Error("an unknown view gives no error")
	}
}
