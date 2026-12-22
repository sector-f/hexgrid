// Package optflags defines the command-line flags of the options that the
// generators share through the genopts package. Each subcommand calls the
// functions for the genopts types that its generator's Options embeds, so that
// the shared flags have the same names and help text in every subcommand. The
// current value of each field becomes the flag's default, so a subcommand
// passes a pointer into the options that its generator's DefaultOptions
// returns.
package optflags

import (
	"github.com/sector-f/hexgrid/generators/genopts"
	"github.com/spf13/pflag"
)

// BindCanvas defines --width (-W), --height (-H), --orientation, and
// --background, which write into c.
func BindCanvas(flags *pflag.FlagSet, c *genopts.Canvas) {
	BindPointyCanvas(flags, c)
	flags.StringVar(&c.Orientation, "orientation", c.Orientation, "Hexagon orientation: 'pointy' or 'flat'.")
}

// BindPointyCanvas defines the flags of BindCanvas except --orientation, for a
// generator that draws only pointy hexagons.
func BindPointyCanvas(flags *pflag.FlagSet, c *genopts.Canvas) {
	flags.Float64VarP(&c.Width, "width", "W", c.Width, "Canvas width in inches.")
	flags.Float64VarP(&c.Height, "height", "H", c.Height, "Canvas height in inches.")
	flags.StringVar(&c.Background, "background", c.Background, "Canvas background fill; use 'none' or 'transparent' for no fill.")
}

// BindOutline defines --top-width and --bottom-width, which write into c. A
// subcommand calls it only if its generator supports an outline.
func BindOutline(flags *pflag.FlagSet, c *genopts.Canvas) {
	flags.Float64Var(&c.TopWidth, "top-width", c.TopWidth, "Width of the top edge of the design, in inches; 0 uses the full canvas width.")
	flags.Float64Var(&c.BottomWidth, "bottom-width", c.BottomWidth, "Width of the bottom edge of the design, in inches; 0 uses the full canvas width.")
}

// GlowStyleUsage explains the values of the flags that select a glow style.
const GlowStyleUsage = "soft puts a blur behind the lines, laser draws white lines with a glowing colored edge, and crisp is laser without the blur."

// BindPalette defines --base-color, --accent-color, and the flags of the base
// and accent glows, which write into p. The two colors mean something
// different in each generator, so the caller passes the help text of
// --base-color as baseUsage and the help text of --accent-color as
// accentUsage.
func BindPalette(flags *pflag.FlagSet, p *genopts.Palette, baseUsage, accentUsage string) {
	flags.StringVar(&p.BaseColor, "base-color", p.BaseColor, baseUsage)
	flags.StringVar(&p.AccentColor, "accent-color", p.AccentColor, accentUsage)
	flags.BoolVar(&p.BaseGlow, "base-glow", p.BaseGlow, "Enable neon glow on the parts drawn in the base color.")
	flags.Float64Var(&p.BaseGlowBlurRadius, "base-glow-blur-radius", p.BaseGlowBlurRadius, "Base-color neon glow Gaussian blur radius, in inches.")
	flags.Float64Var(&p.BaseGlowOpacity, "base-glow-opacity", p.BaseGlowOpacity, "Base-color neon glow opacity from 0 to 1.")
	flags.StringVar(&p.BaseGlowStyle, "base-glow-style", p.BaseGlowStyle, "Base-color glow style: "+GlowStyleUsage)
	flags.BoolVar(&p.AccentGlow, "accent-glow", p.AccentGlow, "Enable neon glow on the parts drawn in the accent color.")
	flags.Float64Var(&p.AccentGlowBlurRadius, "accent-glow-blur-radius", p.AccentGlowBlurRadius, "Accent-color neon glow Gaussian blur radius, in inches.")
	flags.Float64Var(&p.AccentGlowOpacity, "accent-glow-opacity", p.AccentGlowOpacity, "Accent-color neon glow opacity from 0 to 1.")
	flags.StringVar(&p.AccentGlowStyle, "accent-glow-style", p.AccentGlowStyle, "Accent-color glow style: "+GlowStyleUsage)
}

