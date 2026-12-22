package optflags

import (
	"testing"

	"github.com/sector-f/hexgrid/generators/genopts"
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
		"--base-glow", "--base-glow-blur-radius=0.1", "--base-glow-opacity=0.2", "--base-glow-style=crisp",
		"--accent-glow", "--accent-glow-blur-radius=0.3", "--accent-glow-opacity=0.4", "--accent-glow-style=laser",
		"--pitch=0.5", "--component-stroke-width=0.01",
		"--component-middle-hexagon-scale=0.7", "--component-inner-hexagon-scale=0.2",
		"--trace-stroke-width=0.02", "--trace-spacing=0.03", "--node-radius=0.04", "--terminal-style=solid",
		"--show-background-grid", "--grid-color=#333", "--grid-stroke-width=0.005", "--grid-scale=0.9",
		"--background-tiles=holo", "--tile-color=#444", "--tile-variation=0.3", "--tile-scale=0.8", "--tile-opacity=0.5", "--tile-damage=0.6",
	})
	if err != nil {
		t.Fatal(err)
	}

	if want := (genopts.Canvas{Width: 4, Height: 3, Orientation: "flat", Background: "#000"}); canvas != want {
		t.Errorf("canvas = %+v, want %+v", canvas, want)
	}
	wantPalette := genopts.Palette{
		BaseColor: "#111", AccentColor: "#222",
		BaseGlow: true, BaseGlowBlurRadius: 0.1, BaseGlowOpacity: 0.2, BaseGlowStyle: "crisp",
		AccentGlow: true, AccentGlowBlurRadius: 0.3, AccentGlowOpacity: 0.4, AccentGlowStyle: "laser",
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
	wantGrid := genopts.BackgroundGrid{
		ShowBackgroundGrid: true, GridColor: "#333", GridStrokeWidth: 0.005, GridScale: 0.9,
		TileOptions: genopts.TileOptions{BackgroundTiles: "holo", TileColor: "#444", TileVariation: 0.3, TileScale: 0.8, TileOpacity: 0.5, TileDamage: 0.6},
	}
	if grid != wantGrid {
		t.Errorf("background grid = %+v, want %+v", grid, wantGrid)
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
