# `generators/fault`

The `fault` package generates artwork in which fractures propagate through an ordered substrate. The generator first covers the canvas with a regular lattice of small components that short, straight traces connect. It then grows branching fractures from a few impact points along the lattice axes. Each fracture cuts the substrate traces that it crosses, and each substrate component that a fracture passes through either disappears or buckles into a larger component. The image contrasts the rigid, repeating substrate with the sharp, branching fractures, so it can read as a cracked screen, a chip after thermal shock, or a security system that shatters under an intrusion. The [examples](examples/README.md) show the range of images that the options produce.

The package uses `github.com/sector-f/hexgrid` to render the image, so the output uses the same components, trace bundles, terminal pads, glow, and background grid as the other generators.

## Usage

```go
package main

import (
	"log"
	"os"

	"github.com/sector-f/hexgrid/generators/fault"
)

func main() {
	options := fault.DefaultOptions()
	options.Background = "#0b0b16"
	options.Impacts = 1
	options.CrackLength = 90
	options.Seed = new(int64(42))

	svg, err := fault.Generate(options)
	if err != nil {
		log.Fatal(err)
	}
	if err := os.WriteFile("fault.svg", []byte(svg), 0o644); err != nil {
		log.Fatal(err)
	}
}
```

`GenerateContext` works like `Generate`, but it stops and returns an error that wraps `ctx.Err()` if the context ends during generation. `GenerateScene` builds the `hexgrid.Scene` that `GenerateContext` would render and returns it without rendering it, so that a program can change the scene or combine it with its own components before it calls `hexgrid.Render`. `Options.Validate` reports the error that `Generate` would return for invalid options. The SVG records its options and seed in a metadata element, and `OptionsFromMetadata` recovers them. The [top-level README](../../README.md#generation-metadata) describes the metadata.

## Generation model

### Substrate

The generator places a substrate component at each lattice position whose two axial coordinates are both multiples of `SubstrateSpacing`. These positions form a triangular lattice, so each component has a neighbor `SubstrateSpacing` steps away along each of the six lattice directions. Straight single traces connect each component to its neighbors along the first `SubstrateAxes` lattice axes. In the pointy orientation, one axis runs from west to east, the second axis adds the traces that run from northwest to southeast, and the third axis adds the traces that run from southwest to northeast. The substrate draws in `BaseColor` on the base layer.

### Impact points

The generator places up to `Impacts` impact points at random. Each impact point keeps at least 15% of the shorter side of the canvas away from the edges of the outline, so that its fractures have room to spread. The impact points also keep at least a quarter of the shorter side of the canvas, and at least six lattice steps, away from each other. If the canvas has no room for more impact points, the generator places fewer of them.

Each impact point is a large triple component in `AccentColor`, and it destroys the substrate within two steps of its position. The generator removes the substrate components inside this crater and cuts the substrate traces at its edge.

### Fractures

Each impact point sends `MinRays` to `MaxRays` fractures in distinct lattice directions. Each fracture can travel 60% to 140% of `CrackLength` steps. The fractures grow one step at a time, and in each round every fracture tip advances one step, so the fractures of different impact points grow at the same time and compete for space.

Each tip has a heading, which is the direction in which it travels on average. At each step, a tip turns 60 degrees with probability `TurnProbability`. A tip that travels along its heading turns away from it, and a tip that has turned away turns back, so that the fracture zigzags around its heading. With probability `BendProbability`, a tip that would turn back keeps its current direction as its new heading instead, so that the fracture bends. The fractures leave the crater in straight lines before they start to turn.

At each step, a tip also forks with probability `ForkProbability`, if it has traveled at least three steps since it started or last forked. A fork either sends out a side branch at 60 degrees to the tip's heading while the tip keeps its heading, or it splits the tip into two branches whose headings each turn 60 degrees away from the old heading. A branch receives 40% to 80% of the steps that its parent has left. A small filled component marks each fork.

A tip stops when it has used up its steps, when it would leave the canvas, when it would enter another impact point's crater, or when it would touch another fracture. Fractures therefore never cross or touch each other, except where branches leave a fork or an impact point. After the fractures stop growing, the generator removes each side branch that is shorter than three steps, because such a stub reads as noise.

The fractures that leave the impact points have `TrunkLines` parallel traces, and every branch has one trace. A fracture ends in terminal pads at its tip. The fractures draw in `AccentColor` on the accent layer, which lies above the substrate and has its own glow settings.

### Damage

Where a fracture crosses a substrate trace, the generator removes the part of the trace that lies in the fracture's path and keeps the rest of the trace as stubs. Each stub ends in a terminal pad beside the fracture, so the substrate looks physically severed.

Where a fracture passes through a substrate component, the component buckles with probability `BuckleProbability`, and it disappears otherwise:

- A component that buckles survives, but it becomes a larger double or triple component, as if it buckled under the stress. The traces that lead to the component still end at it, unless the fracture cuts them on the way.
- If a component disappears, the traces that led to it end in terminal pads one step before the fracture, in the same way as any other trace that a fracture cuts.

If `BuckleProbability` is 0, which is the default, every component that a fracture passes through disappears. If it is 1, every such component buckles.

## Options

All dimensions are in inches. The sizes of the components are fractions of `Pitch`, so changing the pitch scales the whole image. All probabilities range from 0 to 1.

`Options` embeds the shared option types of [`generators/genopts`](../genopts/genopts.go): `genopts.Canvas`, `genopts.Palette`, `genopts.Lattice`, and `genopts.BackgroundGrid`. You read and assign their fields directly, as in `options.Pitch = 0.2`, but a composite literal must name the embedded type, as in `fault.Options{Lattice: genopts.Lattice{Pitch: 0.2}}`. Start from `DefaultOptions` and change the fields that you need, because a literal leaves every field that it omits at zero.

| Option | Default | Meaning |
| --- | --- | --- |
| `Width`, `Height` | `10`, `8` | Canvas size. |
| `TopWidth`, `BottomWidth` | `0`, `0` | Widths of the top and bottom edges of the design, in inches. A width of 0 uses the full canvas width. The [top-level README](../../README.md#outline) describes the outline. |
| `Orientation` | `"pointy"` | Hexagon orientation, either `"pointy"` or `"flat"`. |
| `BaseColor` | `"#2B7A8C"` | Color of the substrate. |
| `AccentColor` | `"#FF4D6D"` | Color of the fractures and the impact points. |
| `GridColor` | `""` | Color of the background grid. If it is empty, the grid uses `BaseColor`. |
| `Background` | `"none"` | Canvas fill. |
| `BaseGlow` | `false` | Neon glow on the substrate. |
| `BaseGlowBlurRadius`, `BaseGlowOpacity` | `0.03`, `0.55` | Settings of the base glow. |
| `AccentGlow` | `true` | Neon glow on the fractures and the impact points. |
| `AccentGlowBlurRadius`, `AccentGlowOpacity` | `0.05`, `0.6` | Settings of the accent glow. |
| `SubstrateSpacing` | `3` | Number of lattice steps between neighboring substrate components, from 3 to 6. |
| `SubstrateAxes` | `2` | Number of lattice axes along which the substrate traces run, from 1 to 3. |
| `Impacts` | `3` | Number of impact points, from 0 to 20. |
| `MinRays`, `MaxRays` | `3`, `5` | Range of the number of fractures that leave each impact point, from 1 to 6. |
| `CrackLength` | `45` | Typical number of steps that a fracture travels from its impact point, from 1 to 500. |
| `TurnProbability` | `0.25` | Probability that a fracture tip turns at a step. |
| `BendProbability` | `0.2` | Probability that a tip keeps its new direction as its heading instead of turning back. |
| `ForkProbability` | `0.06` | Probability that a fracture tip forks at a step. |
| `TrunkLines` | `2` | Number of parallel traces in each fracture that leaves an impact point, from 1 to 3. |
| `BuckleProbability` | `0` | Probability that a substrate component that a fracture passes through buckles instead of disappearing. |
| `Pitch` | `0.1` | Distance between neighboring lattice positions. |
| `ComponentStrokeWidth` | `0.006` | Outline width of the components. |
| `ComponentMiddleHexagonScale`, `ComponentInnerHexagonScale` | `0.60`, `0.34` | Sizes of the inner outlines of double and triple components, relative to the outer radius. |
| `TraceStrokeWidth` | `0.005` | Width of each trace. |
| `TraceSpacing` | `0.016` | Distance between the centerlines of the parallel traces of a fracture. |
| `NodeRadius` | `0.011` | Radius of the terminal pads at the cut ends of the substrate traces and at the tips of the fractures. |
| `ShowBackgroundGrid` | `false` | Draws the background hexagon grid. |
| `GridStrokeWidth` | `0.003` | Outline width of the background hexagons. |
| `Seed` | `nil` | Seed for reproducible output. If it is nil, `Generate` chooses a new seed. |

`Validate` rejects a combination of `Pitch`, `TraceSpacing`, `TraceStrokeWidth`, and `TrunkLines` in which the widest fracture is more than half as wide as the gap between neighboring parallel lattice lines, or in which it does not fit inside the component at a fork. `Validate` also requires the terminal pads to stay smaller than a quarter of the pitch. If you reduce the pitch, reduce the trace spacing, the stroke widths, and the node radius as well.
