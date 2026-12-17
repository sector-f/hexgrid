# `generators/dendrite`

The `dendrite` package generates branching, tree-shaped artwork on the shared hexagonal grid. The generator grows one tree from each of several roots with one of two algorithms. [Diffusion-limited aggregation](https://en.wikipedia.org/wiki/Diffusion-limited_aggregation) gives fractal shapes like lightning and coral, and [space colonization](https://algorithmicbotany.org/papers/colonization.egwnp2007.html) gives smoother shapes like roots and neural arbors. Each branch's number of parallel traces follows its [Strahler order](https://en.wikipedia.org/wiki/Strahler_number), so twigs merge into thicker limbs on the way to the root. The generator draws the main branch of each large tree in an accent color. The trees never share a cell, so the traces never cross. The [examples](examples/README.md) show the range of trees that the options produce.

The package uses `github.com/sector-f/hexgrid` to render the trees, so the output uses the same components, trace bundles, terminal pads, glow, and background grid as the other generators.

## Usage

```go
package main

import (
	"log"
	"os"

	"github.com/sector-f/hexgrid/generators/dendrite"
)

func main() {
	options := dendrite.DefaultOptions()
	options.Background = "#0b0b16"
	options.AccentGlow = true
	options.RootPlacement = dendrite.RootPlacementTop
	options.Seed = new(int64(42))

	svg, err := dendrite.Generate(options)
	if err != nil {
		log.Fatal(err)
	}
	if err := os.WriteFile("dendrite.svg", []byte(svg), 0o644); err != nil {
		log.Fatal(err)
	}
}
```

`GenerateContext` works like `Generate`, but it stops and returns an error that wraps `ctx.Err()` if the context ends during generation. `GenerateScene` builds the `hexgrid.Scene` that `GenerateContext` would render and returns it without rendering it, so that a program can change the scene or combine it with its own components before it calls `hexgrid.Render`. `Options.Validate` reports the error that `Generate` would return for invalid options. `Generate` also returns an error if no branch holds enough cells to pass `BranchThreshold`, which can happen with sparse attractors or a large threshold. The SVG records its options and seed in a metadata element, and `OptionsFromMetadata` recovers them. The [top-level README](../../README.md#generation-metadata) describes the metadata.

## Generation model

### Growth cells

The trees grow on growth cells, which are the lattice positions whose two coordinates are both multiples of `GrowthStep`. Two growth cells are neighbors if they lie `GrowthStep` positions apart on a lattice line, so the branch between them is a straight run of `GrowthStep` steps. Branches can therefore turn or fork only at growth cells. A larger step draws longer straight runs and leaves more space between neighboring branches.

The generator keeps the growth cells at least one pitch from every edge of the outline, which leaves room for the components at the roots.

Each growth cell belongs to at most one tree, and each cell in a tree, except the root, has one parent among its neighbors. The trees therefore never touch except where a branch passes next to another branch, and no two traces cross.

### Roots

`RootPlacement` selects the cells that can hold a root:

| Placement | Cells |
| --- | --- |
| `"center"` | The cells within a fifth of the shorter canvas side from the center. If the outline has a narrower top or bottom, the generator uses the diameter of the largest circle around the center that fits inside the outline in place of the shorter side. The first root is always the cell nearest the center, so a single root sits at the center. |
| `"scattered"` | Every cell. |
| `"edge"` | Every cell on the edge of the outline. A cell lies on the edge if one of its six neighbors lies outside the outline. |
| `"top"`, `"bottom"`, `"left"`, `"right"` | The edge cells that are nearest to the named edge. The left and right edges are the sides of the outline, which slant if the top and bottom widths differ. |

The generator chooses `RootCount` roots among those cells with Mitchell's best-candidate algorithm, which keeps the roots well separated. If fewer cells qualify than `RootCount`, the generator uses every cell that qualifies.

### Aggregation

With `Growth` set to `"aggregation"`, the generator releases random walkers one at a time. Each walker starts at a random free cell and moves to a random neighbor at each step. When a walker reaches a cell next to a tree, it sticks with probability `Stickiness`, and its cell joins the tree as the child of a random tree cell next to it. Otherwise the walker keeps moving. The tips of the branches reach farther out than the rest of a tree, so the walkers usually touch the tips first, and the trees grow into branching, fractal shapes. The generator stops when the trees fill the fraction `Density` of the growth cells.

A lower stickiness lets a walker slide along a branch and settle deeper in the gaps, so the trees come out denser and fuzzier.

A walker far from the trees would take many steps before it reached them. To save those steps, the generator keeps the distance from every cell to the nearest tree cell. A walker that is `d` steps away from every tree cell cannot touch a tree within `d - 1` steps, so if `d` is at least 3, the walker jumps to a random cell on the ring of cells `d - 1` steps around it. A random walk leaves that ring at a nearly uniform position, so the jump barely changes the shapes of the trees. Near the canvas edge, where part of the ring lies off the canvas, the walker takes a single step instead whenever the chosen cell is off the canvas.

### Colonization

With `Growth` set to `"colonization"`, the generator first places an attractor on each free growth cell with probability `Density`. Each attractor pulls on the tree cell that is nearest to it, if that cell is within `Reach` growth cells. The growth then proceeds in rounds. In each round, every tree cell that attractors pull on grows one cell toward the sum of the unit vectors to its attractors. A new tree cell consumes the attractors on it and on its neighbors. The growth stops when no tree cell can grow.

The sum of the pulls usually points between two lattice directions. The generator picks one of the two neighbors in those directions at random, and the probability of each neighbor falls linearly from 1 if the neighbor lies in the direction of the pull to 0 if it lies 60 degrees away from the pull. A branch therefore follows the pull on average and mixes its steps irregularly instead of zigzagging in a regular staircase.

A longer reach lets distant attractors pull on a branch, which gives longer and straighter branches. Fewer attractors give sparser trees with longer branches between the forks. Colonization looks most like roots and arbors at a density of about 0.1.

### Pruning

The generator draws a cell only if the cell and the cells on the branches beyond it, away from the root, number at least `BranchThreshold`. A parent always has more such cells than its child, so the drawn part of each tree is a smaller tree with the same root. A threshold of 1 draws every cell, and a larger threshold trims the short twigs that aggregation in particular grows along every branch.

### Strahler order

A tip is a drawn cell without drawn children, and it has order 1. Where two or more children have the highest order among a cell's children, the order increases by one. Otherwise, the cell keeps the highest order of its children. The branches of the highest order in the whole image have `MaxLines` parallel traces, and each lower order has one trace fewer, down to one trace.

### Drawing

The generator divides each drawn tree into reaches, which run between two nodes. A node is a root, a tip, or a fork, where a cell has two or more drawn children. Each reach becomes one trace bundle, which starts at the component of the node closer to the root:

| Node | Drawing |
| --- | --- |
| Root | A large triple component. Its radius grows with `GrowthStep`. |
| Fork | A small component. It has a double outline if the Strahler order increases there and a single outline otherwise. |
| Tip | A terminal pad, or a small component at the tip of a main branch. |

The main branch of a tree runs from the root to the drawn tip that is the most steps away from the root. The generator draws the main branches of the `AccentTrees` largest trees in `AccentColor`, in a separate layer with its own glow settings. That layer alone draws the components on a main branch, so the base glow does not mix with the accent glow on them. The base layer keeps them only as hidden anchors for the side branches that join the main branch.

## Options

All dimensions are in inches. The sizes of the components are fractions of `Pitch`, so changing the pitch scales the whole image.

`Options` embeds the shared option types of [`generators/genopts`](../genopts/genopts.go): `genopts.Canvas`, `genopts.Palette`, `genopts.Lattice`, and `genopts.BackgroundGrid`. You read and assign their fields directly, as in `options.Pitch = 0.2`, but a composite literal must name the embedded type, as in `dendrite.Options{Lattice: genopts.Lattice{Pitch: 0.2}}`. Start from `DefaultOptions` and change the fields that you need, because a literal leaves every field that it omits at zero.

| Option | Default | Meaning |
| --- | --- | --- |
| `Width`, `Height` | `10`, `8` | Canvas size. |
| `TopWidth`, `BottomWidth` | `0`, `0` | Widths of the top and bottom edges of the design, in inches. A width of 0 uses the full canvas width. The [top-level README](../../README.md#outline) describes the outline. |
| `Orientation` | `"pointy"` | Hexagon orientation, either `"pointy"` or `"flat"`. |
| `BaseColor` | `"#A66CFF"` | Color of most branches and of their components. |
| `AccentColor` | `"#7DF9FF"` | Color of the main branches. |
| `GridColor` | `""` | Color of the background grid. If it is empty, the grid uses `BaseColor`. |
| `Background` | `"none"` | Canvas fill. |
| `BaseGlow`, `AccentGlow` | `false` | Neon glow on the base layer and on the main branches. |
| `BaseGlowBlurRadius`, `BaseGlowOpacity` | `0.03`, `0.55` | Settings of the base glow. |
| `AccentGlowBlurRadius`, `AccentGlowOpacity` | `0.05`, `0.6` | Settings of the accent glow. |
| `Growth` | `"aggregation"` | Growth algorithm, either `"aggregation"` or `"colonization"`. |
| `RootCount` | `1` | Number of roots, from 1 to 12. One tree grows from each root. |
| `RootPlacement` | `"center"` | Cells that can hold a root: `"center"`, `"scattered"`, `"edge"`, `"top"`, `"bottom"`, `"left"`, or `"right"`. |
| `GrowthStep` | `1` | Number of lattice steps between two places where a branch can turn or fork, from 1 to 4. |
| `Density` | `0.3` | With aggregation, the fraction of the growth cells that the trees fill. With colonization, the probability that a growth cell holds an attractor. It is greater than 0 and at most 1. |
| `Stickiness` | `1` | Probability that a walker sticks to a tree that it touches, from 0.01 to 1. Only aggregation uses it. |
| `Reach` | `5` | Distance in growth cells at which an attractor pulls on a branch, from 2 to 16. Only colonization uses it. |
| `BranchThreshold` | `4` | Number of cells that a cell and the branches beyond it must hold before the generator draws the cell, from 1 to 1000. |
| `MaxLines` | `3` | Number of parallel traces in the branches of the highest Strahler order, from 1 to 3. |
| `AccentTrees` | `1` | Number of trees, largest first, whose main branch uses the accent color, from 0 to 12. |
| `Pitch` | `0.16` | Distance between neighboring lattice positions. |
| `ComponentStrokeWidth` | `0.007` | Outline width of the components. |
| `ComponentMiddleHexagonScale`, `ComponentInnerHexagonScale` | `0.60`, `0.34` | Sizes of the inner outlines of double and triple components, relative to the outer radius. |
| `TraceStrokeWidth` | `0.006` | Width of each trace. |
| `TraceSpacing` | `0.02` | Distance between the centerlines of parallel traces. |
| `NodeRadius` | `0.009` | Radius of the terminal pads at the tips. |
| `ShowBackgroundGrid` | `false` | Draws the background hexagon grid. |
| `GridStrokeWidth` | `0.003` | Outline width of the background hexagons. |
| `Seed` | `nil` | Seed for reproducible output. If it is nil, `Generate` chooses a new seed. |

`Validate` rejects a combination of `Pitch`, `TraceSpacing`, `TraceStrokeWidth`, and `MaxLines` in which the widest bundle does not fit inside the components at the forks. If you reduce the pitch, reduce the trace spacing and stroke widths as well.
