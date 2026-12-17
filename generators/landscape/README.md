# `generators/landscape`

The `landscape` package generates artwork that shows a landscape in perspective, as a halftone on the shared hexagonal grid. It builds a world of hills and mountain ranges in memory, lets rivers cut valleys into it, and floods its lowest parts with a sea and lakes. It then places a camera in the world and casts rays from the camera through the cells of the lattice. Each cell becomes a filled hexagon whose size shows how bright the land, the water, the sky, or the sun is behind it, like a dot of a printed photograph. Haze mixes the colors of distant land and water into the color of the sky. The [examples](examples/README.md) show several scenes.

The package builds its terrain with the same code as the [contour generator](../contour/README.md#terrain), which lives in `internal/terrain`. It uses `github.com/sector-f/hexgrid` to render the image, so the output uses the same components and glow as the other generators. The generator never draws the background grid.

## Usage

```go
package main

import (
	"log"
	"os"

	"github.com/sector-f/hexgrid/generators/landscape"
)

func main() {
	options := landscape.DefaultOptions()
	options.Background = "#0b0b16"
	options.CameraHeading = 90
	options.SunElevation = 8
	options.Seed = new(int64(42))

	svg, err := landscape.Generate(options)
	if err != nil {
		log.Fatal(err)
	}
	if err := os.WriteFile("landscape.svg", []byte(svg), 0o644); err != nil {
		log.Fatal(err)
	}
}
```

`GenerateContext` works like `Generate`, but it stops and returns an error that wraps `ctx.Err()` if the context ends during generation. `GenerateScene` builds the `hexgrid.Scene` that `GenerateContext` would render and returns it without rendering it, so that a program can change the scene or combine it with its own components before it calls `hexgrid.Render`. `Options.Validate` reports the error that `Generate` would return for invalid options. The SVG records its options and seed in a metadata element, and `OptionsFromMetadata` recovers them. The [top-level README](../../README.md#generation-metadata) describes the metadata.

## Units and coordinates

The canvas and the lattice are measured in inches, like the canvases of the other generators. The world is measured in kilometers, except for heights, which are measured in meters. Angles are measured in degrees.

The world's coordinates have their origin at the middle of the world. X grows toward the east, and Y grows toward the north, so `CameraX` and `CameraY` must lie within half of `WorldWidth` and `WorldHeight` of zero. A compass heading of 0 degrees points north, and a heading of 90 degrees points east. `CameraHeading` and `SunAzimuth` both use compass headings.

## Generation model

### World

The generator builds the terrain on a raster with 10 pixels per kilometer, so each pixel is 100 meters across. The terrain sums fractal noise for rolling hills and ridged noise for mountain ranges, warps both so that the landforms bend and branch, and lets rivers cut valleys into the result by the stream power law. The [contour generator's README](../contour/README.md#terrain) describes these steps in detail. The default `FeatureSize` of 8 kilometers spans about as many pixels as the contour generator's default feature size, so the erosion carves valleys of the same shape.

`Relief` sets the height of the highest point above the sea, and the generator scales the rest of the terrain to match. The heightmap is too coarse to show the ground near the camera, so the generator adds fine noise to the land. `Detail` sets the height of this noise, and `DetailSize` sets the size of its largest bumps. The detail fades out toward the water, so that it raises no islands in shallow water.

### Water

The generator sets the sea level so that `WaterFraction` of the raster lies at or below it, and every pixel below the sea level lies under the sea. It then finds the basins without an outlet with the priority-flood algorithm of Barnes, Lehman, and Mulla (2014). The flood starts at the sea and at the edges of the world, and the water in each basin rises to the height where the basin spills over. A basin that covers at least `MinLakeArea` becomes a lake with a flat surface at that height, and a smaller basin stays dry.

`Island` pulls the heights near the edges of the world down toward the lowest point of the terrain. The pull starts 65% of the way from the middle of the world to its edges. An `Island` of 1 lowers the edges all the way, so the world becomes an island in an open sea, whatever the water fraction. A smaller value lowers the edges partway, and a value of 0 leaves the edges as the terrain makes them.

Beyond the edges of the world, the sea continues to the horizon. If `Island` is 0 and the land reaches an edge, the land ends at the edge in a cliff. The haze hides the cliff if the edge lies far from the camera, so a camera near the middle of the default world rarely shows it. A larger world, a shorter `HazeDistance`, or a positive `Island` hides it as well.

### Camera and rays

The camera stands `CameraHeight` above the ground or the water at (`CameraX`, `CameraY`). It looks toward `CameraHeading`, and `CameraTilt` raises or lowers its view. The horizontal axis of the picture always lies level, so the horizon is level too. `FieldOfView` is the angle that the width of the canvas covers, and the height of the canvas covers a proportional angle.

For each cell of the lattice, the generator casts `Samples` by `Samples` rays through evenly spaced points of a square as wide as the pitch. Each ray marches through the world. Each step covers a quarter of the ray's height above the land or the water, so the steps are short near the ground and long high above it. Each step is also at least 20 meters long, and this minimum grows by 2 meters for each kilometer of distance from the camera, because distant ground fills less of the canvas. When a step passes below the surface, the generator halves the step until it finds where the ray meets the surface. After a ray leaves the world, it meets the flat sea, or it meets nothing if it points upward.

Each cell shows the surface that most of its rays meet, and the cell's dot grows with the average brightness of all of its rays, from `HalftoneMinScale` of full size for a brightness of 0 to full size for a brightness of 1. The lattice lies flat on the canvas, so the dots keep the same spacing however far away the land is.

### Light

The sun lies in the direction of `SunAzimuth`, `SunElevation` degrees above the horizon. A ray that meets nothing shows the sun if it points within `SunSize` degrees of the sun, and the sky otherwise. The sky is darkest straight overhead and grows brighter toward the horizon and around the sun.

The land is brightest where it faces the sun. The generator casts a second ray from each point of the land toward the sun, and if that ray meets other land, the point lies in shadow. Light from the sky reaches every point of the land, so flat ground in shadow stays brighter than a steep slope in shadow. If the sun lies below the horizon, it lights only the sky.

The water reflects light. The generator reflects each ray that meets the water and follows the reflection, which shows the land if it meets the land, and the sky and the sun if it meets nothing. The water reflects more light at a grazing angle than when the camera looks down into it, as the Fresnel equations describe. `Waves` tilts the surface of the water with noise, so that the reflection of the sun breaks up into a path of light, and a `Waves` of 0 leaves the water as flat as a mirror.

### Haze and colors

The haze replaces a share of the light from the land and the water with the light of the sky at the horizon, and the share grows with the distance from the camera. At `HazeDistance`, the haze replaces about 63% of the light, and at three times that distance it replaces about 95%. A `HazeDistance` of 0 turns the haze off.

Each layer of the SVG has one color, so the generator draws the haze with `HazeLevels` layers for the land and `HazeLevels` layers for the water. The first layer has the land or water color, the last layer has the sky color, and the layers between mix the two colors in equal steps. Each dot of land or water goes to the layer that is closest to the haze of its rays. The colors are mixed, so the land, water, sky, and sun colors must be hex colors.

The SVG draws the sky first, then the water and the land, and the sun last, so that the sun's glow lies over the sky. Each layer that holds no dots is left out.

### Cost

Generation takes a few seconds with the default options. The erosion takes most of that time, and its cost grows with the area of the world. The rays take the rest, and their cost grows with the number of cells and with the square of `Samples`. A default image holds about 24,000 dots, and its SVG is about 2.7 MB.

## Options

`Options` embeds the shared option type `genopts.Canvas` of [`generators/genopts`](../genopts/genopts.go). You read and assign its fields directly, as in `options.Width = 12`, but a composite literal must name the embedded type, as in `landscape.Options{Canvas: genopts.Canvas{Width: 12}}`. Start from `DefaultOptions` and change the fields that you need, because a literal leaves every field that it omits at zero.

| Option | Default | Meaning |
| --- | --- | --- |
| `Width`, `Height` | `10`, `6` | Canvas size, in inches. |
| `TopWidth`, `BottomWidth` | `0`, `0` | Widths of the top and bottom edges of the design, in inches. A width of 0 uses the full canvas width. The [top-level README](../../README.md#outline) describes the outline. |
| `Orientation` | `"pointy"` | Hexagon orientation, either `"pointy"` or `"flat"`. |
| `LandColor` | `"#F2B035"` | Hex color of the land. |
| `WaterColor` | `"#3DF2FF"` | Hex color of the water. |
| `SkyColor` | `"#8C7BFF"` | Hex color of the sky. The haze mixes the colors of distant land and water into this color. |
| `SunColor` | `"#FFF4D6"` | Hex color of the sun. |
| `Background` | `"none"` | Canvas fill. |
| `LandGlow`, `WaterGlow`, `SkyGlow`, `SunGlow` | `false`, `false`, `false`, `true` | Neon glow on the land, the water, the sky, and the sun. |
| `GlowBlurRadius`, `GlowOpacity` | `0.03`, `0.35` | Settings of every glow. |
| `WorldWidth`, `WorldHeight` | `40`, `40` | Size of the world from west to east and from south to north, in kilometers, from 1 to 500. |
| `FeatureSize` | `8` | Size of the largest hills and mountain ranges, in kilometers, from 1 to 200. |
| `Mountains` | `0.9` | Weight of the mountain ranges against the rolling hills, from 0 to 4. Zero leaves only the hills. |
| `Warp` | `0.4` | How far the generator bends the landforms, as a fraction of the feature size, from 0 to 2. |
| `Erosion` | `1` | How deeply the rivers cut their valleys, from 0 to 10. Zero turns the erosion off. |
| `Relief` | `2500` | Height of the highest point above the sea, in meters, from 10 to 10,000. |
| `WaterFraction` | `0.2` | Fraction of the world that lies under the sea, from 0 to 0.9. |
| `Island` | `0` | How far the edges of the world sink toward the lowest point of the terrain, from 0 to 1. One makes the world an island. |
| `MinLakeArea` | `0.5` | Area of the smallest lake, in square kilometers, from 0 to 1,000. |
| `Detail` | `250` | Height of the fine bumps on the land, in meters, from 0 to 1,000. Zero turns the detail off. |
| `DetailSize` | `0.8` | Size of the largest bumps of the detail, in kilometers, from 0.05 to 10. |
| `Waves` | `0.1` | Steepness of the waves on the water, from 0 to 1. Zero makes the water a flat mirror. |
| `CameraX`, `CameraY` | `0`, `0` | Position of the camera east and north of the middle of the world, in kilometers. |
| `CameraHeight` | `1000` | Height of the camera above the ground or the water under it, in meters, from 1 to 100,000. |
| `CameraHeading` | `0` | Compass direction in which the camera looks, from -360 to 360. |
| `CameraTilt` | `-6` | Angle of the camera above the horizon, from -90 to 90. A negative tilt looks down. |
| `FieldOfView` | `60` | Angle that the width of the canvas covers, from 1 to 150. |
| `SunAzimuth` | `270` | Compass direction of the sun, from -360 to 360. |
| `SunElevation` | `20` | Angle of the sun above the horizon, from -10 to 90. |
| `SunSize` | `2.5` | Angular radius of the sun's disc, from 0 to 20. Zero hides the disc but keeps the light. |
| `HazeDistance` | `20` | Distance over which the haze replaces about 63% of the light, in kilometers, from 0 to 10,000. Zero turns the haze off. |
| `HazeLevels` | `8` | Number of colors from the land or water color to the sky color, from 2 to 32. |
| `HalftoneMinScale` | `0.15` | Size of the smallest dots, as a fraction of full size, from 0.1 to 1. |
| `Samples` | `3` | Number of rays through each cell along each axis, from 1 to 6. |
| `Pitch` | `0.05` | Distance between neighboring lattice positions, in inches. |
| `Grout` | `0.01` | Width of the gap between the hexagons of neighboring cells, in inches. |
| `ComponentStrokeWidth` | `0.005` | Outline width of the hexagons, in inches. |
| `Seed` | `nil` | Seed for reproducible output. If it is nil, `Generate` chooses a new seed. |