// BindLattice defines --pitch and the flags that size the components, traces,
// and terminal pads, which write into l.
func BindLattice(flags *pflag.FlagSet, l *genopts.Lattice) {
	flags.Float64Var(&l.Pitch, "pitch", l.Pitch, "Center-to-center spacing of neighboring grid positions, in inches.")
	flags.Float64Var(&l.ComponentStrokeWidth, "component-stroke-width", l.ComponentStrokeWidth, "Component outline width, in inches.")
	flags.Float64Var(&l.ComponentMiddleHexagonScale, "component-middle-hexagon-scale", l.ComponentMiddleHexagonScale, "Middle component hexagon size as a fraction of the outer radius.")
	flags.Float64Var(&l.ComponentInnerHexagonScale, "component-inner-hexagon-scale", l.ComponentInnerHexagonScale, "Inner component hexagon size as a fraction of the outer radius.")
	flags.Float64Var(&l.TraceStrokeWidth, "trace-stroke-width", l.TraceStrokeWidth, "Trace width, in inches.")
	flags.Float64Var(&l.TraceSpacing, "trace-spacing", l.TraceSpacing, "Perpendicular centerline spacing between parallel traces, in inches.")
	flags.Float64Var(&l.NodeRadius, "node-radius", l.NodeRadius, "Radius of the terminal pads where traces end, in inches.")
	BindTerminalStyle(flags, &l.TerminalStyle)
}

// BindTerminalStyle defines --terminal-style, which writes into style.
func BindTerminalStyle(flags *pflag.FlagSet, style *string) {
	flags.StringVar(style, "terminal-style", *style, "How the terminal pads look: hollow, solid, or none. With none, the traces end without pads.")
}

// BindBackgroundGrid defines --show-background-grid, --grid-color,
// --grid-stroke-width, --grid-scale, and the flags of the background tiles,
// which write into g.
func BindBackgroundGrid(flags *pflag.FlagSet, g *genopts.BackgroundGrid) {
	flags.BoolVar(&g.ShowBackgroundGrid, "show-background-grid", g.ShowBackgroundGrid, "Draw the background hexagonal grid.")
	flags.StringVar(&g.GridColor, "grid-color", g.GridColor, "Background hexagon grid color; defaults to --base-color.")
	flags.Float64Var(&g.GridStrokeWidth, "grid-stroke-width", g.GridStrokeWidth, "Background grid outline width, in inches.")
	flags.Float64Var(&g.GridScale, "grid-scale", g.GridScale, "Size of the background hexagons as a fraction of a full grid cell; at 1, neighboring hexagons share their edges.")
	flags.StringVar(&g.BackgroundTiles, "background-tiles", g.BackgroundTiles, "Tiles behind the design: none, or mosaic, which fills each grid cell with a random shade of --tile-color.")
	flags.StringVar(&g.TileColor, "tile-color", g.TileColor, "Color that the shades of the background tiles vary around.")
	flags.Float64Var(&g.TileVariation, "tile-variation", g.TileVariation, "How far the lightness of the background tiles varies, greater than 0 and at most 1.")
	flags.Float64Var(&g.TileScale, "tile-scale", g.TileScale, "Size of the background tiles as a fraction of a full grid cell; at 1, neighboring tiles touch.")
}

// BindRegionBackgroundGrid is like BindBackgroundGrid, but it describes all
// background tiles and also defines --tile-opacity and --tile-damage. It is for generators whose
// designs have regions.
func BindRegionBackgroundGrid(flags *pflag.FlagSet, g *genopts.BackgroundGrid) {
	BindBackgroundGrid(flags, g)
	flags.Lookup("background-tiles").Usage = "Tiles behind the design: none; mosaic, which fills each grid cell with a random shade of --tile-color; regions, a mosaic that shows the parts of the design in their own colors; shield, which gives each part a glowing border that fades inward; or holo, which adds scan lines to the parts."
	flags.Float64Var(&g.TileOpacity, "tile-opacity", g.TileOpacity, "Opacity of the shield and holo tiles, greater than 0 and at most 1. Lower it if they distract from the design. Other tiles ignore it.")
	flags.Float64Var(&g.TileDamage, "tile-damage", g.TileDamage, "How much of the holo tiles is broken, from 0 to 1. Other tiles ignore it.")
}
