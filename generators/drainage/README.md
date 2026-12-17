# `generators/drainage`

The `drainage` package generates artwork that resembles the channel network of a drainage basin on the shared hexagonal grid. The generator builds a random terrain, lets every part of the canvas drain downhill to a few outlets on the canvas edge, and draws the channels that collect the most flow. Each channel's number of parallel traces follows its [Strahler stream order](https://en.wikipedia.org/wiki/Strahler_number), so small tributaries merge into thicker trunks. The generator draws the main stem of each large basin in an accent color. The result can read as a river map, as runoff gutters in a megacity, or as coolant and data lines that converge on a few outfalls. The [examples](examples/README.md) show the range of networks that the options produce.

The package uses `github.com/sector-f/hexgrid` to render the network, so the output uses the same components, trace bundles, terminal pads, glow, and background grid as the other generators.

## Usage

```go
package main

import (
	"log"
	"os"

	"github.com/sector-f/hexgrid/generators/drainage"
)

func main() {
	options := drainage.DefaultOptions()
	options.Background = "#0b0b16"
	options.AccentGlow = true
	options.OutletEdge = drainage.OutletEdgeBottom
	options.Seed = new(int64(42))

	svg, err := drainage.Generate(options)
	if err != nil {
		log.Fatal(err)
	}
	if err := os.WriteFile("drainage.svg", []byte(svg), 0o644); err != nil {
		log.Fatal(err)
	}
}
```

