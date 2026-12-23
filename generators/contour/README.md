# Contour generator

![A contour map](../../cmd/hexgrid/internal/servecmd/web/images/contour.svg)

The contour generator draws a topographic map of an imaginary landscape. The land appears in the base color, and the sea, the lakes, and the rivers appear in the accent color. You can draw the map as contour lines, as a halftone of dots, or as a mix of the two.

This README assumes that you know the terms that the [repository README](../../README.md#what-every-generator-has-in-common) introduces, such as *pitch*, *base color*, and *accent color*.

## Make an image

Run `hexgrid serve` and open the Contour page to change the options and see the result immediately. To write an SVG file from the command line, run the following command:

```sh
hexgrid contour --seed 1 -o contour.svg
```

## How the generator builds the picture

The generator works in two steps. First, it invents a landscape. It raises rolling hills and mountain ranges, lets rivers cut valleys into them, and floods the lowest part of the land with a sea. Basins that have no outlet fill up and become lakes, and rivers run downhill from the high ground into the water.

Second, it draws that landscape on the grid. `--land-style` chooses how the land looks:

- **`hillshade`** (the default) draws a dot in every cell of land and sizes the dot by how much light falls on the ground from the northwest. Slopes that face the light have large dots, and slopes that face away have small dots, so the mountains look three-dimensional.
- **`halftone`** draws a dot in every cell of land and sizes the dot by the height of the ground.
- **`contours`** draws contour lines, which join points of equal height.

`--water-style` chooses how the water looks:

- **`halftone`** (the default) sizes each dot by the depth of the water.
- **`contours`** draws lines of equal depth.
- **`rings`** draws lines that follow the shore, like the water lines on an old chart.

`--river-style` chooses how the rivers look:

- **`auto`** (the default) uses `traces` if the land style is `contours` and `dots` otherwise, because a line is hard to see among the dots of the other land styles.
- **`dots`** draws each cell of a river as a dot that grows with the area draining through it.
- **`traces`** draws each river as a line that follows the water down its course and joins its tributaries where they meet.

These two maps show the same landscape in the default styles and in contour lines:

| Default styles | `--land-style contours --water-style contours` |
| --- | --- |
| ![Hillshade and halftone](examples/02-dark.svg) | ![Contour lines](examples/03-contours.svg) |

The generator builds the landscape at a fixed resolution, so the same seed and canvas size give the same landscape at every pitch. A smaller pitch only draws the landscape in finer detail.

## Options to try first

| Flag | Default | Effect |
| --- | --- | --- |
| `--land-style`, `--water-style`, `--river-style` | `hillshade`, `halftone`, `auto` | Choose the styles that the previous section describes. |
| `--water-fraction` | `0.2` | Sets the share of the map that lies under the sea. A value such as 0.55 gives an archipelago. |
| `--mountains` | `0.9` | Sets how strongly mountain ranges stand out from the rolling hills. A value of 0 leaves only hills. |
| `--feature-size` | `4` | Sets the size of the largest hills and ranges, in inches. |
| `--erosion` | `1` | Sets how deeply the rivers cut their valleys. A value of 0 turns erosion off. |
| `--river-area` | `1.3` | Sets how much land must drain into a river before the generator draws it. A smaller value draws more rivers, and 0 draws none. |
| `--contour-levels` | `36` | Sets the number of contour lines between the sea and the highest point. |
| `--pitch` | `0.1` | Sets the size of the cells, and with it, the level of detail. |

`--background-tiles` accepts `regions`, `shield`, and `holo` to show the parts of the design behind the lines. Here, they show the height of the land and the depth of the water. `--tile-damage` breaks some of the `holo` tiles.

The contour generator never draws the background grid, because the dots and the contour lines already follow it. The [`hexgrid contour` reference](../../cmd/hexgrid/README.md#hexgrid-contour) lists every flag, and the [examples](examples/README.md) show the commands for several maps.

## Use the package from Go

```go
options := contour.DefaultOptions()
options.Background = "#0b0b16"
options.LandStyle = contour.LandContours
options.WaterStyle = contour.WaterRings
options.Seed = new(int64(1))

svg, err := contour.Generate(options)
```

`Generate` returns the SVG document as a string. Start from `DefaultOptions` and change only the fields that you need. [`options.go`](options.go) documents every field.
