# Circuit generator

![A circuit image](../../cmd/hexgrid/internal/servecmd/web/images/circuit.svg)

The circuit generator draws a stylized circuit board. It scatters hexagonal components of different sizes over a faint hexagonal grid, and it connects pairs of components with bundles of one to three parallel traces that bend as they run between the components. The generator draws everything in one color.

This README assumes that you know the terms that the [repository README](../../README.md#what-every-generator-has-in-common) introduces, such as *component*, *trace*, and *seed*.

## Make an image

Run `hexgrid serve` and open the Circuit page to change the options and see the result immediately. To write an SVG file from the command line, run the following command:

```sh
hexgrid circuit --seed 42 -o circuit.svg
```

## How the generator builds the picture

The generator works in three stages:

1. It places `--component-count` components in a few loose clusters. Some components are small, and others are large hubs. A large component sometimes receives nested hexagons inside its outline.
2. It picks pairs of components to connect, and it prefers pairs that lie near each other. For each pair, it searches the grid for a route that bends at least once and that stays clear of the other components and traces. If it finds a route, it draws the route as a bundle of one to three parallel traces. Each trace ends at a terminal pad inside the destination component.
3. It draws the background grid, the traces, and the components.

The generator stops when it has drawn `--connections` bundles or when it runs out of pairs to try. Because some pairs have no valid route, an image can contain fewer bundles than you asked for.

The circuit generator differs from the other generators in a few ways. It draws in one color, which `--color` sets, and it has no glow. It always draws the background grid. Its component sizes do not depend on the grid spacing, and some of its size flags have different names, such as `--stroke-width` and `--trace-width`.

## Options to try first

| Flag | Default | Effect |
| --- | --- | --- |
| `--component-count` | `18` | Sets how many components the generator places. |
| `--connections` | `18` | Sets how many bundles the generator tries to draw. |
| `--component-radius` | `0.4` | Sets the radius of the largest components, in inches. |
| `--max-parallel` | `3` | Sets the largest number of traces in one bundle. |
| `--detail-prob` | `0.48` | Sets how often a large component receives nested hexagons, from 0 to 1. |
| `--color`, `--grid-color`, `--background` | copper, same as `--color`, transparent | Set the colors. |
| `--show-labels` | off | Adds short word labels beside some of the components. |

A larger canvas with more components and connections gives a denser board:

```sh
hexgrid circuit -W 14 -H 10 --component-count 28 --connections 30 --seed 42 -o dense.svg
```

Labels need Fontconfig, as the [repository README](../../README.md#requirements) explains. The `--label-font`, `--label-probability`, and `--label-words` flags choose the font, the share of components that receive a label, and the words that the labels use.

`--background-tiles` accepts `regions`, `shield`, and `holo` to show the parts of the design behind the lines. Here, they show the cells that are closest to each cluster of components. `--tile-damage` breaks some of the `holo` tiles.

The [`hexgrid circuit` reference](../../cmd/hexgrid/README.md#hexgrid-circuit) lists every flag.

## Common problems

**The image has fewer connections than you asked for.** Give the router more room. You can enlarge the canvas, lower `--connections`, or raise `--route-attempts` and `--max-route-steps` so that the router searches harder.

**The program reports that it cannot place the components.** Raise `--generation-attempts`. The generator then retries with more seeds that it derives from your seed, so the result stays reproducible.

**The program reports that the routing pitch is too small.** Remove `--routing-pitch` from the command. When you leave the flag out, the program raises the pitch as far as the background grid requires.

## Use the package from Go

```go
options := circuit.DefaultOptions()
options.Width = 12
options.Height = 9
options.Color = "#396cf8"
options.Seed = new(int64(42))

svg, accepted, attempts, err := circuit.Generate(options)
```

`Generate` returns the SVG document as a string. It also returns the number of bundles that it drew and the number of component pairs that it tried. Start from `DefaultOptions` and change only the fields that you need. [`options.go`](options.go) documents every field.
