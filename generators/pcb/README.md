![PCB example image](example.svg)

# `generators/pcb`

The `pcb` package generates PCB-inspired SVG artwork on the shared hexagonal grid. It plans an explicit board topology before rendering: ordinary components are placed in compact clusters, signal traces connect components within each cluster, and each cluster receives a randomized number of power feeds from active contacts on the top or bottom edge. Each feed independently selects a destination component within its assigned cluster. A cluster may receive no power feeds. An optional inter-cluster trace layer can add occasional accent-colored connections between separate clusters. Optional decorative traces start at cluster leaf components, find the nearest power, inter-cluster, or previously accepted decorative trace within two grid steps, step onto a one-cell-offset copy, and follow its bends. Each trace can use multiple parallel lines, controlled by `MaxParallel`. `MaxParallel` is an upper bound rather than a requirement. Each power feed uses a randomized track count bounded by the capacity of both its fixed source core and selected destination core. Signal and inter-cluster traces use a count that fits both of their endpoints, and decorative traces use a count that fits their source component. The generator skips an optional trace if not even one line fits, and it rejects options in which one line cannot fit the smallest cluster component.

The package uses `github.com/sector-f/hexgrid` for grid geometry and SVG rendering. It does not model real electrical components, pin assignments, or manufacturable PCB layouts; it generates procedural artwork.

## Usage

```go
package main

import (
	"log"
	"os"

	"github.com/sector-f/hexgrid/generators/pcb"
)

func main() {
	options := pcb.DefaultOptions()
	options.ShowBackgroundGrid = true
	options.MinComponentsPerCluster = 1
	options.MinPowerSourcesPerCluster = 0
	options.MaxPowerSourcesPerCluster = 2
	options.TopPowerSourceCount = 9
	options.BottomPowerSourceCount = 10
	options.PowerSourceSpacing = pcb.PowerSourceSpacingSeparated
	options.PowerSourceStyle = pcb.PowerSourceStyleSingle
	options.ConstrainComponentsToPowerSourceSpan = true
	options.Seed = new(int64(1234))

	svg, componentCount, traceCount, err := pcb.Generate(options)
	if err != nil {
		log.Fatal(err)
	}
	log.Printf("rendered %d components and %d trace bundles", componentCount, traceCount)
	if err := os.WriteFile("board.svg", []byte(svg), 0644); err != nil {
		log.Fatal(err)
	}
}
```

`Generate` returns the SVG document, the number of rendered base-layer components (ordinary cluster components plus all configured top- and bottom-row power-source contacts), the number of routed bundles (signal, power, optional inter-cluster traces, branch traces, and decorative traces), and an error. Every configured physical contact is rendered. The number of active contacts assigned to each cluster is selected between `MinPowerSourcesPerCluster` and `MaxPowerSourcesPerCluster`, inclusive. Defaults of `1..1` preserve the original one-feed-per-cluster behavior; a minimum of zero permits unpowered clusters. Each feed terminates at a randomly selected component in its cluster rather than always terminating at the cluster hub. The total active contact count never exceeds the configured physical contacts, and validation rejects a minimum that cannot be satisfied. Selected contacts receive an accent-colored power core and a power route; unselected contacts remain base-color-only. In separated mode, neighboring physical contacts are placed two lattice cells apart, leaving one empty lattice cell between them. The function does not perform file I/O. Set `Seed` to make output reproducible. If `Seed` is `nil`, each call uses a fresh seed. If randomized placement and mandatory power routing exhaust the attempts for one seed, `GenerationAttempts` retries complete board construction with fallback seeds derived deterministically from the original seed. The default is four total seed attempts, including the original. Validation and other non-random errors are returned without retrying. `Options.Validate` runs the same checks without generating an image. `GenerateContext` accepts a `context.Context` and stops when the context is done, in which case it returns an error that wraps the context's error. `GenerateScene` builds the `hexgrid.Scene` that `GenerateContext` would render and returns it, together with the same counts, without rendering it, so that a program can change the scene or combine it with its own components before it calls `hexgrid.Render`.

