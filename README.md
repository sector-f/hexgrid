# hexgrid

hexgrid draws artwork on a hexagonal grid and saves it as SVG files. It has twenty-six *generators*, each of which makes a different kind of picture from random choices, and an editor in which you can draw a picture by hand. The `hexgrid` program runs the generators from the command line or from a web page in your browser, and the Go packages in this repository let your own programs do the same.

Click a picture to read about its generator:

| | |
| --- | --- |
| [![Circuit](cmd/hexgrid/internal/servecmd/web/images/circuit.svg)](generators/circuit/README.md)<br>[**Circuit**](generators/circuit/README.md) draws a circuit board. | [![PCB](cmd/hexgrid/internal/servecmd/web/images/pcb.svg)](generators/pcb/README.md)<br>[**PCB**](generators/pcb/README.md) draws a circuit board with power feeds. |
| [![Motherboard](cmd/hexgrid/internal/servecmd/web/images/motherboard.svg)](generators/motherboard/README.md)<br>[**Motherboard**](generators/motherboard/README.md) draws a circuit board whose components cover the whole board. | [![District](cmd/hexgrid/internal/servecmd/web/images/district.svg)](generators/district/README.md)<br>[**District**](generators/district/README.md) draws a map of a city. |
| [![Truchet](cmd/hexgrid/internal/servecmd/web/images/truchet.svg)](generators/truchet/README.md)<br>[**Truchet**](generators/truchet/README.md) draws winding curves and loops. | [![Drainage](cmd/hexgrid/internal/servecmd/web/images/drainage.svg)](generators/drainage/README.md)<br>[**Drainage**](generators/drainage/README.md) draws a network of streams. |
| [![Dendrite](cmd/hexgrid/internal/servecmd/web/images/dendrite.svg)](generators/dendrite/README.md)<br>[**Dendrite**](generators/dendrite/README.md) grows branching trees, such as lightning or roots. | [![Vault](cmd/hexgrid/internal/servecmd/web/images/vault.svg)](generators/vault/README.md)<br>[**Vault**](generators/vault/README.md) draws mazes inside concentric walls. |
| [![Sigil](cmd/hexgrid/internal/servecmd/web/images/sigil.svg)](generators/sigil/README.md)<br>[**Sigil**](generators/sigil/README.md) draws a symmetric emblem. | [![Hive](cmd/hexgrid/internal/servecmd/web/images/hive.svg)](generators/hive/README.md)<br>[**Hive**](generators/hive/README.md) draws clusters of honeycomb. |
| [![Contour](cmd/hexgrid/internal/servecmd/web/images/contour.svg)](generators/contour/README.md)<br>[**Contour**](generators/contour/README.md) draws a topographic map. | [![Landscape](cmd/hexgrid/internal/servecmd/web/images/landscape.svg)](generators/landscape/README.md)<br>[**Landscape**](generators/landscape/README.md) draws a landscape as a halftone. |
| [![Fault](cmd/hexgrid/internal/servecmd/web/images/fault.svg)](generators/fault/README.md)<br>[**Fault**](generators/fault/README.md) draws cracks that break a regular pattern. | [![Rupture](cmd/hexgrid/internal/servecmd/web/images/rupture.svg)](generators/rupture/README.md)<br>[**Rupture**](generators/rupture/README.md) draws calm lines that something breaks through. |
| [![Pulse](cmd/hexgrid/internal/servecmd/web/images/pulse.svg)](generators/pulse/README.md)<br>[**Pulse**](generators/pulse/README.md) draws colliding ripples. | [![Virus](cmd/hexgrid/internal/servecmd/web/images/virus.svg)](generators/virus/README.md)<br>[**Virus**](generators/virus/README.md) draws a virus that spreads through a network. |
| [![City](cmd/hexgrid/internal/servecmd/web/images/city.svg)](generators/city/README.md)<br>[**City**](generators/city/README.md) draws an isometric city. | [![Console](cmd/hexgrid/internal/servecmd/web/images/console.svg)](generators/console/README.md)<br>[**Console**](generators/console/README.md) draws the control panels of an unknown machine. |
| [![Stack](cmd/hexgrid/internal/servecmd/web/images/stack.svg)](generators/stack/README.md)<br>[**Stack**](generators/stack/README.md) draws an exploded view of a machine. | [![Breakout](cmd/hexgrid/internal/servecmd/web/images/breakout.svg)](generators/breakout/README.md)<br>[**Breakout**](generators/breakout/README.md) draws a circuit board whose traces branch out from a few chips. |
| [![Core](cmd/hexgrid/internal/servecmd/web/images/core.svg)](generators/core/README.md)<br>[**Core**](generators/core/README.md) draws a processor core inside a tangle of wires. | [![Serpent](cmd/hexgrid/internal/servecmd/web/images/serpent.svg)](generators/serpent/README.md)<br>[**Serpent**](generators/serpent/README.md) draws a dragon that flies through clouds. |
| [![Kowloon](cmd/hexgrid/internal/servecmd/web/images/kowloon.svg)](generators/kowloon/README.md)<br>[**Kowloon**](generators/kowloon/README.md) draws a crowded neighborhood under neon signs. | [![Containment](cmd/hexgrid/internal/servecmd/web/images/containment.svg)](generators/containment/README.md)<br>[**Containment**](generators/containment/README.md) draws a machine that holds something without touching it. |
| [![Collision](cmd/hexgrid/internal/servecmd/web/images/collision.svg)](generators/collision/README.md)<br>[**Collision**](generators/collision/README.md) draws a particle collision inside a detector. | [![Void](cmd/hexgrid/internal/servecmd/web/images/void.svg)](generators/void/README.md)<br>[**Void**](generators/void/README.md) draws a circuit board around an empty area. |
| [![Deco](cmd/hexgrid/internal/servecmd/web/images/deco.svg)](generators/deco/README.md)<br>[**Deco**](generators/deco/README.md) draws a wall of art deco panels and lit displays. | |

