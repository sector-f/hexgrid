# `generators/vault`

The `vault` package generates artwork that resembles a netrunner's map of a data vault on the shared hexagonal grid. Each vault is a core inside concentric hexagonal walls, like the walls of a concentric castle. Gates in the walls connect a maze of corridors in the bands between the walls. An optional intrusion route in the accent color runs from an access port on the canvas edge, through the gates and the maze, to a core. A map can hold several vaults, and optional trunk lines connect them. The [examples](examples/README.md) show the range of maps that the options produce.

The package uses `github.com/sector-f/hexgrid` to render the map, so the output uses the same components, trace bundles, terminal pads, glow, and background grid as the other generators.

## Usage

```go
package main

import (
	"log"
	"os"

	"github.com/sector-f/hexgrid/generators/vault"
)

func main() {
	options := vault.DefaultOptions()
	options.Background = "#0b0b16"
	options.AccentGlow = true
	options.VaultCount = 3
	options.Seed = new(int64(42))

	svg, err := vault.Generate(options)
	if err != nil {
		log.Fatal(err)
	}
	if err := os.WriteFile("vault.svg", []byte(svg), 0o644); err != nil {
		log.Fatal(err)
	}
}
```

`GenerateContext` works like `Generate`, but it stops and returns an error that wraps `ctx.Err()` if the context ends during generation. `GenerateScene` builds the `hexgrid.Scene` that `GenerateContext` would render and returns it without rendering it, so that a program can change the scene or combine it with its own components before it calls `hexgrid.Render`. `Options.Validate` reports the error that `Generate` would return for invalid options. The SVG records its options and seed in a metadata element, and `OptionsFromMetadata` recovers them. The [top-level README](../../README.md#generation-metadata) describes the metadata.

## Generation model

### Corridor cells

The generator lays out the map on corridor cells, which are the lattice positions whose two coordinates are both multiples of `CorridorStep`. Two corridor cells are neighbors if they lie `CorridorStep` positions apart on a lattice line, so the corridor between them is a straight run of `CorridorStep` steps. The walls, the corridors, the trunk lines, and the intrusion route can therefore turn or branch only at corridor cells. All distances below are measured in corridor steps. The generator keeps the corridor cells at least one pitch from every canvas edge, which leaves room for the components at the edge.

### Vaults

A single vault sits at the center of the canvas. For several vaults, the generator chooses up to `VaultCount` centers with Mitchell's best-candidate algorithm, which keeps the vaults well separated. It tries eight such layouts and keeps the layout whose vaults cover the most area. Each vault is as large as its surroundings allow: its outer wall stays at least two steps from the canvas edge and at least three steps from the outer wall of every other vault. If the canvas has no room for another vault, the generator places fewer vaults than `VaultCount`.

Each vault has `Walls` concentric hexagonal walls, which divide the vault into bands. The core band lies inside the innermost wall, and each other band lies between two neighboring walls. The walls are evenly spaced and at least two steps apart, so that every band holds at least one ring of corridor cells. If a vault is too small for `Walls` walls, it has fewer.

A wall is a bundle of `WallLines` traces. A small tower stands at each of the wall's six corners, and the wall has up to `GatesPerWall` gates. A gate is a component in the wall where a corridor passes straight through the wall. Gates never sit at corners, and two gates in the same wall are at least two steps apart. The wall runs as one trace between each pair of neighboring towers and gates.

### Maze

The generator fills each band with a random spanning tree of corridors, using the randomized depth-first search that maze generators call the recursive backtracker. The search walks to an unvisited neighbor while it can and backs up when it cannot, so the corridors are long and have few branches. At each step, the search continues straight ahead with probability `Straightness` if that neighbor is unvisited, and otherwise it picks a random unvisited neighbor. The tree of the core band grows from the core.

The gates connect the trees of neighboring bands. Every corridor cell is therefore connected to its vault's core. A wall with more than one gate gives the maze more than one way through it.

A small component marks each junction where three or more corridors meet. A corridor that ends at a dead end ends at a terminal pad.

### Intrusion route

If `IntrusionRoute` is true, the generator picks a random vault and one of the gates in its outer wall. A router finds the cheapest path from that gate to the canvas edge, where a large component marks the access port. If no path leaves that gate, the generator tries the vault's other outer gates. Inside the vault, the route follows the shortest path through the corridors from the gate to the core. The generator draws the route, its gates and junctions, and the core in `AccentColor`, in an overlay with its own glow settings. The overlay alone draws those components, so the base glow does not mix with the accent glow on them. The base layer keeps them only as hidden anchors for the walls and corridors that reach them.

### Trunk lines

If `Trunks` is true and the map has more than one vault, trunk lines of `TrunkLines` traces connect the vaults. The generator considers the pairs of vaults from the closest pair to the farthest pair, and it connects a pair unless trunk lines already connect the two vaults. This is Kruskal's algorithm for a minimum spanning tree. If no trunk line fits between two vaults, a longer trunk line can still connect them through other vaults. Each trunk line runs between two unused gates in the outer walls of the two vaults.

The router that finds the trunk lines and the intrusion route prefers straight runs and avoids sharp turns. The paths outside the vaults never share a cell, and each gate in an outer wall keeps the cell just outside it free for its own path. A gate in an outer wall that no path uses ends in a short stub with a terminal pad.

## Options

All dimensions are in inches. The sizes of the components are fractions of `Pitch`, so changing the pitch scales the whole map.

| Option | Default | Meaning |
| --- | --- | --- |
| `Width`, `Height` | `10`, `8` | Canvas size. |
| `Orientation` | `"pointy"` | Hexagon orientation, either `"pointy"` or `"flat"`. |
| `BaseColor` | `"#3DDC97"` | Color of the walls, the corridors, and the trunk lines. |
| `AccentColor` | `"#FF2E63"` | Color of the intrusion route. |
| `GridColor` | `""` | Color of the background grid. If it is empty, the grid uses `BaseColor`. |
| `Background` | `"none"` | Canvas fill. |
| `BaseGlow`, `AccentGlow` | `false` | Neon glow on the base layer and on the intrusion route. |
| `BaseGlowBlurRadius`, `BaseGlowOpacity` | `0.03`, `0.55` | Settings of the base glow. |
| `AccentGlowBlurRadius`, `AccentGlowOpacity` | `0.05`, `0.7` | Settings of the accent glow. |
| `VaultCount` | `1` | Number of vaults, from 1 to 8. |
| `Walls` | `4` | Number of walls around each core, from 1 to 8. |
| `GatesPerWall` | `2` | Number of gates in each wall, from 1 to 4. |
| `WallLines` | `3` | Number of parallel traces in each wall, from 1 to 3. |
| `CorridorStep` | `2` | Number of lattice steps between two places where a corridor can turn or branch, from 1 to 4. |
| `Straightness` | `0.6` | Probability that the maze continues a corridor straight ahead, from 0 to 1. |
| `IntrusionRoute` | `true` | Draws the intrusion route. |
| `Trunks` | `true` | Connects the vaults with trunk lines. |
| `TrunkLines` | `2` | Number of parallel traces in each trunk line, from 1 to 3. |
| `Pitch` | `0.16` | Distance between neighboring lattice positions. |
| `ComponentStrokeWidth` | `0.007` | Outline width of the components. |
| `ComponentMiddleHexagonScale`, `ComponentInnerHexagonScale` | `0.60`, `0.34` | Sizes of the inner outlines of double and triple components, relative to the outer radius. |
| `TraceStrokeWidth` | `0.006` | Width of each trace. |
| `TraceSpacing` | `0.02` | Distance between the centerlines of parallel traces. |
| `NodeRadius` | `0.009` | Radius of the terminal pads at the dead ends. |
| `ShowBackgroundGrid` | `false` | Draws the background hexagon grid. |
| `GridStrokeWidth` | `0.003` | Outline width of the background hexagons. |
| `Seed` | `nil` | Seed for reproducible output. If it is nil, `Generate` chooses a new seed. |

`Validate` rejects a combination of `Pitch`, `TraceSpacing`, `TraceStrokeWidth`, `WallLines`, and `TrunkLines` in which the widest bundle does not fit inside the towers. If you reduce the pitch, reduce the trace spacing and stroke widths as well.
