# Void

The `void` generator draws a circuit board whose traces come in from all edges of the canvas. In one area, the board stops. That area holds an eclipse, a rift, or nothing at all.

![An eclipse with two breaches](examples/02-breaches.svg)

```sh
hexgrid void --seed 42 -o void.svg
```

## What it draws

- **The board** consists of pads and the traces that connect them to the edges of the canvas. Traces that go the same way run side by side in a bundle, and the bundle gets thinner each time a trace leaves it.
- **The void** is the area that the board leaves free. `--kind` chooses what is in it:
  - `eclipse`, the default, is a dark disc with a crescent of fine arcs around it. The crescent is widest on the side from which the light comes.
  - `rift` is a long tear between two bundles of traces. Torn connections hang from both sides into the opening.
  - `nothing` leaves the area empty.
  - `auto` lets the seed choose.
- **The light** of the void falls on the traces around it, so they have the accent color instead of the base color. `--spill` sets how far the light reaches.

`--position` moves the void to one side of the canvas, and `--size` sets how large it is. A rift always runs across most of the canvas, so the size sets how wide it opens.

## Breaches

Usually, nothing touches the eclipse. With `--breaches`, some bundles have reached it. Their traces turn and run around the disc, and the color of the eclipse spreads outward along the bundles:

```sh
hexgrid void --seed 1 --breaches 2 -o breaches.svg
```

## Power failure

With `--drain`, the traces lose their power on the way to the void. They turn to the accent color, go dark, and stay faintly visible. The value is about how far from the void this happens, in steps of the lattice:

```sh
hexgrid void --seed 1 --breaches 2 --drain 20 -o drain.svg
```

![Traces that lose their power around an eclipse](examples/09-drain.svg)

The bundles of a breach keep their power, so the eclipse seems to feed on the board through them. `--spill` has no effect on a picture with `--drain`.

## Nothing

If the void is empty, only the ends of the traces show where it is. `--shape` chooses a rectangle, a square, a circle, a hexagon, or a triangle. `--ending` chooses how the traces end:

- With `stop`, the default, they end at a row of pads around the shape.
- With `cut`, the board runs through the area, and the generator then erases everything inside the shape.

| `--ending stop` | `--ending cut` |
| --- | --- |
| ![Traces that stop](examples/04-traces-stop.svg) | ![Traces that are cut off](examples/05-traces-cut-off.svg) |

See the [`hexgrid void` reference](../../cmd/hexgrid/README.md#hexgrid-void) for every flag. The [examples](examples/README.md) show the commands for several pictures. The [editor](../../cmd/hexgrid/README.md#editor) cannot open these pictures. It holds only traces that run from cell to cell in the color of their layer. The traces of a void change color along the way, a shape can cut them off between two cells, and the arcs of an eclipse do not follow the grid.

## Light

The generator also records how bright each part of the picture is. The normal image does not show this, but `--light-output` writes it to a second SVG, in the same place on a black canvas:

```sh
hexgrid void --seed 1 --background '#07070b' -o void.svg --light-output light.svg
hexgrid screen void.svg light.svg -o void.jpg
```

The [`hexgrid screen`](../../cmd/hexgrid/README.md#hexgrid-screen) subcommand combines the two images into a picture of a lit screen. The Void page of `hexgrid serve` shows this picture if you choose Screen above the preview.

These flags set how bright the parts are, from 0 for no light to 1 for fully lit:

| Flag | Default | Parts |
| --- | --- | --- |
| `--trace-light` | `0.6` | The traces of the board. |
| `--pad-light` | `0.8` | The pads of the board. |
| `--object-light` | `0.8` | The eclipse or the rift. |
| `--tile-light` | `0.35` | The background tiles, which are darker away from the void. Only the `shield` and `holo` tiles give off light. |

The light does not affect the normal image, but the metadata records these settings if you change them. If all four are 0, the defaults apply.

From Go, pass the scene that `void.GenerateScene` returns to `hexgrid.RenderLight`.

## Use the package from Go

```go
options := void.DefaultOptions()
options.Background = "#07070b"
options.AccentGlow = true
options.Breaches = 2
options.Seed = new(int64(42))

svg, err := void.Generate(options)
```

`Generate` returns the SVG document as a string. Start from `DefaultOptions` and change only the fields that you need. [`options.go`](options.go) documents every field.
