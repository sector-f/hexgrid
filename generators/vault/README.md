# `generators/vault`

The `vault` package generates artwork that resembles a netrunner's map of a data vault on the shared hexagonal grid. Each vault is a core inside concentric hexagonal walls, like the walls of a concentric castle, and a maze fills the bands between the walls. As in a traditional maze, the passages are the open space between the walls, and the gates are openings in the walls. An optional intrusion route in the accent color runs from an access port on the canvas edge, through an opening in a vault's outer wall and along the passages, to the core. If the map has no intrusion route, each vault looks like an ordinary maze. A map can hold several vaults, and optional trunk lines connect them. The [examples](examples/README.md) show the range of maps that the options produce.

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

The generator lays out the map on corridor cells, which are the lattice positions whose two coordinates are both multiples of `CorridorStep`. Two corridor cells are neighbors if they lie `CorridorStep` positions apart on a lattice line. Three corridor cells that are neighbors of each other form a triangle, and these triangles are the cells of the maze. The walls and the trunk lines run along the edges between corridor cells, so they can turn or branch only at corridor cells. All distances below are measured in corridor steps. The generator keeps the corridor cells at least one pitch from every canvas edge, which leaves room for the components at the edge.

### Vaults

A single vault sits at the center of the canvas. For several vaults, the generator chooses up to `VaultCount` centers with Mitchell's best-candidate algorithm, which keeps the vaults well separated. It tries eight such layouts and keeps the layout whose vaults cover the most area. Each vault is as large as its surroundings allow: its outer wall stays at least two steps from the canvas edge and at least three steps from the outer wall of every other vault. If the canvas has no room for another vault, the generator places fewer vaults than `VaultCount`.

Each vault has `Walls` concentric hexagonal walls, which divide the vault into bands. The core band lies inside the innermost wall, and each other band lies between two neighboring walls. The walls are evenly spaced and at least two steps apart, so that every band holds at least two rings of triangles. If a vault is too small for `Walls` walls, it has fewer.

A wall is a bundle of `WallLines` traces. A small tower stands at each of the wall's six corners, and the wall has up to `GatesPerWall` gates. A gate is an opening of one step in the wall, and a post of the same size as a tower stands at each side of the opening. If a wall is longer than two steps on each side, its gates do not touch a corner. Two gates in the same wall are at least two steps apart. The wall runs as one trace between each pair of neighboring towers, posts, and sockets.

### Maze

The generator fills each band with a random spanning tree of triangles, using the randomized depth-first search that maze generators call the recursive backtracker. The search walks to an unvisited neighboring triangle while it can and backs up when it cannot, so the passages are long and have few branches. When the search moves from one triangle to the next, it opens the edge between them. With probability `Straightness`, the search repeats the step that reached the previous triangle, if that triangle is unvisited, which continues a straight strip of triangles. Otherwise, it picks a random unvisited neighbor.

The six triangles around each core form an open chamber, and the tree of the core band grows from that chamber. The gates connect the trees of neighboring bands, so every triangle is connected to its vault's core. A wall with more than one gate gives the maze more than one way through it.

Every edge between two triangles of the same band that the search leaves closed is a wall of the maze, which the generator draws as a single trace. A small component marks each corridor cell where three or more maze walls meet, and a terminal pad marks the free end of a maze wall. A maze wall that ends at a vault wall ends at a small hidden component, because every trace must start at a component.

### Intrusion route

If `IntrusionRoute` is true, the generator picks a random vault and tries the openings in its outer wall in a random order. For each opening, a router finds a path of lattice positions from the core, through the passages, to the corridor cell just outside the opening. The path never touches a wall, so it runs through the open space between the walls. The router then finds the cheapest path of corridor cells from that cell to the canvas edge, where a large component marks the access port. If no path leaves an opening, the generator tries the next one. The generator draws the route and the core in `AccentColor`, in an overlay with its own glow settings. The overlay alone draws the core, so the base glow does not mix with the accent glow on it. The base layer keeps the core only as a hidden anchor.

