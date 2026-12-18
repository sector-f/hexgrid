# `generators/hive`

The `hive` package generates artwork that resembles a honeycomb on the shared hexagonal grid. Clusters of small filled hexagons sit at random places on an otherwise empty canvas. The hexagons are slightly smaller than the cells of the lattice, so the gaps between neighboring hexagons form a honeycomb of thin dark lines, and the grid appears only inside the clusters as negative space. Ribbons of parallel traces connect neighboring clusters, optional loops of traces fill the empty space between them, and an infection in the accent color spreads into one of the clusters from the place where a ribbon enters it. The [examples](examples/README.md) show the range of hives that the options produce.

The package uses `github.com/sector-f/hexgrid` to render the hive, so the output uses the same components, trace bundles, and glow as the other generators. The generator never draws the background grid.

## Usage

```go
package main

import (
	"log"
	"os"

	"github.com/sector-f/hexgrid/generators/hive"
)

func main() {
	options := hive.DefaultOptions()
	options.Background = "#0b0b16"
	options.ClusterCount = 10
	options.Seed = new(int64(42))

	svg, err := hive.Generate(options)
	if err != nil {
		log.Fatal(err)
	}
	if err := os.WriteFile("hive.svg", []byte(svg), 0o644); err != nil {
		log.Fatal(err)
	}
}
```

