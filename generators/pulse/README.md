# `generators/pulse`

The `pulse` package generates artwork in which hexagonal wavefronts interfere. Several emitters send out concentric hexagonal rings, like ripples in a pond on a hexagonal lattice. Where two rings meet in phase, the generator joins them at a small filled junction, and where they run along the same cells, it merges them into one thicker bundle. Where two rings meet out of phase, the generator breaks the weaker ring and leaves terminal pads at the gap. The image reads as a radar sweep, a jammed radio spectrum, or a sonar map, with concentric rings that lace together in some places and tear apart in others. The [examples](examples/README.md) show the range of images that the options produce.

The package uses `github.com/sector-f/hexgrid` to render the image, so the output uses the same components, trace bundles, terminal pads, glow, and background grid as the other generators.

## Usage

```go
package main

import (
	"log"
	"os"

	"github.com/sector-f/hexgrid/generators/pulse"
)

func main() {
	options := pulse.DefaultOptions()
	options.Background = "#0b0b16"
	options.Align = true
	options.Seed = new(int64(42))

	svg, err := pulse.Generate(options)
	if err != nil {
		log.Fatal(err)
	}
	if err := os.WriteFile("pulse.svg", []byte(svg), 0o644); err != nil {
		log.Fatal(err)
	}
}
```

