# `generators/vault`

The `vault` package generates artwork that resembles a netrunner's map of a data vault on the shared hexagonal grid. Each vault is a core inside concentric hexagonal walls, like the walls of a concentric castle, and a maze fills the bands between the walls. As in a traditional maze, the passages are the open space between the walls, and the gates are openings in the walls. Optional intrusion routes in the accent color run from access ports on the canvas edge, through an opening in a vault's outer wall and along the passages, to the core. A vault without an intrusion route looks like an ordinary maze. A map can hold several vaults, and optional trunk lines connect them. The [examples](examples/README.md) show the range of maps that the options produce.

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
	options.IntrusionRoutes = 3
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

A vault's outer wall stays at least two steps from the canvas edge and at least three steps from the outer wall of every other vault. The generator places the vaults in two stages.

First, it packs `VaultCount` vaults of one radius as large as possible. It sorts the corridor cells along 24 random directions, as if a line swept across the canvas in each direction. For a given radius, it visits the cells in the order of one sweep and places a vault at each cell that leaves room for the vault and lies far enough from the vaults placed before. A sweep packs the vaults against one side of the canvas and against each other, which leaves the rest of the canvas free for more vaults. The generator binary searches for the largest radius at which at least one of the 24 sweeps places every vault, and it picks one of the successful sweeps at random. If the vaults do not fit even at the smallest radius of two steps, it places fewer vaults than `VaultCount`.

Second, it inflates the vaults. In each of three rounds, it visits the vaults in a random order. It moves each vault to the cell where the vault can be largest, given the other vaults as they are, and it makes the vault that large. If several cells allow the same radius, the vault moves to the one nearest the middle of those cells. A vault never shrinks, so every vault stays at least as large as the packed radius. The vaults that move first take the most free space, so the vaults can end up with different sizes. A single vault moves to the middle of the canvas and fills it.

Each vault has `Walls` concentric hexagonal walls, which divide the vault into bands. The core band lies inside the innermost wall, and each other band lies between two neighboring walls. The walls are evenly spaced and at least two steps apart, so that every band holds at least two rings of triangles. If a vault is too small for `Walls` walls, it has fewer.

A wall is a bundle of `WallLines` traces, and it has up to `GatesPerWall` gates. A gate is an opening of one step in the wall, and a small post stands at each side of the opening. Every wall has at least one gate, so every wall has posts. If a wall is longer than two steps on each side, its gates do not touch a corner. Two gates in the same wall are at least two steps apart. The corners of a wall have no components. The wall runs as one trace between each pair of neighboring posts, sockets, and joints, and the trace turns at the corners that it passes. A joint is a component of the same size as a post, and the generator puts one at each cell where a maze wall meets the vault wall.

### Maze

The generator fills each band with a random spanning tree of triangles, using the randomized depth-first search that maze generators call the recursive backtracker. The search walks to an unvisited neighboring triangle while it can and backs up when it cannot, so the passages are long and have few branches. When the search moves from one triangle to the next, it opens the edge between them. With probability `Straightness`, the search repeats the step that reached the previous triangle, if that triangle is unvisited, which continues a straight strip of triangles. Otherwise, it picks a random unvisited neighbor.

The six triangles around each core form an open chamber, and the tree of the core band grows from that chamber. The gates connect the trees of neighboring bands, so every triangle is connected to its vault's core. A wall with more than one gate gives the maze more than one way through it.

Every edge between two triangles of the same band that the search leaves closed is a wall of the maze, which the generator draws as a single trace. A small component marks each corridor cell where three or more maze walls meet, and a terminal pad marks the free end of a maze wall. A maze wall that reaches a vault wall ends at the joint there.

### Intrusion routes

The generator picks `IntrusionRoutes` vaults at random, or every vault if the map has no more vaults than that, and it plans an intrusion route into each of them. For each vault, it tries the openings in the outer wall in a random order. For each opening, a router finds a path of lattice positions from the core, through the passages, to the corridor cell just outside the opening. The path never touches a wall, so it runs through the open space between the walls. The router then finds the cheapest path of corridor cells from that cell to the canvas edge, where a large component marks the access port. If no path leaves an opening, the generator tries the next one, and if no opening of a vault has a path, that vault gets no route. The generator draws the routes and their cores in `AccentColor`, in a separate layer with its own glow settings. That layer alone draws those cores, so the base glow does not mix with the accent glow on them. The base layer keeps a hidden copy of each of those cores.

Each intrusion route is a trace of its own and does not cover any trace of the maze. If a vault has no intrusion route, nothing marks a path through its maze.

