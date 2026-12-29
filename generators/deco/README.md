# Deco

The `deco` generator draws a wall of overlapping panels. Most panels are made of metal and have art deco designs. The others are lit displays, and the ones in the middle show one large image together.

![A wall whose displays show rings of light](examples/02-poster.svg)

```sh
hexgrid deco --seed 42 --background '#04050a' -o deco.svg
```

## What it draws

- **The panels** are hexagons that overlap like the scales of a fish, so you see only the upper part of each one. The seed picks four metal designs for each wall.
- **The displays** are the lit panels. Each one has a thin frame and shows something that a computer could show, such as a radar, a spectrum, or unreadable characters.
- **The image** is much larger than one panel. Every lit panel in the middle shows its part of it, as in a wall of screens. Farther out, fewer panels are lit, and a lit panel shows either a part of the image or a display of its own.

## The image

`--image` chooses what the panels show together:

- `signal`, the default, consists of rings around a bright core. The seed composes a few rings from bands, lines, and characters, and these repeat in other colors up to the edge of the canvas.
- `processor` is a processor whose buses run across the wall, with smaller chips along the way.
- `none` leaves out the image, so every lit panel has its own display.
- `auto` lets the seed choose one of these three.

| `--image signal` | `--image processor` | `--image none` |
| --- | --- | --- |
| ![Rings](examples/02-poster.svg) | ![A processor](examples/03-processor.svg) | ![Separate displays](examples/04-no-image.svg) |

## The metal

`--metal-pattern` chooses which panels have the same art deco design:

| `--metal-pattern random` | `--metal-pattern rows` | `--metal-pattern rings` |
| --- | --- | --- |
| ![Random designs](examples/02-poster.svg) | ![Rows](examples/12-rows.svg) | ![Rings](examples/13-rings.svg) |

## Options to try first

- **`--lit`** sets how many panels are displays. With an image, the panels in the middle are always lit, so this changes the rest of the wall. A panel at the edge of the canvas stays dark if less than 40% of its screen is visible. Above `--lit 0.6`, this limit falls, and with `--lit 1` every panel is lit.
- **`--image-share`** sets how many of the displays far from the middle continue the image. At 0, the image ends near the middle. With `--lit 1 --image-share 1`, it fills the whole wall.
- **`--position`** moves the middle of the image to one side or corner, such as `top` or `bottom-left`.
- **`--scale`** sets how large the panels are. At 2, everything is twice as large, so fewer panels fit on the canvas.
- **`--metal-pattern`** arranges the art deco designs. By default, each metal panel has a random one. With `rows`, `columns`, `chevrons`, or `rings`, the panels of a group share a design, and neighboring groups have different ones. The rings surround the middle of the image. They are diamonds, or hexagons with `--orientation flat`. With `uniform`, the whole wall has one design.
- **`--metal`** sets how strongly the metal stands out from the background.
- **`--orientation flat`** gives the panels flat tops.

The base color is the color of the metal. The displays have four colors, which you set with `--accent-color`, `--second-color`, `--third-color`, and `--fourth-color`.

See the [`hexgrid deco` reference](../../cmd/hexgrid/README.md#hexgrid-deco) for every flag. The [examples](examples/README.md) show the commands for several pictures. The [editor](../../cmd/hexgrid/README.md#editor) cannot open these pictures, because their lines do not follow the grid.

## Light

A wall looks best as a lit screen. The generator records how bright each part of the picture is, and `--light-output` writes this to a second SVG:

```sh
hexgrid deco --seed 5 -W 12 -H 18 --background '#04050a' -o deco.svg --light-output light.svg
hexgrid screen deco.svg light.svg -o deco.jpg
```

The [`hexgrid screen`](../../cmd/hexgrid/README.md#hexgrid-screen) subcommand combines the two images into a picture in which the displays glow. The Deco page of `hexgrid serve` shows this picture if you choose Screen above the preview.

To make the displays look like real screens in a metal wall, add `--tube-area screens --glass-area screens` to `hexgrid screen`. The color separation, the scan lines, and the reflections then apply to each display on its own, and the metal stays sharp.

These flags set how bright the parts are, from 0 for no light to 1 for fully lit:

| Flag | Default | Parts |
| --- | --- | --- |
| `--metal-light` | `0.35` | The metal of the panels. |
| `--display-light` | `0.95` | The displays. |
| `--tile-light` | `0.3` | The background tiles. Only the `shield` and `holo` tiles give off light. |

The light does not affect the normal image, but the metadata records these settings if you change them. If all three are 0, the defaults apply.

From Go, pass the scene that `deco.GenerateScene` returns to `hexgrid.RenderLight`.

## Use the package from Go

```go
options := deco.DefaultOptions()
options.Background = "#04050a"
options.Image = deco.ImageProcessor
options.Seed = new(int64(42))

svg, err := deco.Generate(options)
```

`Generate` returns the SVG document as a string. Start from `DefaultOptions` and change only the fields that you need. [`options.go`](options.go) documents every field.
