# Core generator

![A processor core in a tangle of wires](../../cmd/hexgrid/internal/servecmd/web/images/core.svg)

The core generator draws a processor core with a dense pattern inside it. Wires leave the pins around the core, run around it in rings, and turn outward again. The result is either an emblem in the middle of the canvas or a page that the wires cover from edge to edge.

This README assumes that you know the terms that the [repository README](../../README.md#what-every-generator-has-in-common) introduces, such as *component*, *trace*, *pitch*, and *accent color*.

## Make an image

Run `hexgrid serve` and open the Core page to change the options and see the result immediately. To write an SVG file from the command line, run the following command:

```sh
hexgrid core --seed 42 -o core.svg
```

## How the generator builds the picture

1. The seed chooses a layout, a shape, and a size. An emblem is as large as the canvas allows, and all its wires end at pads that form a larger shape around the core. On a page, the core can be anywhere, new wires start farther out, and the wires run off the edges.
2. The generator puts pins around the core. All rings around the core have the same shape as its outline, but they are larger.
3. It routes the wires in stages. In each stage, a wire goes straight outward, follows a ring for a while, and goes outward again to its place on the next stage. Two wires can cross, but they never run on top of each other. If there is no room for all the wires, the generator tries again with shorter ways around the core.
4. It fills the core with a pattern. Some patterns, such as the halftone, show random hills: the lowest areas are dark, higher ones have the base color, and the peaks have the accent color. The other patterns follow the outline of the core.

In an emblem, the wiring can repeat two, three, or six times around the core, and the patterns that show hills repeat with it.

## Shapes and patterns

| Shape | Description |
| --- | --- |
| `hexagon` | One hexagon. |
| `triangle` | A triangle with cut corners. |
| `bar` | A long hexagon. |
| `diamond` | A diamond with two cut corners. |
| `row` | Two or three hexagons in a row. |
| `triad` | Three hexagons around a point. |
| `flower` | One hexagon with six others around it. |
| `split` | A hexagon that gaps divide into three or six parts. |

| Pattern | Description |
| --- | --- |
| `halftone` | Dots that are larger where the hills are higher. |
| `honeycomb` | Outlined cells, which are filled on the hills. |
| `parts` | Larger components, which are double or filled on the hills. |
| `rings` | Rings of dots that follow the outline. |
| `sectors` | Areas with stripes, one along each side. |
| `nested` | Lines and rows of dots inside each other, with a bright center. |
| `meters` | Rows of dots that are filled to different levels. |

If a core has several parts, each of them can have its own pattern.

## Options to try first

| Flag | Default | Effect |
| --- | --- | --- |
| `--layout` | `auto` | Chooses between `emblem` and `page`. |
| `--shape`, `--fill` | `auto` | Choose the shape of the core and the pattern inside it. |
| `--tangle` | `0.5` | Sets how far the wires run around the core, from 0 to 1. |
| `--symmetry` | `0` | Sets how often the wiring repeats: 1, 2, 3, or 6. With 0, the seed chooses. |
| `--min-wire-spacing`, `--max-wire-spacing` | `2`, `4` | Set the range of the distance between the pins. Smaller distances give more wires. |
| `--min-core-size`, `--max-core-size` | `0.28`, `0.48` | Set the range of the size of the core, as a share of the emblem or of the shorter side of a page. |

A few combinations are worth knowing:

- For a back patch or a T-shirt, use `--layout emblem` with `--scale 1.8`, so that the lines are thick enough to print.
- For a poster or a wallpaper, use `--layout page`, which fills a canvas of any proportions.
- For a strict seal, use `--layout emblem --shape hexagon --symmetry 6`.

The [`hexgrid core` reference](../../cmd/hexgrid/README.md#hexgrid-core) lists every flag, and the [examples](examples/README.md) show the commands for several cores.

## Light

The core also records how bright each of its parts is. The normal image does not show this, but `--light-output` writes it to a second SVG, in the same place on a black canvas:

```sh
hexgrid core --seed 5 --background '#0b0b16' --background-tiles holo -o core.svg --light-output light.svg
```

The [`hexgrid screen`](../../cmd/hexgrid/README.md#hexgrid-screen) subcommand combines the two images into a picture of a lit screen. The Core page of `hexgrid serve` shows this picture if you choose Screen above the preview, and it shows the light alone if you also turn on *Preview only the light*. Every wire, every part of the core, and every cell in it has its own brightness, and a few wires are almost dark. The seed chooses these differences.

These flags set how bright the parts are, from 0 for no light to 1 for fully lit:

| Flag | Default | Parts |
| --- | --- | --- |
| `--signal-light` | `1` | The wires that carry a signal, with their pads. |
| `--wire-light` | `0.3` | The other wires. |
| `--pad-light` | `0.5` | The pins and pads of the other wires. |
| `--hot-light` | `0.7` | The parts of the core in the accent color. |
| `--warm-light` | `0.45` | The parts of the core in the base color. |
| `--cold-light` | `0.15` | The parts of the core in the darker shade. |
| `--edge-light` | `0.6` | The line around the core, which some cores do not have, and the rim of an emblem. |
| `--tile-light` | `0.35` | The background tiles, which are darker behind the wires. Only the `shield` and `holo` tiles give off light. |

The light does not affect the normal image, but the metadata records these settings if you change them. If all eight are 0, the defaults apply.

From Go, pass the scene that `core.GenerateScene` returns to `hexgrid.RenderLight`.

## Use the package from Go

```go
options := core.DefaultOptions()
options.Background = "#0b0b16"
options.AccentGlow = true
options.Layout = core.LayoutPage
options.Seed = new(int64(42))

svg, err := core.Generate(options)
```

`Generate` returns the SVG document as a string. Start from `DefaultOptions` and change only the fields that you need. [`options.go`](options.go) documents every field.
