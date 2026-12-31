# Void

The `void` generator draws a circuit board whose traces come in from the edges of the canvas. In one area, the board stops. That area is the void. It holds an eclipse, a rift, or nothing at all.

![An eclipse with two breaches](examples/02-breaches.svg)

```sh
hexgrid void --seed 42 -o void.svg
```

## What it draws

- **The board** consists of pads and the traces that connect them to the edges of the canvas. Traces that go the same way run side by side in a bundle, and the bundle gets thinner each time a trace leaves it.
- **The void** is the area that the board leaves free. `--kind` chooses what is in it:
  - `eclipse`, the default, is a dark disc with a crescent of fine arcs around it. The crescent is widest on the side from which the light comes.
  - `rift` is a long tear between two bundles of traces. Torn connections hang from both sides into the opening.
  - `nothing` leaves the area empty, so that only its shape shows.
  - `auto` lets the seed choose one of these three.
  - `full` draws a board without a void.
- **The light** of the void falls on the traces around it, so they have the accent color instead of the base color. `--spill` sets how far the light reaches.

`--position` moves the void to one side of the canvas, and `--size` sets how large it is. A rift always runs across most of the canvas, so the size sets how wide it opens.

## Direction

By default, the traces come from all edges and end around the void. With `--from`, they come from one edge, such as `top`, or from one corner, such as `top-left`, and run across the canvas:

```sh
hexgrid void --seed 1 -W 12 -H 18 --orientation flat --from top --kind nothing --shape circle -o top.svg
```

The generator then draws the board as if there were no void, and the void breaks the traces in its way. A pad stands at each place where the void breaks a trace. If the traces are close together, their pads are smaller.

Few of these traces reach the far part of the canvas, so other traces come in from the sides there. `--sides=false` leaves them out.

Traces are straight only if they are parallel to a direction of the lattice. Use `--orientation flat` for traces from the top or the bottom, and `--orientation pointy`, the default, for traces from the left or the right. With the other orientation, they zigzag.

## Traces from the void

With `--from void`, the traces start at the void and spread over the canvas:

```sh
hexgrid void --seed 1 --from void --position center --max-bundle 8 --spill 18 -o from-void.svg
```

There is not enough room around the void for a trace to every pad. The other pads connect to a trace nearby, and a small dot marks the junction. `--fill` sets how many of them there are, from 0 to 1. With the same seed, a higher value only adds traces.

| `--fill 1` | `--fill 0.3` |
| --- | --- |
| ![A full board around an eclipse](examples/13-from-void.svg) | ![A sparse board around a hexagon](examples/14-from-void-sparse.svg) |

The traces start at the outermost ring of an eclipse, at the torn lines of a rift, or at the edge of an empty shape. If the shape has corners, a trace starts at each corner inside the canvas. With `--max-bundle 8` or less, more bundles have room side by side, so the edge of an empty shape is easier to see. If one side still has a gap, try another seed.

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

The bundles of a breach keep their power, so the eclipse seems to feed on the board through them. `--spill` has no effect here, because the accent color marks where the traces lose their power.

With `--drain-from edge`, the distance starts at the edge or the corner where the traces come from instead. The traces then go dark on their way across the canvas, even if there is no void. Traces from the sides have no power at all. The light of the void still falls on the traces around it, and `--spill` sets how far it reaches. `--dead-color` sets the color of the dark parts.

| No void | An empty circle |
| --- | --- |
| ![Traces that lose their power on the way down](examples/10-blackout.svg) | ![The same board around an empty circle](examples/11-blackout-void.svg) |

If the traces come from the void, `--drain` always measures the distance from there, so the traces go dark on their way outward.

## Empty shapes

If the void is empty, only the ends of the traces show where it is. `--shape` chooses a rectangle, a square, a circle, a hexagon, or a triangle. `--ending` chooses how the traces end:

- With `stop`, the default, they end at a row of pads around the shape. If the traces come from all edges, there is also a pad at each corner.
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