`GenerateContext` works like `Generate`, but it stops and returns an error that wraps `ctx.Err()` if the context ends during generation. `GenerateScene` builds the `hexgrid.Scene` that `GenerateContext` would render and returns it without rendering it, so that a program can change the scene or combine it with its own components before it calls `hexgrid.Render`. `Options.Validate` reports the error that `Generate` would return for invalid options. The SVG records its options and seed in a metadata element, and `OptionsFromMetadata` recovers them. The [top-level README](../../README.md#generation-metadata) describes the metadata.

## Generation model

### Emitters

The generator places one accent emitter and up to `Emitters` base emitters at random. Each emitter keeps 8% of the shorter side of the canvas away from the edges of the outline. The emitters also keep a quarter of the shorter side of the canvas, and at least `2*RingSpacing+2` lattice steps, away from each other. If the canvas has no room for more base emitters, the generator places fewer of them. The accent emitter is a triple component in `AccentColor`, and each base emitter is a double component in `BaseColor`. The emitters shrink when `RingSpacing` is small, so that they stay clear of their first rings.

If `Align` is true, the generator places every emitter at a lattice position whose two axial coordinates are both multiples of `RingSpacing`. The sides of all the rings then lie on the same set of lattice lines, so rings of different emitters often run along the same cells for long stretches instead of only crossing at single cells.

### Rings

Each emitter sends out rings at distances of `RingSpacing`, `2*RingSpacing`, `3*RingSpacing`, and so on, up to its number of rings. The accent emitter has `AccentRings` rings, and each base emitter has a random number of rings from `MinRings` to `MaxRings`. A ring is the hexagon of lattice positions at that distance from its emitter. Each ring of the accent emitter has `AccentLines` parallel traces, and each ring of a base emitter has `BaseLines` parallel traces.

The generator numbers each emitter's rings outward from 1. Two rings meet *in phase* if their numbers are both even or both odd, and they meet *out of phase* otherwise. The rings of one emitter never meet each other.

A ring leaves out the positions within two steps of any other emitter, so that it stays clear of that emitter's component, and the ring ends in terminal pads beside the emitter. A ring that leaves the outline continues a short way past its edge, so that its terminal pads lie outside the image. The renderer crops the ring at the edge of the outline, including the slanted sides of a narrower top or bottom.

### Interference

At each lattice position that several rings pass through, the strongest of those rings wins. An accent ring is stronger than any base ring. Of two base rings, the ring that is closer to its emitter is stronger, and of two rings that are equally close to their emitters, the ring of the emitter that the generator placed first is stronger.

- **Destructive interference.** Each ring that is out of phase with the winner breaks at that position. It also gives up `GapMargin` positions on each side, so that the gap is wide enough to see. The broken ends of the ring end in terminal pads, so a ring that crosses many stronger rings becomes a row of short stubs. The accent rings never break.
- **Constructive interference.** The rings that are in phase with the winner keep the position. Where they cross at a single position, the generator places a small filled junction component there, and the rings end flush at the junction. `JunctionScale` sets the radius of the junctions as a fraction of the pitch. Where they run along the same positions for a stretch, the generator places a junction at each end of the stretch, and the traces of the rings form one bundle between the two junctions. A junction belongs to the accent layer if an accent ring ends at it, and to the base layer otherwise.

A junction can hold only so many parallel traces at one of its sides. Where the in-phase rings that meet at a position have more traces together than a junction can hold, the weakest of them break in the same way as a ring that is out of phase. With the default sizes, a junction holds 4 traces, which is enough for an accent ring and two base rings. A smaller `JunctionScale` makes a junction hold fewer traces, so more of the weaker rings break.

## Options

All dimensions are in inches. The sizes of the components are fractions of `Pitch`, so changing the pitch scales the whole image.

`Options` embeds the shared option types of [`generators/genopts`](../genopts/genopts.go): `genopts.Canvas`, `genopts.Palette`, `genopts.Lattice`, and `genopts.BackgroundGrid`. You read and assign their fields directly, as in `options.Pitch = 0.2`, but a composite literal must name the embedded type, as in `pulse.Options{Lattice: genopts.Lattice{Pitch: 0.2}}`. Start from `DefaultOptions` and change the fields that you need, because a literal leaves every field that it omits at zero.

| Option | Default | Meaning |
| --- | --- | --- |
| `Width`, `Height` | `10`, `8` | Canvas size. |
| `TopWidth`, `BottomWidth` | `0`, `0` | Widths of the top and bottom edges of the design, in inches. A width of 0 uses the full canvas width. The [top-level README](../../README.md#outline) describes the outline. |
| `Orientation` | `"pointy"` | Hexagon orientation, either `"pointy"` or `"flat"`. |
| `BaseColor` | `"#2B7A8C"` | Color of the base emitters and their rings. |
| `AccentColor` | `"#FF4D6D"` | Color of the accent emitter and its rings. |
| `GridColor` | `""` | Color of the background grid. If it is empty, the grid uses `BaseColor`. |
| `Background` | `"none"` | Canvas fill. |
| `BaseGlow` | `false` | Neon glow on the base emitters and their rings. |
| `BaseGlowBlurRadius`, `BaseGlowOpacity` | `0.03`, `0.55` | Settings of the base glow. |
| `AccentGlow` | `true` | Neon glow on the accent emitter and its rings. |
| `AccentGlowBlurRadius`, `AccentGlowOpacity` | `0.05`, `0.6` | Settings of the accent glow. |
| `Emitters` | `4` | Number of base emitters, from 0 to 12. The generator always places one accent emitter as well. |
| `RingSpacing` | `3` | Number of lattice steps between neighboring rings of one emitter, from 2 to 6. |
| `MinRings`, `MaxRings` | `5`, `10` | Range of the number of rings of each base emitter, from 1 to 40. |
| `AccentRings` | `12` | Number of rings of the accent emitter, from 1 to 40. |
| `BaseLines`, `AccentLines` | `1`, `2` | Number of parallel traces in each ring of a base emitter and of the accent emitter, from 1 to 3. |
| `GapMargin` | `1` | Number of extra positions, from 0 to 3, that a broken ring gives up on each side of the position where it breaks. |
| `Align` | `false` | Places every emitter so that the sides of all the rings lie on shared lattice lines. |
| `Pitch` | `0.12` | Distance between neighboring lattice positions. |
| `JunctionScale` | `0.3` | Radius of the filled junctions, as a fraction of the pitch. Junctions larger than about 0.58 overlap the junctions in neighboring cells. |
| `ComponentStrokeWidth` | `0.006` | Outline width of the emitters. |
| `ComponentMiddleHexagonScale`, `ComponentInnerHexagonScale` | `0.60`, `0.34` | Sizes of the inner outlines of the emitters, relative to the outer radius. |
| `TraceStrokeWidth` | `0.005` | Width of each trace. |
| `TraceSpacing` | `0.016` | Distance between the centerlines of parallel traces. |
| `NodeRadius` | `0.011` | Radius of the terminal pads at the ends of the broken rings. |
| `ShowBackgroundGrid` | `false` | Draws the background hexagon grid. |
| `GridStrokeWidth` | `0.003` | Outline width of the background hexagons. |
| `Seed` | `nil` | Seed for reproducible output. If it is nil, `Generate` chooses a new seed. |

`Validate` rejects a combination of `Pitch`, `JunctionScale`, `TraceSpacing`, `TraceStrokeWidth`, `BaseLines`, and `AccentLines` in which two of the widest rings do not fit inside a junction together. With the default trace sizes and the default line counts, the smallest junction scale that `Validate` accepts is about 0.26. Rings of three traces need a junction scale of about 0.41 or more with the default trace sizes. `Validate` also requires the terminal pads to stay smaller than a quarter of the pitch. If you reduce the pitch, reduce the trace spacing, the stroke widths, and the node radius as well.
