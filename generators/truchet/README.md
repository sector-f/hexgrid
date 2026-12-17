# `generators/truchet`

The `truchet` package generates Truchet-tile artwork on the shared hexagonal grid. The generator covers the canvas with hexagonal tiles, and each tile joins the midpoints of its six sides in pairs with short traces. The traces of neighboring tiles meet at the midpoints that the tiles share, so they combine into long, winding curves and closed loops that never cross. The [examples](examples/README.md) show the range of patterns that the options produce.

The package uses `github.com/sector-f/hexgrid` to render the pattern, so the output uses the same components, trace bundles, terminal pads, glow, and background grid as the other generators.

## Usage

```go
package main

import (
	"log"
	"os"

	"github.com/sector-f/hexgrid/generators/truchet"
)

func main() {
	options := truchet.DefaultOptions()
	options.Background = "#0b0b16"
	options.AccentGlow = true
	options.StraightProbability = 0.5
	options.Seed = new(int64(42))

	svg, err := truchet.Generate(options)
	if err != nil {
		log.Fatal(err)
	}
	if err := os.WriteFile("truchet.svg", []byte(svg), 0o644); err != nil {
		log.Fatal(err)
	}
}
```

`GenerateContext` works like `Generate`, but it stops and returns an error that wraps `ctx.Err()` if the context ends during generation. `GenerateScene` builds the `hexgrid.Scene` that `GenerateContext` would render and returns it without rendering it, so that a program can change the scene or combine it with its own components before it calls `hexgrid.Render`. `Options.Validate` reports the error that `Generate` would return for invalid options. The SVG records its options and seed in a metadata element, and `OptionsFromMetadata` recovers them. The [top-level README](../../README.md#generation-metadata) describes the metadata.

## Generation model

### Tiles

A classic Truchet tile draws arcs between the midpoints of a tile's sides. The hexgrid renderer draws traces only along the lines between lattice positions, so this generator builds its tiles from lattice positions. A tile is the hexagon of 19 positions within two steps of its center, and the centers of neighboring tiles are four steps apart. The six corners of that hexagon are the tile's ports, and each port lies halfway between two tile centers, so two neighboring tiles share it. Every other position belongs to exactly one tile.

A tile joins its six ports in pairs with three routes. Each route leaves a port either along the line through the tile's center or at 60 degrees to that line, and it turns at most 60 degrees at each position. The generator uses three kinds of routes:

| Route | Ports | Path |
| --- | --- | --- |
| Inner arc | Neighboring ports | The arc turns twice by 60 degrees and passes through two positions next to the tile's center. |
| Outer arc | Neighboring ports | The arc follows the tile's edge as one straight line. |
| Straight line | Opposite ports | The line passes through the tile's center. |

With probability `StraightProbability`, a tile has one straight line and two arcs. Otherwise, a tile has three arcs, which leave its center free. Each arc is an outer arc with probability `OuterArcProbability` and an inner arc otherwise. With probability `EmptyTileProbability`, a tile has no routes at all.

Where two outer arcs meet at a shared port, they can continue in a straight line, or they can turn by 120 degrees. A turn that sharp would draw a narrow V and pinch the parallel traces of a bundle, so the generator uses an inner arc instead whenever an outer arc would make one. Every curve therefore turns at most 60 degrees at each position.

### Curves

Each port lies on one route of each of its two tiles, and every other position lies on at most one route. The routes therefore join into curves that never cross or touch. A curve is either a closed loop, or it ends where it leaves the canvas or reaches an empty tile. The generator drops every open curve that has fewer than four positions, because such a curve would appear as a stray stub.

Each curve is a bundle of `MinLines` to `MaxLines` parallel traces. Small components, called vias, split each curve into traces. Each position on a curve becomes a via with probability `ViaProbability`. The ends of an open curve become terminal pads. If no position on an open curve becomes a via, the generator draws the curve as one trace that runs from one terminal pad to the other. Every closed loop has at least one via, because a loop that started and ended at the same empty position would draw two terminal pads there. If you set `ViaProbability` to 0, the open curves have no vias, and each closed loop has exactly one via. A closed loop is drawn in `AccentColor` with probability `AccentLoopProbability`. The renderer draws those loops in a separate layer with its own glow settings.

### Tile centers

With probability `CenterProbability`, a free tile center holds a component. If no route passes next to that center, which happens in an empty tile or a tile with three outer arcs, the component is a large triple hexagon. Otherwise, it is a small single or double hexagon.

## Options

All dimensions are in inches. The sizes of the components are fractions of `Pitch`, so changing the pitch scales the whole pattern. All probabilities range from 0 to 1.

`Options` embeds the shared option types of [`generators/genopts`](../genopts/genopts.go): `genopts.Canvas`, `genopts.Palette`, `genopts.Lattice`, and `genopts.BackgroundGrid`. You read and assign their fields directly, as in `options.Pitch = 0.2`, but a composite literal must name the embedded type, as in `truchet.Options{Lattice: genopts.Lattice{Pitch: 0.2}}`. Start from `DefaultOptions` and change the fields that you need, because a literal leaves every field that it omits at zero.

| Option | Default | Meaning |
| --- | --- | --- |
| `Width`, `Height` | `10`, `8` | Canvas size. |
| `TopWidth`, `BottomWidth` | `0`, `0` | Widths of the top and bottom edges of the design, in inches. A width of 0 uses the full canvas width. The [top-level README](../../README.md#outline) describes the outline. |
| `Orientation` | `"pointy"` | Hexagon orientation, either `"pointy"` or `"flat"`. |
| `BaseColor` | `"#20C4B0"` | Color of most curves and of the components. |
| `AccentColor` | `"#F2A541"` | Color of the highlighted closed loops. |
| `GridColor` | `""` | Color of the background grid. If it is empty, the grid uses `BaseColor`. |
| `Background` | `"none"` | Canvas fill. |
| `BaseGlow`, `AccentGlow` | `false` | Neon glow on the base layer and on the accent loops. |
| `BaseGlowBlurRadius`, `BaseGlowOpacity` | `0.03`, `0.55` | Settings of the base glow. |
| `AccentGlowBlurRadius`, `AccentGlowOpacity` | `0.05`, `0.6` | Settings of the accent glow. |
| `StraightProbability` | `0.3` | Probability that a tile has a straight line through its center. |
| `OuterArcProbability` | `0.35` | Probability that an arc follows the tile's edge. |
| `EmptyTileProbability` | `0.04` | Probability that a tile has no routes. |
| `MinLines`, `MaxLines` | `1`, `3` | Range of the number of parallel traces in a curve, from 1 to 3. |
| `AccentLoopProbability` | `0.25` | Probability that a closed loop uses the accent color. |
| `ViaProbability` | `0.04` | Probability that a position on a curve holds a via. |
| `CenterProbability` | `0.6` | Probability that a free tile center holds a component. |
| `Pitch` | `0.16` | Distance between neighboring lattice positions. Tile centers are four pitches apart. |
| `ComponentStrokeWidth` | `0.007` | Outline width of the components. |
| `ComponentMiddleHexagonScale`, `ComponentInnerHexagonScale` | `0.60`, `0.34` | Sizes of the inner outlines of double and triple components, relative to the outer radius. |
| `TraceStrokeWidth` | `0.006` | Width of each trace. |
| `TraceSpacing` | `0.02` | Distance between the centerlines of parallel traces. |
| `NodeRadius` | `0.009` | Radius of the terminal pads where curves end. |
| `ShowBackgroundGrid` | `false` | Draws the background hexagon grid. |
| `GridStrokeWidth` | `0.003` | Outline width of the background hexagons. |
| `Seed` | `nil` | Seed for reproducible output. If it is nil, `Generate` chooses a new seed. |

`Validate` rejects a combination of `Pitch`, `TraceSpacing`, `TraceStrokeWidth`, and `MaxLines` in which the widest bundle is more than half as wide as the gap between neighboring parallel lattice lines, or in which it does not fit inside a via. If you reduce the pitch, reduce the trace spacing and stroke widths as well.
