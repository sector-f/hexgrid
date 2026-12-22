# Truchet generator

![A Truchet pattern](../../cmd/hexgrid/internal/servecmd/web/images/truchet.svg)

The Truchet generator draws a pattern of long, winding curves and closed loops that never cross. It builds the pattern from [Truchet tiles](https://en.wikipedia.org/wiki/Truchet_tiles): small tiles whose lines join up with the lines of the neighboring tiles.

This README assumes that you know the terms that the [repository README](../../README.md#what-every-generator-has-in-common) introduces, such as *component*, *trace*, *pitch*, and *accent color*.

## Make an image

Run `hexgrid serve` and open the Truchet page to change the options and see the result immediately. To write an SVG file from the command line, run the following command:

```sh
hexgrid truchet --seed 42 -o truchet.svg
```

## How the generator builds the picture

The generator covers the canvas with large hexagonal tiles. Each tile has six *ports*, one at each corner of the tile, and each port is shared with a neighboring tile. Inside each tile, the generator joins the six ports in three pairs. Each pair becomes one of three kinds of route:

- An *inner arc* joins two neighboring ports with a curve that bends toward the tile's center.
- An *outer arc* joins two neighboring ports with a straight line along the tile's edge.
- A *straight line* joins two opposite ports through the tile's center.

Because neighboring tiles share their ports, the routes of all the tiles join into continuous curves. A curve either closes into a loop, or it runs until it leaves the canvas. The generator draws each curve as a bundle of one to three parallel traces, and it draws some of the closed loops in the accent color.

Three kinds of decoration break up the curves. Small components called *vias* sit on some of the curves. Components sit in some of the tile centers that no route passes through. A few tiles have no routes at all, and the curves that reach such an empty tile end there at terminal pads.

The kinds of routes that the tiles use set the character of the whole pattern. Inner arcs alone give the classic rings and chains on the left, and outer arcs give the long lines and triangles on the right:

| Only inner arcs | Mostly outer arcs |
| --- | --- |
| ![Rings and chains](examples/03-honeycomb.svg) | ![Lines and triangles](examples/04-triangles.svg) |

## Options to try first

| Flag | Default | Effect |
| --- | --- | --- |
| `--straight-probability` | `0.3` | Sets the share of tiles that have a straight line through the center. A high value gives long ribbons. |
| `--outer-arc-probability` | `0.35` | Sets the share of arcs that follow the tile's edge instead of bending toward the center. |
| `--min-lines`, `--max-lines` | `1`, `3` | Set the range of the number of parallel traces in each curve. |
| `--accent-loop-probability` | `0.25` | Sets the share of closed loops that use the accent color. |
| `--via-probability`, `--center-probability`, `--empty-tile-probability` | `0.04`, `0.6`, `0.04` | Set how often vias, tile-center components, and empty tiles appear. |
| `--pitch` | `0.16` | Scales the whole pattern. A smaller pitch fits more tiles on the canvas. |

`--background-tiles` accepts `regions`, `shield`, and `holo` to show the parts of the design behind the lines. Here, they show the areas between the curves, and an area inside an accent-color loop has the accent color. `--tile-damage` breaks some of the `holo` tiles.

The [`hexgrid truchet` reference](../../cmd/hexgrid/README.md#hexgrid-truchet) lists every flag, and the [examples](examples/README.md) show the commands for several patterns.

## Use the package from Go

```go
options := truchet.DefaultOptions()
options.Background = "#0b0b16"
options.AccentGlow = true
options.StraightProbability = 0.5
options.Seed = new(int64(42))

svg, err := truchet.Generate(options)
```

`Generate` returns the SVG document as a string. Start from `DefaultOptions` and change only the fields that you need. [`options.go`](options.go) documents every field.
