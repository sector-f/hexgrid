// Command prototype draws scenes of the hexgrid generators as cities.
package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"

	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/generators/district"
	"github.com/sector-f/hexgrid/generators/genopts"
	"github.com/sector-f/hexgrid/generators/sigil"
	"github.com/sector-f/hexgrid/generators/truchet"
	"github.com/sector-f/hexgrid/generators/vault"
	"github.com/sector-f/hexgrid/generators/virus"
	"github.com/sector-f/hexgrid/skyline"
)

// look is a palette with the colors of the scene's two layers.
type look struct {
	base, accent, grid string
	palette            skyline.Palette
}

var looks = map[string]look{
	"neon": {"#22d3ff", "#ff2fa8", "#5a2f8f", skyline.Palette{
		Sky: []string{"#0b0620", "#130828", "#1f0a35", "#330d45", "#511157", "#7a1767", "#a81f72"},
		Sun: []string{"#ffe45e", "#ffb545", "#ff7a4d", "#ff3f78", "#e81f8f"},
		Fog: "#c42c8a", Ground: "#120a2e", Dark: "#150f38", Tint: 0.5,
		Lamps: []string{"#ffd27a", "#ffd27a", "#8fe9ff", "#ff9ad5"}, Signs: []string{"#ff2fa8", "#fff04a", "#2dffb0", "#22d3ff"}, Glow: 0.8}},
	"smog": {"#ffb04a", "#2fe6d6", "#7a4020", skyline.Palette{
		Sky: []string{"#1c1012", "#2d1512", "#471d12", "#6b2a12", "#963c12", "#c25416", "#e5741f"},
		Sun: []string{"#fff1c4", "#ffe39a", "#ffd070", "#ffbd55", "#ffab48"},
		Fog: "#d9752a", Ground: "#1f1210", Dark: "#24161a", Tint: 0.45,
		Lamps: []string{"#ffe7a3", "#ffcf6b", "#2fe6d6"}, Signs: []string{"#ff3b30", "#2fe6d6", "#ffe9a8"}, Glow: 0.7}},
	"acid": {"#3affa0", "#ff3d7f", "#14584a", skyline.Palette{
		Sky: []string{"#020c10", "#04161a", "#062326", "#083433", "#0b4a42", "#0f6650", "#1a8a5c"},
		Sun: []string{"#f4ffb8", "#d9ff6b", "#a8f55a", "#6fe05c", "#3fc466"},
		Fog: "#2f9c66", Ground: "#04151a", Dark: "#081f24", Tint: 0.4,
		Lamps: []string{"#eaffb0", "#d4ff3a", "#3affe0"}, Signs: []string{"#ff3d7f", "#d4ff3a", "#3affe0"}, Glow: 0.75}},
	"print": {"#24566a", "#e2483d", "#dcc39a", skyline.Palette{
		Sky: []string{"#f3e6cc", "#f3e6cc", "#f1dfc0", "#efd8b4", "#edd0a8", "#ebc89d"},
		Sun: []string{"#e2483d", "#e2483d"},
		Fog: "#f0d2a8", Ground: "#f3e6cc", Dark: "#1b3a4f", Tint: 0.5, Walls: []string{"#1d4459", "#e07a55", "#f6e3bd"},
		Lamps: []string{"#f7e3b0", "#f2a541"}, Signs: []string{"#f2a541", "#f6e3bd"}}},
}

