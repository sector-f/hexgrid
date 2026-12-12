# hexgrid command

`hexgrid` is the program that exposes the generators in this repository. It has the following subcommands:

| Subcommand | Purpose |
| --- | --- |
| `circuit` | Write a circuit-board SVG. |
| `pcb` | Write a PCB-inspired SVG. |
| `district` | Write an SVG that resembles a city map. |
| `truchet` | Write a hexagonal Truchet-tile SVG. |
| `drainage` | Write an SVG that resembles a drainage network. |
| `dendrite` | Write an SVG of branching trees, such as lightning, coral, or roots. |
| `vault` | Write an SVG that resembles a map of data vaults. |
| `sigil` | Write a symmetric, emblem-like SVG. |
| `serve` | Serve the web interfaces of the generators. |

## Build and run

From the repository root:

```sh
go build -o hexgrid ./cmd/hexgrid
./hexgrid circuit -o circuit.svg
```

You can also run the program without building a separate binary:

```sh
go run ./cmd/hexgrid circuit -o circuit.svg
```

To see the flags of a subcommand and their current defaults, run `hexgrid help <subcommand>` or `hexgrid <subcommand> --help`.

`hexgrid` exits with status 1 for every error, including invalid flags, failed generation, and failed file output.

## Source layout

The program keeps each subcommand in its own package under `internal/`:

| Path | Contents |
| --- | --- |
| [`main.go`](main.go) | The root command, which adds every subcommand. |
| `internal/<name>cmd/` | One package for each generator subcommand, such as [`internal/circuitcmd/`](internal/circuitcmd). Each package defines its subcommand's flags, passes the options to the generator, and writes the SVG file. |
| [`internal/servecmd/`](internal/servecmd) | The `serve` subcommand. It holds the HTTP routes, the handlers and request type of each page, and the editor's render and import APIs. |
| [`internal/servecmd/web/`](internal/servecmd/web) | The HTML templates of the pages, the pages' scripts in `static/`, and the card images of the landing page. The program embeds these files when you build it. |
| [`internal/flagvalue/`](internal/flagvalue) | The parsers for seeds and comma-separated lists, which the generator subcommands and the circuit page share. |

## `hexgrid circuit`

`hexgrid circuit` creates a randomized circuit-board-inspired illustration with [`generators/circuit`](../../generators/circuit/README.md) and writes the result as an SVG file. The subcommand handles command-line parsing and file output. The generator package owns the composition and routing algorithm, and you can also call it directly from Go.

The default output filename is `circuit_motif.svg`. The default canvas is 10 inches wide by 8 inches high. All dimension and spacing flags are expressed in inches, except `--label-font-size`, which is expressed in points.

### Examples

Generate a larger, denser composition:

```sh
./hexgrid circuit \
  --width 14 \
  --height 10 \
  --component-count 28 \
  --connections 30 \
  --seed 42 \
  -o dense-circuit.svg
```

Use a dark background and a blue stroke:

```sh
./hexgrid circuit \
  --background '#141314' \
  --color '#396cf8' \
  --grid-color '#263b70' \
  --seed 42 \
  -o blue-circuit.svg
```

Use flat-top hexagons and omit partially clipped background cells:

```sh
./hexgrid circuit \
  --orientation flat \
  --omit-partial-grid-hexagons \
  -o flat-circuit.svg
```

Enable component labels:

```sh
./hexgrid circuit \
  --show-labels \
  --label-font 'DejaVu Sans Mono' \
  --label-probability 0.6 \
  -o labeled-circuit.svg
```

Use a fixed seed to reproduce an output:

```sh
./hexgrid circuit --seed 2026 -o repeatable.svg
```

Omit `--seed` or pass `--seed random` to generate a fresh composition.

### Options

Run `./hexgrid circuit --help` for the exact defaults printed by the executable. The following tables summarize the available flags.

#### Output and canvas

| Flag | Default | Description |
| --- | --- | --- |
| `-o`, `--output` | `circuit_motif.svg` | Destination SVG filename. |
| `-W`, `--width` | `10` | Canvas width in inches. |
| `-H`, `--height` | `8` | Canvas height in inches. |
| `--background` | `none` | Canvas fill. `none` or `transparent` leaves the background transparent. |
| `--color` | `#C7834A` | Stroke color for components, traces, and terminal pads. |
| `--grid-color` | (same as `--color`) | Background hexagon grid color. |
| `--orientation` | `pointy` | Hexagon orientation: `pointy` or `flat`. |

#### Grid and component layout

| Flag | Default | Description |
| --- | --- | --- |
| `--component-count` | `18` | Target number of components to place. |
| `--component-radius` | `0.4` | Maximum component radius in inches. Individual components may be smaller. |
| `--routing-pitch` | `0.62` | Center-to-center spacing of neighboring lattice positions, in inches. See the automatic adjustment note below. |
| `--grid-radius` | `0.33255` | Circumradius of background hexagons, in inches. |
| `--grid-gap` | `0.04` | Intended visible gap between neighboring background hexagon outlines, in inches. |
| `--grid-width` | `0.004` | Background hexagon outline width, in inches. |
| `--omit-partial-grid-hexagons` | `false` | Omit background hexagons whose outlines would be clipped by the canvas edge. |

By default, the CLI allows the generator to increase the routing pitch when necessary to accommodate the selected grid radius, gap, and outline width. Supplying `--routing-pitch` explicitly disables that automatic increase: the supplied value is validated as-is.

#### Connections and drawing style

| Flag | Default | Description |
| --- | --- | --- |
| `--connections` | `18` | Target number of accepted component-to-component trace bundles. |
| `--max-parallel` | `3` | Maximum number of parallel tracks in one bundle. |
| `--track-count-weights` | `11.1111,44.44445,44.44445` | Percentage weights for bundles containing 1 through `--max-parallel` tracks. |
| `--parallel-spacing` | `0.035` | Perpendicular centerline spacing between tracks in a bundle, in inches. |
| `--stroke-width` | `0.012` | Component outline width, in inches. |
| `--trace-width` | `0.008` | Trace and terminal outline width, in inches. |
| `--node-radius` | `0.014` | Radius of hollow terminal pads, in inches. |
| `--trace-clearance` | `0.025` | Minimum extra separation requested between traces and other routes or unrelated components, in inches. |
| `--detail-prob` | `0.48` | Base probability that an eligible component receives inner hexagonal details. |

`--track-count-weights` must contain exactly one percentage for every possible bundle size from 1 through `--max-parallel`, and the percentages must total 100. For example, `--max-parallel 4` requires four values.

#### Routing and labels

| Flag | Default | Description |
| --- | --- | --- |
| `--max-route-steps` | `24` | Maximum number of lattice steps explored in a candidate route. |
| `--route-attempts` | `12` | Alternative route attempts for a candidate component pair and direction. |
| `--generation-attempts` | `4` | Complete layout-generation attempts using deterministic fallback seeds; includes the initial seed. Allowed values are 1 through 20. |
| `--show-labels` | `false` | Enable generated component labels. |
| `--label-font` | `monospace` | Font family used for labels. The font is not embedded in the SVG. |
| `--label-probability` | `0.35` | Probability that an eligible component receives a label. |
| `--label-font-size` | `8` | Label font size in points (1/72 inch). |
| `--label-distance` | `0.025` | Minimum gap between a component and a label outside it, or minimum inset of a label inside it, in inches. |
| `--font-color` | (same as `--color`) | Label text color. |
| `--label-inside-components` | `false` | Allow a label inside its component when no position outside it fits. |
| `--label-words` | (built-in list) | Comma-separated words for labels. |
| `--seed` | `random` | Integer seed for repeatable generation, or `random` for a fresh pattern. |
| `-h`, `--help` | `false` | Print usage and flag descriptions. |

### How to interpret the output

The image combines a regular hexagonal background grid with larger hexagonal components and routed connections. Components are placed in loose clusters rather than filling every grid cell. Connections are drawn as one or more parallel tracks, and each track normally ends in a hollow circular terminal pad.

The requested connection count is a target, not a guarantee. The generator rejects routes that cannot satisfy its geometry and collision constraints. As a result, an output can contain fewer bundles than requested without being an error.

### Troubleshooting

