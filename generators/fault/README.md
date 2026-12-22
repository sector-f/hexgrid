# Fault generator

![A fault image](../../cmd/hexgrid/internal/servecmd/web/images/fault.svg)

The fault generator draws cracks that spread through a regular pattern and break it apart. The picture can read as a cracked screen, a chip that split under stress, or a security grid that shatters under an attack.

This README assumes that you know the terms that the [repository README](../../README.md#what-every-generator-has-in-common) introduces, such as *component*, *trace*, *terminal pad*, *pitch*, and *accent color*.

## Make an image

Run `hexgrid serve` and open the Fault page to change the options and see the result immediately. To write an SVG file from the command line, run the following command:

```sh
hexgrid fault --seed 1 -o fault.svg
```

## How the generator builds the picture

The generator first covers the canvas with a *substrate*, which is a regular lattice of small components that short, straight traces connect. The substrate uses the base color.

It then places a few *impact points*, which are large accent-colored components, and it clears a small crater around each one. Several fractures leave each impact point in different directions. Each fracture zigzags across the grid and sometimes forks into two branches. A fracture stops when it has traveled its full length, when it reaches the edge of the canvas, or when it would touch another fracture, so the fractures never cross.

Each fracture damages the substrate that it passes through. It cuts the substrate traces that it crosses, and the cut ends finish in terminal pads beside the fracture. It also destroys the substrate components in its path, unless you ask some of them to buckle into larger components instead.

| `--impacts 1 --min-rays 5 --max-rays 6 --crack-length 90` | `--impacts 8 --crack-length 70 --fork-probability 0.12` |
| --- | --- |
| ![One impact point](examples/03-single-impact.svg) | ![Eight impact points](examples/04-shattered.svg) |

## Options to try first

| Flag | Default | Effect |
| --- | --- | --- |
| `--impacts` | `3` | Sets the number of impact points. The generator places fewer if they do not fit. |
| `--min-rays`, `--max-rays` | `3`, `5` | Set the range of the number of fractures that leave each impact point, from 1 to 6. |
| `--crack-length` | `45` | Sets how far a typical fracture travels, in grid steps. |
| `--turn-probability` | `0.25` | Sets how often a fracture changes direction. A value of 0 gives straight fractures. |
| `--fork-probability` | `0.06` | Sets how often a fracture forks. |
| `--buckle-probability` | `0` | Sets the share of damaged substrate components that buckle into larger components instead of disappearing. |
| `--substrate-axes`, `--substrate-spacing` | `2`, `3` | Set how many directions the substrate traces run in and how far apart the substrate components are. |
| `--trunk-lines` | `2` | Sets the number of parallel traces in each fracture where it leaves an impact point. |

`--background-tiles` accepts `regions`, `shield`, and `holo` to show the parts of the design behind the lines. Here, they show the ground around the cracks and the intact pieces of the substrate between them. `--tile-damage` breaks some of the `holo` tiles.

The [`hexgrid fault` reference](../../cmd/hexgrid/README.md#hexgrid-fault) lists every flag, and the [examples](examples/README.md) show the commands for several images.

## Use the package from Go

```go
options := fault.DefaultOptions()
options.Background = "#0b0b16"
options.Impacts = 5
options.Seed = new(int64(1))

svg, err := fault.Generate(options)
```

`Generate` returns the SVG document as a string. Start from `DefaultOptions` and change only the fields that you need. [`options.go`](options.go) documents every field.
