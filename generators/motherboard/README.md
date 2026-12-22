# Motherboard generator

![A motherboard image](../../cmd/hexgrid/internal/servecmd/web/images/motherboard.svg)

The motherboard generator draws a printed circuit board whose components cover the whole board evenly. The components form clusters, and signal traces connect the components of each cluster. Rows of power contacts line the top and bottom edges, and accent-colored power feeds run from the contacts to the clusters. The board is artwork, so the generator does not model real electrical parts.

The [PCB generator](../pcb/README.md) draws a similar board, but it packs each cluster into a compact group, so its boards have more empty space and longer power feeds.

This README assumes that you know the terms that the [repository README](../../README.md#what-every-generator-has-in-common) introduces, such as *component*, *trace*, *base color*, and *accent color*.

## Make an image

Run `hexgrid serve` and open the Motherboard page to change the options and see the result immediately. To write an SVG file from the command line, run the following command:

```sh
hexgrid motherboard --seed 1 -o motherboard.svg
```

## How the generator builds the picture

The generator builds a board in five steps:

1. **Contacts and regions.** The generator places a row of contacts along the top edge and another along the bottom edge. The contacts of a row sit as close together as their size and `--separate-power-sources` allow, all at the same spacing, and the row is centered on the canvas. If the grid row along an edge cannot center the contacts, the generator moves them one row toward the middle of the board. It then divides the board into one region for each cluster. Each region starts at a group of neighboring contacts and grows into the board until it holds its share of the cells. A cluster with more components gets a larger region. The borders between the regions wander, and the image does not draw them.
2. **Components.** The generator gives each cluster a random number of components between `--min-components-per-cluster` and `--max-components-per-cluster`. It places them one at a time and takes turns between the clusters, and it puts each component in a free cell of its region that lies far from the components that are already on the board. The components therefore cover the board evenly, and the components of neighboring clusters mix along the borders. If a region fills up before its cluster reaches the minimum, the generator gives that cluster a larger region and places all the components again. On a crowded board, it also packs the components closer together.
3. **Signal traces.** Base-color signal traces connect the components of each cluster. A signal trace stays inside its cluster's region, so the traces of different clusters stay apart. If a narrow region leaves no room to connect two parts of a cluster, the generator lets one trace pass through a neighboring region. If even that fails, it keeps the largest connected part of the cluster and removes the other components. If fewer components than the minimum remain, it starts over with another seed.
4. **Power feeds and extra traces.** Each cluster receives a random number of power feeds between `--min-power-sources-per-cluster` and `--max-power-sources-per-cluster`. A feed starts at one of the contacts beside the cluster's region and runs to one of the cluster's components near that contact, so no feed crosses the board. The generator draws an accent-colored core inside the contact and inside the component at each end of a feed. The contacts that receive no feed stay in the base color. Then `--connections` adds more signal traces between nearby components of the same cluster, and `--inter-cluster-traces` adds accent-colored traces between components of neighboring clusters.
5. **Filler.** If `--filler-density` is above 0, the generator fills the empty space with filler traces. A filler trace connects no components. It runs between two small hexagons called vias, and it bends up to four times. The generator fills the most open places first, and a density of 1 adds every filler trace that fits. The filler has its own color, `--filler-color`, which the base color replaces if you leave it empty.

No two traces cross or share a cell. Each cluster draws its components and signal traces in its own color, which is the base color with its hue rotated by a random amount of up to `--cluster-hue-variation` degrees. The contacts always use the exact base color.

Because the generator adds the inter-cluster traces and the filler last, turning them on adds traces without changing the rest of the board. These two boards use the same seed, and the second one adds eight inter-cluster traces:

| Without inter-cluster traces | With inter-cluster traces |
| --- | --- |
| ![A board without inter-cluster traces](examples/02-dark.svg) | ![The same board with inter-cluster traces](examples/03-inter-cluster-traces.svg) |

## Options to try first

| Flag | Default | Effect |
| --- | --- | --- |
| `--cluster-count` | `6` | Sets how many clusters the board has. |
| `--min-components-per-cluster`, `--max-components-per-cluster` | `8`, `14` | Set the range of the number of components in each cluster. |
| `--inter-cluster-traces` | `0` | Sets how many accent-colored traces the generator tries to add between clusters. |
| `--cluster-hue-variation` | `12` | Sets the largest hue rotation of a cluster's color, in degrees. A value of 0 draws every cluster in the base color. |
| `--component-min-size`, `--component-max-size` | `0.39`, `0.494` | Set the range of the component radii, as fractions of `--pitch`. |
| `--power-source-size` | `0.52` | Sets the radius of the contacts, as a fraction of `--pitch`. The contacts move apart if they grow. |
| `--top-power-source-count`, `--bottom-power-source-count` | `10`, `10` | Set the number of contacts along each edge. Either count can be 0. |
| `--max-power-sources-per-cluster` | `1` | Lets a cluster receive more than one power feed. |
| `--filler-density` | `0` | Sets the share, from 0 to 1, of the filler traces that fit to add. |
| `--filler-color`, `--filler-hue-variation` | base color, `12` | Set the color of the filler and the largest hue rotation of that color, in degrees. |
| `--pitch` | `0.5` | Sets the spacing of the grid that the board is laid out on, in inches. Every component, contact, and via grows or shrinks with it. |

`--background-tiles` accepts `regions`, `shield`, and `holo` to show the parts of the design behind the lines. Here, they show the part of the board that belongs to each cluster, in the color of the cluster, and the surroundings of the contacts that supply power. `--tile-damage` breaks some of the `holo` tiles.

Filler works best on a board with room to spare, such as one with fewer clusters or fewer components per cluster. The [filler example](examples/README.md#filler) shows such a board. To pack many small components densely between a few large contacts, reduce `--pitch`, raise `--power-source-size`, and then raise the component counts. The [large contacts example](examples/README.md#large-contacts-and-small-components) shows such a board. The [`hexgrid motherboard` reference](../../cmd/hexgrid/README.md#hexgrid-motherboard) lists every flag, and the [examples](examples/README.md) show the commands for several boards. The motherboard generator draws only pointy hexagons, so it has no `--orientation` flag.

## Common problems

When the generator cannot build a board, its error message names the setting to change. These are the usual causes:

- **A contact row does not fit its edge.** If you leave a count at its default, the generator places as many contacts as fit and tells you how many. A count that you set yourself has to fit. Lower the count for that row or `--power-source-size`. This error often appears after you narrow an edge with `--top-width` or `--bottom-width`.
- **The contacts cannot be centered.** Neither the row that holds the contacts nor the next row toward the middle can center them. Change the count for that row by one, or change `--power-source-size`.
- **The rows have too few contacts.** Each cluster needs at least `--min-power-sources-per-cluster` contacts beside it. Add contacts, lower `--cluster-count`, or set the minimum to 0 to allow clusters without power.
- **A cluster has no room for its minimum number of components.** The board is too small for `--cluster-count` clusters of `--min-components-per-cluster` components, or the contacts leave too few cells for the clusters to grow from. Lower one of the two counts, enlarge the canvas, or reduce `--pitch`.
- **The board has fewer components than you expected.** Every cluster has at least `--min-components-per-cluster` components, but a region that fills up holds fewer components than its cluster drew, and the generator does not report this as an error. Enlarge the canvas, or reduce `--pitch`.

## Use the package from Go

```go
options := motherboard.DefaultOptions()
options.Background = "#0b0b16"
options.AccentGlow = true
options.InterClusterTraces = 8
options.Seed = new(int64(1))

svg, err := motherboard.Generate(options)
```

`Generate` returns the SVG document as a string. Start from `DefaultOptions` and change only the fields that you need. [`options.go`](options.go) documents every field.
