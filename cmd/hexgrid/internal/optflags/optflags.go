// Package optflags defines the command-line flags of the options that the
// generators share through the genopts package. Each subcommand calls the
// functions for the genopts types that its generator's Options embeds, so that
// the shared flags have the same names and help text in every subcommand. The
// current value of each field becomes the flag's default, so a subcommand
// passes a pointer into the options that its generator's DefaultOptions
// returns.
package optflags

import (
	"fmt"
	"reflect"
	"strconv"
	"strings"

	"github.com/sector-f/hexgrid/generators/genopts"
	"github.com/sector-f/hexgrid/skyline"
	"github.com/sector-f/hexgrid/view"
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
	flags.BoolVar(&p.AccentGlow, "accent-glow", p.AccentGlow, "Enable neon glow on the parts drawn in the accent color.")
	flags.Float64Var(&p.AccentGlowBlurRadius, "accent-glow-blur-radius", p.AccentGlowBlurRadius, "Accent-color neon glow Gaussian blur radius, in inches.")
	flags.Float64Var(&p.AccentGlowOpacity, "accent-glow-opacity", p.AccentGlowOpacity, "Accent-color neon glow opacity from 0 to 1.")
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
// --grid-stroke-width, and --grid-scale, which write into g.
func BindBackgroundGrid(flags *pflag.FlagSet, g *genopts.BackgroundGrid) {
	flags.BoolVar(&g.ShowBackgroundGrid, "show-background-grid", g.ShowBackgroundGrid, "Draw the background hexagonal grid.")
	flags.StringVar(&g.GridColor, "grid-color", g.GridColor, "Background hexagon grid color; defaults to --base-color.")
	flags.Float64Var(&g.GridStrokeWidth, "grid-stroke-width", g.GridStrokeWidth, "Background grid outline width, in inches.")
	flags.Float64Var(&g.GridScale, "grid-scale", g.GridScale, "Size of the background hexagons as a fraction of a full grid cell; at 1, neighboring hexagons share their edges.")
}

// View holds the values of the flags that BindView defines.
type View struct {
	flags *pflag.FlagSet
	name  string
	// values receives the flags' values. Its defaults are those of the city
	// view, and Options replaces the ones that the user did not set.
	values skyline.Options
	// fields maps the name of each flag to the name of its field in
	// skyline.Options.
	fields map[string]string
}

// BindView defines --view and the flags of the tilted view and the city view.
// The names of the latter start with "view-", because some of them would
// otherwise repeat the names of a generator's own flags. The caller must parse
// flags before it calls the Options method of the result.
func BindView(flags *pflag.FlagSet) *View {
	v := &View{flags: flags, values: skyline.DefaultOptions(), fields: map[string]string{}}
	flags.StringVar(&v.name, "view", view.Flat, "How to draw the design: "+strings.Join(view.Names(), ", ")+". The tilted view looks at it from high above, and the city view from the side, under a sky. In both, components become towers and traces become streets. The other --view flags apply only to these two views.")
	tilted := skyline.TiltedOptions()
	number := func(name, field, usage string) {
		p := reflect.ValueOf(&v.values).Elem().FieldByName(field).Addr().Interface().(*float64)
		// The usage text names the default of the tilted view if it differs.
		if other := reflect.ValueOf(tilted).FieldByName(field).Float(); other != *p {
			usage += " The tilted view uses " + strconv.FormatFloat(other, 'g', -1, 64) + " by default."
		}
		flags.Float64Var(p, "view-"+name, *p, usage)
		v.fields["view-"+name] = field
	}
	text := func(name, field, usage string) {
		p := reflect.ValueOf(&v.values).Elem().FieldByName(field).Addr().Interface().(*string)
		flags.StringVar(p, "view-"+name, *p, usage)
		v.fields["view-"+name] = field
	}
	toggle := func(name, field, usage string) {
		p := reflect.ValueOf(&v.values).Elem().FieldByName(field).Addr().Interface().(*bool)
		flags.BoolVar(p, "view-"+name, *p, usage)
		v.fields["view-"+name] = field
	}
	number("camera-height", "CameraHeight", "Angle of the camera above the ground, in degrees (10-85).")
	number("camera-angle", "CameraAngle", "Rotation of the design under the camera, in degrees.")
	number("zoom", "Zoom", "Magnification of the design (0.4-5).")
	number("tower-height", "TowerHeight", "Height of the towers relative to their usual height (0-3).")
	number("fog", "Fog", "Amount of fog from 0 for none to 1.")
	toggle("shadows", "Shadows", "Draw the shadows of the towers on the ground.")
	number("light-angle", "LightAngle", "Direction that the light comes from, in degrees clockwise: 0 is behind the design, 90 is the right, 180 is behind the camera, and 270 is the left.")
	number("light-height", "LightHeight", "Angle of the light above the ground, in degrees (10-90). A low light casts long shadows.")
	number("horizon", "Horizon", "Place where the ground meets the sky, as a fraction of the page's height from the top (0-0.9). At 0, the ground fills the page.")
	text("sky", "Sky", "Background colors: "+strings.Join(skyline.SkyNames(), ", ")+". With none, the canvas background fills the page.")
	text("sky-color", "SkyColor", "Color of the sky far from the sun; empty uses the color of --view-sky.")
	text("horizon-color", "HorizonColor", "Color of the sky around the sun; empty uses the color of --view-sky.")
	text("sun-color", "SunColor", "Color of the top of the sun; empty uses the color of --view-sky.")
	text("sunset-color", "SunsetColor", "Color of the bottom of the sun; empty uses the color of --view-sky.")
	text("fog-color", "FogColor", "Color of the fog; empty uses the color of --view-sky.")
	toggle("sun", "ShowSun", "Draw the sun.")
	number("sun-x", "SunX", "Place of the sun as a fraction of the page's width.")
	number("sun-height", "SunHeight", "Height of the sun above the horizon as a fraction of the sky.")
	number("sun-size", "SunSize", "Radius of the sun as a fraction of the page's shorter side (0.02-1).")
	toggle("skyline", "ShowSkyline", "Draw distant towers along the horizon.")
	toggle("stars", "ShowStars", "Draw stars in a dark sky.")
	return v
}

// Options returns the view that the parsed flags describe. The flags that the
// user did not set have the defaults of the chosen view. Options returns an
// error if a flag of the tilted and city views is set for the flat view, which
// would ignore it.
func (v *View) Options() (view.Options, error) {
	o := view.DefaultOptions(v.name)
	target, source := reflect.ValueOf(&o.Options).Elem(), reflect.ValueOf(v.values)
	unused := ""
	v.flags.Visit(func(f *pflag.Flag) {
		if field, ok := v.fields[f.Name]; ok {
			target.FieldByName(field).Set(source.FieldByName(field))
			unused = f.Name
		}
	})
	o, err := o.Normalize()
	if err != nil {
		return o, err
	}
	if o.Name == view.Flat && unused != "" {
		return o, fmt.Errorf("--%s needs --view tilted or --view city", unused)
	}
	return o, nil
}