## Requirements

You need Go 1.26 or later to build the program.

Some images contain text labels. The circuit generator draws labels when you pass `--show-labels`, the virus generator draws them by default, and the editor draws the labels that you add. To size the labels, the program runs `fc-match` from [Fontconfig](https://www.freedesktop.org/wiki/Software/fontconfig/), and it reports an error if `fc-match` is missing. Most Linux distributions install Fontconfig by default, and Homebrew provides it on macOS as the `fontconfig` package. Every image without labels works without Fontconfig.

The [`hexgrid screen`](cmd/hexgrid/README.md#hexgrid-screen) subcommand also needs `rsvg-convert`, which is part of [librsvg](https://gitlab.gnome.org/GNOME/librsvg).

## Get started

Build the program from the root of the repository:

```sh
go build -o hexgrid ./cmd/hexgrid
```

The easiest way to explore the generators is the web interface. Start it with the following command, and then open http://127.0.0.1:8080 in your browser:

```sh
./hexgrid serve
```

The first page lists every generator. When you open the page of a generator, it shows examples. Click an example to load it, change its settings, and then click Export to save it as an SVG, a PNG, or a JPG. For eleven of the generators, the page can also show the design as a photo of a lit screen behind glass:

![A design on the Breakout page as a lit screen](docs/images/web-screen.jpg)

The [guide to the web interface](docs/web-interface.md) explains these steps and shows a picture of each one.

To write an SVG file from the command line instead, run the generator's subcommand:

```sh
./hexgrid pcb --seed 42 -o board.svg
```

Every option on a web page is also a command-line flag. Run `./hexgrid help pcb` to list the flags of the PCB generator with their defaults, and replace `pcb` with the name of any other generator. To turn off a flag that is on by default, pass it with `=false`, as in `--traces=false`. The [`hexgrid` command reference](cmd/hexgrid/README.md) describes every flag of every generator.

## What every generator has in common

The generators draw very different pictures, but they build all of them from the same few parts and share many options. This section explains those parts and options once, and each generator's README explains only what is particular to that generator.

### Components, traces, and terminal pads

Every picture sits on a grid of hexagonal cells, and every generator draws with three elements:

- A **component** is a hexagon centered on one cell. It has one, two, or three concentric outlines, or it is a filled hexagon. Depending on the generator, a component can stand for a part on a circuit board, a building, the junction of two streams, or a single dot of a halftone.
- A **trace** is a line that runs from cell to cell. A trace can run only along the three directions of the grid, so every turn in a trace is a turn of 60 or 120 degrees. A generator often draws a trace as a *bundle* of two or three parallel lines.
- A **terminal pad** is the small hollow circle at the end of a trace that does not end at a component. `--terminal-style` changes the pads to solid dots with `solid`, or leaves them out with `none`. A hollow pad whose radius is at most half the trace stroke width has no room for a hole, so it looks solid.

### Size and pitch

The generators measure every length in inches. Most canvases are 10 inches wide and 8 inches high by default, and `-W` and `-H` change the width and the height.

The **pitch** is the distance between the centers of neighboring cells, and `--pitch` sets it. In most generators, the pitch sets the scale of the whole design, because the generator sizes its components in proportion to the pitch. A smaller pitch therefore fits more, finer detail onto the same canvas.

`--scale` enlarges the whole design without enlarging the canvas. At `--scale 2`, the generator makes the design that it would make for a canvas of half the width and height, and then doubles every length in it, so the image has fewer and larger parts. Because the enlargement comes last, `--scale` also multiplies the sizes that you set with other flags: `--pitch 0.25 --scale 2` puts the cells 0.5 inch apart. Only the canvas size, `--top-width`, and `--bottom-width` are final sizes.

`--line-weight` multiplies the widths of the lines and the size of the terminal pads, and it leaves the layout as it is. If the weight that you ask for would make parallel traces merge, the generator uses the heaviest weight that keeps them apart, and it tells you so.

The widths of the lines do not change with the pitch. If you make the pitch much smaller, the bundles of parallel lines can become too wide for the smaller components, and the generator then reports an error. To avoid the error, reduce `--trace-spacing`, `--trace-stroke-width`, `--component-stroke-width`, and `--node-radius` in proportion to the pitch.

Wide traces can suit a large print. The truchet, vault, sigil, and dendrite generators allow single lines that are more than 40% as wide as the pitch, if `--node-radius` is at most half of `--trace-stroke-width`, or if `--terminal-style` is `none`. With larger pads, `--node-radius` and `--trace-stroke-width` together must be less than a quarter of the pitch. That limit applies to pads of every size in the district, drainage, fault, and pulse generators, and without pads, it applies to `--trace-stroke-width` alone.

The circuit generator and the landscape generator handle size differently, and their READMEs explain how.

### Colors and glow

Most generators draw with two colors. The **base color** draws most of the design, and the **accent color** highlights one feature of it, such as the power feeds of a circuit board or the main stem of a river. Each generator's README says what its accent color highlights. `--base-color` and `--accent-color` set the two colors, and `--background` fills the canvas, which is transparent by default.

A color can be a hex color, such as `#3df2ff` or `#fff`, or a CSS color name, such as `teal`.

`--base-glow` and `--accent-glow` add a neon glow to the parts in each color. Glow looks best on a dark background.

`--base-glow-style` and `--accent-glow-style` change how each glow looks:

- `soft`, the default, draws the lines in their own color, with a blur behind them.
- `laser` draws each line as a white core with a glowing edge in the line's color.
- `crisp` is `laser` without the blur.

A style has an effect only if its glow is on, and many generators turn on just one of the two glows by default. The white cores of `laser` and `crisp` need a dark background.

Many generators can also draw the cells of the grid faintly behind the design. Pass `--show-background-grid` to turn the grid on, and use `--grid-color` to change its color. `--grid-scale` sets the size of the hexagons, from separate small hexagons to a continuous honeycomb at 1.

Every generator except the landscape generator can fill the background with tiles. `--background-tiles mosaic` fills each cell of the grid with a random shade of `--tile-color`, which is a dark gray by default. `--tile-variation` sets how much the shades differ, and `--tile-scale` sets the size of the tiles. Below 1, the background shows through the gaps between them. A pure black tile color has no lighter shades, so use a dark gray instead. For a light mosaic, choose a light color and a small variation, such as `--background "#d8d2c4" --tile-color "#efe9dc" --tile-variation 0.08`.

Three other kinds of tiles show the parts of the design, such as the subnets of a network, the land that drains into each river, or the neighborhoods of a city. The README of each generator says what its tiles show. `--background-tiles` also accepts:

- `regions`, a mosaic in which each part leans toward its own color.
- `shield`, which gives each part a glowing border that fades inward.
- `holo`, which adds scan lines to the borders. `--tile-damage`, from 0 to 1, breaks some of its tiles. They come in clusters and are dark, faint, or stuck on bright.

`shield` and `holo` take their colors from the design, so they ignore `--tile-color`, `--tile-variation`, and `--tile-scale`. `--tile-opacity` sets how strong they are. The default, 0.6, keeps them behind the design. Lower it if they still distract from the lines, or raise it to 1 for a bold background. The `laser` glow with a small blur radius, such as 0.011, also makes the lines stand out from the tiles, as in this [example](generators/virus/examples/README.md#tight-glow-over-faint-tiles).

### Seeds

Each generator makes its choices with random numbers, and the *seed* is the number that starts the random sequence. The generator picks a new seed for every image unless you pass `--seed`. The same seed, the same options, and the same version of the program always produce the same image.

If you keep the seed fixed, the design stays the same while you change the colors or the glow. A change to an option that decides what the generator places, such as a count, can produce a completely different design.

Every SVG that a generator writes records its seed and options. To find them, open the SVG in a text editor and look for the `<metadata id="hexgrid-generation">` element near the top. Its contents are JSON, with each quotation mark written as `&#34;`.

### Counts are targets

When you ask for a number of things, such as connections, clusters, or vaults, the generator treats the number as a target. It skips anything that does not fit, so an image can contain fewer things than you asked for.

### Orientation

By default, each hexagon has a point at the top. Pass `--orientation flat` to give each hexagon a flat side at the top instead. The grid then has vertical lines instead of horizontal ones, so the straight runs of the design turn by 90 degrees. The PCB, motherboard, and console generators support only the default orientation. The city, kowloon, and stack generators support only the flat one, and they use it by default.

### Shaped canvas

`--top-width` and `--bottom-width` narrow the top or the bottom of the design, so that the design fills a trapezoid instead of a rectangle, such as the back panel of a jacket. Each flag sets the width of one edge in inches. The generator places everything inside the trapezoid, and the image fills only the trapezoid with the background color.

### Frame and wear

`--frame` puts the design into a border with text:

- `schematic` looks like a technical drawing. It has a border with grid references, rulers, and a title block.
- `hud` looks like the display of a machine. It has corner brackets and a few lines of text.

The design shrinks to fit inside the frame, and the canvas keeps its size. The frame does not change the design, so you can add one to a seed that you like. A frame needs straight sides, so it does not work together with `--top-width` or `--bottom-width`.

The text describes the design, such as the number of hosts in a network or of peaks on a map. `hexgrid help` and the name of a generator list the labels that its frames have. `--frame-title` and `--frame-subtitle` replace the title and the subtitle. `--frame-label NAME=TEXT` replaces any other label, and you can repeat it. An empty text hides the label, as in `--frame-label STEP=`, and a new name adds one, as in `--frame-label 'DRAWN BY=Me'`. The block of hexagons in the corner is a pattern that belongs to the seed.

`--wear`, from 0 to 1, makes the image look like an old print. It removes chips, scratches, and creases from the design and the frame, so that the background shows through. It works with and without a frame.

| `--frame schematic` | `--frame hud` | `--frame schematic --wear 0.3` |
| --- | --- | --- |
| ![Four vaults in a schematic frame](generators/vault/examples/14-schematic.svg) | ![A city plan in a HUD frame](generators/district/examples/13-hud.svg) | ![A worn topographic map](generators/contour/examples/18-worn-map.svg) |

The commands for these images are in the example scripts of the [vault](generators/vault/examples/generate.sh), [district](generators/district/examples/generate.sh), and [contour](generators/contour/examples/generate.sh) generators.

## Print an image

An SVG file is a vector image, so you can scale it to any size without losing sharpness. Each SVG declares its size at 96 pixels per inch, so a 10-inch canvas opens 960 pixels wide. To make a PNG with an exact number of pixels or at print resolution, open the design in the web interface and choose **Export > Picture**. You can also export the SVG with a vector editor such as [Inkscape](https://inkscape.org/):

```sh
inkscape image.svg --export-type=png --export-dpi=300
```

Keep these points in mind when you prepare an image for a physical print:

- **Thicken the lines.** The default lines are thin, because they suit a screen. Many printers, especially fabric printers, need lines and gaps of at least about 0.5 mm (0.02 inch). To thicken the lines without crowding the design, use `--scale`, which also widens the gaps. `--line-weight` thickens the lines further but narrows the gaps. Check the limits of your printer before you order.
- **Consider the glow.** The glow is a soft blur. Some printers, such as DTF printers, print a blur as a coarse halftone or cut it off, so consider turning the glow off for those printers. The `crisp` glow style keeps the look of a glow without any blur.
- **Convert the labels to paths.** The SVG names the font of its labels, but it does not contain the font. A computer that lacks the font shows the labels in a different one. Before you send a labeled image to a printer, open it in Inkscape and convert the text to paths with **Path > Object to Path**.

## Edit an image by hand

The web interface also has an editor, which you open from the first page of `hexgrid serve`. In the editor, you place components on the grid, connect them with traces, add labels, and stack several colored layers. To start from a generated image, click **Open in editor** on the generator's page, or open a saved SVG with the editor's Open button. The [editor section of the command reference](cmd/hexgrid/README.md#editor) describes the tools.

## Use the Go packages

Each generator is a Go package in [`generators/`](generators). Every generator package has a `DefaultOptions` function and a `Generate` function, which returns the SVG as a string:

```go
options := pcb.DefaultOptions()
options.AccentGlow = true
options.Seed = new(int64(42))

svg, _, _, err := pcb.Generate(options)
```

The fields of a generator's `Options` type have the names of its command-line flags, written in Go style. For example, `--accent-glow` sets `AccentGlow`. Each generator's README shows a short example, and its `options.go` documents every field.

Two more functions are useful when you build on a generator:

- `GenerateScene` returns the design as a `hexgrid.Scene` instead of an SVG. You can add your own components and traces to the scene before you render it with `hexgrid.Render`.
- `OptionsFromMetadata` recovers the options and the seed of an SVG, after `hexgrid.ReadGenerationMetadata` reads the record from the file. You can then generate the same image again, or a variation of it.

### Draw a scene in code

The root package, `github.com/sector-f/hexgrid`, renders scenes that you build yourself. A `Scene` holds one or more `Layer` values, and each layer holds components, traces, and labels in one color.

Cells are identified by *axial coordinates*, a pair of integers `(Q, R)`. The cell `(0, 0)` lies at the center of the canvas. With pointy hexagons, increasing `Q` moves one cell east, and increasing `R` moves one cell southeast. A trace lists the cells where it starts and turns, and each straight segment between two of those cells must run along one of the three directions of the grid. A segment can therefore change only `Q`, only `R`, or both by opposite amounts.

This program draws two components and connects them with a bundle of two traces:

```go
package main

import (
	"log"
	"os"

	"github.com/sector-f/hexgrid"
)

func main() {
	options := hexgrid.DefaultOptions()
	options.Width = 8
	options.Height = 6
	options.Color = "#396cf8"

	base := hexgrid.Layer{
		Name: "base",
		Components: []hexgrid.GridComponent{
			{Position: hexgrid.GridPosition{Q: -2, R: 0}, Style: hexgrid.ComponentStyleSingle},
			{Position: hexgrid.GridPosition{Q: 2, R: 2}, Style: hexgrid.ComponentStyleTriple},
		},
		Traces: []hexgrid.GridTrace{{
			Start:        hexgrid.GridPosition{Q: -2, R: 0},
			Path:         []hexgrid.GridPosition{{Q: 2, R: 0}, {Q: 2, R: 2}},
			Lines:        2,
			HideTerminal: true,
		}},
	}

	svg, err := hexgrid.Render(hexgrid.Scene{Options: options, Layers: []hexgrid.Layer{base}})
	if err != nil {
		log.Fatal(err)
	}
	if err := os.WriteFile("scene.svg", []byte(svg), 0o644); err != nil {
		log.Fatal(err)
	}
}
```

The trace starts at the first component, runs east to `(2, 0)`, turns, and runs southeast to the second component. `HideTerminal` ends the trace at the second component's outline instead of at a terminal pad inside it. The documentation of the package, which `go doc -all github.com/sector-f/hexgrid` prints, explains the rest of the rules, such as how traces that share a side of a component form one bundle. To draw lines and hexagons that do not follow the grid, such as arcs, add them to the `FreeTraces` and `FreeComponents` of a layer. The color of a free trace can change along the way if you set its `Stops`. The [`geometry`](geometry) package draws lower-level shapes at positions in inches instead of grid cells.

### Render the light of a scene

`hexgrid.RenderLight` returns a second SVG of the same scene, which shows only the light that its parts give off, on black. The [`screen`](screen) package combines it with the SVG from `hexgrid.Render` to make a picture of the design as a lit screen behind glass. Its `Render` function takes images, so first convert both SVGs to pixels. If you want the background to give off light, the function also needs a picture of the design without its background. The [`hexgrid screen`](cmd/hexgrid/README.md#hexgrid-screen) subcommand does both steps.

The `Dimming` field of a component, a trace, or a region sets how much of its light it lacks, from 0 for a fully lit part to 1 for a dark one. It has no effect on `hexgrid.Render`. Only the `console`, `district`, `city`, `kowloon`, `breakout`, `stack`, `core`, `rupture`, `containment`, `collision`, `void`, and `deco` generators set it. The parts of the other generators are all fully lit.

The `Screens` field of a scene holds the outlines of the parts that show screens, such as the displays of a console. `hexgrid.RenderLight` records them in its SVG, and `geometry.ReadScreenMap` reads them. If you pass the result to the `screen` package, it can apply the effects of the tube and the glass to each of these screens. Only the `console` and `deco` generators set this field.

## Work on the repository

Run `go test ./...` to run the tests. Some tests measure label text, so they need Fontconfig and the DejaVu Sans Mono font.

The repository commits the images that its READMEs show. Each `examples/generate.sh` script regenerates the examples of one generator, and `make images` regenerates every committed SVG, including the pictures at the top of this README. The CI checks fail if a committed image differs from the image that its script produces, so run `make images` and commit the result after you change a generator's output. Then run `make example-pictures`, which needs `rsvg-convert`, to update the small pictures of the examples in the web interface. CI does not check those pictures.
