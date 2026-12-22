# PCB generator

![A PCB image](../../cmd/hexgrid/internal/servecmd/web/images/pcb.svg)

The PCB generator draws a printed circuit board. Groups of components sit in the middle of the board, rows of power contacts line its top and bottom edges, and accent-colored power feeds run from the contacts to the groups. The board is artwork, so the generator does not model real electrical parts.

This README assumes that you know the terms that the [repository README](../../README.md#what-every-generator-has-in-common) introduces, such as *component*, *trace*, *base color*, and *accent color*.

## Make an image

Run `hexgrid serve` and open the PCB page to change the options and see the result immediately. To write an SVG file from the command line, run the following command:

```sh
hexgrid pcb --seed 42 -o pcb.svg
```

## How the generator builds the picture

A board has three main parts, and the generator draws them in this order:

1. **Clusters.** The generator divides `--component-count` components among `--cluster-count` compact clusters. Base-color *signal traces* connect the components of each cluster to each other, and `--connections` adds more signal traces inside the clusters. Signal traces never run from one cluster to another.
2. **Power contacts.** A row of contacts lines the top edge and another row lines the bottom edge. `--top-power-source-count` and `--bottom-power-source-count` set the number of contacts in each row, and either count can be zero.
3. **Power feeds.** Each cluster receives one power feed by default. A feed is an accent-colored trace that runs from a contact to one component of the cluster, and the generator draws a small accent-colored core inside the contact and inside the component. The feeds never cross each other. The generator still draws the contacts that receive no feed, but only in the base color.

After the main parts, the generator can add optional traces. It adds them only if you ask for them, and it skips any trace that does not fit:

- `--inter-cluster-traces` adds a few accent-colored traces between clusters.
- `--component-branch-count` and `--pad-branch-count` add branches. A branch leaves a component beside an existing signal trace or inter-cluster trace, runs with it as one bundle, and then turns away at one of its bends. A component branch ends at another component, and a pad branch ends at a terminal pad.
- `--decorative-trace-count` adds short base-color traces that run parallel to a nearby power feed or inter-cluster trace.

The generator places the branches after everything else, so turning them on adds branches without changing the rest of the board. These two boards use the same seed, and the second one adds branches:

| Without branches | With branches |
| --- | --- |
| ![A board without branches](examples/01-without-branches.svg) | ![The same board with branches](examples/02-with-branches.svg) |

## Options to try first

| Flag | Default | Effect |
| --- | --- | --- |
| `--component-count`, `--cluster-count` | `38`, `6` | Set how many components the board has and how many clusters they form. |
| `--connections` | `18` | Sets how many extra signal traces the generator tries to add inside the clusters. |
| `--max-power-sources-per-cluster` | `1` | Lets a cluster receive up to this many power feeds, from 1 to 6. |
| `--min-power-sources-per-cluster` | `1` | Sets the fewest feeds per cluster. A value of 0 allows clusters without power. |
| `--component-min-radius`, `--component-max-radius` | `0`, `0` | Give each component a random radius between the two values, in inches. When both values are 0, the generator uses its usual sizes. |
| `--inter-cluster-traces`, branch counts, `--decorative-trace-count` | off | Add the optional traces that the previous section describes. |
| `--pitch` | `0.5` | Sets the spacing of the grid that the board is laid out on, in inches. |
| `--base-color`, `--accent-color` | blue, orange | Set the colors of the board and of the power feeds. |

`--background-tiles` accepts `regions`, `shield`, and `holo` to show the parts of the design behind the lines. Here, they show the surroundings of each cluster and the cells along the power feeds. `--tile-damage` breaks some of the `holo` tiles.

The [`hexgrid pcb` reference](../../cmd/hexgrid/README.md#hexgrid-pcb) lists every flag, and the [examples](examples/README.md) show the commands for several boards. The PCB generator draws only pointy hexagons, so it has no `--orientation` flag.

## Common problems

When the generator cannot build a board, its error message names the setting to change. These are the usual causes:

- **The canvas is too small for the components.** Lower `--component-count` or `--cluster-count`, or enlarge the canvas.
- **The rows have too few contacts.** Every feed needs its own contact, so the two rows together must hold at least `--cluster-count` × `--min-power-sources-per-cluster` contacts.
- **A contact row does not fit its edge.** If you leave a count at its default, the generator places as many contacts as fit and tells you how many. A count that you set yourself has to fit. Lower the count for that row, or pass `--power-source-spacing adjacent` to pack the contacts closer together. This error often appears after you narrow an edge with `--top-width` or `--bottom-width`.

If a seed fails to produce a board, the generator retries with new seeds that it derives from your seed, up to `--generation-attempts` times. Raising that value can help when the board is crowded.

## Use the package from Go

```go
options := pcb.DefaultOptions()
options.Background = "#0b0b16"
options.AccentGlow = true
options.MaxPowerSourcesPerCluster = 2
options.Seed = new(int64(42))

svg, componentCount, traceCount, err := pcb.Generate(options)
```

`Generate` returns the SVG document as a string. It also returns the number of components and the number of trace bundles that it drew. Start from `DefaultOptions` and change only the fields that you need. [`options.go`](options.go) documents every field.
