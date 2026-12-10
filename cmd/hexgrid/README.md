# hexgrid command

`hexgrid` generates the artwork of the [`generators/circuit`](../../generators/circuit/README.md) and [`generators/pcb`](../../generators/pcb/README.md) packages. It has three subcommands:

| Subcommand | Description |
| --- | --- |
| `hexgrid circuit` | Writes a circuit-board motif as an SVG file. |
| `hexgrid pcb` | Writes a PCB-inspired layout as an SVG file. |
| `hexgrid serve` | Serves a web interface for each generator. |

## Build and run

From the repository root:

```sh
go build -o hexgrid ./cmd/hexgrid
./hexgrid circuit -o circuit.svg
./hexgrid pcb -o board.svg
./hexgrid serve
```

You can also run it without building a separate binary:

```sh
go run ./cmd/hexgrid circuit -o circuit.svg
```

Pass `--help` to `hexgrid` to list the subcommands, or to a subcommand to list its flags and their defaults.

## hexgrid circuit

`hexgrid circuit` creates a randomized circuit-board-inspired illustration and writes the result as an SVG file.

The default output filename is `circuit_motif.svg`. The default canvas is 10 inches wide by 8 inches high. All dimension and spacing flags are expressed in inches.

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

Run `--help` for the exact defaults printed by the executable. The following tables summarize the available flags.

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

By default, the command allows the generator to increase the routing pitch when necessary to accommodate the selected grid radius, gap, and outline width. Supplying `--routing-pitch` explicitly disables that automatic increase: the supplied value is validated as-is.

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
| `--label-distance` | `0.025` | Minimum gap between a label and its component, in inches. |
| `--font-color` | (same as `--color`) | Label text color. |
| `--label-inside-components` | `false` | Place a label inside its component if no position outside it fits. |
| `--label-words` | (built-in list) | Comma-separated words that labels use, such as `CPU,RAM,CLOCK`. |
| `--seed` | `random` | Integer seed for repeatable generation, or `random` for a fresh pattern. |
| `-h`, `--help` | `false` | Print usage and flag descriptions. |

### How to interpret the output

The image combines a regular hexagonal background grid with larger hexagonal components and routed connections. Components are placed in loose clusters rather than filling every grid cell. Connections are drawn as one or more parallel tracks, and each track normally ends in a hollow circular terminal pad.

The requested connection count is a target, not a guarantee. The generator rejects routes that cannot satisfy its geometry and collision constraints. As a result, an output can contain fewer bundles than requested without being an error.

### Troubleshooting

**Fewer connections were generated than requested.** Increase the canvas or routing pitch, reduce `--connections`, increase `--route-attempts` or `--max-route-steps`, or give components and traces more room. Some component pairs may not admit a valid route under the current constraints.

**The routing pitch is rejected.** The pitch must leave room for the background hexagons and their gap and stroke. Usually the simplest approach is to omit `--routing-pitch` and let the command adjust it automatically. An explicitly supplied pitch must satisfy the geometric constraints.

**The track-count weights are rejected.** Supply exactly `--max-parallel` comma-separated percentages whose sum is 100. For example, `--max-parallel 4 --track-count-weights 10,20,30,40`.

**Component placement fails despite enough space being available.** Increase `--generation-attempts` to let the generator retry the full layout with different, deterministic seeds. The default is four total attempts, including the initial seed; use `1` to disable fallback. Insufficient candidate capacity and invalid geometry are not retried.

**The result changes between runs.** Supply an integer `--seed`. Repeating the same seed with the same options and program version reproduces the composition, including its fallback-seed sequence.

**The grid is clipped at the canvas edges.** That is the default. Use `--omit-partial-grid-hexagons` to draw only complete background hexagons. This flag changes only the background grid; it does not change component or trace placement.

## hexgrid pcb

`hexgrid pcb` runs [`generators/pcb`](../../generators/pcb/README.md). It generates randomized PCB-inspired artwork as an SVG file. The composition uses compact component clusters, connected local signal traces, and power feeds originating from contacts along the top and/or bottom edge.

