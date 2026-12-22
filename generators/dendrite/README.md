# Dendrite generator

![A dendrite image](../../cmd/hexgrid/internal/servecmd/web/images/dendrite.svg)

The dendrite generator grows branching trees, such as lightning, coral, plant roots, or nerve cells. Thin twigs join into thicker limbs on their way back to the root, and the main branch of each large tree uses the accent color. The trees never touch each other, so no two traces cross.

This README assumes that you know the terms that the [repository README](../../README.md#what-every-generator-has-in-common) introduces, such as *component*, *trace*, *pitch*, and *accent color*.

## Make an image

Run `hexgrid serve` and open the Dendrite page to change the options and see the result immediately. To write an SVG file from the command line, run the following command:

```sh
hexgrid dendrite --seed 3 -o dendrite.svg
```

## How the generator builds the picture

The generator grows one tree from each root. By default, the image has one root at the center of the canvas. `--root-count` adds more roots, and `--root-placement` chooses where they go: near the `center`, `scattered` over the canvas, along any `edge`, or along one edge (`top`, `bottom`, `left`, or `right`).

`--growth` chooses one of two ways to grow the trees, and the choice changes the look of the image more than any other option:

- **`aggregation`** (the default) releases particles one at a time. Each particle wanders at random until it touches a tree, and then it sticks and becomes part of the tree. The tips of the branches catch most of the particles, so the trees grow into jagged, fractal shapes like lightning and coral.
- **`colonization`** scatters target points over the canvas, and the nearest branches grow toward them. The branches come out smoother and longer, like roots or the dendrites of a nerve cell.

| `--growth aggregation --root-placement top` | `--growth colonization --root-placement bottom` |
| --- | --- |
| ![Lightning](examples/03-lightning.svg) | ![Roots](examples/06-roots.svg) |

After the trees stop growing, the generator removes the shortest twigs and draws what remains. Each branch has a rank. A twig has rank 1, and where two branches of the same rank join, the branch toward the root ranks one higher. The branches of the highest rank have `--max-lines` parallel traces, and each lower rank has one trace fewer, down to a single trace. The generator draws each root as a large component, each fork as a small component, and each tip as a terminal pad.

## Options to try first

| Flag | Default | Effect |
| --- | --- | --- |
| `--growth` | `aggregation` | Chooses `aggregation` or `colonization`, as the previous section describes. |
| `--root-count`, `--root-placement` | `1`, `center` | Set the number of trees and where their roots go. |
| `--density` | `0.3` | Sets how much of the canvas the trees fill. With `colonization`, it sets how many target points the generator scatters, and a low value such as 0.1 gives long, sparse branches. |
| `--stickiness` | `1` | Sets the chance that a wandering particle sticks when it touches a tree. A lower value gives denser, fuzzier trees. Only `aggregation` uses it. |
| `--reach` | `5` | Sets how far away a target point can pull on a branch. A larger reach gives longer, straighter branches. Only `colonization` uses it. |
| `--branch-threshold` | `4` | Removes twigs that are smaller than this. A larger value gives cleaner trees. |
| `--growth-step` | `1` | Sets how far a branch runs before it can turn or fork, from 1 to 4. A larger step gives a more engineered look. |
| `--accent-trees` | `1` | Sets how many trees draw their main branch in the accent color. |

`--background-tiles` accepts `regions`, `shield`, and `holo` to show the parts of the design behind the lines. Here, they show the surroundings of each limb, and the main branch has the accent color. `--tile-damage` breaks some of the `holo` tiles.

The [`hexgrid dendrite` reference](../../cmd/hexgrid/README.md#hexgrid-dendrite) lists every flag, and the [examples](examples/README.md) show the commands for several kinds of trees.

## Use the package from Go

```go
options := dendrite.DefaultOptions()
options.Background = "#0b0b16"
options.AccentGlow = true
options.Growth = dendrite.GrowthColonization
options.Seed = new(int64(3))

svg, err := dendrite.Generate(options)
```

`Generate` returns the SVG document as a string. Start from `DefaultOptions` and change only the fields that you need. [`options.go`](options.go) documents every field.
