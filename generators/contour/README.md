# `generators/contour`

The `contour` package generates artwork that resembles a topographic map. It builds a landscape in memory, floods its lowest part with a sea, finds the lakes and rivers on it, and draws the result on the shared hexagonal grid. The land appears in the base color as contour lines, as a halftone of filled hexagons that grow with the height, or as a halftone that shades the slopes as if a light shone on them from the northwest. The water appears in the accent color as depth contours, as rings that follow the shore, or as a halftone whose dots grow with the depth. Rivers are rows of accent-colored dots that run downhill into the water. The [examples](examples/README.md) show the styles and the range of landscapes that the options produce.

The package uses `github.com/sector-f/hexgrid` to render the map, so the output uses the same components, traces, and glow as the other generators. The generator never draws the background grid.

## Usage

```go
package main

import (
	"log"
	"os"

	"github.com/sector-f/hexgrid/generators/contour"
)

func main() {
	options := contour.DefaultOptions()
	options.Background = "#0b0b16"
	options.LandStyle = contour.LandContours
	options.Seed = new(int64(42))

	svg, err := contour.Generate(options)
	if err != nil {
		log.Fatal(err)
	}
	if err := os.WriteFile("contour.svg", []byte(svg), 0o644); err != nil {
		log.Fatal(err)
	}
}
```