**Fewer connections were generated than requested.** Increase the canvas or routing pitch, reduce `--connections`, increase `--route-attempts` or `--max-route-steps`, or give components and traces more room. Some component pairs may not admit a valid route under the current constraints.

**The routing pitch is rejected.** The pitch must leave room for the background hexagons and their gap and stroke. Usually the simplest approach is to omit `--routing-pitch` and let the CLI adjust it automatically. An explicitly supplied pitch must satisfy the geometric constraints.

**The track-count weights are rejected.** Supply exactly `--max-parallel` comma-separated percentages whose sum is 100. For example, `--max-parallel 4 --track-count-weights 10,20,30,40`.

**Component placement fails despite enough space being available.** Increase `--generation-attempts` to let the generator retry the full layout with different, deterministic seeds. The default is four total attempts, including the initial seed; use `1` to disable fallback. Insufficient candidate capacity and invalid geometry are not retried.

**The result changes between runs.** Supply an integer `--seed`. Repeating the same seed with the same options and program version reproduces the composition, including its fallback-seed sequence.

**The grid is clipped at the canvas edges.** That is the default. Use `--omit-partial-grid-hexagons` to draw only complete background hexagons. This flag changes only the background grid; it does not change component or trace placement.

## `hexgrid pcb`

![PCB example image](../../generators/pcb/example.svg)

`hexgrid pcb` generates randomized PCB-inspired artwork as an SVG file with [`generators/pcb`](../../generators/pcb). The composition uses compact component clusters, connected local signal traces, and power feeds originating from contacts along the top and/or bottom edge.

All dimensional options are expressed in inches.

### Basic usage

Generate an SVG using the default options:

```sh
./hexgrid pcb
```

The default output filename is `pcb.svg`. Choose another filename with `-o` or `--output`:

```sh
./hexgrid pcb --output board.svg
```

### Examples

Enable the background hexagonal field and use a fixed seed to make the result reproducible:

```sh
./hexgrid pcb \
  --show-background-grid \
  --seed 42 \
  --output board.svg
```

Generate a larger board with more clusters and larger minimum cluster sizes:

```sh
./hexgrid pcb \
  --width 12 \
  --height 9 \
  --component-count 52 \
  --cluster-count 8 \
  --min-components-per-cluster 2 \
  --connections 26 \
  --decorative-trace-count 8 \
  --decorative-trace-min-length 4 \
  --decorative-trace-max-length 10 \
  --seed 42 \
  --output dense-board.svg
```

Configure both power-source rows, leave visible gaps between active sources, and constrain the components to the horizontal span between the active sources:

```sh
./hexgrid pcb \
  --top-power-source-count 10 \
  --bottom-power-source-count 10 \
  --power-source-spacing separated \
  --power-source-style single \
  --constrain-components-to-power-source-span \
  --seed 42 \
  --output balanced-board.svg
```

Use adjacent double-hexagon power contacts instead:

```sh
./hexgrid pcb \
  --power-source-spacing adjacent \
  --power-source-style double \
  --output dense-power.svg
```

Only one edge needs to provide power. Set the count for the other edge to zero:

```sh
./hexgrid pcb \
  --top-power-source-count 0 \
  --bottom-power-source-count 10 \
  --output bottom-powered.svg
```

Change the signal and power colors:

```sh
./hexgrid pcb \
  --base-color '#396CF8' \
  --grid-color '#243c75' \
  --accent-color '#FF6A00' \
  --background '#141314' \
  --output blue-and-orange.svg
```

### Composition

The generator first assigns each cluster a random number of active contacts within the configured per-cluster minimum and maximum, then places compact component clusters and routes each selected feed to a randomly selected component in its assigned cluster. Source contacts are matched to clusters from left to right. A cluster may have no active feed. When a cluster has multiple feeds, distinct components are chosen as destinations before any component is reused.

Selected power-source contacts receive an accent-colored core and a power feed. Every configured physical contact is rendered. In `separated` mode, one empty lattice cell lies between neighboring contacts; in `adjacent` mode, contacts occupy neighboring cells.

`--inter-cluster-traces` optionally enables a randomized number of accent-colored traces between components in different clusters. The generator may produce no such traces for a given seed or layout.

`--decorative-trace-count` requests best-effort decorative base-color bundles that run alongside nearby power-feed or inter-cluster traces and end at hollow terminal pads. Each starts at a cluster leaf component, finds the nearest trace within two grid steps, steps onto a one-cell-offset copy, then follows that route. Decorative traces are generated after all other routes, and previously placed decorative traces can serve as sources for additional parallel runs. The default length range is 4–10 grid steps, with up to 3 bends; the line count is randomized up to `--max-parallel`. Paths blocked by components, existing power/inter-cluster/decorative routes, or the canvas boundary are skipped. Use `--decorative-trace-min-length` and `--decorative-trace-max-length` to configure the inclusive length range in grid steps, and `--decorative-trace-max-bends` to cap the number of bends. If no power-feed or inter-cluster routes exist, no decorative traces can be placed.

`--component-count` controls the number of ordinary components distributed among clusters. It excludes power-source row contacts. `--cluster-count` determines the number of clusters. `--min-components-per-cluster` sets the minimum number of ordinary components in every cluster; the default of `1` permits singleton clusters. `--min-power-sources-per-cluster` and `--max-power-sources-per-cluster` set the inclusive range of active power feeds per cluster. Both default to `1`; a minimum of `0` permits unpowered clusters, and a maximum of `6` is currently supported.

When `--constrain-components-to-power-source-span` is enabled, every ordinary component and every signal/power route stays horizontally between the leftmost and rightmost active power-source contacts. The option is disabled by default. Narrow source spans may leave insufficient room for the requested component count, in which case generation returns an error rather than placing components outside the requested bounds.

Power-source count flags describe the number of physical contact components on each edge, not the number that will be active. Active contacts are assigned to clusters according to the configured minimum and maximum feeds per cluster; multiple feeds within a cluster are routed to different components before destinations are reused. In `separated` mode, neighboring physical contacts are placed two lattice cells apart. In `adjacent` mode, they occupy neighboring lattice cells.

The base color is used for ordinary components, all source-contact outlines (including unused contacts), and signal traces. When either cluster-radius bound is set, every cluster component is randomized within the effective range; both bounds set to zero preserve the existing sizing behavior. All power-source contacts retain the fixed component radius. The optional background grid uses the grid color, which defaults to the base color unless --grid-color is set. The accent color is used for power feeds and their connected power-entry cores at source contacts and selected destination components, plus optional inter-cluster traces. The background hexagonal field is disabled by default; enable it with `--show-background-grid`. Base and accent neon glow are independently disabled by default. Use `--base-glow` and `--accent-glow` to enable them separately; each has its own blur-radius and opacity settings. Glow does not affect the background grid.

The generator uses randomized placement and routing. It first makes up to `--route-attempts` complete mandatory power-feed routing passes for each placement, and it tries up to `--generation-attempts` complete board generations if randomized placement/routing is exhausted. The latter defaults to 4 total attempts, including the original seed. Fallback seeds are derived deterministically from the first seed, so supplying an integer `--seed` keeps the entire retry sequence reproducible for the same generator version and options. Static validation and geometry errors are not retried. Without `--seed`, each run selects a fresh master seed.

```sh
./hexgrid pcb --seed 1234 --output repeatable.svg
```

Use `--seed random` to explicitly request a new random result.

### Command-line options

Run `./hexgrid pcb --help` for the complete flag list and defaults reported by the program. Unless noted otherwise, dimensions and distances are in inches.

#### Output and canvas

| Flag | Default | Description |
| --- | ---: | --- |
| `-o, --output` | `pcb.svg` | SVG file to write. |
| `-W, --width` | `10` | Canvas width. |
| `-H, --height` | `8` | Canvas height. |
| `--base-color` | `#396CF8` | Color for ordinary components and signal traces. |
| `--accent-color` | `#FF6A00` | Color for power feeds, connected power-entry cores, and optional inter-cluster traces. |
| `--background` | `none` | Canvas fill. Use `none` or `transparent` for no fill. |
| `--base-glow` | `false` | Enable a soft neon bloom on base-color components and signal traces. |
| `--base-glow-blur-radius` | `0.05` | Base-color glow Gaussian blur standard deviation, in inches. |
| `--base-glow-opacity` | `0.55` | Base-color glow opacity, from `0` to `1`. |
| `--accent-glow` | `false` | Enable a soft neon bloom on accent-color power and inter-cluster traces. |
| `--accent-glow-blur-radius` | `0.05` | Accent-color glow Gaussian blur standard deviation, in inches. |
| `--accent-glow-opacity` | `0.55` | Accent-color glow opacity, from `0` to `1`. |