`GenerateContext` works like `Generate`, but it stops and returns an error that wraps `ctx.Err()` if the context ends during generation. `GenerateScene` builds the `hexgrid.Scene` that `GenerateContext` would render and returns it without rendering it, so that a program can change the scene or combine it with its own components before it calls `hexgrid.Render`. `Options.Validate` reports the error that `Generate` would return for invalid options. The SVG records its options and seed in a metadata element, and `OptionsFromMetadata` recovers them. The [top-level README](../../README.md#generation-metadata) describes the metadata.

## Generation model

### Drainage cells

The generator models the terrain on drainage cells, which are the lattice positions whose two coordinates are both multiples of `ChannelStep`. Two drainage cells are neighbors if they lie `ChannelStep` positions apart on a lattice line, so the channel between them is a straight run of `ChannelStep` steps. Channels can therefore turn or branch only at drainage cells. A larger step draws longer straight runs and leaves more space between neighboring channels.

The generator keeps the drainage cells at least one pitch from every edge of the outline, which leaves room for the components at the outlets.

### Outlets

A drainage cell lies on the edge if one of its six neighbors lies outside the outline. The generator chooses `OutletCount` outlets among the edge cells that are nearest to the edge that `OutletEdge` selects, or among all edge cells if `OutletEdge` is `"any"`. It uses Mitchell's best-candidate algorithm, which keeps the outlets well separated. If the selected edge has fewer cells than `OutletCount`, the generator uses every cell on that edge. The left and right edges are the sides of the outline, which slant if the top and bottom widths differ.

### Terrain

Each drainage cell receives a height from 0 to 1 that mixes three parts:

- A slope that rises with the number of steps to the nearest outlet, so that each outlet drains the area around it.
- Twelve bell-shaped hills with random positions inside the outline, and with random sizes and heights. The channels flow around the hills, so the hills bend the large channels and collect the flow between them. The terrain has no hollows, because a hollow far from an outlet lets one outlet capture the area around it and leaves the other outlets with tiny basins.
- Random noise for each cell.

`Roughness` is the weight of the noise, and the slope and the hills share the rest of the weight in the ratio 7:3. Smooth terrain gives straight channels that run directly to the outlets. Rough terrain gives winding channels and more unequal basins.

### Drainage

The generator decides where each cell drains with the priority-flood algorithm. The flood starts at the outlets, which are the lowest cells, and repeatedly takes the lowest cell that it has reached. Each neighbor of that cell that the flood has not reached yet drains into it. A cell in a hollow of the noise therefore drains over the lowest point of the hollow's rim, as if the hollow had filled with water. Every cell drains to exactly one outlet, and the drainage forms one tree for each outlet.

The flow of a cell is the number of cells that drain through it, including the cell itself. A cell holds a channel if its flow is at least `ChannelThreshold`. A smaller threshold draws more and shorter tributaries.

### Stream order

A source is a channel cell that no other channel drains into, and it has order 1. Where two or more channels of the highest order among a cell's tributaries meet, the order increases by one. Otherwise, the cell keeps the highest order of its tributaries. The channels of the highest order in the whole network have `MaxLines` parallel traces, and each lower order has one trace fewer, down to one trace.

### Drawing

The generator divides the channels into reaches, which run between two nodes. A node is an outlet, a source, or a confluence where two or more channels join. Each reach becomes one trace bundle, which starts at the component of its downstream node:

| Node | Drawing |
| --- | --- |
| Outlet | A large triple component. Its radius grows with `ChannelStep`. |
| Confluence | A small component. It has a double outline if the stream order increases there and a single outline otherwise. |
| Source | A terminal pad, or a small component at the source of a main stem. |

The main stem of a basin starts at the outlet and follows the tributary that carries the most flow at each confluence, until it reaches a source. The generator draws the main stems of the `AccentRivers` largest basins in `AccentColor`, in a separate layer with its own glow settings. A main stem therefore becomes thicker as it flows downstream. That layer alone draws the components on a main stem, so the base glow does not mix with the accent glow on them. The base layer keeps them only as hidden anchors for the tributaries that join the main stem.

The reaches share only their nodes, and no reach passes through a node, so the traces never cross or touch.

## Options

All dimensions are in inches. The sizes of the components are fractions of `Pitch`, so changing the pitch scales the whole network.

`Options` embeds the shared option types of [`generators/genopts`](../genopts/genopts.go): `genopts.Canvas`, `genopts.Palette`, `genopts.Lattice`, and `genopts.BackgroundGrid`. You read and assign their fields directly, as in `options.Pitch = 0.2`, but a composite literal must name the embedded type, as in `drainage.Options{Lattice: genopts.Lattice{Pitch: 0.2}}`. Start from `DefaultOptions` and change the fields that you need, because a literal leaves every field that it omits at zero.

| Option | Default | Meaning |
| --- | --- | --- |
| `Width`, `Height` | `10`, `8` | Canvas size. |
| `TopWidth`, `BottomWidth` | `0`, `0` | Widths of the top and bottom edges of the design, in inches. A width of 0 uses the full canvas width. The [top-level README](../../README.md#outline) describes the outline. |
| `Orientation` | `"pointy"` | Hexagon orientation, either `"pointy"` or `"flat"`. |
| `BaseColor` | `"#4C9BE8"` | Color of most channels and of their components. |
| `AccentColor` | `"#E8E04C"` | Color of the main stems. |
| `GridColor` | `""` | Color of the background grid. If it is empty, the grid uses `BaseColor`. |
| `Background` | `"none"` | Canvas fill. |
| `BaseGlow`, `AccentGlow` | `false` | Neon glow on the base layer and on the main stems. |
| `BaseGlowBlurRadius`, `BaseGlowOpacity` | `0.03`, `0.55` | Settings of the base glow. |
| `AccentGlowBlurRadius`, `AccentGlowOpacity` | `0.05`, `0.6` | Settings of the accent glow. |
| `OutletCount` | `3` | Number of outlets, from 1 to 12. |
| `OutletEdge` | `"any"` | Edge of the outline that holds the outlets: `"any"`, `"top"`, `"bottom"`, `"left"`, or `"right"`. |
| `ChannelStep` | `2` | Number of lattice steps between two places where a channel can turn or branch, from 1 to 4. |
| `ChannelThreshold` | `4` | Smallest flow, in drainage cells, that a channel cell carries, from 1 to 1000. |
| `Roughness` | `0.5` | Weight of the random noise in the terrain, from 0 to 1. |
| `MaxLines` | `3` | Number of parallel traces in the channels of the highest stream order, from 1 to 3. |
| `AccentRivers` | `3` | Number of basins, largest first, whose main stem uses the accent color, from 0 to 12. |
| `Pitch` | `0.16` | Distance between neighboring lattice positions. |
| `ComponentStrokeWidth` | `0.007` | Outline width of the components. |
| `ComponentMiddleHexagonScale`, `ComponentInnerHexagonScale` | `0.60`, `0.34` | Sizes of the inner outlines of double and triple components, relative to the outer radius. |
| `TraceStrokeWidth` | `0.006` | Width of each trace. |
| `TraceSpacing` | `0.02` | Distance between the centerlines of parallel traces. |
| `NodeRadius` | `0.009` | Radius of the terminal pads at the sources. |
| `ShowBackgroundGrid` | `false` | Draws the background hexagon grid. |
| `GridStrokeWidth` | `0.003` | Outline width of the background hexagons. |
| `Seed` | `nil` | Seed for reproducible output. If it is nil, `Generate` chooses a new seed. |

`Validate` rejects a combination of `Pitch`, `TraceSpacing`, `TraceStrokeWidth`, and `MaxLines` in which the widest bundle does not fit inside the components at the confluences. If you reduce the pitch, reduce the trace spacing and stroke widths as well.
