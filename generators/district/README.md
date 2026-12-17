# `generators/district`

The `district` package generates artwork that resembles a city map on the shared hexagonal grid. The generator divides the canvas into districts, draws the border between each pair of neighboring districts as a bundle of parallel traces in an accent color, and fills each district with components ("buildings") and traces ("streets") in one of four styles.

The package uses `github.com/sector-f/hexgrid` to render the map, so the output uses the same components, trace bundles, terminal pads, glow, and background grid as the other generators.

## Usage

```go
package main

import (
	"log"
	"os"

	"github.com/sector-f/hexgrid/generators/district"
)

func main() {
	options := district.DefaultOptions()
	options.Background = "#0b0b16"
	options.BaseColor = "#2bd9e6"
	options.AccentColor = "#ff3fb4"
	options.AccentGlow = true
	options.DistrictCount = 12
	options.Seed = new(int64(42))

	svg, err := district.Generate(options)
	if err != nil {
		log.Fatal(err)
	}
	if err := os.WriteFile("district.svg", []byte(svg), 0o644); err != nil {
		log.Fatal(err)
	}
}
```

`GenerateContext` works like `Generate`, but it stops and returns an error that wraps `ctx.Err()` if the context ends during generation. `GenerateScene` builds the `hexgrid.Scene` that `GenerateContext` would render and returns it without rendering it, so that a program can change the scene or combine it with its own components before it calls `hexgrid.Render`. `Options.Validate` reports the error that `Generate` would return for invalid options. The SVG records its options and seed in a metadata element, and `OptionsFromMetadata` recovers them. The [top-level README](../../README.md#generation-metadata) describes the metadata.

## Generation model

### Districts

The generator chooses `DistrictCount` seed positions with Mitchell's best-candidate algorithm, which keeps the seeds well separated. It then builds a Voronoi diagram of the seeds, in which each part of the canvas belongs to the district whose seed is nearest.

The diagram assigns the triangles of the lattice to districts, rather than the lattice positions. Each line between two neighboring positions separates two triangles, so every border between districts runs along lattice lines, where a trace can follow it. The generator measures distance with the hex distance, which counts steps between neighboring positions. The circles of the hex distance are hexagons whose sides follow the lattice lines, so most borders become straight lattice lines.

The generator assigns the districts on a coarser copy of the lattice, whose lines are every `BorderStep` lines of the real lattice, and each small triangle takes the district of the coarse triangle that contains it. A border that cannot follow a single lattice line therefore turns at most every `BorderStep` positions instead of zigzagging at every position. A smoothing pass then moves each coarse triangle that has neighbors from one other district on two of its three sides into that district. That pass removes single-triangle teeth and rows of alternating triangles.

### Borders and junctions

A junction is a position where three or more districts meet or where a border reaches the edge of the canvas. The generator places a small component at each junction and draws each border between two junctions as a bundle of `BorderLines` traces. The borders and junctions form a separate layer that the renderer draws above the districts in `AccentColor` with its own glow settings.

### District styles

The generator places buildings and streets only at positions whose six surrounding triangles all belong to one district, so nothing touches a border. Each district receives a random style in proportion to the four style weights:

| Style | Weight option | Contents |
| --- | --- | --- |
| Grid | `GridWeight` | A regular street grid that follows two or three lattice directions, with a spacing between `MinStreetSpacing` and `MaxStreetSpacing` steps. A small component marks each intersection. A street that leaves the last intersection ends at a terminal pad. If a street crosses the district without meeting another street, the generator draws it with a terminal pad at each end. Buildings fill the blocks with a probability of `BuildingDensity`. |
| Hub | `HubWeight` | A large landmark near the district's seed. Three to six avenues of two or three traces radiate from the landmark, short side streets branch from the avenues, and scattered buildings fill some of the remaining space. |
| Industrial | `IndustrialWeight` | A few large buildings that bundles of one to three traces connect. A router finds paths that prefer straight runs, and the connections form a spanning tree with occasionally one extra connection. |
| Park | `ParkWeight` | A monument inside a hexagonal ring path, a few short winding trails, and sparse small buildings. |

If a district is too small for a hub's landmark, the generator fills it as a park.

The generator keeps track of every position that a component or trace uses, and no trace passes through a position that another component or trace uses. Two lattice lines can meet only at a position, so the traces never cross.

## Options

All dimensions are in inches. The sizes of the components are fractions of `Pitch`, so changing the pitch scales the whole map.

`Options` embeds the shared option types of [`generators/genopts`](../genopts/genopts.go): `genopts.Canvas`, `genopts.Palette`, `genopts.Lattice`, and `genopts.BackgroundGrid`. You read and assign their fields directly, as in `options.Pitch = 0.2`, but a composite literal must name the embedded type, as in `district.Options{Lattice: genopts.Lattice{Pitch: 0.2}}`. Start from `DefaultOptions` and change the fields that you need, because a literal leaves every field that it omits at zero.

| Option | Default | Meaning |
| --- | --- | --- |
| `Width`, `Height` | `10`, `8` | Canvas size. |
| `TopWidth`, `BottomWidth` | `0`, `0` | Widths of the top and bottom edges of the design, in inches. A width of 0 uses the full canvas width. The [top-level README](../../README.md#outline) describes the outline. |
| `Orientation` | `"pointy"` | Hexagon orientation, either `"pointy"` or `"flat"`. |
| `BaseColor` | `"#396CF8"` | Color of the buildings and streets. |
| `AccentColor` | `"#E0399A"` | Color of the borders and junctions. |
| `GridColor` | `""` | Color of the background grid. If it is empty, the grid uses `BaseColor`. |
| `Background` | `"none"` | Canvas fill. |
| `BaseGlow`, `AccentGlow` | `false` | Neon glow on the base layer and on the border layer. |
| `BaseGlowBlurRadius`, `BaseGlowOpacity` | `0.03`, `0.55` | Settings of the base glow. |
| `AccentGlowBlurRadius`, `AccentGlowOpacity` | `0.05`, `0.6` | Settings of the accent glow. |
| `DistrictCount` | `9` | Number of districts. |
| `BorderLines` | `2` | Number of parallel traces in each border, from 1 to 3. |
| `BorderStep` | `3` | Shortest distance in lattice steps between two turns of a border, from 1 to 4. |
| `GridWeight`, `HubWeight`, `IndustrialWeight`, `ParkWeight` | `4`, `2`, `2`, `1` | Relative probabilities of the district styles. Each weight must be from 0 to 1000, and at least one weight must be positive. |
| `BuildingDensity` | `0.55` | Probability that a free position in a grid district holds a building. The other styles use a fraction of this value. |
| `MinStreetSpacing`, `MaxStreetSpacing` | `2`, `4` | Range of the street spacing in grid districts, from 2 to 8 steps. |
| `Pitch` | `0.22` | Distance between neighboring lattice positions. |
| `ComponentStrokeWidth` | `0.008` | Outline width of the components. |
| `ComponentMiddleHexagonScale`, `ComponentInnerHexagonScale` | `0.60`, `0.34` | Sizes of the inner outlines of double and triple components, relative to the outer radius. |
| `TraceStrokeWidth` | `0.007` | Width of each trace. |
| `TraceSpacing` | `0.026` | Distance between the centerlines of parallel traces. |
| `NodeRadius` | `0.012` | Radius of the terminal pads at dead ends. |
| `ShowBackgroundGrid` | `false` | Draws the background hexagon grid. |
| `GridStrokeWidth` | `0.003` | Outline width of the background hexagons. |
| `Seed` | `nil` | Seed for reproducible output. If it is nil, `Generate` chooses a new seed. |

`Validate` rejects a combination of `Pitch`, `TraceSpacing`, and `BorderLines` in which a bundle is too wide for the junctions or the street intersections. If you reduce the pitch, reduce the trace spacing and stroke widths as well.