#### Components and clusters

| Flag | Default | Description |
| --- | ---: | --- |
| `--component-count` | `38` | Number of ordinary components distributed among clusters, excluding power contacts. |
| `--cluster-count` | `6` | Number of component clusters. |
| `--min-components-per-cluster` | `1` | Minimum number of ordinary components in each cluster. |
| `--min-power-sources-per-cluster` | `1` | Minimum active power feeds per cluster; 0 permits unpowered clusters. |
| `--max-power-sources-per-cluster` | `1` | Maximum active power feeds per cluster; values up to 6 are supported. |
| `--constrain-components-to-power-source-span` | `false` | Restrict components and all routes to the horizontal span between the leftmost and rightmost active power contacts. |
| `--constrain-layout-to-power-source-trapezoid` | `false` | Restrict components and all routes to the trapezoid connecting the left/right extents of the top and bottom source rows. Requires both rows. |
| `--pitch` | `0.50` | Center-to-center spacing of neighboring grid positions. |
| `--component-radius` | `0.26` | Base cluster-component circumradius and fallback for either unset cluster-radius bound. |
| `--power-source-component-radius` | `0.26` | Fixed circumradius for physical power-source contacts. |
| `--component-min-radius` | `0` | Minimum randomized cluster-component circumradius; zero falls back to `--component-radius`. |
| `--component-max-radius` | `0` | Maximum randomized cluster-component circumradius; zero falls back to `--component-radius`; both zero preserve legacy sizing. |
| `--component-stroke-width` | `0.012` | Component outline width. |
| `--component-middle-hexagon-scale` | `0.60` | Middle component hexagon size relative to the outer radius. |
| `--component-inner-hexagon-scale` | `0.34` | Inner component hexagon size relative to the outer radius. |

The inner and middle scales must satisfy `0 < inner < middle < 1`. Setting either radius bound randomizes every cluster component; an unset bound falls back to `--component-radius`. When both bounds are zero, the existing full-size center and randomized outer-component sizes are preserved. Power-source contacts use `--power-source-component-radius`, which defaults to 0.26 inches. If you set it to 0, the generator uses `--component-radius`. Pitch validation and source-contact checks use the actual pointy-top hexagon outlines to prevent overlap. The minimum cluster size must be at least one, and `component-count` must be large enough to satisfy the requested minimum across all clusters.

#### Traces and terminal pads

| Flag | Default | Description |
| --- | ---: | --- |
| `--connections` | `18` | Target number of additional intra-cluster signal connections beyond mandatory spanning-tree connections. |
| `--decorative-trace-count` | `0` | Best-effort count of decorative traces; zero disables them. |
| `--decorative-trace-min-length` | `4` | Minimum decorative trace length in grid steps. |
| `--decorative-trace-max-length` | `10` | Maximum decorative trace length in grid steps. |
| `--decorative-trace-max-bends` | `3` | Maximum number of direction changes per decorative trace. |
| `--inter-cluster-traces` | `false` | Enable optional randomized accent-colored traces between clusters. |
| `--max-parallel` | `3` | Maximum requested tracks in a bundle; bundles automatically use fewer when an endpoint component or core is too small. |
| `--trace-stroke-width` | `0.009` | Width of each signal trace. |
| `--trace-spacing` | `0.032` | Perpendicular centerline spacing between parallel traces. |
| `--node-radius` | `0.014` | Radius of hollow terminal pads. |
| `--route-attempts` | `12` | Complete randomized power-feed routing passes per component placement. |
| `--generation-attempts` | `4` | Complete board-generation attempts using deterministic fallback seeds; includes the initial seed and accepts values from 1 to 20. |

Power-feed line counts are randomized up to the capacity of both the fixed source core and selected destination core, capped by `--max-parallel`. Smaller components that cannot fit one track are skipped as destinations; larger viable components are preferred. A three-track request can therefore fall back to two or one without requiring a separate option change. The requested decorative-trace count is best-effort. Traces start at cluster leaf components near a power-feed, inter-cluster, or earlier decorative route, then run parallel to it at a one-cell offset and end at hollow pads in empty cells. Earlier decorative traces can become sources for later ones. Their line count is randomized up to `--max-parallel`; the default length range is 4–10 grid steps and the default maximum is 3 bends. The requested connection count is a target; the generator's routing constraints may prevent every candidate connection from being placed. The connection count must be nonnegative. `--route-attempts` controls complete randomized passes over mandatory power feeds for one placement. `--generation-attempts` controls how many different deterministic seeds may be tried for the entire board when placement/routing exhausts its internal search; `1` disables seed fallback.

#### Background grid

| Flag | Default | Description |
| --- | ---: | --- |
| `--show-background-grid` | `false` | Draw the background hexagonal field. |
| `--omit-partial-grid-hexagons` | `false` | Omit background hexagons whose stroked outlines would be clipped by the canvas edge. |
| `--grid-radius` | `0.26` | Circumradius of background grid hexagons. |
| `--grid-stroke-width` | `0.0035` | Background hexagon outline width; zero disables the outlines. |

`--omit-partial-grid-hexagons` affects only the background grid. Component placement and routing already avoid edge cells.

#### Power-source rows

| Flag | Default | Description |
| --- | ---: | --- |
| `--top-power-source-count` | `10` | Number of physical power contacts along the top edge. |
| `--bottom-power-source-count` | `10` | Number of physical power contacts along the bottom edge. |
| `--power-source-spacing` | `separated` | `separated` places physical contacts two lattice cells apart; `adjacent` places them in neighboring cells. |
| `--power-source-style` | `single` | Base-layer style for all contacts: `single` or concentric `double` hexagons. |
| `--connector-inset` | `0.25` | Requested gap between each enabled source row and its nearest canvas edge. |

The two row counts may individually be zero. Their sum must be at least `cluster-count × min-power-sources-per-cluster`; contacts beyond the selected number remain visible but unused. When the minimum is zero, no physical power contacts are required even when the maximum is nonzero. Each enabled row must fit on its corresponding canvas edge. In separated mode, each physical contact occupies every other lattice position.

#### Randomness and help

| Flag | Default | Description |
| --- | ---: | --- |
| `--seed` | `random` | Integer seed for reproducible output, or `random` for a fresh pattern. |
| `-h, --help` | `false` | Print this help. |

### Troubleshooting

**The command rejects the options.** The generator validates dimensions, source-row capacity for the minimum feed count, cluster minimums, and geometric relationships before rendering. Check that the configured contact count is at least `cluster-count × min-power-sources-per-cluster`, and run `--help` to verify flag names and defaults.

**Generation cannot fit the components inside the power-source span or trapezoid.** Disable the relevant constraint, increase the canvas width or source-row counts, or reduce the component count/cluster sizes. The trapezoid option also requires both power-source rows.

**Fewer additional signal traces appear than requested.** `--connections` is a target, not a guarantee. Routing candidates can be rejected when they cannot satisfy the geometry and collision constraints. Try increasing the canvas size or reducing the connection target.

**The background grid is not visible.** The grid is off by default. Enable it with `--show-background-grid`; `--grid-stroke-width` must also be greater than zero for visible outlines.

**Repeated runs produce different boards.** Supply the same integer `--seed` and the same options to reproduce a layout.

## `hexgrid district`