The intrusion route is a trace of its own and does not cover any trace of the maze. If the map has no intrusion route, nothing marks a path through the maze.

### Trunk lines

If `Trunks` is true and the map has more than one vault, trunk lines of `TrunkLines` traces connect the vaults. The generator considers the pairs of vaults from the closest pair to the farthest pair, and it connects a pair unless trunk lines already connect the two vaults. This is Kruskal's algorithm for a minimum spanning tree. If no trunk line fits between two vaults, a longer trunk line can still connect them through other vaults.

A trunk line runs between two sockets in the outer walls of the two vaults. A socket can be any corridor cell of an outer wall that is not a corner and not the side of an opening. The generator tries the closest pairs of sockets first, and it draws a gate component at each socket that a trunk line uses.

The router that finds the trunk lines and the outer part of the intrusion route prefers straight runs and avoids sharp turns. The paths outside the vaults never share a cell, and the trunk lines keep away from the cell just outside each opening in an outer wall, so that they never block an entrance to the maze.

## Options

All dimensions are in inches. The sizes of the components are fractions of `Pitch`, so changing the pitch scales the whole map.

| Option | Default | Meaning |
| --- | --- | --- |
| `Width`, `Height` | `10`, `8` | Canvas size. |
| `Orientation` | `"pointy"` | Hexagon orientation, either `"pointy"` or `"flat"`. |
| `BaseColor` | `"#3DDC97"` | Color of the vault walls, the maze walls, and the trunk lines. |
| `AccentColor` | `"#FF2E63"` | Color of the intrusion route. |
| `GridColor` | `""` | Color of the background grid. If it is empty, the grid uses `BaseColor`. |
| `Background` | `"none"` | Canvas fill. |
| `BaseGlow`, `AccentGlow` | `false` | Neon glow on the base layer and on the intrusion route. |
| `BaseGlowBlurRadius`, `BaseGlowOpacity` | `0.03`, `0.55` | Settings of the base glow. |
| `AccentGlowBlurRadius`, `AccentGlowOpacity` | `0.05`, `0.7` | Settings of the accent glow. |
| `VaultCount` | `1` | Number of vaults, from 1 to 8. |
| `Walls` | `4` | Number of walls around each core, from 1 to 8. |
| `GatesPerWall` | `2` | Number of gates, which are openings, in each wall, from 1 to 4. |
| `WallLines` | `3` | Number of parallel traces in each wall, from 1 to 3. |
| `CorridorStep` | `2` | Side length in lattice steps of the triangles that form the maze, from 2 to 4. It sets the width of the passages. The minimum is 2, because the intrusion route needs a lattice position between two walls. |
| `Straightness` | `0.6` | Probability that the maze continues a passage straight ahead, from 0 to 1. |
| `IntrusionRoute` | `true` | Draws the intrusion route. |
| `Trunks` | `true` | Connects the vaults with trunk lines. |
| `TrunkLines` | `2` | Number of parallel traces in each trunk line, from 1 to 3. |
| `Pitch` | `0.16` | Distance between neighboring lattice positions. |
| `ComponentStrokeWidth` | `0.007` | Outline width of the components. |
| `ComponentMiddleHexagonScale`, `ComponentInnerHexagonScale` | `0.60`, `0.34` | Sizes of the inner outlines of double and triple components, relative to the outer radius. |
| `TraceStrokeWidth` | `0.006` | Width of each trace. |
| `TraceSpacing` | `0.02` | Distance between the centerlines of parallel traces. |
| `NodeRadius` | `0.009` | Radius of the terminal pads at the free ends of the maze walls. |
| `ShowBackgroundGrid` | `false` | Draws the background hexagon grid. |
| `GridStrokeWidth` | `0.003` | Outline width of the background hexagons. |
| `Seed` | `nil` | Seed for reproducible output. If it is nil, `Generate` chooses a new seed. |

`Validate` rejects a combination of `Pitch`, `TraceSpacing`, `TraceStrokeWidth`, `WallLines`, and `TrunkLines` in which the widest bundle does not fit inside the towers. If you reduce the pitch, reduce the trace spacing and stroke widths as well.