## Generation model

1. **Power-source rows.** The generator defines potential contact positions along the top and/or bottom edge. `TopPowerSourceCount` and `BottomPowerSourceCount` control how many positions are available on each row. Active contacts are selected within each cluster's configured minimum/maximum range. Rows are horizontally centered; if the outermost row with enough room cannot produce a symmetric placement at the configured spacing, the contacts move one lattice row inward. Unselected contacts remain visible in the base color; when both limits are zero, no physical source rows are required.
2. **Source selection.** The generator randomly chooses an active feed count for each cluster, then selects that many unique contacts from the combined top and bottom rows. When the random total exceeds the available contacts, random extra feeds are removed until the selection fits; every cluster's minimum is preserved. With `PowerSourceSpacingSeparated`, neighboring physical contacts are placed two lattice cells apart; the intervening lattice cells are empty and are not contacts. `PowerSourceSpacingAdjacent` allows neighboring contacts. After selection, contacts are matched to cluster hubs from left to right and grouped by cluster. This keeps source-to-cluster pairing monotonic while leaving the choice of top versus bottom source independent of the cluster's vertical position.
3. **Cluster placement.** The generator allocates the requested ordinary component count across clusters, respecting `MinComponentsPerCluster`. Cluster centers are distributed using farthest-point sampling. Components grow outward from each hub through adjacent lattice cells. When either `ComponentMinRadius` or `ComponentMaxRadius` is set, every cluster component (including the first component in each cluster) receives an independently randomized circumradius within the effective range; an unset bound falls back to `ComponentRadius`. When both bounds are zero, the legacy full-size cluster center and randomized outer-component sizes are preserved. Power-source contacts always use the fixed `PowerSourceComponentRadius`, which defaults to `ComponentRadius`. Placement clearance and pitch validation use the largest possible radius and the hexagon edge normals to prevent overlap. Cluster footprints retain separation from neighboring clusters. Power feeds are routed after all clusters have been placed, around component footprints. Ordinary components are excluded from the physical top/bottom source rows. When `ConstrainComponentsToPowerSourceSpan` is enabled, candidate positions and all signal/power routes are restricted to the horizontal interval between the leftmost and rightmost active source contacts. If no feeds are active, the configured physical contacts define the span.
4. **Signal topology.** The placement parent relationships form a spanning tree, so every component in a multi-component cluster is connected. `Connections` requests additional local signal connections beyond these required tree edges. Optional links never connect different clusters, avoid power-route cells, and stay inside the same source-bounded routing region as the components.
5. **Power routing.** Each feed starts at its selected top or bottom contact and routes to a component in its assigned cluster. Components whose power-entry cores cannot contain even one track are skipped. With variable sizing enabled, larger viable components are preferred as destinations, with randomized tie-breaking; distinct destinations are preferred until every eligible component has been used once. If a placement does not produce enough distinct viable destinations for its feeds, it is retried with new component sizes. If repeated placements cannot find enough, the generator returns an error suggesting larger component radii or narrower traces. A top feed initially travels downward; a bottom feed initially travels upward. Routes cannot pass through other component footprints, and separate feeds do not share route vertices except when the number of feeds exceeds the number of components and a destination must be reused. Power-feed line counts are randomized up to the available capacity at both endpoints. A request for three tracks therefore falls back to two or one when the source or destination core is too small. The A* router uses the axial hex lattice and reserves every cell used by a completed power route. The router never turns a route sharply: each step continues straight or turns 60 degrees, so every bend of every power, signal, inter-cluster, and branch route has an angle of 120 degrees. Decorative traces follow the same rule, and the generator skips a decorative trace that would need a sharper turn. Because grid-axis segments on this lattice can intersect only at lattice vertices, reserving all visited vertices prevents power-feed crossings. For each placement, the generator makes up to `RouteAttempts` randomized passes over the complete feed set. A different path for an earlier feed may leave room for a later feed. If no pass routes every feed without crossings, the placement is discarded and another placement is tried. If all placement attempts for that seed fail, complete board generation may be retried with a derived seed, up to `GenerationAttempts` total attempts. The generator returns an error rather than rendering crossing power feeds. The power layer draws an accent-colored core at each selected source and each unique destination component. Clusters with no assigned feeds have no power routes or accent-colored destination core. Before drawing accent cores, the generator checks their actual size against nested outlines on the matching base components. If an outline would leave less than a 0.02-inch edge-to-edge gap, only that inner outline is removed (triple to double, then double to single). This applies to both power and inter-cluster endpoint cores; larger, well-spaced components retain their full style.
6. **Inter-cluster routing.** When `InterClusterTraces` is enabled, the generator randomly chooses zero or more distinct cluster pairs, up to one fewer than the number of clusters. For each selected pair it shuffles component endpoints and tries to route one trace between the clusters. Pairs with no valid route are skipped; no inter-cluster trace is guaranteed. Each accepted route adds small accent-colored endpoint components to the separate inter-cluster layer. Routes reuse the same collision and layout constraints as the other route types, and reserve their interior cells so they do not cross other routed traces.
7. **Branch traces.** When `ComponentBranchCount` or `PadBranchCount` is positive, the generator adds branch traces after the inter-cluster traces and before the decorative traces. See [Branch traces](#branch-traces).
8. **Rendering and color semantics.** Ordinary components, source-contact outlines, and intra-cluster signal traces use `BaseColor`. The optional background hexagon grid uses `GridColor`, falling back to `BaseColor` when left empty. `AccentColor` is used for power feeds, power-entry cores, and optional inter-cluster traces. Power feeds and their entry cores originate at the two edge rows; optional inter-cluster traces are separate accent-colored links between component clusters. The base-layer style of active source contacts is controlled by `PowerSourceStyle`. Base-color and accent-color foreground layers have independent optional neon glows; each glow affects its own traces, components, and terminal pads while leaving the background grid and labels crisp.

## Options

All physical dimensions are in inches.

`Options` embeds the shared option types of [`generators/genopts`](../genopts/genopts.go): `genopts.Canvas`, `genopts.Palette`, `genopts.Lattice`, and `genopts.BackgroundGrid`. You read and assign their fields directly, as in `options.Pitch = 0.2`, but a composite literal must name the embedded type, as in `pcb.Options{Lattice: genopts.Lattice{Pitch: 0.2}}`. Start from `DefaultOptions` and change the fields that you need, because a literal leaves every field that it omits at zero.

| Option | Meaning |
|---|---|
| `Width`, `Height` | SVG canvas dimensions |
| `ComponentCount` | Number of ordinary clustered components, excluding all power-source row contacts |
| `ComponentRadius` | Base cluster-component radius and fallback for either unset cluster-radius bound |
| `PowerSourceComponentRadius` | Fixed radius for physical power-source contacts; defaults to `ComponentRadius` |
| `ComponentMinRadius`, `ComponentMaxRadius` | Optional lower and upper bounds for randomized cluster-component radii; zero falls back to `ComponentRadius`, and both zero preserve legacy sizing |
| `ClusterCount` | Number of component clusters |
| `MinComponentsPerCluster` | Minimum cluster size; defaults to `1`, allowing singleton clusters |
| `MinPowerSourcesPerCluster` | Minimum active feeds assigned to each cluster; defaults to `1`, and `0` allows unpowered clusters |
| `MaxPowerSourcesPerCluster` | Maximum active feeds assigned to each cluster; defaults to `1`, with a supported limit of six |
| `Connections` | Target number of additional intra-cluster signal connections beyond required spanning trees |
| `DecorativeTraceCount` | Best-effort target number of decorative traces; defaults to `0` (disabled) |
| `DecorativeTraceMinLength`, `DecorativeTraceMaxLength` | Inclusive trace-length range in grid steps; defaults to `4`–`10` |
| `DecorativeTraceMaxBends` | Maximum number of direction changes per trace; defaults to `3` |
| `InterClusterTraces` | Enables opportunistic accent-colored routes between components in different clusters; disabled by default |
| `ComponentBranchCount` | Best-effort number of branch traces that end at components; defaults to `0` (disabled) |
| `PadBranchCount` | Best-effort number of branch traces that end at terminal pads on empty cells; defaults to `0` (disabled) |
| `TopPowerSourceCount` | Number of physical power-source contacts along the top row |
| `BottomPowerSourceCount` | Number of physical power-source contacts along the bottom row |
| `PowerSourceSpacing` | `PowerSourceSpacingSeparated` places physical contacts two lattice cells apart; `PowerSourceSpacingAdjacent` places them in neighboring cells |
| `PowerSourceStyle` | `PowerSourceStyleSingle` or `PowerSourceStyleDouble` base-layer hexagons for rendered source contacts |
| `ConstrainComponentsToPowerSourceSpan` | Restricts ordinary components and every route to the horizontal span between the leftmost and rightmost active power-source contacts; disabled by default |
| `TopWidth`, `BottomWidth` | Widths of the top and bottom edges of the board, in inches. A width of 0 uses the full canvas width. The contact rows, the components, and every route stay inside the outline. |
| `MaxParallel` | Maximum requested parallel tracks per bundle (`1`–`3`); bundles automatically use fewer when an endpoint component or core is too small |
| `RouteAttempts` | Randomized complete power-feed routing passes per component placement; defaults to `12` |
| `GenerationAttempts` | Complete board-generation attempts with deterministic fallback seeds; defaults to `4` total attempts including the original seed |
| `BaseColor` | Ordinary components, rendered source contact outlines (including unused contacts outside separated gaps), and signal traces |
| `GridColor` | Optional background hexagon grid; an empty value falls back to `BaseColor` |
| `AccentColor` | Power feeds, their connected power-entry cores, and optional inter-cluster traces |
| `BaseGlow` | Enables a neon bloom for base-color components and signal traces; disabled by default |
| `BaseGlowBlurRadius` | Base-color glow Gaussian blur standard deviation, in inches; defaults to `0.05` |
| `BaseGlowOpacity` | Base-color glow opacity, from `0` to `1`; defaults to `0.55` |
| `AccentGlow` | Enables a neon bloom for accent-color power and inter-cluster traces; disabled by default |
| `AccentGlowBlurRadius` | Accent-color glow Gaussian blur standard deviation, in inches; defaults to `0.05` |
| `AccentGlowOpacity` | Accent-color glow opacity, from `0` to `1`; defaults to `0.55` |
| `ShowBackgroundGrid` | Enables the optional low-contrast hexagonal background grid |
| `Seed` | A pointer to the seed that makes generation reproducible, or `nil` to use a fresh seed; the generator derives fallback seeds from it if generation retries |

Decorative traces are generated last, after power feeds, intra-cluster connections, and inter-cluster traces are complete. Each cluster leaf component searches for the nearest cell on an existing power, inter-cluster, or decorative route within two grid steps. A candidate steps from that component onto a one-cell-offset copy of the nearby route and follows the source route's bends. Previously accepted decorative traces are eligible as source routes, allowing the decoration to build up in parallel layers. The route length remains within the configured inclusive grid-step range, and the maximum-bend setting applies to the resulting path. Paths that hit components, leave the allowed routing region, overlap power, inter-cluster, intra-cluster signal, or decorative routes, or leave a terminal pad too close to an occupied cell are skipped. Their hollow endpoint pads use the existing `NodeRadius` setting and inherit base-color glow. Placement is best-effort; unavailable offsets do not cause board generation to fail. If no power or inter-cluster routes exist, there is no source for decorative traces.

## Branch traces

A branch trace leaves a cluster component through the same side as an existing trace, which is called its trunk. A trunk is an inter-cluster trace or a signal trace from `Connections`. Power feeds start at power-source contacts, so they are never trunks, and branches never start at power-source contacts. The branch and its trunk form one bundle until the trunk bends. At that bend, the branch turns 60 degrees away from the direction in which the trunk arrived, so that the two traces form a Y, and the branch then runs to its own destination. A branch that `ComponentBranchCount` requests routes to another component: a signal branch stays within its trunk's cluster, and an inter-cluster branch can reach any cluster component, where the generator draws an accent core if the component has no inter-cluster core. A branch that `PadBranchCount` requests runs a few cells and ends at a terminal pad on an empty cell that no component or other route touches. A branch has the color of its trunk.

The `hexgrid` package draws the bundle centered on the shared component side and orders its lines so that the traces do not cross. Each trace changes its place in the bundle at the bend where the branch leaves, and each trace arrives centered at its own destination. The lines of a trunk and all of its branches must fit within the trunk's side of the start component, or within the side of its accent core for an inter-cluster trunk, with room for one more line at each edge of the bundle, so that the gap between the bundle and each corner of the side is as wide as the gap between two lines. Each branch uses as many lines as still fit, up to `MaxParallel`, and the generator adds no branch to a side that is full. An inter-cluster trace starts at a small accent core, so with the default sizes its side holds only the trace itself, and inter-cluster traces gain branches only when components and their cores are larger. The generator places branches after everything except the decorative traces. For a given seed, turning branches on therefore adds branches without changing the rest of the board, unless the board also has decorative traces, which the generator then places around the branches. Placement is best-effort: the generator skips a branch if it finds no room for it.

The first two images use the same seed and options, except that the second adds branches. The examples were made with [`examples/generate.sh`](examples/generate.sh), which you can run from any directory to regenerate them.

![The board without branches](examples/01-without-branches.svg)

![The same board with branches](examples/02-with-branches.svg)

With many extra connections, most trunks are signal traces, and the branches form buses of base-color traces around the clusters:

![Signal buses](examples/03-signal-buses.svg)

The last image combines branches with inter-cluster and decorative traces:

![All trace kinds](examples/04-all-trace-kinds.svg)

The remaining options control grid pitch, component geometry, trace geometry, source-row inset, canvas background, and partial background-grid clipping. See `Options` for their full documentation.

Every configured physical contact is rendered in both modes. In separated mode, one empty lattice cell is left between neighboring contacts; in adjacent mode, contacts occupy neighboring lattice cells.

`TopPowerSourceCount` and `BottomPowerSourceCount` may be zero individually, but their sum must be at least `ClusterCount × MinPowerSourcesPerCluster`. If the minimum is zero, both physical rows may be empty even when the maximum is nonzero; with no configured contacts, no feeds can be assigned. Each enabled row must fit on its corresponding canvas edge. In separated mode, physical contacts are spaced two lattice cells apart; in adjacent mode, they occupy neighboring cells.

`ConstrainComponentsToPowerSourceSpan` uses the leftmost and rightmost **active** sources, not unselected contacts. When enabled, components and their signal/power routes stay within that horizontal span. If the selected source span is too narrow to fit the requested connected clusters, generation returns an error. Disabling the option allows the regular full-width component placement region.

`TopWidth` and `BottomWidth` narrow the top or the bottom of the board to a trapezoid, as the [top-level README](../../README.md#outline) describes. The contact rows, the components, the cluster growth, and every trace stay inside the trapezoid. A contact row must fit inside its edge, so a narrower edge may need a smaller `TopPowerSourceCount` or `BottomPowerSourceCount`, or adjacent spacing. `ConstrainComponentsToPowerSourceSpan` applies inside the outline as well.

The board below narrows its bottom edge to 6 inches with `BottomWidth`. The bottom row holds five contacts, because the default row of ten separated contacts is wider than that edge. The example was made with [`examples/generate.sh`](examples/generate.sh).

![A board with a narrower bottom](examples/05-narrow-bottom.svg)

`MinComponentsPerCluster` must be at least one, and the requested ordinary component count must be sufficient to satisfy that minimum across all clusters. Power-source limits must satisfy `0 <= MinPowerSourcesPerCluster <= MaxPowerSourcesPerCluster <= 6`. The current option limit is six feeds per cluster. Component density and route clearance may make lower practical maxima necessary.
