# Pulse generator

![A pulse image](../../cmd/hexgrid/internal/servecmd/web/images/pulse.svg)

The pulse generator draws ripples that collide. Several emitters send out rings of hexagonal waves, like stones dropped into a pond. Where two waves agree, the generator joins them, and where they disagree, it breaks one of them apart. The picture can read as a radar screen, a jammed radio signal, or a sonar map.

This README assumes that you know the terms that the [repository README](../../README.md#what-every-generator-has-in-common) introduces, such as *component*, *trace*, *terminal pad*, *pitch*, and *accent color*.

## Make an image

Run `hexgrid serve` and open the Pulse page to change the options and see the result immediately. To write an SVG file from the command line, run the following command:

```sh
hexgrid pulse --seed 1 -o pulse.svg
```

## How the generator builds the picture

The generator places one accent-colored emitter and `--emitters` base-colored emitters on the canvas. Each emitter sends out concentric hexagonal rings, which are evenly spaced.

The generator numbers the rings of each emitter outward from 1. When rings of two emitters meet, the generator compares their numbers:

- If both numbers are odd or both are even, the rings are *in phase*, and they join. Where they cross, the generator places a small filled junction. Where they run along the same cells, it merges them into one thicker bundle.
- Otherwise, the rings are *out of phase*, and the weaker ring breaks. The generator leaves a gap in the weaker ring and ends each side of the gap at a terminal pad.

A ring of the accent emitter is stronger than any base ring, so the accent rings never break. Between two base rings, the ring that is closer to its own emitter is stronger. A base ring that crosses many accent rings therefore breaks into a row of short pieces.

`--align` places every emitter so that the sides of all the rings lie on the same lines of the grid. Rings of different emitters then run together for long stretches instead of crossing at single points:

| Default | `--align` |
| --- | --- |
| ![Default placement](examples/02-dark.svg) | ![Aligned emitters](examples/03-aligned.svg) |

## Options to try first

| Flag | Default | Effect |
| --- | --- | --- |
| `--emitters` | `4` | Sets the number of base emitters. The generator always adds one accent emitter. |
| `--ring-spacing` | `3` | Sets the distance between neighboring rings of one emitter, in grid steps. |
| `--min-rings`, `--max-rings`, `--accent-rings` | `5`, `10`, `12` | Set how many rings each emitter sends out. |
| `--align` | off | Lines the rings up, as the previous section shows. |
| `--base-lines`, `--accent-lines` | `1`, `2` | Set the number of parallel traces in each ring. Rings of three traces also need a larger `--junction-scale`, such as 0.42. |
| `--gap-margin` | `1` | Sets how much extra a broken ring gives up on each side of a gap, from 0 to 3. |
| `--junction-scale` | `0.3` | Sets the size of the junctions, as a fraction of the pitch. |

`--background-tiles` accepts `regions`, `shield`, and `holo` to show the parts of the design behind the lines. Here, they show the cells that the waves of each emitter reach first. `--tile-damage` breaks some of the `holo` tiles.

The [`hexgrid pulse` reference](../../cmd/hexgrid/README.md#hexgrid-pulse) lists every flag, and the [examples](examples/README.md) show the commands for several images.

## Use the package from Go

```go
options := pulse.DefaultOptions()
options.Background = "#0b0b16"
options.Align = true
options.Seed = new(int64(1))

svg, err := pulse.Generate(options)
```

`Generate` returns the SVG document as a string. Start from `DefaultOptions` and change only the fields that you need. [`options.go`](options.go) documents every field.
