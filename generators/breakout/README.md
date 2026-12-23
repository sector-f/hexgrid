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

A few combinations are worth knowing:

- For a back patch or a T-shirt, use `--min-chips 1 --max-chips 3 --connector-count 0` with `--scale 2`, so that the trees are large and the lines are thick enough to print.
- For a poster, use `--scale 2`. Without it, a large canvas has thousands of pads.
- To show which chip each pad belongs to, use `--background-tiles regions`. The area around each branch is a region, in the color of the branch.
- For connectors on the left and the right, use `--orientation flat`. Connectors follow the straight lines of the grid, so the default orientation has them at the top and the bottom.

The [`hexgrid breakout` reference](../../cmd/hexgrid/README.md#hexgrid-breakout) lists every flag, and the [examples](examples/README.md) show the commands for several boards.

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
