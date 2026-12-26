# Breakout generator

![A routed circuit board](../../cmd/hexgrid/internal/servecmd/web/images/breakout.svg)

The breakout generator draws a circuit board on which a few large chips connect to hundreds of pads. Thick bundles of traces leave the sides of the chips and branch again and again, until a single trace reaches each pad. The name comes from board design, where a breakout is the pattern of traces that leads away from a chip.

This README assumes that you know the terms that the [repository README](../../README.md#what-every-generator-has-in-common) introduces, such as *component*, *trace*, *pitch*, and *accent color*.

## Make an image

Run `hexgrid serve` and open the Breakout page to change the options and see the result immediately. To write an SVG file from the command line, run the following command:

```sh
hexgrid breakout --seed 42 -o breakout.svg
```

## How the generator builds the picture

The generator lays out the board first:

1. It places connectors along the edges. A connector is one or two rows of pins with a bracket around them.
2. It places the chips. Three to six sides of each chip can have a branch.
3. It divides the rest of the board into areas and fills each area with rows of pads. Each area has its own distance between the pads, so some parts of the board are denser than others.

Then it routes the pads one at a time. Each trace looks for the cheapest way to a chip or to a trace that is already there, and it joins that trace at a junction. Every cell of the board has a random cost, which makes the traces wander. The generator mostly begins with the pads that are far from a chip, so that their traces become the trunks that the others join.

The number of parallel traces in a bundle grows with the number of pads that it leads to: a bundle has one trace for up to 3 pads, two for up to 15, three for up to 63, and four for more. In rare cases, a pad has no way out, and the generator removes it.

With `--reach`, the branches stop growing at a distance from their chip, so that each chip has a tree with empty space around it. The first chip lies near the middle, or exactly there with `--center-chip`, and the others spread out around it. Each of these chips has five or six branches, and there are no connectors.

At the end, the generator chooses some of the branches and draws them in the accent color, as if they carried a signal.

## Options to try first

| Flag | Default | Effect |
| --- | --- | --- |
| `--min-chips`, `--max-chips` | `2`, `8` | Set the range from which the seed chooses the number of chips. With one or two chips, each branch grows into a huge tree. |
| `--min-pad-spacing`, `--max-pad-spacing` | `3`, `5` | Set the range of the distance between the pads, in grid steps. |
| `--connector-count` | `2` | Sets the number of connectors. With 0, there are none. |
| `--wander` | `0.5` | Sets how much the traces wander, from 0 to 1. With 0, they take the most direct way. |
| `--max-trace-lines` | `4` | Sets the largest number of parallel traces in a bundle, from 1 to 5. |
| `--accent-share` | `0.2` | Sets the approximate share of the pads that connect to an accent-colored branch. |

These options suit boards with short trees:

| Flag | Default | Effect |
| --- | --- | --- |
| `--reach` | `0` | Sets about how far the branches grow, as a share of the shorter side of the canvas, from 0.05 to 3. With 0, they fill the board. On a tall or wide canvas, the branches need more than 1 to get to all edges: about 1.6 suits a poster. |
| `--center-chip` | off | Puts the first chip at the center of the canvas. If there are several chips, it is the largest one, and the others lie around it. |
| `--filled-chips` | off | Fills the chips with lit cells, and fills the junctions. |
| `--ring-count` | `0` | Draws up to 12 large rings around the first chip, in a darker shade of the accent color. |
| `--scatter` | `0` | Scatters small hexagons in the empty parts of the board, from 0 to 1. |

A few combinations are worth knowing:

- For one glowing tree, use `--min-chips 1 --max-chips 1 --min-chip-size 9 --max-chip-size 12 --reach 0.45 --filled-chips --ring-count 5 --scatter 0.5 --accent-share 0`. The **Layout** menu on the Breakout page has this combination and one for several trees.
- For a back patch or a T-shirt, use `--min-chips 1 --max-chips 3 --connector-count 0` with `--scale 2`, so that the trees are large and the lines are thick enough to print.
- For a poster, use `--scale 2`. Without it, a large canvas has thousands of pads.
- To show which chip each pad belongs to, use `--background-tiles regions`. The area around each branch is a region, in the color of the branch.
- For connectors on the left and the right, use `--orientation flat`. Connectors follow the straight lines of the grid, so the default orientation has them at the top and the bottom.

The [`hexgrid breakout` reference](../../cmd/hexgrid/README.md#hexgrid-breakout) lists every flag, and the [examples](examples/README.md) show the commands for several boards.

## Light

The generator also records how bright each part of the board is. The normal image does not show this, but `--light-output` writes it to a second SVG, in the same place on a black canvas:

```sh
hexgrid breakout --seed 3 --background '#07070f' --reach 0.4 --filled-chips --ring-count 5 -o breakout.svg --light-output light.svg
```

The [`hexgrid screen`](../../cmd/hexgrid/README.md#hexgrid-screen) subcommand combines the two images into a picture of a lit screen. The Breakout page of `hexgrid serve` shows this picture if you choose Screen above the preview. To see the light alone, also turn on *Preview only the light*. The junctions have the same color as the traces. To give the cells of filled chips more color, lower `--line-size` for `hexgrid screen`, or **Largest shape to draw like a line** on the page. Every branch, every cell in a chip, and every scattered hexagon has its own brightness, which the seed chooses.

These flags set how bright the parts are, from 0 for no light to 1 for fully lit:

| Flag | Default | Parts |
| --- | --- | --- |
| `--trace-light` | `0.8` | The traces in the base color, and the connectors' brackets. |
| `--signal-light` | `1` | The traces in the accent color. |
| `--pad-light` | `1` | The pads, the pins, and the junctions. |
| `--chip-light` | `1` | The outlines of the chips. |
| `--core-light` | `0.65` | The cells in filled chips. |
| `--ring-light` | `0.9` | The rings. |
| `--scatter-light` | `0.8` | The scattered hexagons. |
| `--tile-light` | `0.35` | The background tiles, which are darker behind the branches. Only the `shield` and `holo` tiles give off light. |

The light does not affect the normal image, but the metadata records these settings if you change them. If all eight are 0, the defaults apply.

From Go, pass the scene that `breakout.GenerateScene` returns to `hexgrid.RenderLight`.

## Use the package from Go

```go
options := breakout.DefaultOptions()
options.Background = "#0b0b16"
options.AccentGlow = true
options.MaxChips = 3
options.Seed = new(int64(42))

svg, err := breakout.Generate(options)
```

`Generate` returns the SVG document as a string. Start from `DefaultOptions` and change only the fields that you need. [`options.go`](options.go) documents every field.