`hexgrid district` generates artwork that resembles a city map with [`generators/district`](../../generators/district/README.md) and writes it as an SVG file. The generator divides the canvas into districts, draws the borders between districts as accent-colored bundles of traces, and fills each district with buildings and streets in a grid, hub, industrial, or park style. The `serve` subcommand also offers a [web interface](#district-interface) for this generator.

The default output filename is `district.svg`. The default canvas is 10 inches wide by 8 inches high, and all dimension flags are expressed in inches.

### Examples

Generate a neon map on a dark background:

```sh
./hexgrid district \
  --background '#0b0b16' \
  --base-color '#2bd9e6' \
  --accent-color '#ff3fb4' \
  --accent-glow \
  --seed 42 \
  -o neon-district.svg
```

Generate a dense downtown with many small grid districts and triple-line borders:

```sh
./hexgrid district \
  --district-count 16 \
  --border-lines 3 \
  --grid-weight 6 --hub-weight 2 --industrial-weight 0 --park-weight 0 \
  --seed 7 \
  -o downtown.svg
```

### Command-line options

Run `./hexgrid district --help` for the complete flag list and the defaults that the program reports. The [package README](../../generators/district/README.md#options) explains each option in more detail.

| Flag | Default | Description |
| --- | ---: | --- |
| `-o, --output` | `district.svg` | SVG file to write. |
| `-W, --width`, `-H, --height` | `10`, `8` | Canvas size. |
| `--orientation` | `pointy` | Hexagon orientation, either `pointy` or `flat`. |
| `--base-color`, `--accent-color` | `#396CF8`, `#E0399A` | Colors of the districts' contents and of the borders. |
| `--grid-color`, `--background` | empty, `none` | Background grid color and canvas fill. An empty grid color uses `--base-color`. |
| `--base-glow`, `--accent-glow` | `false` | Neon glow on the districts' contents and on the borders. |
| `--base-glow-blur-radius`, `--base-glow-opacity` | `0.03`, `0.55` | Settings of the base glow. |
| `--accent-glow-blur-radius`, `--accent-glow-opacity` | `0.05`, `0.6` | Settings of the accent glow. |
| `--district-count` | `9` | Number of districts. |
| `--border-lines` | `2` | Number of parallel traces in each border, from 1 to 3. |
| `--border-step` | `3` | Shortest distance in lattice steps between two turns of a border, from 1 to 4. |
| `--grid-weight`, `--hub-weight`, `--industrial-weight`, `--park-weight` | `4`, `2`, `2`, `1` | Relative probabilities of the district styles. |
| `--building-density` | `0.55` | Probability that a free position in a grid district holds a building. |
| `--min-street-spacing`, `--max-street-spacing` | `2`, `4` | Range of the street spacing in grid districts, from 2 to 8 steps. |
| `--pitch` | `0.22` | Distance between neighboring lattice positions. The component sizes scale with it. |
| `--component-stroke-width` | `0.008` | Component outline width. |
| `--component-middle-hexagon-scale`, `--component-inner-hexagon-scale` | `0.6`, `0.34` | Sizes of the inner outlines, relative to the outer radius. |
| `--trace-stroke-width`, `--trace-spacing` | `0.007`, `0.026` | Trace width and the distance between parallel traces. |
| `--node-radius` | `0.012` | Radius of the terminal pads at dead ends. |
| `--show-background-grid`, `--grid-stroke-width` | `false`, `0.003` | Background hexagon grid. |
| `--seed` | `random` | Integer seed for reproducible output, or `random` for a new map on each run. |

## `hexgrid truchet`

`hexgrid truchet` generates hexagonal Truchet-tile artwork with [`generators/truchet`](../../generators/truchet/README.md) and writes it as an SVG file. The generator covers the canvas with hexagonal tiles, and each tile joins the midpoints of its sides in pairs, so that the traces of neighboring tiles combine into long, non-crossing curves and closed loops. The [examples](../../generators/truchet/examples/README.md) show the range of patterns that the options produce. The `serve` subcommand also offers a [web interface](#truchet-interface) for this generator.

The default output filename is `truchet.svg`. The default canvas is 10 inches wide by 8 inches high, and all dimension flags are expressed in inches.

### Examples

Generate a glowing pattern on a dark background:

```sh
./hexgrid truchet \
  --background '#0b0b16' \
  --accent-glow \
  --seed 42 \
  -o glowing-truchet.svg
```

Generate long ribbons of parallel traces:

```sh
./hexgrid truchet \
  --straight-probability 0.8 \
  --min-lines 2 --max-lines 3 \
  --seed 7 \
  -o ribbons.svg
```

### Command-line options

Run `./hexgrid truchet --help` for the complete flag list and the defaults that the program reports. The [package README](../../generators/truchet/README.md#options) explains each option in more detail. All probabilities range from 0 to 1.

| Flag | Default | Description |
| --- | ---: | --- |
| `-o, --output` | `truchet.svg` | SVG file to write. |
| `-W, --width`, `-H, --height` | `10`, `8` | Canvas size. |
| `--orientation` | `pointy` | Hexagon orientation, either `pointy` or `flat`. |
| `--base-color`, `--accent-color` | `#20C4B0`, `#F2A541` | Colors of most curves and of the highlighted loops. |
| `--grid-color`, `--background` | empty, `none` | Background grid color and canvas fill. An empty grid color uses `--base-color`. |
| `--base-glow`, `--accent-glow` | `false` | Neon glow on the base layer and on the accent loops. |
| `--base-glow-blur-radius`, `--base-glow-opacity` | `0.03`, `0.55` | Settings of the base glow. |
| `--accent-glow-blur-radius`, `--accent-glow-opacity` | `0.05`, `0.6` | Settings of the accent glow. |
| `--straight-probability` | `0.3` | Probability that a tile has a straight line through its center. |
| `--outer-arc-probability` | `0.35` | Probability that an arc follows the tile's edge instead of curving around its center. |
| `--empty-tile-probability` | `0.04` | Probability that a tile has no arcs. |
| `--min-lines`, `--max-lines` | `1`, `3` | Range of the number of parallel traces in a curve, from 1 to 3. |
| `--accent-loop-probability` | `0.25` | Probability that a closed loop uses the accent color. |
| `--via-probability` | `0.04` | Probability that a position on a curve holds a small component. |
| `--center-probability` | `0.6` | Probability that a free tile center holds a component. |
| `--pitch` | `0.16` | Distance between neighboring lattice positions. Tile centers are four pitches apart, and the component sizes scale with the pitch. |
| `--component-stroke-width` | `0.007` | Component outline width. |
| `--component-middle-hexagon-scale`, `--component-inner-hexagon-scale` | `0.6`, `0.34` | Sizes of the inner outlines, relative to the outer radius. |
| `--trace-stroke-width`, `--trace-spacing` | `0.006`, `0.02` | Trace width and the distance between parallel traces. |
| `--node-radius` | `0.009` | Radius of the terminal pads where curves end. |
| `--show-background-grid`, `--grid-stroke-width` | `false`, `0.003` | Background hexagon grid. |
| `--seed` | `random` | Integer seed for reproducible output, or `random` for a new pattern on each run. |

## `hexgrid drainage`

`hexgrid drainage` generates a drainage network with [`generators/drainage`](../../generators/drainage/README.md) and writes it as an SVG file. The generator builds a random terrain, lets every part of the canvas drain to a few outlets on the canvas edge, and draws the channels that collect the most flow. Each channel's number of parallel traces follows its Strahler stream order, so small tributaries merge into thicker trunks, and the main stem of each large basin uses the accent color. The [examples](../../generators/drainage/examples/README.md) show the range of networks that the options produce. The `serve` subcommand also offers a [web interface](#drainage-interface) for this generator.

The default output filename is `drainage.svg`. The default canvas is 10 inches wide by 8 inches high, and all dimension flags are expressed in inches.

### Examples

Generate a glowing network on a dark background:

```sh
./hexgrid drainage \
  --background '#0b0b16' \
  --accent-glow \
  --seed 42 \
  -o glowing-drainage.svg
```

Drain the whole canvas to four outlets on the bottom edge, and draw denser, more winding channels:

```sh
./hexgrid drainage \
  --outlet-edge bottom --outlet-count 4 \
  --channel-threshold 2 --roughness 0.8 \
  --seed 7 \
  -o coast.svg
```

### Command-line options

Run `./hexgrid drainage --help` for the complete flag list and the defaults that the program reports. The [package README](../../generators/drainage/README.md#options) explains each option in more detail.

| Flag | Default | Description |
| --- | ---: | --- |
| `-o, --output` | `drainage.svg` | SVG file to write. |
| `-W, --width`, `-H, --height` | `10`, `8` | Canvas size. |
| `--orientation` | `pointy` | Hexagon orientation, either `pointy` or `flat`. |
| `--base-color`, `--accent-color` | `#4C9BE8`, `#E8E04C` | Colors of most channels and of the main stems. |
| `--grid-color`, `--background` | empty, `none` | Background grid color and canvas fill. An empty grid color uses `--base-color`. |
| `--base-glow`, `--accent-glow` | `false` | Neon glow on the base layer and on the main stems. |
| `--base-glow-blur-radius`, `--base-glow-opacity` | `0.03`, `0.55` | Settings of the base glow. |
| `--accent-glow-blur-radius`, `--accent-glow-opacity` | `0.05`, `0.6` | Settings of the accent glow. |
| `--outlet-count` | `3` | Number of outlets on the canvas edge, from 1 to 12. |
| `--outlet-edge` | `any` | Canvas edge that holds the outlets: `any`, `top`, `bottom`, `left`, or `right`. |
| `--channel-step` | `2` | Number of lattice steps between two places where a channel can turn or branch, from 1 to 4. |
| `--channel-threshold` | `4` | Number of drainage cells that must drain through a cell before it holds a channel, from 1 to 1000. |
| `--roughness` | `0.5` | Weight of the random noise in the terrain, from 0 to 1. Rough terrain makes the channels wind more. |
| `--max-lines` | `3` | Number of parallel traces in the channels of the highest stream order, from 1 to 3. |
| `--accent-rivers` | `3` | Number of basins, largest first, whose main stem uses the accent color, from 0 to 12. |
| `--pitch` | `0.16` | Distance between neighboring lattice positions. The component sizes scale with the pitch. |
| `--component-stroke-width` | `0.007` | Component outline width. |
| `--component-middle-hexagon-scale`, `--component-inner-hexagon-scale` | `0.6`, `0.34` | Sizes of the inner outlines, relative to the outer radius. |
| `--trace-stroke-width`, `--trace-spacing` | `0.006`, `0.02` | Trace width and the distance between parallel traces. |
| `--node-radius` | `0.009` | Radius of the terminal pads at the channel sources. |
| `--show-background-grid`, `--grid-stroke-width` | `false`, `0.003` | Background hexagon grid. |
| `--seed` | `random` | Integer seed for reproducible output, or `random` for a new network on each run. |

## `hexgrid dendrite`

`hexgrid dendrite` grows branching trees with [`generators/dendrite`](../../generators/dendrite/README.md) and writes them as an SVG file. The generator grows one tree from each root, either by diffusion-limited aggregation, which gives lightning and coral shapes, or by space colonization, which gives roots and neural arbors. Each branch's number of parallel traces follows its Strahler order, so twigs merge into thicker limbs on the way to the root, and the main branch of each large tree uses the accent color. The [examples](../../generators/dendrite/examples/README.md) show the range of trees that the options produce. The `serve` subcommand also offers a [web interface](#dendrite-interface) for this generator.

The default output filename is `dendrite.svg`. The default canvas is 10 inches wide by 8 inches high, and all dimension flags are expressed in inches.

### Examples

Grow a glowing bolt of lightning down from the top edge:

```sh
./hexgrid dendrite \
  --background '#0b0b16' \
  --root-placement top \
  --accent-glow \
  --seed 3 \
  -o lightning.svg
```

Grow three root systems up from the bottom edge by space colonization:

```sh
./hexgrid dendrite \
  --growth colonization --density 0.1 \
  --root-count 3 --root-placement bottom --accent-trees 3 \
  --seed 6 \
  -o roots.svg
```

### Command-line options

Run `./hexgrid dendrite --help` for the complete flag list and the defaults that the program reports. The [package README](../../generators/dendrite/README.md#options) explains each option in more detail.

| Flag | Default | Description |
| --- | ---: | --- |
| `-o, --output` | `dendrite.svg` | SVG file to write. |
| `-W, --width`, `-H, --height` | `10`, `8` | Canvas size. |
| `--orientation` | `pointy` | Hexagon orientation, either `pointy` or `flat`. |
| `--base-color`, `--accent-color` | `#A66CFF`, `#7DF9FF` | Colors of most branches and of the main branches. |
| `--grid-color`, `--background` | empty, `none` | Background grid color and canvas fill. An empty grid color uses `--base-color`. |
| `--base-glow`, `--accent-glow` | `false` | Neon glow on the base layer and on the main branches. |
| `--base-glow-blur-radius`, `--base-glow-opacity` | `0.03`, `0.55` | Settings of the base glow. |
| `--accent-glow-blur-radius`, `--accent-glow-opacity` | `0.05`, `0.6` | Settings of the accent glow. |
| `--growth` | `aggregation` | Growth algorithm, either `aggregation` (diffusion-limited aggregation) or `colonization` (space colonization). |
| `--root-count` | `1` | Number of roots, from 1 to 12. One tree grows from each root. |
| `--root-placement` | `center` | Cells that can hold a root: `center`, `scattered`, `edge`, `top`, `bottom`, `left`, or `right`. |
| `--growth-step` | `1` | Number of lattice steps between two places where a branch can turn or fork, from 1 to 4. |
| `--density` | `0.3` | Fraction of the growth cells that the trees fill with aggregation, or the probability that a growth cell holds an attractor with colonization. |
| `--stickiness` | `1` | Probability that a random walker sticks to a tree that it touches, from 0.01 to 1. Only aggregation uses it. |
| `--reach` | `5` | Distance in growth cells at which an attractor pulls on a branch, from 2 to 16. Only colonization uses it. |
| `--branch-threshold` | `4` | Number of cells that a cell and the branches beyond it must hold before the generator draws the cell, from 1 to 1000. |
| `--max-lines` | `3` | Number of parallel traces in the branches of the highest Strahler order, from 1 to 3. |
| `--accent-trees` | `1` | Number of trees, largest first, whose main branch uses the accent color, from 0 to 12. |
| `--pitch` | `0.16` | Distance between neighboring lattice positions. The component sizes scale with the pitch. |
| `--component-stroke-width` | `0.007` | Component outline width. |
| `--component-middle-hexagon-scale`, `--component-inner-hexagon-scale` | `0.6`, `0.34` | Sizes of the inner outlines, relative to the outer radius. |
| `--trace-stroke-width`, `--trace-spacing` | `0.006`, `0.02` | Trace width and the distance between parallel traces. |
| `--node-radius` | `0.009` | Radius of the terminal pads at the branch tips. |
| `--show-background-grid`, `--grid-stroke-width` | `false`, `0.003` | Background hexagon grid. |
| `--seed` | `random` | Integer seed for reproducible output, or `random` for new trees on each run. |

## `hexgrid vault`

`hexgrid vault` generates a map of data vaults with [`generators/vault`](../../generators/vault/README.md) and writes it as an SVG file. Each vault is a core inside concentric hexagonal walls, and gates in the walls connect a maze of corridors in the bands between the walls. An intrusion route in the accent color runs from an access port on the canvas edge, through the gates and the maze, to a core, and trunk lines connect several vaults. The [examples](../../generators/vault/examples/README.md) show the range of maps that the options produce. The `serve` subcommand also offers a [web interface](#vault-interface) for this generator.

The default output filename is `vault.svg`. The default canvas is 10 inches wide by 8 inches high, and all dimension flags are expressed in inches.

### Examples

Generate one glowing vault on a dark background:

```sh
./hexgrid vault \
  --background '#0b0b16' \
  --accent-glow \
  --seed 42 \
  -o vault.svg
```

Generate four vaults that trunk lines connect, without an intrusion route:

```sh
./hexgrid vault \
  --vault-count 4 --walls 3 \
  --intrusion-route=false \
  --seed 7 \
  -o vault-network.svg
```

### Command-line options

Run `./hexgrid vault --help` for the complete flag list and the defaults that the program reports. The [package README](../../generators/vault/README.md#options) explains each option in more detail. To turn off a Boolean flag whose default is `true`, pass it with `=false`, for example `--trunks=false`.

| Flag | Default | Description |
| --- | ---: | --- |
| `-o, --output` | `vault.svg` | SVG file to write. |
| `-W, --width`, `-H, --height` | `10`, `8` | Canvas size. |
| `--orientation` | `pointy` | Hexagon orientation, either `pointy` or `flat`. |
| `--base-color`, `--accent-color` | `#3DDC97`, `#FF2E63` | Colors of the walls, corridors, and trunk lines, and of the intrusion route. |
| `--grid-color`, `--background` | empty, `none` | Background grid color and canvas fill. An empty grid color uses `--base-color`. |
| `--base-glow`, `--accent-glow` | `false` | Neon glow on the base layer and on the intrusion route. |
| `--base-glow-blur-radius`, `--base-glow-opacity` | `0.03`, `0.55` | Settings of the base glow. |
| `--accent-glow-blur-radius`, `--accent-glow-opacity` | `0.05`, `0.7` | Settings of the accent glow. |
| `--vault-count` | `1` | Number of vaults, from 1 to 8. The generator places fewer if the canvas has no room for more. |
| `--walls` | `4` | Number of concentric walls around each core, from 1 to 8. |
| `--gates-per-wall` | `2` | Number of gates in each wall, from 1 to 4. |
| `--wall-lines` | `3` | Number of parallel traces in each wall, from 1 to 3. |
| `--corridor-step` | `2` | Number of lattice steps between two places where a corridor can turn or branch, from 1 to 4. |
| `--straightness` | `0.6` | Probability that the maze continues a corridor straight ahead, from 0 to 1. |
| `--intrusion-route` | `true` | Draw the intrusion route from the canvas edge to a core. |
| `--trunks` | `true` | Connect the vaults with trunk lines. |
| `--trunk-lines` | `2` | Number of parallel traces in each trunk line, from 1 to 3. |
| `--pitch` | `0.16` | Distance between neighboring lattice positions. The component sizes scale with the pitch. |
| `--component-stroke-width` | `0.007` | Component outline width. |
| `--component-middle-hexagon-scale`, `--component-inner-hexagon-scale` | `0.6`, `0.34` | Sizes of the inner outlines, relative to the outer radius. |
| `--trace-stroke-width`, `--trace-spacing` | `0.006`, `0.02` | Trace width and the distance between parallel traces. |
| `--node-radius` | `0.009` | Radius of the terminal pads at the dead ends of the corridors. |
| `--show-background-grid`, `--grid-stroke-width` | `false`, `0.003` | Background hexagon grid. |
| `--seed` | `random` | Integer seed for reproducible output, or `random` for a new map on each run. |

## `hexgrid sigil`

`hexgrid sigil` generates a symmetric, emblem-like design with [`generators/sigil`](../../generators/sigil/README.md) and writes it as an SVG file. The generator places hexagonal components of several sizes around a central component and connects them with trace bundles. Every component and trace is repeated by the rotations and mirror images of a symmetry group, so the design reads as a seal, a snowflake, or a mask that suits a patch. The [examples](../../generators/sigil/examples/README.md) show the range of designs that the options produce. The `serve` subcommand also offers a [web interface](#sigil-interface) for this generator.

The default output filename is `sigil.svg`. The default canvas is 10 inches square, and all dimension flags are expressed in inches. The component radii are multiples of the pitch.

### Examples

Generate a glowing snowflake on a dark background:

```sh
./hexgrid sigil \
  --background '#0b0b16' \
  --accent-glow \
  --seed 42 \
  -o sigil.svg
```

Generate a damaged snowflake with three glowing breach routes:

```sh
./hexgrid sigil \
  --corruption 0.12 --breaches 3 \
  --background '#0b0b16' --breach-glow \
  --seed 4 \
  -o breached.svg
```

Generate a dense design that is symmetric only from left to right:

```sh
./hexgrid sigil \
  --symmetry mirror \
  --component-groups 16 --extra-connections 4 \
  --seed 7 \
  -o mask.svg
```

### Command-line options

Run `./hexgrid sigil --help` for the complete flag list and the defaults that the program reports. The [package README](../../generators/sigil/README.md#options) explains each option in more detail. To turn off a Boolean flag whose default is `true`, pass it with `=false`, for example `--accent-center=false`.

| Flag | Default | Description |
| --- | ---: | --- |
| `-o, --output` | `sigil.svg` | SVG file to write. |
| `-W, --width`, `-H, --height` | `10`, `10` | Canvas size. The sigil fits inside a circle whose diameter is the smaller of the two, less two pitches. |
| `--orientation` | `pointy` | Hexagon orientation, either `pointy` or `flat`. |
| `--base-color`, `--accent-color` | `#F2C14E`, `#B15EFF` | Colors of most traces and components, and of the accented traces and the center. |
| `--grid-color`, `--background` | empty, `none` | Background grid color and canvas fill. An empty grid color uses `--base-color`. |
| `--base-glow`, `--accent-glow` | `false` | Neon glow on the base layer and on the accent layer. |
| `--base-glow-blur-radius`, `--base-glow-opacity` | `0.03`, `0.55` | Settings of the base glow. |
| `--accent-glow-blur-radius`, `--accent-glow-opacity` | `0.05`, `0.7` | Settings of the accent glow. |
| `--symmetry` | `d6` | Symmetry of the design: `d6`, `d3`, `d2`, or `mirror`. |
| `--component-groups` | `8` | Number of groups of symmetric components, from 1 to 40. |
| `--center-radius` | `2.2` | Radius of the central component in pitches, from 0 to 6. Zero omits it. |
| `--min-component-radius`, `--max-component-radius` | `0.4`, `1.6` | Range of the other components' radii in pitches, from 0.3 to 4. |
| `--extra-connections` | `2` | Number of additional groups of traces that form loops, from 0 to 20. |
| `--min-lines`, `--max-lines` | `1`, `3` | Range of the number of parallel traces in a connection, from 1 to 3. |
| `--ray-probability` | `0.4` | Probability that a group of components sends rays outward. |
| `--accent-probability` | `0.25` | Probability that a group of traces between components uses the accent color. |
| `--accent-center` | `true` | Draw the central component in the accent color. |
| `--corruption` | `0` | Probability that each component other than the center is removed and that each trace between two components is cut, which breaks the symmetry. |
| `--breaches` | `0` | Number of asymmetric breach routes from the rim of the sigil to the center, from 0 to 8. |
| `--breach-color` | `#FF2E63` | Color of the breach routes and of the components on them. |
| `--breach-glow` | `false` | Neon glow on the breach routes. |
| `--breach-glow-blur-radius`, `--breach-glow-opacity` | `0.05`, `0.7` | Settings of the breach glow. |
| `--pitch` | `0.18` | Distance between neighboring lattice positions. The component sizes scale with the pitch. |
| `--component-stroke-width` | `0.008` | Component outline width. |
| `--component-middle-hexagon-scale`, `--component-inner-hexagon-scale` | `0.6`, `0.34` | Sizes of the inner outlines, relative to the outer radius. |
| `--trace-stroke-width`, `--trace-spacing` | `0.007`, `0.022` | Trace width and the distance between parallel traces. |
| `--node-radius` | `0.011` | Radius of the terminal pads at the ends of the rays. |
| `--show-background-grid`, `--grid-stroke-width` | `false`, `0.003` | Background hexagon grid. |
| `--seed` | `random` | Integer seed for reproducible output, or `random` for a new sigil on each run. |

## `hexgrid serve`

`hexgrid serve` serves a web interface for each generator. Each interface generates SVG artwork on the server, previews the result in the browser, and downloads the currently displayed SVG. Its Open in Editor button opens the displayed design in the [editor](#editor-interface) in a new tab, so that you can change it by hand while the generator page keeps its settings.

You can zoom into the preview of every page. The mouse wheel and a trackpad pinch zoom around the pointer, the + and - keys zoom in and out, and the 0 key fits the whole design in the view again. The controls in the bottom-left corner of the preview do the same and show the zoom level. Dragging with the right mouse button pans a zoomed view on every page, so the preview has no context menu. On a generator page, a drag with the left button also pans the preview, and a double-click fits it again. The pages resize the image instead of scaling it, so the SVG stays sharp at every zoom. The server also serves the [editor](#editor-interface), where you draw your own components and traces and the server renders them with the `hexgrid` library.

```sh
./hexgrid serve
```

Open http://127.0.0.1:8080 in a browser. Use `--addr` to listen on a different address:

```sh
./hexgrid serve --addr 0.0.0.0:8080
```

The landing page at `/` shows the editor's card in its header, apart from the grid of the generators' cards below it, because the editor is not a generator. The background of each card is an example of that page's output, and clicking a card opens the page. Every page has a navigation bar at the top that links to the landing page, to the generators, and to the editor, and that highlights the current page. The editor's link sits at the right end of the bar, apart from the generators. The generator pages share the markup in [`layout.html`](internal/servecmd/web/layout.html), the script in [`static/generator.js`](internal/servecmd/web/static/generator.js), and the style in [`page.html`](internal/servecmd/web/page.html), which matches the landing page. Each page's own HTML file defines only its title, its texts, its accent colors, and its settings sections, and the comment at the top of `layout.html` lists the templates that a page defines. Each page's script in [`static/`](internal/servecmd/web/static) passes the page's own settings to `createGeneratorPage`. The scripts are ES modules, and the Go templates contain no JavaScript. The server sends the data that a script needs, such as the color presets and the default request, in JSON blocks in the page.

The card images are SVG files in [`internal/servecmd/web/images/`](internal/servecmd/web/images), and the program embeds them when you build it. The [`generate.sh`](internal/servecmd/web/images/generate.sh) script in that directory regenerates them with the `hexgrid` program. Run it after a change to a generator's output, and then rebuild `hexgrid`:

```sh
cmd/hexgrid/internal/servecmd/web/images/generate.sh
```

The script does not regenerate `editor.svg`, because no generator draws it. That image is a layout that was saved from the editor. To change it, open it in the editor with Open SVG, edit it, and save it back to `editor.svg` in the same directory.

To add a generator to the landing page and the navigation bar, add an entry to `generatorPages` in [`internal/servecmd/landing.go`](internal/servecmd/landing.go) and add a command that writes `<name>.svg` to `generate.sh`.

### Routes

| Route | Purpose |
| --- | --- |
| `GET /` | The landing page, which links to every generator. |
| `GET /images/{name}` | A card image of the landing page, such as `/images/sigil.svg`. |
| `GET /static/{name}` | A page script, such as `/static/sigil.js`. |
| `GET /circuit` | The circuit generator page. |
| `GET /pcb` | The PCB generator page. |
| `GET /district` | The district map generator page. |
| `GET /truchet` | The Truchet tile generator page. |
| `GET /drainage` | The drainage network generator page. |
| `GET /dendrite` | The dendrite generator page. |
| `GET /vault` | The data vault generator page. |
| `GET /sigil` | The sigil generator page. |
| `GET /editor` | The editor. |
| `POST /api/circuit/generate` | The circuit generation API. |
| `POST /api/pcb/generate` | The PCB generation API. |
| `POST /api/district/generate` | The district map generation API. |
| `POST /api/truchet/generate` | The Truchet tile generation API. |
| `POST /api/drainage/generate` | The drainage network generation API. |
| `POST /api/dendrite/generate` | The dendrite generation API. |
| `POST /api/vault/generate` | The data vault generation API. |
| `POST /api/sigil/generate` | The sigil generation API. |
| `POST /api/editor/render` | The editor's rendering API. |
| `POST /api/editor/import` | The API that converts a generator's SVG into an editor layout. |

Each API accepts one JSON object and returns an SVG string. The server limits request bodies to 1 MiB, rejects unknown JSON fields, and applies restrictive browser security headers. A field that a request omits keeps its value from the generator's `DefaultOptions`. Each field of a generator API has the name of a field of the generator's `Options` type, such as `Width` or `BaseColor`, and the server matches the names without regard to case. A generator request also has the fields `Seed`, which holds the seed as a string, and `SeedSet`, which tells the server to use that seed instead of a random one. The circuit API takes `TrackCountWeights` as a comma-separated string, and it uses `FontColor` only if the request sets `FontColorSpecified` to true. The editor APIs take a layout or generation metadata instead of generator options, and the [Editor interface](#editor-interface) section describes them.

### PCB interface

The controls cover the PCB generator options: canvas dimensions, base/accent colors, an independent background-grid color (defaulting to the base color when unspecified), independent base-color and accent-color neon glow controls (enablement, blur radius, and opacity for each), component and cluster counts, component geometry (including independent minimum/maximum cluster-component radii and a separately configurable power-source component radius), minimum and maximum active power feeds per cluster (including zero), optional randomized inter-cluster traces, bent decorative traces (target count, inclusive minimum/maximum length, and maximum bends; parallel-line count uses the max-parallel setting), top/bottom power-source rows, contact spacing and style, the active-source span and power-source trapezoid constraints, routing dimensions, per-placement power-route attempts, complete-generation seed attempts, background grid settings, and reproducible seeds. Complete-generation retries use deterministic fallback seeds derived from the current seed and occur only after randomized placement/routing exhaustion. The page also has the [color preset menu](#color-presets).

Generation is debounced while settings change. When newer settings trigger generation, the browser aborts the previous fetch and ignores any stale response. The page saves the SVG currently displayed in the preview. A fixed seed keeps the randomized composition reproducible; the Generate new layout button changes that seed when fixed-seed mode is enabled.

### District interface

The controls cover every option of the district generator: the canvas size and hexagon orientation, the building, border, grid, and background colors, the district count, the number of border traces and the border step, the four style weights, the building density and street spacing, the pitch and the stroke and spacing dimensions, an independent glow for the buildings and for the borders, the background grid, and the seed. The page also has the [color preset menu](#color-presets).

The page shares the behavior of the PCB page. It regenerates the map after a short pause when a setting changes, and it ignores the response to any request that newer settings replace. A fixed seed keeps the same districts while you change other settings, and the Generate new map button chooses a new seed.

### Truchet interface

The controls cover every option of the Truchet generator: the canvas size and hexagon orientation, the curve, accent, grid, and background colors, the probabilities of straight lines, outer arcs, and empty tiles, the range of traces per curve, the probabilities of accent loops, vias, and tile-center components, the pitch and the stroke and spacing dimensions, an independent glow for the curves and for the accent loops, the background grid, and the seed. Like the district page, the page has the [color preset menu](#color-presets) and regenerates the pattern after a short pause when a setting changes.

### Drainage interface

The controls cover every option of the drainage generator: the canvas size and hexagon orientation, the channel, main stem, grid, and background colors, the outlet count and edge, the roughness, the channel step and threshold, the number of traces in the largest channels, the number of accented main stems, the pitch and the stroke and spacing dimensions, an independent glow for the channels and for the main stems, the background grid, and the seed. Like the district page, the page has the [color preset menu](#color-presets) and regenerates the network after a short pause when a setting changes.

### Dendrite interface

The controls cover every option of the dendrite generator: the canvas size and hexagon orientation, the branch, main branch, grid, and background colors, the growth algorithm, the root count and placement, the growth step, the density, the stickiness and the reach, the branch threshold, the number of traces in the thickest branches, the number of accented main branches, the pitch and the stroke and spacing dimensions, an independent glow for the branches and for the main branches, the background grid, and the seed. The page disables the stickiness while the growth algorithm is colonization and disables the reach while it is aggregation, because each algorithm uses only one of them. Like the district page, the page has the [color preset menu](#color-presets) and regenerates the trees after a short pause when a setting changes.

### Vault interface

The controls cover every option of the vault generator: the canvas size and hexagon orientation, the wall and corridor, intrusion route, grid, and background colors, the number of vaults, walls, and gates, the number of traces in each wall, the corridor step and straightness, the intrusion route and the trunk lines and their number of traces, the pitch and the stroke and spacing dimensions, an independent glow for the walls and corridors and for the intrusion route, the background grid, and the seed. The page disables the trunk-line trace count while the trunk lines are off. Like the district page, the page has the [color preset menu](#color-presets) and regenerates the map after a short pause when a setting changes.

### Sigil interface

The controls cover every option of the sigil generator: the canvas size and hexagon orientation, the base, accent, grid, and background colors, the symmetry, the number of component groups, the radii of the center and of the other components, the number of extra connections, the range of traces per connection, the probabilities of rays and accent traces, whether the center uses the accent color, the corruption, the number and color of the breaches, the pitch and the stroke and spacing dimensions, an independent glow for the base layer, the accent layer, and the breaches, the background grid, and the seed. The page disables the accent-center checkbox while the center radius is 0. Like the district page, the page has the [color preset menu](#color-presets) and regenerates the sigil after a short pause when a setting changes.

### Editor interface

The editor is a drawing page for the `hexgrid` scene API itself. You place components on the hexagonal grid and draw traces between them, and the server renders the drawing with `hexgrid.Render`. The page shows the rendered SVG on the canvas and draws its own marks above it, such as faint guide outlines of the cells, the item under the pointer, and the trace that you are drawing. Clear the Guides checkbox to hide the guide outlines. The guides do not appear in the saved SVG.

A toolbar below the page's header spans both the settings panel and the canvas, so it stays in view while the settings panel scrolls. Its left end holds six tools, which you can choose with the mouse or with the key in parentheses. The options of the current tool follow the tools in the same row, and the editing actions sit at the right end:

| Tool | Use |
| --- | --- |
| Select (S) | Click a component or trace to select it, and Ctrl+click (Command+click on a Mac) to add an item to the selection or remove it. The toolbar shows the options that every selected item has: the layer for any selection, the style and size if every selected item is a component, and the number of lines and the end if every selected item is a trace. An option whose value differs between the selected items is blank, and choosing a value applies it to all of them in one undo step. Only the selected traces that end at a component can stop at its border. The Delete button and the Delete key erase the whole selection. |
| Component (C) | Click a cell, or drag across cells, to place components of the chosen style (single, double, or triple outline) and size on the current layer. The size multiplies the component radius. If the current layer already has a component on the cell, the new component replaces it. |
| Trace (T) | Click a component to start a trace, and then click to add each corner. Every segment follows one of the three grid axes, so the editor moves each corner to the axis cell nearest to the pointer. Clicking a component ends the trace there. Double-click, press Enter, or click Finish to end the trace at the last corner with a terminal pad. Press Backspace to remove the last corner, and press Escape or click Cancel to discard the trace. |
| Eraser (E) | Click a component or trace, or drag across them, to erase them. If erasing a component leaves its cell without a component, the eraser also erases the traces that start or end at the cell, because the library requires every trace to start at a component. |
| Pan (H) | Drag to move a zoomed view. With any tool, you can also pan by dragging with the right or middle mouse button, or by holding the space bar and dragging. |
| Move to layer (F) | Click a component or trace to move it to the current layer. A component that moves to a cell where the current layer already has a component replaces that component. |

When the Component tool points at a cell, a solid outline in the size of the background grid's hexagons marks the cell, and a dashed outline shows the size of the component that a click places there. The component radius is a separate setting, so a component can cover several cells of a fine grid.

Each trace has a number of parallel lines. The "End at a component" choice of the trace tool decides how a trace that ends at a component looks. If you choose Pad, the trace ends in a terminal pad inside the component. If you choose Border, every line stops at the component's border. A trace that ends at an empty cell always ends in a terminal pad.

The Layers section lists the layers with the topmost layer first, and a drawing can have up to 8 layers. The tools draw on the layer that is selected in the list. Each layer has a name, a color, and an optional glow. The Add, Raise, Lower, and Delete buttons change the list. Deleting a layer erases its components and traces, together with the traces of other layers that start or end at its components. The eye button hides a layer, and the saved SVG leaves out hidden layers. The server renders the first layer as the scene's base layer and each later layer as a `hexgrid.GridOverlay`, in the order of the list. Each layer can hold its own component on a cell, so a component on a higher layer can sit on top of a component on a lower layer, as the PCB generator's power cores sit inside its power contacts. A trace attaches to a cell, not to one of the components on it, so a trace can connect components on different layers. In each layer that has no component of its own on a cell, the server adds a hidden copy of the cell's component on the highest layer, and the library clips the layer's traces at that copy's border.

The settings panel also sets the canvas size, the hexagon orientation, the background, the grid pitch and hexagon radius, the background grid, and the dimensions of the components and traces. Changing the orientation or the canvas size keeps each component on the same axial grid position.

Undo (Ctrl+Z) and Redo (Ctrl+Y or Ctrl+Shift+Z) cover every change to the drawing and to the layers. Clear erases every component and trace and keeps the settings. Reset does the opposite: it restores the default canvas and grid settings, such as the canvas size, the orientation, and the pitch, and it keeps the drawing and its layers. The settings in the settings panel are not part of the undo history, so Reset asks for confirmation first. The page saves the drawing and the settings in the browser's local storage, so the drawing survives a reload.

The page sends the whole layout to `/api/editor/render` after each change. If the library rejects a trace, for example because its lines do not fit inside a small component, the server names the trace's index in the response, and the page shows the error and outlines that trace in red. The page keeps showing the last image that rendered.

Save SVG downloads the rendered SVG. The server stores the layout in the SVG's generation metadata under the generator name `editor`, so Open SVG can load a saved SVG back into the editor.

Open SVG also opens the SVGs of the generators. Their metadata holds the generator's options and seed instead of a layout, so the page sends the metadata to `/api/editor/import`. The server applies the same resource limits as the generator's page, regenerates the scene with the generator's `GenerateScene` function, and converts the scene into a layout:

- The scene's base layer becomes the bottom layer, and each overlay becomes a layer above it, named after the overlay, such as "Power" or "Intrusion." Each layer keeps the color and glow of its source layer.
- Each layer holds the components that the same layer of the scene draws. Generators also put hidden copies of components in other layers so that those layers can connect traces to them. The import leaves those copies out, because the render endpoint adds them again.
- If no layer draws a component on a cell but a trace starts or ends there, the import puts that component in an extra layer named "Hidden anchors," which is hidden.

The Open in Editor button of a generator page uses the same import. It passes the SVG's generation metadata to the editor through the browser's local storage, and the editor imports it when it starts. The design replaces the drawing that was open in the editor, but the replaced drawing goes onto the undo history, and the notice says so.

The page shows a notice above the canvas with any warnings until you dismiss it. The import warns about two cases:

- If a different version of the generator made the SVG, the regenerated drawing can differ from the image. The import still opens it.
- The editor has no labels yet, so the import leaves out the circuit generator's labels.

### Color presets

Every generator page has a "Color preset" menu in its "Canvas and appearance" section, and the editor has one in its "Canvas" section. When you choose a preset, the page copies the preset's colors into its color inputs and regenerates the image. You can adjust each color afterward. The menu does not change any other setting.

The first preset, "Default colors," restores the generator's default colors and a transparent background. The other presets are the same on every page: Neon, Synthwave, Downtown, Sprawl, Ember, Forest, Industrial, Monochrome, and Blueprint. Each of these presets sets a dark background color.

Each preset has a base color, an accent color, a grid color, and a background color. The following table shows which input on each page receives the base, accent, and grid colors:

| Page | Base color | Accent color | Grid color |
| --- | --- | --- | --- |
| Circuit | Stroke color | Font color | Grid color |
| PCB | Base color | Power color | Grid color |
| District | Building color | Border color | Grid color |
| Truchet | Curve color | Accent loop color | Grid color |
| Drainage | Channel color | Main stem color | Grid color |
| Dendrite | Branch color | Main branch color | Grid color |
| Vault | Wall and corridor color | Intrusion route color | Grid color |
| Sigil | Base color | Accent color | Grid color |
| Editor | Color of the bottom layer | Color of the second layer from the bottom | Grid color |

The circuit page uses the font color only if you select "Use a custom font color." Otherwise, the labels use the stroke color.

The shared presets are defined in `sharedColorPresets` in [`internal/servecmd/presets.go`](internal/servecmd/presets.go). If you add or change an entry there, the menu of every page changes. Each page builds its "Default colors" preset from its generator's `DefaultOptions`.

### Limits

The server rejects a request with status `400` if the canvas is wider or taller than 100 inches, if a component, cluster, connection, parallel-track, route-step, route-attempt, power-source, or district count exceeds the server's limit, if an editor layout has more than 8 layers, 10,000 components, or 10,000 traces, a trace with more than 8 lines, or a component larger than 10 times the component radius, or if the canvas would hold more than about 250,000 lattice cells at the requested pitch. It also rejects a request if building the lattice would require examining more than 4,000,000 positions, which can happen on a long, narrow canvas.

The server runs at most one generation per CPU at a time across all generators, and each request has 30 seconds to wait for its turn and generate. The server returns status `503` if the request ends while it waits, and status `504` if generation takes too long.