All dimensional options are expressed in inches.

![PCB example image](../../generators/pcb/example.svg)

The default output filename is `pcb.svg`.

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

The inner and middle scales must satisfy `0 < inner < middle < 1`. Setting either radius bound randomizes every cluster component; an unset bound falls back to `--component-radius`. When both bounds are zero, the existing full-size center and randomized outer-component sizes are preserved. Power-source contacts use `--power-source-component-radius`, which defaults to 0.26 inches. If you set it to `0`, the contacts use `--component-radius`. Pitch validation and source-contact checks use the actual pointy-top hexagon outlines to prevent overlap. The minimum cluster size must be at least one, and `component-count` must be large enough to satisfy the requested minimum across all clusters.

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

## hexgrid serve

`hexgrid serve` serves both web interfaces. Each page generates SVG artwork on the server, previews it in the browser, and downloads the SVG that is currently displayed.

```sh
./hexgrid serve
```

Open http://127.0.0.1:8080 in a browser. Pass `--addr` to listen on a different address:

```sh
./hexgrid serve --addr 0.0.0.0:8080
```

| Route | Purpose |
| --- | --- |
| `GET /` | A page that links to both generators. |
| `GET /circuit` | The circuit generator page. |
| `GET /pcb` | The PCB generator page. |
| `POST /api/circuit/generate` | The circuit generation API. |
| `POST /api/pcb/generate` | The PCB generation API. |

### Interface

The controls on the circuit page cover the options of the circuit generator, apart from the label word list.

The controls on the PCB page cover these options: canvas dimensions, base/accent colors, an independent background-grid color (defaulting to the base color when unspecified), independent base-color and accent-color neon glow controls (enablement, blur radius, and opacity for each), component and cluster counts, component geometry (including independent minimum/maximum cluster-component radii and a separately configurable power-source component radius), minimum and maximum active power feeds per cluster (including zero), optional randomized inter-cluster traces, bent decorative traces (target count, inclusive minimum/maximum length, and maximum bends; parallel-line count uses the max-parallel setting), top/bottom power-source rows, contact spacing and style, the active-source span and power-source trapezoid constraints, routing dimensions, per-placement power-route attempts, complete-generation seed attempts, background grid settings, and reproducible seeds. Complete-generation retries use deterministic fallback seeds derived from the current seed and occur only after randomized placement/routing exhaustion.

Generation is debounced while settings change. When newer settings trigger generation, the browser aborts the previous fetch and ignores any stale response. Each page saves the SVG currently displayed in the preview. A fixed seed keeps the randomized composition reproducible; the Generate new layout button changes that seed when fixed-seed mode is enabled.

Each API accepts one JSON object and returns the SVG as a string. A field that a request omits keeps its value from the generator's `DefaultOptions`. Request bodies are limited to 1 MiB, unknown JSON fields are rejected, and the server applies restrictive browser security headers.

### Limits

The server rejects a request with status `400` if it exceeds one of these limits:

| Limit | Value |
| --- | --- |
| Canvas width and height | 100 inches each |
| Components | 500 |
| Connections | 1000 |
| Route attempts | 1000 |
| Parallel tracks (circuit) | 12 |
| Route steps (circuit) | 1000 |
| Clusters (PCB) | 50 |
| Power-source contacts per row (PCB) | 100 |
| Estimated lattice cells at the requested pitch | 250,000 |
| Positions that building the lattice examines, which grows on a long, narrow canvas | 4,000,000 |

The server runs at most one generation per CPU at a time, and each request has 30 seconds to wait for its turn and generate. The server returns status `503` if the request ends while it waits, and status `504` if generation takes too long.

## Related documentation

- [Repository and `hexgrid` library](../../README.md)
- [`generators/circuit` package](../../generators/circuit/README.md)
- [`generators/pcb` package](../../generators/pcb/README.md)
