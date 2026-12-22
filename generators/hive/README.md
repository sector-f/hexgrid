# Hive generator

![A hive](../../cmd/hexgrid/internal/servecmd/web/images/hive.svg)

The hive generator draws clusters of honeycomb on an empty canvas. Each cluster is a patch of small filled hexagons with thin gaps between them. Ribbons of parallel traces connect neighboring clusters, and an infection in the accent color spreads into one of the clusters.

This README assumes that you know the terms that the [repository README](../../README.md#what-every-generator-has-in-common) introduces, such as *component*, *trace*, *pitch*, and *accent color*.

## Make an image

Run `hexgrid serve` and open the Hive page to change the options and see the result immediately. To write an SVG file from the command line, run the following command:

```sh
hexgrid hive --seed 1 -o hive.svg
```

## How the generator builds the picture

The generator scatters `--cluster-count` clusters over the canvas and grows each one, cell by cell, into a compact blob. A few clusters are large, and the rest are small satellites. Each cell is a hexagon that is slightly smaller than its space on the grid, and the thin gap that remains around each hexagon is called the *grout*. The grout makes the clusters look like honeycomb.

Each cluster has one of two styles, which the generator picks at random:

| Honey | Halftone |
| --- | --- |
| ![Honey clusters](examples/06-honey.svg) | ![Halftone clusters](examples/07-halftone.svg) |

A *honey* cluster fills a few patches of its cells and draws the other cells as outlines, like a comb that is partly full. Its cells shrink toward its rim. A *halftone* cluster fills every cell, and its cells shrink from full size at the center to small dots at the rim.

Ribbons of parallel traces connect each cluster to its nearest neighbors. The infection then spreads into a cluster from the place where a ribbon enters it, as if the ribbon had carried it in. The generator draws the infected cells in the accent color.

If you set `--loop-fill`, the generator also fills the empty space between the clusters with loops of traces that follow the outlines of the clusters and ribbons, like ripples around them.

## Options to try first

| Flag | Default | Effect |
| --- | --- | --- |
| `--cluster-count`, `--large-clusters` | `8`, `2` | Set the number of clusters and how many of them are large. |
| `--honey-weight`, `--halftone-weight` | `1`, `1` | Set how often each style appears. A weight of 0 turns a style off. |
| `--infected-clusters`, `--infection-fraction` | `1`, `0.35` | Set how many clusters the infection reaches and how much of each one it covers. |
| `--traces` | `true` | Draws the ribbons. Pass `--traces=false` to leave the clusters unconnected. |
| `--ribbon-traces`, `--ribbon-lines` | `4`, `2` | Set the widest ribbon that the generator tries and the number of lines in each trace of a ribbon. |
| `--loop-fill` | `0` | Sets how much of the empty space the loops fill, from 0 to 1. |
| `--grout` | `0.012` | Sets the width of the gaps between the cells, in inches. |
| `--pitch` | `0.12` | Sets the spacing of the cells. A smaller pitch gives finer honeycomb. |

`--background-tiles` accepts `regions`, `shield`, and `holo` to show the parts of the design behind the lines. Here, they show the cells that are closest to each cluster, and the surroundings of an infected cluster have the accent color. `--tile-damage` breaks some of the `holo` tiles.

The hive generator never draws the background grid, because the grout already shows the grid. The [`hexgrid hive` reference](../../cmd/hexgrid/README.md#hexgrid-hive) lists every flag, and the [examples](examples/README.md) show the commands for several hives.

## Use the package from Go

```go
options := hive.DefaultOptions()
options.Background = "#0b0b16"
options.LoopFill = 0.5
options.Seed = new(int64(1))

svg, err := hive.Generate(options)
```

`Generate` returns the SVG document as a string. Start from `DefaultOptions` and change only the fields that you need. [`options.go`](options.go) documents every field.
