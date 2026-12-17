# `generators/sigil`

The `sigil` package generates symmetric, emblem-like artwork on the shared hexagonal grid. The generator places hexagonal components of several sizes around a central component and connects them with trace bundles. Every component and every trace is repeated by the rotations and mirror images of a symmetry group, so the design reads as a seal, a snowflake, or a mask. The circular outline and the bold symmetry suit a patch or another print that people see from a distance. The [examples](examples/README.md) show the range of designs that the options produce.

The package uses `github.com/sector-f/hexgrid` to render the sigil, so the output uses the same components, trace bundles, terminal pads, glow, and background grid as the other generators.

## Usage

```go
package main

import (
	"log"
	"os"

	"github.com/sector-f/hexgrid/generators/sigil"
)

func main() {
	options := sigil.DefaultOptions()
	options.Background = "#0b0b16"
	options.AccentGlow = true
	options.Symmetry = sigil.SymmetryMirror
	options.Seed = new(int64(42))

	svg, err := sigil.Generate(options)
	if err != nil {
		log.Fatal(err)
	}
	if err := os.WriteFile("sigil.svg", []byte(svg), 0o644); err != nil {
		log.Fatal(err)
	}
}
```

`GenerateContext` works like `Generate`, but it stops and returns an error that wraps `ctx.Err()` if the context ends during generation. `GenerateScene` builds the `hexgrid.Scene` that `GenerateContext` would render and returns it without rendering it, so that a program can change the scene or combine it with its own components before it calls `hexgrid.Render`. `Options.Validate` reports the error that `Generate` would return for invalid options. The SVG records its options and seed in a metadata element, and `OptionsFromMetadata` recovers them. The [top-level README](../../README.md#generation-metadata) describes the metadata.

## Generation model

### Symmetry

`Symmetry` selects one of four symmetry groups. Each group is a set of transforms that map the lattice onto itself: rotations by multiples of 60 degrees around the canvas center, and mirror images across lines through the center.

| Symmetry | Transforms | Appearance |
| --- | --- | --- |
| `"d6"` | 6 rotations and 6 mirror images | A snowflake. |
| `"d3"` | 3 rotations and 3 mirror images | A triangular emblem. |
| `"d2"` | 2 rotations and mirror images across the vertical and horizontal axes | A wide emblem, like an insignia or a playing card. |
| `"mirror"` | A mirror image across the vertical axis | A bilateral design, like a mask or an insect. |

The mirrors of every group include the vertical axis of the canvas, in either orientation, so every design is symmetric from left to right.

Until the corruption, the breaches, and the overgrowth, which break the symmetry on purpose, the generator makes every decision for one representative and applies it to all of the representative's images. The set of distinct images of a position is its orbit. A component at a general position has as many images as the group has transforms. A component on a symmetry axis has fewer, and the central component has one.

### Components

The sigil fits inside the largest circle around the canvas center that keeps one pitch from every edge of the outline. The circle is symmetric under every transform, unlike the canvas. If the outline has a narrower top or bottom, the sigil stays at the canvas center, and the slanted sides of the outline shrink the circle.

If `CenterRadius` is positive, a component of that radius sits at the center. The generator then draws `ComponentGroups` radii between `MinComponentRadius` and `MaxComponentRadius` and places one group of components for each radius, largest first. For each group, it draws a random distance from the center, which is uniform so that the inner rings receive as many components as the outer rings, and a random position at that distance. With probability 0.35, the position lies on a symmetry axis, which gives a smaller group that straight spokes can connect to the center. The group places a component at every image of the position. If a component would leave the circle or crowd another component, the generator tries another position, up to 80 times, and otherwise omits the group.

Each component reserves a footprint, which is every position close enough that a passing trace would come within 0.3 pitch of the component's outline. The footprints of two components are always separated by at least one free ring of positions. A component with a radius of at least 1.2 pitches has three outlines, a component with a radius of at least 0.7 pitch has two, and a smaller component has one.

### Connections

The generator connects the groups like a spanning tree that grows from the center. In each round, it takes the unconnected groups in order of their distance from the connected components, and it routes a trace from a group's representative to one of the four nearest connected components. The symmetry copies the trace to every image, which connects every component of the group. A group that cannot connect in one round tries again after another group connects. The generator omits the groups that never connect. After the tree, the generator adds up to `ExtraConnections` groups of traces between random components and nearby components, which form loops.

A router finds each trace. It takes a straight trace if both components lie on one lattice line. Otherwise, it finds the cheapest path that prefers straight runs and avoids sharp turns. Apart from its two ends, a path that turns never touches a symmetry axis, because a path that touches a mirror axis without running along it would overlap its own mirror image there. The generator rejects a trace if any two of its images share a position, and it tries the next target instead. Straight traces along an axis connect the components on that axis, which gives the spokes of a snowflake.

Each group of traces has a random number of parallel traces from `MinLines` to `MaxLines`, and it uses `AccentColor` with probability `AccentProbability`. No trace passes through another component's footprint or shares a position with another trace.

### Rays

With probability `RayProbability`, each group of components sends a group of rays. A ray leaves the representative in a random direction that points away from the center, runs straight for two to five steps beyond the footprint, and ends at a terminal pad. A ray from the central component may point in any direction. The rays always use `BaseColor`, because an accent trace must end at a component.

If `AccentCenter` is true, the central component is drawn in `AccentColor`.

### Branches

`ComponentBranchGroups` and `PadBranchGroups` add groups of branches after the rays. A branch leaves a component through the same side as an existing trace or ray, which is called its trunk, and the two traces form one bundle up to a position of the trunk where the branch turns 60 degrees away. The branch then runs to its own destination. A branch that `ComponentBranchGroups` requests routes to one of the four live components nearest to that position, other than the trunk's own components. A branch that `PadBranchGroups` requests runs a few steps and ends at a terminal pad that no other trace passes next to. Like every other trace, a branch avoids the symmetry axes and the footprints of other components, and the symmetry repeats it at every image.

A branch can start at either end of a trace between two components, or at the start of a ray. The renderer can move a trace to a new place in a shared bundle only at a turn, or else at a short jog that needs room. A branch always turns where it splits, and a ray never needs to move, so a branch can split anywhere along a ray. From a trace that ends at a component, a branch splits only where the trace turns, or where the trace runs straight and a mirror image of the branch splits from the same position in the other direction. The trace then stays in the middle of the bundle between the two branches, which gives the spokes of a snowflake their side shoots.

The lines of a trunk and of all its branches must fit through one side of the start component, with room for one more line at each edge of the bundle. Each group of branches uses as many lines as still fit, up to `MaxLines`, and the generator skips a group if it finds no room. The large central component has the most room, so most branches start there. With the default sizes, a side of the smallest components holds only one line, so those components never start a branch.

A branch that ends at a pad uses `BaseColor`, because an accent trace must end at a component. A branch that ends at a component uses `AccentColor` if its trunk does, and otherwise with probability `AccentProbability`, in which case an accent trace peels out of a base bundle. A branch that grows from a breach route has the breach color (see [Overgrowth](#overgrowth)).

### Corruption

`Corruption` breaks the symmetry of the finished design, as if the sigil were damaged. The generator removes each component except the central one with probability `Corruption`. A trace that ends at a removed component stops before that component's footprint and ends at a terminal pad, like a dangling wire. A trace whose components are both removed disappears, and so does a ray from a removed component. The generator then cuts each other trace between two components with probability `Corruption`: a gap of three steps opens at a random place between the footprints, and both pieces end at terminal pads. A damaged trace always uses `BaseColor`, because an accent trace must end at a component.

Each copy of a component or a trace is damaged independently, so the damage has no symmetry, while the undamaged design keeps it.

Corruption keeps the branches attached to their trunks. A cut always opens beyond the last position that a trace shares with its trunk or its branches. If corruption shortens a trunk so much that it no longer reaches beyond its branches, the trunk disappears, and its branches still run from the component. If the start component of a branch is removed, the branch disappears.

### Breaches

`Breaches` adds up to that many breach routes, which have no symmetry. A breach starts at a port on the rim of the sigil's circle, far from the other ports, where a small component marks the port. A router finds a path from the port to a component that intact traces connect to the central component. On the way, the path may cross the symmetry axes, because it has no images, but it never passes under a component. The breach then follows the intact traces to the center, and those traces turn into breach traces.

The generator adds the breaches after the corruption, so a breach never follows a cut trace or passes through a removed component. No two breaches share a trace, and the paths from the ports never share a position, so every breach takes its own way through the sigil, and the breaches meet only at shared components and at the center. If no port leads to an intact path, the generator adds fewer breaches. A sigil without a central component has no breaches.

The breaches use `BreachColor`, in their own layer with its own glow settings. The components on a breach show the breach color. That includes the central component, even if `AccentCenter` is true.

### Overgrowth

`Overgrowth` adds branches without symmetry after the corruption and the breaches. For each trace that is not a branch, the generator grows one branch with probability `Overgrowth`. The branch ends at a component or at a terminal pad, with equal probability, and the generator tries the other kind if the first one finds no room. An overgrowth branch follows the same rules as a symmetric branch, except that it may cross the symmetry axes, because it has no images. Overgrowth can also grow from the pieces of a trace that corruption cut and from the breach routes. A branch that grows from a breach route has the breach color, so the breach spreads into the sigil.

Overgrowth shows the most in a design that has empty space, such as a `"mirror"` design. A crowded snowflake leaves little room, so most of its traces cannot grow a branch.

### Layers

The sigil has three layers, from the bottom to the top: the base layer in `BaseColor`, the accent layer in `AccentColor`, and the breach layer in `BreachColor`. Each component is drawn only in the highest layer that uses it, so the glows of two layers never mix on one component. A lower layer whose traces reach that component holds it as a hidden anchor, which clips the traces at the component's outline without drawing it.

## Options

All dimensions are in inches. The component radii are multiples of `Pitch`, so changing the pitch scales the whole sigil.

`Options` embeds the shared option types of [`generators/genopts`](../genopts/genopts.go): `genopts.Canvas`, `genopts.Palette`, `genopts.Lattice`, and `genopts.BackgroundGrid`. You read and assign their fields directly, as in `options.Pitch = 0.2`, but a composite literal must name the embedded type, as in `sigil.Options{Lattice: genopts.Lattice{Pitch: 0.2}}`. Start from `DefaultOptions` and change the fields that you need, because a literal leaves every field that it omits at zero.

| Option | Default | Meaning |
| --- | --- | --- |
| `Width`, `Height` | `10`, `10` | Canvas size. The sigil fits inside the largest circle around the canvas center that keeps one pitch from every edge of the outline. |
| `TopWidth`, `BottomWidth` | `0`, `0` | Widths of the top and bottom edges of the design, in inches. A width of 0 uses the full canvas width. The [top-level README](../../README.md#outline) describes the outline. |
| `Orientation` | `"pointy"` | Hexagon orientation, either `"pointy"` or `"flat"`. |
| `BaseColor` | `"#F2C14E"` | Color of most traces and components. |
| `AccentColor` | `"#B15EFF"` | Color of the accented traces and of the center. |
| `BreachColor` | `"#FF2E63"` | Color of the breach routes and of the components on them. |
| `GridColor` | `""` | Color of the background grid. If it is empty, the grid uses `BaseColor`. |
| `Background` | `"none"` | Canvas fill. |
| `BaseGlow`, `AccentGlow` | `false` | Neon glow on the base layer and on the accent layer. |
| `BaseGlowBlurRadius`, `BaseGlowOpacity` | `0.03`, `0.55` | Settings of the base glow. |
| `AccentGlowBlurRadius`, `AccentGlowOpacity` | `0.05`, `0.7` | Settings of the accent glow. |
| `BreachGlow` | `false` | Neon glow on the breach routes. |
| `BreachGlowBlurRadius`, `BreachGlowOpacity` | `0.05`, `0.7` | Settings of the breach glow. |
| `Symmetry` | `"d6"` | Symmetry group: `"d6"`, `"d3"`, `"d2"`, or `"mirror"`. |
| `ComponentGroups` | `8` | Number of groups of symmetric components, from 1 to 40. |
| `CenterRadius` | `2.2` | Radius of the central component in pitches, from 0 to 6. Zero omits it. |
| `MinComponentRadius`, `MaxComponentRadius` | `0.4`, `1.6` | Range of the other components' radii in pitches, from 0.3 to 4. |
| `ExtraConnections` | `2` | Number of additional groups of traces that form loops, from 0 to 20. |
| `MinLines`, `MaxLines` | `1`, `3` | Range of the number of parallel traces in a connection, from 1 to 3. |
| `RayProbability` | `0.4` | Probability that a group of components sends a group of rays. |
| `AccentProbability` | `0.25` | Probability that a group of traces between components uses the accent color. |
| `AccentCenter` | `true` | Draws the central component in the accent color. |
| `Corruption` | `0` | Probability that each component other than the center is removed, and that each trace between two components is cut. |
| `Breaches` | `0` | Number of breach routes from the rim to the center, from 0 to 8. |
| `ComponentBranchGroups`, `PadBranchGroups` | `0`, `0` | Best-effort numbers of groups of branches that end at components and at terminal pads, from 0 to 20. |
| `Overgrowth` | `0` | Probability that each trace grows one branch without symmetry after the corruption and the breaches. |
| `Pitch` | `0.18` | Distance between neighboring lattice positions. |
| `ComponentStrokeWidth` | `0.008` | Outline width of the components. |
| `ComponentMiddleHexagonScale`, `ComponentInnerHexagonScale` | `0.60`, `0.34` | Sizes of the inner outlines of double and triple components, relative to the outer radius. |
| `TraceStrokeWidth` | `0.007` | Width of each trace. |
| `TraceSpacing` | `0.022` | Distance between the centerlines of parallel traces. |
| `NodeRadius` | `0.011` | Radius of the terminal pads at the ends of the rays. |
| `ShowBackgroundGrid` | `false` | Draws the background hexagon grid. |
| `GridStrokeWidth` | `0.003` | Outline width of the background hexagons. |
| `Seed` | `nil` | Seed for reproducible output. If it is nil, `Generate` chooses a new seed. |

`Validate` rejects a combination of `Pitch`, `TraceSpacing`, `TraceStrokeWidth`, `MaxLines`, and `MinComponentRadius` in which the widest bundle is more than half as wide as the gap between neighboring parallel lattice lines, or in which it does not fit inside the smallest component. If you reduce the pitch, reduce the trace spacing and stroke widths as well.

## Printing a patch

The default line widths suit a screen or a small print. For a printed or DTF patch that people see from a few feet away, increase `Pitch` and scale the stroke widths, `TraceSpacing`, and `NodeRadius` by the same factor, because many printers ask for lines and gaps of at least about 0.5 mm (0.02 inch). Check the limits with your printer. A soft Gaussian glow prints well by sublimation, but a DTF printer may print it as a halftone or clip it, so consider turning the glow off for DTF.
