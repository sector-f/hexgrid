# `generators/circuit`

The `circuit` package generates randomized SVG artwork built from a hexagonal lattice, larger component hexagons, and routed bundles of parallel traces. It is a procedural composition generator: it decides where components go, which components should connect, and how to route those connections while respecting the available geometry.

The package uses [`github.com/sector-f/hexgrid`](https://github.com/sector-f/hexgrid) for grid-scene validation, label placement, and SVG rendering. This package supplies circuit-specific placement, network construction, routing, and visual variation. It uses the lower-level `hexgrid/geometry` package for the geometry that its collision checks need.

## Usage

`Generate` returns the SVG document as a string and does not perform file I/O:

```go
package main

import (
    "log"
    "os"

    "github.com/sector-f/hexgrid/generators/circuit"
)

func main() {
    options := circuit.DefaultOptions()
    options.Width = 12
    options.Height = 9
    options.Color = "#396cf8"
    options.Background = "#141314"
    options.Seed = new(int64(42))

    svg, accepted, attempts, err := circuit.Generate(options)
    if err != nil {
        log.Fatal(err)
    }

    log.Printf("accepted %d trace bundles from %d candidate pairs", accepted, attempts)
    if err := os.WriteFile("circuit.svg", []byte(svg), 0644); err != nil {
        log.Fatal(err)
    }
}
```

The return values are:

```go
svg, acceptedBundles, candidatePairAttempts, err := circuit.Generate(options)
```

The second value is the number of successfully routed trace bundles. The third is the number of candidate component pairs attempted. The requested connection count is a target; it is not guaranteed that every candidate can be routed successfully.

## Generation approach

The generator works in the hexagonal lattice first and converts the accepted layout into drawable geometry only after placement and routing are complete.

### 1. Normalize the options and initialize randomness

`DefaultOptions` provides a complete starting configuration. `Generate` validates the supplied options and adjusts the routing pitch when automatic pitch adjustment is enabled. `Options.Validate` runs the same checks without generating an image. `GenerateContext` accepts a `context.Context` and stops when the context is done, in which case it returns an error that wraps the context's error. `GenerateScene` builds the `hexgrid.Scene` that `GenerateContext` would render and returns it, together with the same counts, without rendering it. The scene holds the label requests, and `hexgrid.Render` places the labels when it renders the scene. If `Seed` is not `nil`, its value controls random placement, route choices, component details, and labels. Otherwise, the generator selects a fresh master seed for the run. When randomized component placement gets trapped after enough candidate cells were found, `GenerationAttempts` retries the complete layout using deterministic seeds derived from that master seed. The default is four total attempts, including the first seed; validation, insufficient candidate capacity, and rendering errors are not retried.

All dimensional options are expressed in inches. The background grid's radius, gap, and outline width are separate from the routing pitch, which is the center-to-center distance between lattice positions.

### 2. Place components in loose clusters

The generator selects lattice cells for the requested number of components. Rather than filling the grid uniformly, it creates a small number of loose clusters. Components added near an existing component retain a preferred parent relationship; those relationships provide the first candidate connections for the network.

Component sizes vary. Some components are relatively small, while others are larger hubs. Component positions and sizes are chosen with the canvas boundaries and available routing space in mind. Some sufficiently large components later receive nested hexagonal details.

### 3. Build candidate connections

The generator first considers the relationships created during component placement. It then considers fallback component pairs, in randomized order, to fill the requested connection count when preferred connections cannot be routed.

### 4. Search for routes on the lattice

Each candidate connection is routed through the six directions of the axial hexagonal lattice. A route leaves the source component through a selected side and reaches the destination component. A valid route must contain at least three lattice moves and at least one bend; straight, direct connections are deliberately not used.

The route search uses a cost and distance heuristic to explore promising paths. The cost of a route depends on its number of moves and turns, and the search adds a small random jitter to the cost of each move. Search is bounded by `MaxRouteSteps` and makes alternative attempts according to `RouteAttempts`.

Other components and positions too close to the canvas boundary are excluded from candidate paths. This keeps routes from passing through unrelated components or running too close to the edge.

### 5. Turn each route into a trace bundle

A successful lattice route becomes a bundle of parallel tracks. The number of tracks is selected from 1 through `MaxParallel`, using `TrackCountWeights` as percentage weights. The generator only considers bundle sizes that fit the available source and destination component sides. If every size that fits has a weight of zero, the generator uses the smallest size that fits.

Tracks are offset perpendicular to the route centerline by `ParallelSpacing`. The resulting geometry is checked against other components, terminal pads, and previously accepted tracks. Component sides are reserved when used, preventing later connections from reusing the same connection face. A candidate is rejected when it violates the configured clearance or collision constraints.

Each track normally ends at a hollow terminal pad inside its destination component. Track width, terminal radius, and bundle spacing determine whether the bundle fits.

### 6. Render the accepted composition

Once placement and routing finish, the package converts the components and accepted connections into a grid-oriented `hexgrid.Scene`. It places labels through `hexgrid.TryPlaceLabel`, chooses component styles on the grid components, and passes the scene to `hexgrid.Render`.

The shared renderer draws the optional background fill and grid, then traces, components and their details, labels, and terminal pads. Circuit-specific decisions remain in this package; the root `hexgrid` package does not know how many components to place or which paths form a useful circuit composition.

## Important behavior

### A target, not a fixed result

`Connections` is the desired number of accepted trace bundles. It is not a promise that the result will contain exactly that many. Some candidate pairs may have no route that satisfies all of the constraints. The returned `accepted` count reports how many bundles were actually produced.

When the result is too sparse, try increasing the canvas size, increasing the routing pitch, reducing the connection target, increasing route attempts or maximum route steps, or reducing the amount of space consumed by components and bundles.

### Reproducibility

Set `Seed` to reproduce a composition:

```go
options.Seed = new(int64(42))
```

The same seed, options, and program version produce the same generated composition, including the fallback-seed sequence. If you leave `Seed` as `nil`, the generator chooses a new master seed for each run. A pointer to zero selects the seed zero. Set `GenerationAttempts` to `1` to disable seed fallback.

### Automatic routing pitch

`AutoRoutingPitch` is enabled by default. When the requested pitch is too small to accommodate the background hexagon radius, gap, and stroke width, the generator raises it to the minimum valid value. Disable automatic adjustment when a fixed pitch is required; an invalid fixed pitch then returns an error.

The component radius must also leave enough room for terminal pads and trace width, and the routing pitch must leave room between neighboring components for routed traces. These geometric constraints are validated before generation.

### Labels

Labels are optional. Set `ShowLabels` to enable them. The generator chooses labels probabilistically according to `LabelProbability`, and attempts to place them beside components without colliding with the artwork. `LabelFont` selects the font family, and `LabelFontSize` sets the font size in physical points (1/72 inch), which is 8 by default. The generator measures label text during generation, while the SVG refers to the font family rather than embedding a font file. The package also supports custom label word lists, label color, label distance, and allowing labels inside components. If `LabelWordList` is empty, the generator uses its default word list, and if `FontColor` is empty, labels use `Color`.

## Options

Use `DefaultOptions` and modify only the values that need to change. The primary option groups are:

`Options` embeds the shared option type `genopts.Canvas` of [`generators/genopts`](../genopts/genopts.go). You read and assign its fields directly, as in `options.Width = 12`, but a composite literal must name the embedded type, as in `circuit.Options{Canvas: genopts.Canvas{Width: 12}}`. Start from `DefaultOptions` and change the fields that you need, because a literal leaves every field that it omits at zero.

| Group | Options | Purpose |
| --- | --- | --- |
| Canvas and styling | `Width`, `Height`, `TopWidth`, `BottomWidth`, `Color`, `GridColor`, `Background`, `Orientation` | SVG dimensions, widths of the top and bottom edges of the board, component/trace color, independent background-grid color, and pointy/flat orientation. A top or bottom width of 0 uses the full canvas width, and the [top-level README](../../README.md#outline) describes the outline. An empty `GridColor` falls back to `Color`. |
| Grid geometry | `GridRadius`, `GridGap`, `GridWidth`, `RoutingPitch`, `AutoRoutingPitch`, `OmitPartialGridHexagons` | Background hexagon geometry and lattice spacing. |
| Components | `ComponentCount`, `ComponentRadius`, `StrokeWidth`, `DetailProb` | Component population, size, outline, and internal details. |
| Connections | `Connections`, `MaxParallel`, `TrackCountWeights`, `ParallelSpacing` | Target bundle count and distribution of bundle sizes. |
| Trace geometry | `TraceWidth`, `NodeRadius`, `TraceClearance` | Track thickness, terminal pads, and route separation. |
| Search | `MaxRouteSteps`, `RouteAttempts` | Route search bounds. |
| Reproducibility | `Seed`, `GenerationAttempts` | Control the random sequence and the number of complete-layout seed attempts (default 4, maximum 20). |
| Labels | `ShowLabels`, `LabelWordList`, `LabelFont`, `LabelFontSize`, `LabelProbability`, `FontColor`, `LabelDistance`, `LabelInsideComponents` | Enable and customize component labels. |

See [`options.go`](options.go) for field-level documentation and defaults.

## Related documentation

- [Repository and `hexgrid` library](../../README.md)
- [`hexgrid circuit` command](../../cmd/hexgrid/README.md#hexgrid-circuit)