func main() {
	o := skyline.DefaultOptions()
	generator := flag.String("generator", "district", "district, virus, vault, sigil, or truchet")
	name := flag.String("look", "neon", "neon, smog, acid, or print")
	seed := flag.Int64("seed", 3, "seed")
	pitch := flag.Float64("pitch", 0.4, "grid pitch in inches")
	plan := flag.Float64("plan", 30, "size of the flat drawing in inches")
	flat := flag.Bool("flat", false, "draw the scene flat, as hexgrid does")
	flag.Float64Var(&o.Width, "w", o.Width, "width in inches")
	flag.Float64Var(&o.Height, "h", o.Height, "height in inches")
	flag.Float64Var(&o.Turn, "turn", o.Turn, "rotation in degrees")
	flag.Float64Var(&o.Tilt, "tilt", o.Tilt, "viewing angle in degrees")
	flag.Float64Var(&o.Zoom, "zoom", o.Zoom, "zoom")
	flag.Float64Var(&o.Rise, "rise", o.Rise, "height of the towers")
	flag.Float64Var(&o.FocusX, "fx", o.FocusX, "place of the main tower")
	flag.Float64Var(&o.FocusY, "fy", o.FocusY, "place of the main tower")
	flag.Float64Var(&o.Horizon, "horizon", o.Horizon, "place of the horizon")
	flag.Float64Var(&o.SunX, "sunx", o.SunX, "place of the sun")
	flag.Float64Var(&o.SunY, "suny", o.SunY, "place of the sun")
	flag.Float64Var(&o.SunSize, "sun", o.SunSize, "size of the sun")
	flag.Parse()
	l, ok := looks[*name]
	if !ok {
		log.Fatalf("unknown look %q", *name)
	}
	o.Palette = l.palette
	o.Seed = uint64(*seed)

	canvas := func(c *genopts.Canvas) { c.Width, c.Height, c.Background = *plan, *plan, l.palette.Ground }
	colors := func(p *genopts.Palette) {
		p.BaseColor, p.AccentColor = l.base, l.accent
		p.BaseGlow, p.AccentGlow = l.palette.Glow > 0, l.palette.Glow > 0
		p.BaseGlowBlurRadius, p.AccentGlowBlurRadius, p.BaseGlowOpacity, p.AccentGlowOpacity = 0.06, 0.08, 0.6, 0.7
	}
	lattice := func(g *genopts.Lattice, b *genopts.BackgroundGrid) {
		g.Pitch = *pitch
		g.TraceStrokeWidth, g.TraceSpacing = 0.075**pitch, 0.12**pitch
		g.ComponentStrokeWidth = 0.09 * *pitch
		g.NodeRadius, g.TerminalStyle = 0.08**pitch, hexgrid.TerminalStyleSolid
		b.ShowBackgroundGrid, b.GridColor, b.GridStrokeWidth, b.GridScale = true, l.grid, 0.014, 1
	}
	var scene hexgrid.Scene
	var err error
	ctx := context.Background()
	switch *generator {
	case "district":
		g := district.DefaultOptions()
		canvas(&g.Canvas)
		colors(&g.Palette)
		lattice(&g.Lattice, &g.BackgroundGrid)
		g.BorderLines, g.DistrictCount, g.ParkWeight, g.Seed = 3, 14, 0, seed
		scene, err = district.GenerateScene(ctx, g)
	case "virus":
		g := virus.DefaultOptions()
		canvas(&g.Canvas)
		colors(&g.Palette)
		lattice(&g.Lattice, &g.BackgroundGrid)
		g.Subnets, g.MinDevices, g.MaxDevices, g.DeviceSpacing = 22, 15, 30, 0.12
		g.IoTReduction, g.Packets, g.SubnetLabels, g.OriginLabel, g.Heat = 1, false, false, "", false
		g.Steps, g.Seed = 45, seed
		scene, err = virus.GenerateScene(ctx, g)
	case "sigil":
		g := sigil.DefaultOptions()
		canvas(&g.Canvas)
		colors(&g.Palette)
		lattice(&g.Lattice, &g.BackgroundGrid)
		g.Seed = seed
		scene, err = sigil.GenerateScene(ctx, g)
	case "truchet":
		g := truchet.DefaultOptions()
		canvas(&g.Canvas)
		colors(&g.Palette)
		lattice(&g.Lattice, &g.BackgroundGrid)
		g.Seed = seed
		scene, err = truchet.GenerateScene(ctx, g)
	case "vault":
		g := vault.DefaultOptions()
		canvas(&g.Canvas)
		colors(&g.Palette)
		lattice(&g.Lattice, &g.BackgroundGrid)
		g.Seed = seed
		scene, err = vault.GenerateScene(ctx, g)
	default:
		log.Fatalf("unknown generator %q", *generator)
	}
	if err != nil {
		log.Fatal(err)
	}
	var svg string
	if *flat {
		svg, err = hexgrid.Render(scene)
	} else {
		svg, err = skyline.Render(scene, o)
	}
	if err != nil {
		log.Fatal(err)
	}
	fmt.Fprint(os.Stdout, svg)
}