### Sockets

The trunk lines start and end at sockets in the outer walls. A socket is a corridor cell of an outer wall that is not a corner. It lies at least two steps from the posts of every opening and from every other socket. The generator draws a gate component at each socket that a path uses.

### Trunk lines

If `TrunksPerVault` is greater than zero and the map has more than one vault, trunk lines of `TrunkLines` traces connect the vaults. The generator first considers the pairs of vaults from the closest pair to the farthest pair, and it connects a pair unless trunk lines already connect the two vaults. This is Kruskal's algorithm for a minimum spanning tree. If no trunk line fits between two vaults, a longer trunk line can still connect them through other vaults. The generator runs this pass twice. The first run accepts only direct trunk lines, which are at most 1.5 times as long as the distance between their sockets. The second run accepts any trunk line, so a long detour around a vault connects only vaults that no direct trunk line can reach. These passes connect every vault that they can, even if a vault ends up with more than `TrunksPerVault` trunk lines.

The generator then makes more passes over the pairs, closest pair first. In each pass, it adds a direct trunk line to each pair whose vaults both have fewer than `TrunksPerVault` trunk lines, and it stops after a pass that adds no trunk line. Two vaults can therefore have several trunk lines between them. For each trunk line, the generator tries the four closest pairs of free sockets.

### Paths outside the vaults

The router that finds the trunk lines and the outer part of each intrusion route prefers straight runs and avoids sharp turns. The paths outside the vaults never share a cell. They also keep away from the cell just outside each opening in an outer wall, so that they never block an entrance to the maze.

## Options

All dimensions are in inches. The sizes of the components are fractions of `Pitch`, so changing the pitch scales the whole map.

`Options` embeds the shared option types of [`generators/genopts`](../genopts/genopts.go): `genopts.Canvas`, `genopts.Palette`, `genopts.Lattice`, and `genopts.BackgroundGrid`. You read and assign their fields directly, as in `options.Pitch = 0.2`, but a composite literal must name the embedded type, as in `vault.Options{Lattice: genopts.Lattice{Pitch: 0.2}}`. Start from `DefaultOptions` and change the fields that you need, because a literal leaves every field that it omits at zero.

| Option | Default | Meaning |
| --- | --- | --- |
| `Width`, `Height` | `10`, `8` | Canvas size. |
| `TopWidth`, `BottomWidth` | `0`, `0` | Widths of the top and bottom edges of the design, in inches. A width of 0 uses the full canvas width. The [top-level README](../../README.md#outline) describes the outline. |
| `Orientation` | `"pointy"` | Hexagon orientation, either `"pointy"` or `"flat"`. |
| `BaseColor` | `"#3DDC97"` | Color of the vault walls, the maze walls, and the trunk lines. |
| `AccentColor` | `"#FF2E63"` | Color of the intrusion routes. |
| `GridColor` | `""` | Color of the background grid. If it is empty, the grid uses `BaseColor`. |
| `Background` | `"none"` | Canvas fill. |
| `BaseGlow`, `AccentGlow` | `false` | Neon glow on the base layer and on the intrusion routes. |
| `BaseGlowBlurRadius`, `BaseGlowOpacity` | `0.03`, `0.55` | Settings of the base glow. |
| `AccentGlowBlurRadius`, `AccentGlowOpacity` | `0.05`, `0.7` | Settings of the accent glow. |
| `VaultCount` | `1` | Number of vaults, from 1 to 8. |
| `Walls` | `4` | Number of walls around each core, from 1 to 8. |
| `GatesPerWall` | `2` | Number of gates, which are openings, in each wall, from 1 to 4. |
| `WallLines` | `3` | Number of parallel traces in each wall, from 1 to 3. |
| `CorridorStep` | `2` | Side length in lattice steps of the triangles that form the maze, from 2 to 4. It sets the width of the passages. The minimum is 2, because the intrusion route needs a lattice position between two walls. |
| `Straightness` | `0.6` | Probability that the maze continues a passage straight ahead, from 0 to 1. |
| `IntrusionRoutes` | `1` | Number of vaults that get an intrusion route, from 0 to 8. |
| `TrunksPerVault` | `2` | Best-effort number of trunk lines that end at each vault, from 0 to 6. Zero omits the trunk lines. |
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

`Validate` rejects a combination of `Pitch`, `TraceSpacing`, `TraceStrokeWidth`, `WallLines`, and `TrunkLines` in which the widest bundle does not fit inside the posts. If you reduce the pitch, reduce the trace spacing and stroke widths as well.
