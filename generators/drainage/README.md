# Drainage generator

![A drainage network](../../cmd/hexgrid/internal/servecmd/web/images/drainage.svg)

The drainage generator draws the network of streams that drain a stretch of land into a few outlets on the edge of the canvas. Small streams join into larger ones, and the larger streams have more parallel traces. The picture can read as a river map, as the gutters of a city, or as coolant lines that converge on a few drains.

This README assumes that you know the terms that the [repository README](../../README.md#what-every-generator-has-in-common) introduces, such as *component*, *trace*, *pitch*, and *accent color*.

## Make an image

Run `hexgrid serve` and open the Drainage page to change the options and see the result immediately. To write an SVG file from the command line, run the following command:

```sh
hexgrid drainage --seed 42 -o drainage.svg
```

## How the generator builds the picture

The generator invents a random terrain that slopes down toward `--outlet-count` outlets on the edge of the canvas. Every point of the terrain drains downhill, and all of the water eventually leaves through one of the outlets. The generator counts how much area drains through each point, and it draws a stream wherever that area is large enough.

Each stream has a rank. A stream without side streams has rank 1, and where two streams of the same rank join, the stream below the junction ranks one higher. The streams of the highest rank have `--max-lines` parallel traces, and each lower rank has one trace fewer, down to a single trace. The generator draws each outlet as a large component, each junction as a small component, and the source of each stream as a terminal pad. It draws the main stem of the largest basins in the accent color. The main stem of a basin is the path from its outlet up its largest stream.

The terrain decides how the streams wind. Smooth terrain gives streams that run almost straight to the outlets, and rough terrain gives winding streams and basins of unequal sizes:

| `--roughness 0` | `--roughness 1` |
| --- | --- |
| ![Straight streams](examples/10-roughness-0.svg) | ![Winding streams](examples/10-roughness-1.svg) |

## Options to try first

| Flag | Default | Effect |
| --- | --- | --- |
| `--outlet-count` | `3` | Sets the number of outlets, from 1 to 12. |
| `--outlet-edge` | `any` | Puts every outlet on one edge: `top`, `bottom`, `left`, or `right`. |
| `--channel-threshold` | `4` | Sets how much area must drain through a point before the generator draws a stream there. A smaller value draws more, shorter side streams. |
| `--roughness` | `0.5` | Sets how much the streams wind, from 0 to 1. |
| `--channel-step` | `2` | Sets how far a stream runs before it can turn or split, from 1 to 4. A larger step gives longer straight runs and more space between streams. |
| `--accent-rivers` | `3` | Sets how many main stems use the accent color. |
| `--pitch` | `0.16` | Scales the whole network. A smaller pitch draws a finer network. |

`--background-tiles` also accepts `regions`, `shield`, and `holo` here. They show the land around each tributary behind the lines, and `--tile-damage` breaks some of the `holo` tiles.

The [`hexgrid drainage` reference](../../cmd/hexgrid/README.md#hexgrid-drainage) lists every flag, and the [examples](examples/README.md) show the commands for several networks.

## Use the package from Go

```go
options := drainage.DefaultOptions()
options.Background = "#0b0b16"
options.AccentGlow = true
options.OutletEdge = drainage.OutletEdgeBottom
options.Seed = new(int64(42))

svg, err := drainage.Generate(options)
```

`Generate` returns the SVG document as a string. Start from `DefaultOptions` and change only the fields that you need. [`options.go`](options.go) documents every field.