`GenerateContext` works like `Generate`, but it stops and returns an error that wraps `ctx.Err()` if the context ends during generation. `GenerateScene` builds the `hexgrid.Scene` that `GenerateContext` would render and returns it without rendering it, so that a program can change the scene or combine it with its own components before it calls `hexgrid.Render`. `Options.Validate` reports the error that `Generate` would return for invalid options. The SVG records its options and seed in a metadata element, and `OptionsFromMetadata` recovers them. The [top-level README](../../README.md#generation-metadata) describes the metadata.

## Generation model

### Cells and grout

Every cluster cell is a lattice position, and the generator draws it as a hexagon centered on that position. Two neighboring hexagons face each other with parallel sides, so the gap between them has the same width all along their sides. The generator chooses the radius of a full-size hexagon so that this gap, measured between the outer edges of the two outlines, equals `Grout`:

```text
radius = (Pitch - Grout - ComponentStrokeWidth) / sqrt(3)
```

Some cells are smaller than full size. The gap around a smaller cell is wider, so the cell reads as a dot inside the honeycomb.

### Clusters

The generator chooses the seed cell of each cluster with Mitchell's best-candidate algorithm. For each seed, it draws 12 random cells and keeps the one that is farthest from the seeds chosen so far, so the clusters spread across the canvas. The first `LargeClusters` seeds start large clusters, and the others start small satellites. The generator chooses the size of each cluster at random between the bounds for its kind.

The clusters then grow by random accretion and take turns, one cell at a time, so that no cluster crowds out the others. Each time a cluster grows, it compares four random cells next to it and takes the one with the most neighbors that already belong to the cluster, which keeps the cluster compact. Two clusters never come closer than three lattice steps to each other, which leaves at least two empty cells between them for a ribbon. A cluster that runs out of room stays smaller than its chosen size, and the generator places fewer clusters if the canvas has no room for more.

### Styles

The generator chooses the style of each cluster at random, in proportion to `HoneyWeight` and `HalftoneWeight`.

- A **honey** cluster looks like a comb that is partly filled with honey. One to three compact patches, which grow by the same accretion as the clusters, fill `HoneyFill` of the cluster's cells, and the other cells are single outlines. A honey cluster also has a fringe, which shrinks the cells in its outer `FringeRings` rings. The rim cells are the smallest, and each ring inward is larger, so the cluster fades out at its edge.
- A **halftone** cluster fills every cell, but it shrinks each cell with its distance from the cell nearest the cluster's centroid. The cells at the center have full size, and the cells farthest from the center have `HalftoneMinScale` of full size, so the cluster fades out toward its edge.

### Ribbons

If `Traces` is true, ribbons connect the clusters. A ribbon is a row of parallel traces, each with `RibbonLines` lines. The traces leave a straight row of neighboring rim cells of one cluster, bend together up to twice, and end flush at a matching row of rim cells of another cluster. Each trace follows the same path as the trace beside it, shifted by one step along the rows. The path uses only the two lattice axes that the rows do not use, so the traces run side by side and never meet.

The generator tries to connect every pair of neighboring clusters. Two clusters are neighbors if no other cluster's center lies inside the circle whose diameter joins their centers, which makes the pairs the edges of the Gabriel graph of the cluster centers. These pairs include each cluster's nearest neighbors, but a pair never links two clusters across a third. The generator tries the nearest pairs first. For each pair, it tries ribbons of `RibbonTraces` traces first and narrower ribbons after them, down to two traces, and it tries the nearest rows first. A ribbon never crosses a cluster or another trace, and every leg of a ribbon is at least two lattice steps long. The generator skips a pair if no ribbon fits.

### Infection

The infection spreads into `InfectedClusters` clusters. The generator prefers the clusters where a ribbon ends, and the infection starts at the cells where a ribbon enters the cluster, as if the ribbon had carried it in. In a cluster without a ribbon, the infection starts at a random rim cell. The infection grows by the same accretion as the clusters until it covers `InfectionFraction` of the cluster's cells.

The accent layer alone draws the infected cells, in `AccentColor` with the accent glow, so that the base glow does not mix with the accent glow on them. The base layer keeps those cells only as hidden anchors, so that the ribbons that end at them still stop at their outlines.

### Loops

If `LoopFill` is greater than zero, loops fill the empty space around the clusters and the ribbons. A loop is a closed trace with `LoopLines` lines. It runs once around a space and ends at the cell where it starts, and the renderer joins its two ends like any other corner, so a loop has no pad and no visible start.

The generator divides the empty cells into spaces, which are the connected groups of cells that hold neither a cluster cell nor a ribbon. It then peels each space from its edge inward, one ring of cells at a time. The first ring holds the cells of the space that touch a cluster, a ribbon, or a straight edge of the outline, and each later ring holds the cells that touch the ring before it.

The top and bottom edges of the outline run along a lattice axis in the pointy orientation, so they are straight. In the flat orientation, the generator treats the side edges as straight instead. A ring that followed one of the other two edges would zigzag, so the generator treats those edges as open. If the outline has a narrower top or bottom, its sides slant. The slanted sides are open edges in both orientations, because a ring that followed one of them would form a staircase along it. In the flat orientation, the outline then has no straight edge, so the rings run off all four edges. The rings ignore an open edge, as if the space continued past it, and no ring runs through the cells beside it. A ring that reaches an open edge becomes one or more open paths instead of a loop. Each end of an open path runs straight past the edge, and the renderer crops it there, so its lines appear to run into the edge. The generator traces each ring in order along its edge, so a space with an island in it, such as a cluster that no ribbon reaches, gets one loop along its outside and one loop around the island. Where a ring narrows to a single cell, a loop would have to pass through that cell twice, so the generator leaves the cell empty and traces the parts on either side of it as separate loops. The generator skips a loop that is shorter than six cells, and it stops peeling a space when the space has no cells left.

If a space holds `n` rings, the generator keeps the outer `ceil(LoopFill * n)` of them. A value of 1 therefore fills each space until no room is left, and a value of 0.5 fills the outer half of each space. Every space with room for a loop or an open path gets at least one unless `LoopFill` is 0. The generator skips an open path that is shorter than four cells.

The generator adds the loops after it spreads the infection, so a hive with loops has the same clusters, ribbons, and infection as the same hive without loops.

## Options

All dimensions are in inches.

`Options` embeds the shared option types of [`generators/genopts`](../genopts/genopts.go): `genopts.Canvas` and `genopts.Palette`. You read and assign their fields directly, as in `options.Width = 12`, but a composite literal must name the embedded type, as in `hive.Options{Canvas: genopts.Canvas{Width: 12}}`. Start from `DefaultOptions` and change the fields that you need, because a literal leaves every field that it omits at zero.

| Option | Default | Meaning |
| --- | --- | --- |
| `Width`, `Height` | `10`, `8` | Canvas size. |
| `TopWidth`, `BottomWidth` | `0`, `0` | Widths of the top and bottom edges of the design, in inches. A width of 0 uses the full canvas width. The [top-level README](../../README.md#outline) describes the outline. |
| `Orientation` | `"pointy"` | Hexagon orientation, either `"pointy"` or `"flat"`. |
| `BaseColor` | `"#F2B035"` | Color of the clusters and the ribbons. |
| `AccentColor` | `"#3DF2FF"` | Color of the infected cells. |
| `Background` | `"none"` | Canvas fill. |
| `BaseGlow` | `false` | Neon glow on the clusters and the ribbons. |
| `AccentGlow` | `true` | Neon glow on the infected cells. |
| `BaseGlowBlurRadius`, `BaseGlowOpacity` | `0.03`, `0.3` | Settings of the base glow. Glow on filled hexagons is much stronger than glow on outlines, so the default opacity is lower than in the other generators. |
| `AccentGlowBlurRadius`, `AccentGlowOpacity` | `0.04`, `0.35` | Settings of the accent glow. |
| `ClusterCount` | `8` | Number of clusters, including the large ones, from 1 to 16. |
| `LargeClusters` | `2` | Number of large clusters, from 0 to 16. It cannot be greater than `ClusterCount`. |
| `MinLargeClusterCells`, `MaxLargeClusterCells` | `260`, `420` | Bounds on the number of cells in a large cluster, from 1 to 2000. |
| `MinClusterCells`, `MaxClusterCells` | `20`, `70` | Bounds on the number of cells in a small cluster, from 1 to 2000. |
| `HoneyWeight`, `HalftoneWeight` | `1`, `1` | Relative weights of the cluster styles, from 0 to 100. At least one must be greater than zero. |
| `HalftoneMinScale` | `0.3` | Size of the smallest cells of a halftone cluster or a fringe, as a fraction of full size, from 0.1 to 1. |
| `HoneyFill` | `0.45` | Fraction of the cells of a honey cluster that its patches fill, from 0 to 1. |
| `FringeRings` | `2` | Width in cells of the fringe of each honey cluster, from 0 to 8. Zero turns the fringe off. |
| `InfectedClusters` | `1` | Number of clusters that the infection spreads into, from 0 to 16. |
| `InfectionFraction` | `0.35` | Fraction of the cells of an infected cluster that the infection covers, from 0 to 1. The infection always covers the cells where a ribbon enters the cluster. Zero turns the infection off. |
| `Traces` | `true` | Draws the ribbons. If it is false, the hive has no ribbons. |
| `RibbonTraces` | `4` | Greatest number of traces in a ribbon, from 2 to 8. |
| `RibbonLines` | `2` | Number of parallel lines in each trace of a ribbon, from 1 to 4. |
| `LoopFill` | `0` | Fraction of each empty space that loops fill, from 0 to 1. Zero turns the loops off. |
| `LoopLines` | `3` | Number of parallel lines in each loop, from 1 to 4. |
| `Pitch` | `0.12` | Distance between neighboring lattice positions. |
| `Grout` | `0.012` | Width of the gap between the hexagons of neighboring cells. |
| `ComponentStrokeWidth` | `0.006` | Outline width of the hexagons. |
| `TraceStrokeWidth` | `0.006` | Width of each line of a ribbon or a loop. |
| `TraceSpacing` | `0.018` | Distance between the centerlines of the lines of one ribbon trace or one loop. |
| `Seed` | `nil` | Seed for reproducible output. If it is nil, `Generate` chooses a new seed. |

`Validate` rejects a combination of `Pitch`, `Grout`, `ComponentStrokeWidth`, `TraceSpacing`, `TraceStrokeWidth`, and `RibbonLines` in which a ribbon trace does not fit inside a full-size cell. A ribbon trace can end only at a cell that is large enough to hold it, so a hive with a small `HalftoneMinScale` or many `RibbonLines` has fewer places where ribbons can end. If `LoopFill` is greater than zero, `Validate` also rejects a `LoopLines` value for which a loop does not fit inside a full-size cell, because the lines of neighboring rings would then run into each other or into the clusters.