`GenerateContext` works like `Generate`, but it stops and returns an error that wraps `ctx.Err()` if the context ends during generation. `GenerateScene` builds the `hexgrid.Scene` that `GenerateContext` would render and returns it without rendering it, so that a program can change the scene or combine it with its own components before it calls `hexgrid.Render`. `Options.Validate` reports the error that `Generate` would return for invalid options. The SVG records its options and seed in a metadata element, and `OptionsFromMetadata` recovers them. The [top-level README](../../README.md#generation-metadata) describes the metadata.

## Generation model

### Terrain

The generator builds the terrain as a raster of heights with 20 pixels per inch. The resolution does not depend on the pitch, so the same seed and canvas size give the same landscape at every pitch, and a smaller pitch only draws it in more detail.

The generator first sums two kinds of Perlin noise. Fractal noise forms rolling hills whose largest features are about `FeatureSize` across. Ridged noise, which turns the zero crossings of the noise into sharp crests, forms mountain ranges. A third, broader noise confines the ranges to part of the map, so that the map has both lowlands and mountains, and `Mountains` sets the weight of the ranges. More noise warps the coordinates of both kinds by up to `Warp` times the feature size, so that the hills and ranges bend and branch instead of looking like round blobs.

Rivers then cut valleys into the terrain. The generator follows the stream power law of fluvial geomorphology, which says that a river lowers its bed at a rate proportional to the square root of the area that drains through it, times the slope. Large rivers therefore cut deep valleys, small streams cut shallow gullies, and the valleys join into branching networks like the ones on real maps. The generator runs 40 time steps. In each step, it finds where the water from each pixel goes, adds up the area that drains through each pixel, and lowers each pixel toward the pixel downstream with the implicit scheme of Braun and Willett (2013), which stays stable for any strength. The water drains into the edges of the raster and into the lowest `WaterFraction` of it, which later becomes the sea, and those pixels keep their heights. After each step, the generator moves each pixel a little toward the average of its neighbors, which rounds the narrow channels into V-shaped valleys and smooths the sea floor. `Erosion` scales the rate of the erosion, and a value of 0 turns the erosion off.

### Sea and lakes

The generator samples the terrain at the center of each cell of the lattice. It sets the sea level so that `WaterFraction` of the cells lie at or below it. The generator samples only the cells inside the outline, so `WaterFraction` measures the water that the image shows. Each connected group of those cells is a body of sea water. The generator turns a body that covers less than `MinLakeArea` into land just above sea level, so that the map shows no puddles, but it always keeps the largest body. The map therefore always shows some water.

The generator then finds the basins on land that have no outlet, with the priority-flood algorithm of Barnes, Lehman, and Mulla (2014). The flood starts at the sea and at the cells along the edges of the outline, and it always spreads next from the lowest cell that it has reached. A cell that the flood reaches from a higher cell lies in a basin, and the water in the basin rises to the height where the basin spills over. A basin that covers at least `MinLakeArea` becomes a lake with a flat surface at that height. The generator fills a smaller basin up to its rim instead.

### Rivers

Water runs from each cell to the neighbor with the lowest water level. On a flat, such as a lake, the water follows the path of the flood back to the outlet. The generator counts the cells whose water drains through each cell, and a river runs through each cell of dry land that drains at least `RiverArea`. Every river therefore continues downhill until it reaches the sea, a lake, or the edge of the outline. The generator draws the cells of a river as accent-colored dots. At the source of a river, a dot's size lies 40% of the way from `HalftoneMinScale` of full size to full size, and the dots grow until they reach full size where 40 times `RiverArea` drains through the river. A `RiverArea` of 0 turns the rivers off.

### Land styles

`LandStyle` selects how the generator draws the land:

- **`contours`** draws contour lines in the base color. The lowest line runs one contour interval above the sea, and the interval is the height from the sea to the highest point divided by `ContourLevels`. Every `IndexEvery`th line is an index line with `IndexLines` parallel lines, and the other lines have `ContourLines` lines.
- **`halftone`** draws each cell of dry land as a filled hexagon whose size grows with the height, in `HalftoneLevels` steps from `HalftoneMinScale` of full size at the shore to full size at the highest point.
- **`hillshade`** draws each cell of dry land as a filled hexagon whose size grows with the light that falls on the ground from the northwest, 45 degrees above the horizon. A slope that faces the light has full-size dots, a slope that faces away from it has the smallest dots, and flat ground has dots of medium size. `HillshadeRelief` exaggerates the slopes before the generator shades them, and a larger value makes deeper shadows.

### Water styles

`WaterStyle` selects how the generator draws the water in the accent color. The sea and the lakes use the same style, and the depth of a lake counts from its own surface.

- **`contours`** draws depth contours. The first line runs along the shore inside the water, and each later line runs where the water is one depth interval deeper. The depth interval is `WaterInterval` times the contour interval on land.
- **`rings`** draws rings that follow the shore, like the water lines on an old chart. The first ring runs along the shore inside the water, and each later ring runs one cell inside the ring before it, whatever the depth.
- **`halftone`** draws each cell of water as a filled hexagon whose size grows with the depth, in steps of the depth interval, so that the dots form bands like depth contours. The shallowest dots are slightly larger than `HalftoneMinScale` of full size, so that shallow water stays visible.

The `contours` and `rings` styles draw at most `WaterLines` lines, including the shore. The shore is an index line if `IndexEvery` is greater than zero.

### Contour lines

Each contour line, on land or in the water, is a trace that follows the axes of the lattice. A line that encloses a hill, a hollow, or a deep part of the water is a closed loop with no terminal pad. A line that reaches an edge of the outline runs straight past that edge, so the image crops its ends. The generator traces the lines with the same ring tracing as the loops of the [hive generator](../hive/README.md#loops), but every edge of the outline is open, so the lines run off all four sides, including the slanted sides of a narrower top or bottom.

The generator peels the land one level at a time. The region of level 1 holds the cells more than one contour interval above the sea, and the generator traces its edges as the lines of level 1. The region of each later level holds the cells of the region below it that lie one step inside that region's edge and lie above the new level. Each line therefore runs at least one cell inside the line below it, so two lines never share a cell or touch. Where the ground climbs more than one interval in the width of one cell, as on a cliff, the higher lines move uphill by a cell or more to make room, and a hilltop too small to hold a loop of six cells has no line.

A lake is flat, so a contour line below the surface of a lake runs around the lake rather than through it. A contour line that reaches a river ends at the outline of the river's dot, and it continues on the far side of the river. The lines therefore bend upstream into a V where they cross a valley, as they do on real maps. In the `contours` land style with the `halftone` water style, a contour line that reaches the water also ends at the outline of a water dot.

## Options

All lengths are in inches, and all areas are in square inches.

`Options` embeds the shared option types of [`generators/genopts`](../genopts/genopts.go): `genopts.Canvas` and `genopts.Palette`. You read and assign their fields directly, as in `options.Width = 12`, but a composite literal must name the embedded type, as in `contour.Options{Canvas: genopts.Canvas{Width: 12}}`. Start from `DefaultOptions` and change the fields that you need, because a literal leaves every field that it omits at zero.

| Option | Default | Meaning |
| --- | --- | --- |
| `Width`, `Height` | `10`, `8` | Canvas size. |
| `TopWidth`, `BottomWidth` | `0`, `0` | Widths of the top and bottom edges of the design, in inches. A width of 0 uses the full canvas width. The [top-level README](../../README.md#outline) describes the outline. |
| `Orientation` | `"pointy"` | Hexagon orientation, either `"pointy"` or `"flat"`. |
| `BaseColor` | `"#F2B035"` | Color of the land. |
| `AccentColor` | `"#3DF2FF"` | Color of the water and the rivers. |
| `Background` | `"none"` | Canvas fill. |
| `BaseGlow` | `false` | Neon glow on the land. |
| `AccentGlow` | `true` | Neon glow on the water and the rivers. |
| `BaseGlowBlurRadius`, `BaseGlowOpacity` | `0.03`, `0.3` | Settings of the base glow. Glow on filled hexagons is much stronger than glow on lines, so the default opacity is lower than in the generators that draw only lines. |
| `AccentGlowBlurRadius`, `AccentGlowOpacity` | `0.04`, `0.35` | Settings of the accent glow. |
| `FeatureSize` | `4` | Size of the largest hills and mountain ranges, from 0.5 to 100. |
| `Mountains` | `0.9` | Weight of the mountain ranges against the rolling hills, from 0 to 4. Zero leaves only the hills. |
| `Warp` | `0.4` | How far the generator bends the landforms, as a fraction of the feature size, from 0 to 2. |
| `Erosion` | `1` | How deeply the rivers cut their valleys into the terrain, from 0 to 10. Zero turns the erosion off. |
| `WaterFraction` | `0.2` | Fraction of the cells that lie under the sea, from 0.01 to 0.9. |
| `MinLakeArea` | `0.1` | Area of the smallest lake or body of sea water, from 0 to 100. The largest body of sea water stays whatever its size. |
| `RiverArea` | `1.3` | Area that must drain through a cell for a river to run through it, from 0 to 1000. Zero turns the rivers off. |
| `LandStyle` | `"hillshade"` | Style of the land: `"contours"`, `"halftone"`, or `"hillshade"`. |
| `WaterStyle` | `"halftone"` | Style of the water: `"contours"`, `"rings"`, or `"halftone"`. |
| `ContourLevels` | `36` | Number of contour intervals between the sea and the highest point, from 2 to 200. |
| `IndexEvery` | `5` | Interval of the index lines, from 0 to 50. Every `IndexEvery`th contour line is an index line. Zero draws no index lines. |
| `ContourLines`, `IndexLines` | `1`, `2` | Number of parallel lines in each contour line and in each index line, from 1 to 4. |
| `WaterInterval` | `1` | Depth interval of the depth contours and of the steps of the water halftone, as a multiple of the contour interval on land, from 0.1 to 10. |
| `WaterLines` | `8` | Greatest number of depth contours or rings, including the shore, from 1 to 100. |
| `HalftoneLevels` | `8` | Number of dot sizes on land in the `halftone` land style, from 2 to 100. |
| `HalftoneMinScale` | `0.3` | Size of the smallest halftone dots, as a fraction of full size, from 0.1 to 1. |
| `HillshadeRelief` | `20` | Factor by which the `hillshade` land style exaggerates the slopes, from 1 to 200. |
| `Pitch` | `0.1` | Distance between neighboring lattice positions. |
| `Grout` | `0.01` | Width of the gap between the hexagons of neighboring cells. |
| `ComponentStrokeWidth` | `0.005` | Outline width of the hexagons. |
| `TraceStrokeWidth` | `0.006` | Width of each line of a contour. |
| `TraceSpacing` | `0.016` | Distance between the centerlines of the lines of one contour. |
| `Seed` | `nil` | Seed for reproducible output. If it is nil, `Generate` chooses a new seed. |

If the map draws any lines, which it does in the `contours` land style and in the `contours` and `rings` water styles, `Validate` rejects a combination of `Pitch`, `Grout`, `ComponentStrokeWidth`, `TraceSpacing`, `TraceStrokeWidth`, and line counts in which the widest contour does not fit inside a cell of full size. Neighboring contour lines run one cell apart, so their lines would otherwise run into each other.
