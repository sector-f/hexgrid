# hexgrid command

`hexgrid` is the command-line program for the generators in this repository. Each generator has a subcommand that writes one SVG file. The `serve` subcommand runs a web server that has a page for each generator, where you can change the options and see the result immediately, and an editor, where you can draw a design by hand.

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
| `hive` | Write an SVG of honeycomb clusters. |
| `contour` | Write an SVG that resembles a topographic map. |
| `landscape` | Write an SVG of a landscape in perspective, drawn as a halftone. |
| `fault` | Write an SVG of fractures that break an ordered substrate. |
| `pulse` | Write an SVG of hexagonal wavefronts that interfere. |
| `virus` | Write an SVG of a virus spreading through a computer network. |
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

## What the generators have in common

Every generator draws with the same three elements, which the [library README](../../README.md) describes in detail:

- A **component** is a hexagon that sits on one cell of a hexagonal lattice. It has one, two, or three concentric outlines, or it is a filled hexagon. Of the generators, only the hive, contour, landscape, fault, pulse, and virus generators draw filled components, and the editor can draw them too.
- A **trace** is a line that runs from cell to cell along the three axes of the lattice. Generators often draw a trace as a bundle of two or three parallel lines.
- A **terminal pad** is the small hollow circle that ends a trace when the trace does not end at a component.

Because the generators share these elements, many of their flags work the same way. This section explains those flags once, and the sections about the individual subcommands cover only what is particular to each generator.

### Canvas and units

Every length is in inches, except the circuit generator's `--label-font-size`, which is in points. The canvas is 10 inches wide and 8 inches high unless you pass `-W` and `-H`. The sigil generator's default canvas is 10 inches square, and the landscape generator's default canvas is 10 inches wide and 6 inches high. The landscape generator also measures its world in kilometers and meters, and its camera and sun angles in degrees. Each subcommand writes to the file that its options table lists as the default of `-o`.

`--pitch` sets the distance between neighboring cells of the lattice. The district, Truchet, drainage, dendrite, vault, sigil, hive, contour, landscape, fault, pulse, and virus generators scale their components with the pitch, so in those generators the pitch sets the scale of the whole design. A smaller pitch draws more, finer detail on the same canvas.

`--top-width` and `--bottom-width` narrow the top or the bottom of the design to a trapezoid, for example to fit the back panel of a jacket. Each flag sets the width of one edge in inches, and a width of 0 uses the full canvas width. The generator places everything inside the trapezoid, and the image fills only the trapezoid with the background color. Every generator has these flags.

### Colors and glow

Most generators draw in two colors. The base color draws most of the design, and the accent color highlights one feature, such as the power feeds of a PCB or the main stems of a drainage network. Each subcommand's options table says what its accent color highlights. The circuit generator draws in one color, which you set with `--color`. The landscape generator draws in four colors, one each for the land, the water, the sky, and the sun.

`--background` fills the canvas, which is transparent by default. `--grid-color` colors the background grid, and it falls back to the base color if you leave it empty. The hive, contour, and landscape generators have no `--grid-color` flag, because they never draw the background grid.

`--base-glow` and `--accent-glow` add a blurred neon halo around the base-color and accent-color parts of the design. Each glow has its own `-blur-radius` and `-opacity` flags. The landscape generator instead has `--land-glow`, `--water-glow`, `--sky-glow`, and `--sun-glow`, which share one `--glow-blur-radius` and one `--glow-opacity`. The generators never apply glow to the background grid.

### Background grid

Every generator except the circuit, hive, contour, and landscape generators can draw the cells of the lattice faintly behind the design. These generators leave the grid out unless you pass `--show-background-grid`. The circuit generator always draws its grid. The hive, contour, and landscape generators never draw it. The gaps between the hive's cells already show the lattice, the contour lines and the halftone dots of a contour map follow it, and a landscape draws a dot in every cell.

### Seeds and reproducibility

Each run picks a new random seed unless you pass `--seed`. To reproduce an image, pass an integer seed. The same seed, the same options, and the same version of the program always produce the same SVG.

The circuit and PCB generators can fail to lay out a design with a particular seed. When that happens, they start over with a new seed, up to `--generation-attempts` times in total. They derive each new seed from the seed you passed, so a seeded run stays reproducible even when it retries.

### Counts are targets

Flags that request a number of connections, traces, vaults, clusters, or impact points set a target. A generator skips any connection, trace, vault, cluster, or impact point that it cannot fit within its geometric rules, so an image can contain fewer of them than you requested. The program does not treat a shortfall as an error.

### Boolean flags

To turn off a Boolean flag whose default is `true`, pass the flag with `=false`, for example `--accent-center=false`.

## `hexgrid circuit`

`hexgrid circuit` draws a circuit board with [`generators/circuit`](../../generators/circuit/README.md). It places hexagonal components in loose clusters over a background grid and routes bundles of parallel traces between them, and each trace ends at a hollow terminal pad.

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

Narrow the bottom edge of the board to 6 inches, so the board fills a trapezoid:

```sh
./hexgrid circuit \
  --background '#141314' \
  --color '#396cf8' \
  --grid-color '#263b70' \
  --bottom-width 6 \
  --seed 42 \
  -o narrow-bottom-circuit.svg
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

### Options

#### Output and canvas

| Flag | Default | Description |
| --- | --- | --- |
| `-o`, `--output` | `circuit_motif.svg` | Destination SVG filename. |
| `-W`, `--width` | `10` | Canvas width in inches. |
| `-H`, `--height` | `8` | Canvas height in inches. |
| `--top-width`, `--bottom-width` | `0`, `0` | Widths of the top and bottom edges of the board. A width of 0 uses the full canvas width. |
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

The routing pitch must leave room for the background hexagons, the gap between them, and their outlines. If you do not pass `--routing-pitch`, the program increases the pitch as far as the grid flags require. If you do pass `--routing-pitch`, the program uses the value as given and reports an error if the value is too small, so the simplest fix for that error is to leave the flag out.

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

`--track-count-weights` must contain one percentage for each bundle size from 1 through `--max-parallel`, and the percentages must add up to 100. For example, `--max-parallel 4` requires four values, such as `10,20,30,40`.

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
| `--seed` | `random` | Integer seed for reproducible generation, or `random` for a fresh pattern. |
| `-h`, `--help` | `false` | Print usage and flag descriptions. |

### Common problems

If the image has fewer connections than you requested, give the router more room or more effort. You can enlarge the canvas, increase the routing pitch, lower `--connections`, or raise `--route-attempts` or `--max-route-steps`.

If the program reports that it cannot place the components even though the canvas has enough space, raise `--generation-attempts` so that the generator can try more seeds. The generator does not retry errors that another seed cannot fix, such as invalid geometry or a canvas that is too small to hold the requested components.

## `hexgrid pcb`

![PCB example image](../../generators/pcb/example.svg)

`hexgrid pcb` draws a printed circuit board with [`generators/pcb`](../../generators/pcb/README.md). The board has four kinds of parts, and most of the flags control one of them:

- **Clusters of components.** The generator divides `--component-count` components among `--cluster-count` compact clusters. Base-color signal traces connect every component of a cluster to the rest of that cluster, and `--connections` requests additional signal traces within clusters. Signal traces never run between clusters.
- **Power contacts.** Rows of contacts line the top and bottom edges of the board. `--top-power-source-count` and `--bottom-power-source-count` set the number of contacts in each row, and you can set either of them to zero.
- **Power feeds.** Each cluster receives between `--min-power-sources-per-cluster` and `--max-power-sources-per-cluster` power feeds. A feed is an accent-colored trace from one contact to one component of the cluster, and the generator draws an accent-colored core inside the contact and inside the component. The generator still draws the contacts that do not receive a feed, but only in the base color.
- **Optional traces.** `--inter-cluster-traces` adds a random number of accent-colored traces between clusters, and that number can be zero. `--decorative-trace-count` adds short base-color traces that run parallel to a nearby power feed, inter-cluster trace, or earlier decorative trace and end at terminal pads. Because decorative traces need another trace to follow, the generator places none on a board that has no power feeds and no inter-cluster traces.
- **Branches.** `--component-branch-count` and `--pad-branch-count` add branch traces. A branch leaves a cluster component through the same side as an inter-cluster trace or a signal trace from `--connections`, and it runs beside that trace as part of one bundle. Branches never start at power contacts. At one of the trace's bends, the branch turns a different way and runs to another component or to a terminal pad on an empty cell. A branch has the color of the trace that it splits from.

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

Power the board from the bottom edge only by setting the top row's count to zero:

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

### Options

#### Output and canvas

| Flag | Default | Description |
| --- | ---: | --- |
| `-o, --output` | `pcb.svg` | SVG file to write. |
| `-W, --width` | `10` | Canvas width. |
| `-H, --height` | `8` | Canvas height. |
| `--top-width`, `--bottom-width` | `0`, `0` | Widths of the top and bottom edges of the board. A width of 0 uses the full canvas width. |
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
| `--pitch` | `0.50` | Center-to-center spacing of neighboring grid positions. |
| `--component-radius` | `0.26` | Base cluster-component circumradius and fallback for either unset cluster-radius bound. |
| `--power-source-component-radius` | `0.26` | Fixed circumradius for physical power-source contacts. |
| `--component-min-radius` | `0` | Minimum randomized cluster-component circumradius; zero falls back to `--component-radius`. |
| `--component-max-radius` | `0` | Maximum randomized cluster-component circumradius; zero falls back to `--component-radius`; both zero preserve legacy sizing. |
| `--component-stroke-width` | `0.012` | Component outline width. |
| `--component-middle-hexagon-scale` | `0.60` | Middle component hexagon size relative to the outer radius. |
| `--component-inner-hexagon-scale` | `0.34` | Inner component hexagon size relative to the outer radius. |

By default, the first component of each cluster has the full `--component-radius`, and the generator draws the other components of the cluster somewhat smaller. If you set `--component-min-radius` or `--component-max-radius`, the generator instead picks the radius of every cluster component at random between the two bounds, and it uses `--component-radius` for a bound that you leave at zero. Power contacts always use `--power-source-component-radius`, or `--component-radius` if you set that flag to zero.

The inner and middle scales must satisfy `0 < inner < middle < 1`. The component count must be at least `--cluster-count` × `--min-components-per-cluster`.

`--constrain-components-to-power-source-span` keeps the components and all of their traces between the leftmost and rightmost contacts that receive a feed. If that area is too small to hold the requested components, the generator reports an error instead of placing components outside it. To narrow the board itself, use `--top-width` or `--bottom-width`. The contact rows must then fit inside the narrower edge, so you may need fewer contacts in that row.

#### Traces and terminal pads

| Flag | Default | Description |
| --- | ---: | --- |
| `--connections` | `18` | Target number of additional intra-cluster signal connections beyond mandatory spanning-tree connections. |
| `--decorative-trace-count` | `0` | Best-effort count of decorative traces; zero disables them. |
| `--decorative-trace-min-length` | `4` | Minimum decorative trace length in grid steps. |
| `--decorative-trace-max-length` | `10` | Maximum decorative trace length in grid steps. |
| `--decorative-trace-max-bends` | `3` | Maximum number of direction changes per decorative trace. |
| `--inter-cluster-traces` | `false` | Enable optional randomized accent-colored traces between clusters. |
| `--component-branch-count` | `0` | Best-effort count of branch traces that end at components; zero disables them. |
| `--pad-branch-count` | `0` | Best-effort count of branch traces that end at terminal pads on empty cells; zero disables them. |
| `--max-parallel` | `3` | Maximum requested tracks in a bundle; bundles automatically use fewer when an endpoint component or core is too small. |
| `--trace-stroke-width` | `0.009` | Width of each signal trace. |
| `--trace-spacing` | `0.032` | Perpendicular centerline spacing between parallel traces. |
| `--node-radius` | `0.014` | Radius of hollow terminal pads. |
| `--route-attempts` | `12` | Complete randomized power-feed routing passes per component placement. |
| `--generation-attempts` | `4` | Complete board-generation attempts using deterministic fallback seeds; includes the initial seed and accepts values from 1 to 20. |

The generator picks a random number of lines for each power feed, up to `--max-parallel`. It uses fewer lines when the core of the contact or of the destination component is too small to hold them, and it does not send a feed to a component whose core cannot hold even one line.

The generator retries at two levels. For each arrangement of the components, it makes up to `--route-attempts` passes at routing every power feed without a crossing. If no pass succeeds, it tries another arrangement. If it cannot find an arrangement that works with the current seed, it starts over with a new seed, up to `--generation-attempts` times in total.

#### Background grid

| Flag | Default | Description |
| --- | ---: | --- |
| `--show-background-grid` | `false` | Draw the background hexagonal field. |
| `--omit-partial-grid-hexagons` | `false` | Omit background hexagons whose stroked outlines would be clipped by the canvas edge. |
| `--grid-radius` | `0.26` | Circumradius of background grid hexagons. |
| `--grid-stroke-width` | `0.0035` | Background hexagon outline width; zero disables the outlines. |

#### Power-source rows

| Flag | Default | Description |
| --- | ---: | --- |
| `--top-power-source-count` | `10` | Number of physical power contacts along the top edge. |
| `--bottom-power-source-count` | `10` | Number of physical power contacts along the bottom edge. |
| `--power-source-spacing` | `separated` | `separated` places physical contacts two lattice cells apart; `adjacent` places them in neighboring cells. |
| `--power-source-style` | `single` | Base-layer style for all contacts: `single` or concentric `double` hexagons. |
| `--connector-inset` | `0.25` | Requested gap between each enabled source row and its nearest canvas edge. |

The two rows together must have at least `--cluster-count` × `--min-power-sources-per-cluster` contacts, because each feed needs its own contact. Each row must also fit along its edge of the canvas. If the minimum number of feeds per cluster is zero, the board needs no contacts at all.

#### Randomness and help

| Flag | Default | Description |
| --- | ---: | --- |
| `--seed` | `random` | Integer seed for reproducible output, or `random` for a fresh pattern. |
| `-h, --help` | `false` | Print this help. |

## `hexgrid district`

`hexgrid district` draws an SVG that resembles a city map with [`generators/district`](../../generators/district/README.md). The generator divides the canvas into districts and draws the border between each pair of neighboring districts as an accent-colored bundle of traces. It fills each district with buildings and streets in one of four styles: a street grid, a central hub, an industrial zone, or a park.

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

### Options

The [package README](../../generators/district/README.md#options) explains each option in more detail.

| Flag | Default | Description |
| --- | ---: | --- |
| `-o, --output` | `district.svg` | SVG file to write. |
| `-W, --width`, `-H, --height` | `10`, `8` | Canvas size. |
| `--top-width`, `--bottom-width` | `0`, `0` | Widths of the top and bottom edges of the design. A width of 0 uses the full canvas width. |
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

`hexgrid truchet` draws hexagonal Truchet tiles with [`generators/truchet`](../../generators/truchet/README.md). The generator covers the canvas with hexagonal tiles, and each tile connects the midpoints of its sides in pairs. The arcs of neighboring tiles meet at the shared sides, so they join into long curves and closed loops that never cross. The [examples](../../generators/truchet/examples/README.md) show the range of patterns that the options produce.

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

### Options

The [package README](../../generators/truchet/README.md#options) explains each option in more detail. All probabilities range from 0 to 1.

| Flag | Default | Description |
| --- | ---: | --- |
| `-o, --output` | `truchet.svg` | SVG file to write. |
| `-W, --width`, `-H, --height` | `10`, `8` | Canvas size. |
| `--top-width`, `--bottom-width` | `0`, `0` | Widths of the top and bottom edges of the design. A width of 0 uses the full canvas width. |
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

`hexgrid drainage` draws a drainage network with [`generators/drainage`](../../generators/drainage/README.md). The generator builds a random terrain, lets water from every part of the canvas flow downhill to a few outlets on the edge of the canvas, and draws the channels that carry the most water. Each channel's number of parallel traces grows with its Strahler stream order, so small tributaries merge into thicker trunks. The main stem of each large basin uses the accent color. The [examples](../../generators/drainage/examples/README.md) show the range of networks that the options produce.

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

### Options

The [package README](../../generators/drainage/README.md#options) explains each option in more detail.

| Flag | Default | Description |
| --- | ---: | --- |
| `-o, --output` | `drainage.svg` | SVG file to write. |
| `-W, --width`, `-H, --height` | `10`, `8` | Canvas size. |
| `--top-width`, `--bottom-width` | `0`, `0` | Widths of the top and bottom edges of the design. A width of 0 uses the full canvas width. |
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

`hexgrid dendrite` grows branching trees with [`generators/dendrite`](../../generators/dendrite/README.md). The generator grows one tree from each root with one of two algorithms. Diffusion-limited aggregation produces shapes like lightning and coral, and space colonization produces shapes like roots and nerve cells. Each branch's number of parallel traces grows with its Strahler order, so twigs merge into thicker limbs on the way to the root. The main branch of each large tree uses the accent color. The [examples](../../generators/dendrite/examples/README.md) show the range of trees that the options produce.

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

### Options

The [package README](../../generators/dendrite/README.md#options) explains each option in more detail.

| Flag | Default | Description |
| --- | ---: | --- |
| `-o, --output` | `dendrite.svg` | SVG file to write. |
| `-W, --width`, `-H, --height` | `10`, `8` | Canvas size. |
| `--top-width`, `--bottom-width` | `0`, `0` | Widths of the top and bottom edges of the design. A width of 0 uses the full canvas width. |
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

`hexgrid vault` draws a map of data vaults with [`generators/vault`](../../generators/vault/README.md). Each vault is a core inside concentric hexagonal walls, and a maze fills the bands between the walls. The passages of the maze are the open space between its walls, and the gates are openings in the walls. Accent-colored intrusion routes run from access ports on the edge of the canvas, through an opening in a vault's outer wall and along the passages, to the core. Trunk lines connect the vaults to each other. The [examples](../../generators/vault/examples/README.md) show the range of maps that the options produce.

### Examples

Generate one glowing vault on a dark background:

```sh
./hexgrid vault \
  --background '#0b0b16' \
  --accent-glow \
  --seed 42 \
  -o vault.svg
```

Generate four vaults that trunk lines connect, without intrusion routes:

```sh
./hexgrid vault \
  --vault-count 4 --walls 3 \
  --intrusion-routes 0 \
  --seed 7 \
  -o vault-network.svg
```

### Options

The [package README](../../generators/vault/README.md#options) explains each option in more detail.

| Flag | Default | Description |
| --- | ---: | --- |
| `-o, --output` | `vault.svg` | SVG file to write. |
| `-W, --width`, `-H, --height` | `10`, `8` | Canvas size. |
| `--top-width`, `--bottom-width` | `0`, `0` | Widths of the top and bottom edges of the design. A width of 0 uses the full canvas width. |
| `--orientation` | `pointy` | Hexagon orientation, either `pointy` or `flat`. |
| `--base-color`, `--accent-color` | `#3DDC97`, `#FF2E63` | Colors of the walls and trunk lines, and of the intrusion routes. |
| `--grid-color`, `--background` | empty, `none` | Background grid color and canvas fill. An empty grid color uses `--base-color`. |
| `--base-glow`, `--accent-glow` | `false` | Neon glow on the base layer and on the intrusion routes. |
| `--base-glow-blur-radius`, `--base-glow-opacity` | `0.03`, `0.55` | Settings of the base glow. |
| `--accent-glow-blur-radius`, `--accent-glow-opacity` | `0.05`, `0.7` | Settings of the accent glow. |
| `--vault-count` | `1` | Number of vaults, from 1 to 8. The generator places fewer if the canvas has no room for more. |
| `--walls` | `4` | Number of concentric walls around each core, from 1 to 8. |
| `--gates-per-wall` | `2` | Number of gates, which are openings, in each wall, from 1 to 4. |
| `--wall-lines` | `3` | Number of parallel traces in each wall, from 1 to 3. |
| `--corridor-step` | `2` | Side length in lattice steps of the triangles that form the maze, from 2 to 4. It sets the width of the passages. |
| `--straightness` | `0.6` | Probability that the maze continues a passage straight ahead, from 0 to 1. |
| `--intrusion-routes` | `1` | Number of vaults that get an intrusion route from the canvas edge through the maze to the core, from 0 to 8. The generator picks the vaults at random. If you pass `--intrusion-routes 0`, the vaults look like ordinary mazes. |
| `--trunks-per-vault` | `2` | Best-effort number of trunk lines that end at each vault, from 0 to 6. The generator first connects every vault, and then it adds trunk lines between nearby vaults. Pass `0` to omit the trunk lines. |
| `--trunk-lines` | `2` | Number of parallel traces in each trunk line, from 1 to 3. |
| `--pitch` | `0.16` | Distance between neighboring lattice positions. The component sizes scale with the pitch. |
| `--component-stroke-width` | `0.007` | Component outline width. |
| `--component-middle-hexagon-scale`, `--component-inner-hexagon-scale` | `0.6`, `0.34` | Sizes of the inner outlines, relative to the outer radius. |
| `--trace-stroke-width`, `--trace-spacing` | `0.006`, `0.02` | Trace width and the distance between parallel traces. |
| `--node-radius` | `0.009` | Radius of the terminal pads at the free ends of the maze walls. |
| `--show-background-grid`, `--grid-stroke-width` | `false`, `0.003` | Background hexagon grid. |
| `--seed` | `random` | Integer seed for reproducible output, or `random` for a new map on each run. |

## `hexgrid sigil`

`hexgrid sigil` draws a symmetric emblem with [`generators/sigil`](../../generators/sigil/README.md). The generator places hexagonal components of several sizes around a central component and connects them with bundles of traces. It repeats every component and trace under the rotations and reflections of a symmetry group, so the design looks like a seal, a snowflake, or a mask. The [examples](../../generators/sigil/examples/README.md) show the range of designs that the options produce.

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

Generate a snowflake whose spokes grow side branches:

```sh
./hexgrid sigil \
  --component-branch-groups 4 --pad-branch-groups 4 \
  --background '#0b0b16' --accent-glow \
  --seed 42 \
  -o branches.svg
```

Generate a dense design that is symmetric only from left to right:

```sh
./hexgrid sigil \
  --symmetry mirror \
  --component-groups 16 --extra-connections 4 \
  --seed 7 \
  -o mask.svg
```

### Options

The [package README](../../generators/sigil/README.md#options) explains each option in more detail.

| Flag | Default | Description |
| --- | ---: | --- |
| `-o, --output` | `sigil.svg` | SVG file to write. |
| `-W, --width`, `-H, --height` | `10`, `10` | Canvas size. The sigil fits inside the largest circle around the canvas center that keeps one pitch from every edge of the outline. |
| `--top-width`, `--bottom-width` | `0`, `0` | Widths of the top and bottom edges of the design. A width of 0 uses the full canvas width. |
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
| `--component-branch-groups`, `--pad-branch-groups` | `0`, `0` | Best-effort numbers of symmetric groups of branches that end at components and at terminal pads, from 0 to 20. A branch leaves a component beside an existing trace, shares its bundle, and turns away from it. |
| `--overgrowth` | `0` | Probability that each trace grows one asymmetric branch after the corruption and the breaches. |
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

## `hexgrid hive`

`hexgrid hive` draws a honeycomb with [`generators/hive`](../../generators/hive/README.md). Clusters of small filled hexagons sit at random places on an otherwise empty canvas, and the thin gaps between neighboring hexagons form a honeycomb. A honey cluster fills a few patches of its cells and draws the other cells as outlines, like a comb that is partly filled with honey, and its cells shrink toward its edge. A halftone cluster fills every cell and shrinks the cells with their distance from its center. Ribbons of parallel traces connect neighboring clusters, optional concentric loops of traces fill the empty space between them, and an accent-colored infection spreads into a cluster from the place where a ribbon enters it. The [examples](../../generators/hive/examples/README.md) show the range of hives that the options produce.

### Examples

Generate a hive on a dark background:

```sh
./hexgrid hive \
  --background '#0b0b16' \
  --seed 1 \
  -o hive.svg
```

Generate sixteen small clusters without traces:

```sh
./hexgrid hive \
  --cluster-count 16 --large-clusters 0 \
  --traces=false \
  --seed 4 \
  -o hive-swarm.svg
```

### Options

The [package README](../../generators/hive/README.md#options) explains each option in more detail.

| Flag | Default | Description |
| --- | ---: | --- |
| `-o, --output` | `hive.svg` | SVG file to write. |
| `-W, --width`, `-H, --height` | `10`, `8` | Canvas size. |
| `--top-width`, `--bottom-width` | `0`, `0` | Widths of the top and bottom edges of the design. A width of 0 uses the full canvas width. |
| `--orientation` | `pointy` | Hexagon orientation, either `pointy` or `flat`. |
| `--base-color`, `--accent-color` | `#F2B035`, `#3DF2FF` | Colors of the clusters and ribbons, and of the infected cells. |
| `--background` | `none` | Canvas fill. |
| `--base-glow`, `--accent-glow` | `false`, `true` | Neon glow on the clusters and ribbons, and on the infected cells. Pass `--accent-glow=false` to turn off the accent glow. |
| `--base-glow-blur-radius`, `--base-glow-opacity` | `0.03`, `0.3` | Settings of the base glow. The default opacity is low, because glow on filled hexagons is much stronger than glow on outlines. |
| `--accent-glow-blur-radius`, `--accent-glow-opacity` | `0.04`, `0.35` | Settings of the accent glow. |
| `--cluster-count` | `8` | Number of clusters, including the large ones, from 1 to 16. The generator places fewer if the canvas has no room for more. |
| `--large-clusters` | `2` | Number of large clusters, from 0 to 16. The other clusters are small satellites. |
| `--min-large-cluster-cells`, `--max-large-cluster-cells` | `260`, `420` | Range of the number of cells in a large cluster, from 1 to 2000. |
| `--min-cluster-cells`, `--max-cluster-cells` | `20`, `70` | Range of the number of cells in a small cluster, from 1 to 2000. |
| `--honey-weight`, `--halftone-weight` | `1`, `1` | Relative weights of the honey and halftone styles, from 0 to 100. |
| `--honey-fill` | `0.45` | Fraction of the cells of a honey cluster that its patches fill, from 0 to 1. |
| `--fringe-rings` | `2` | Width in cells of the shrinking fringe of each honey cluster, from 0 to 8. Pass `0` to turn the fringe off. |
| `--halftone-min-scale` | `0.3` | Size of the smallest cells of a halftone cluster or a fringe, as a fraction of full size, from 0.1 to 1. |
| `--infected-clusters` | `1` | Number of clusters that the infection spreads into, from 0 to 16. |
| `--infection-fraction` | `0.35` | Fraction of the cells of an infected cluster that the infection covers, from 0 to 1. Pass `0` to turn the infection off. |
| `--traces` | `true` | Connect neighboring clusters with ribbons. Pass `--traces=false` to draw no ribbons. |
| `--ribbon-traces` | `4` | Greatest number of traces in a ribbon, from 2 to 8. |
| `--ribbon-lines` | `2` | Number of parallel lines in each trace of a ribbon, from 1 to 4. |
| `--loop-fill` | `0` | Fraction of each empty space that concentric loops of traces fill, from 0 to 1. Pass `1` to fill each space completely, or `0` to draw no loops. |
| `--loop-lines` | `3` | Number of parallel lines in each loop, from 1 to 4. |
| `--pitch` | `0.12` | Distance between neighboring lattice positions. The cell sizes scale with the pitch. |
| `--grout` | `0.012` | Width of the gap between the hexagons of neighboring cells. |
| `--component-stroke-width` | `0.006` | Hexagon outline width. |
| `--trace-stroke-width`, `--trace-spacing` | `0.006`, `0.018` | Trace width and the distance between the lines of a ribbon trace or a loop. |
| `--seed` | `random` | Integer seed for reproducible output, or `random` for a new hive on each run. |

## `hexgrid contour`

`hexgrid contour` draws a topographic map with [`generators/contour`](../../generators/contour/README.md). The generator builds a landscape of hills and mountain ranges in memory, lets rivers cut branching valleys into it, and floods its lowest part with a sea. It draws the land in the base color as contour lines, as a halftone of filled hexagons that grow with the height, or as a hillshade halftone whose hexagons grow with the light that falls on the slopes from the northwest. It draws the water in the accent color as depth contours, as rings that follow the shore, or as a halftone whose hexagons grow with the depth, and rivers run downhill into the water as rows of accent-colored dots. The [examples](../../generators/contour/examples/README.md) show the styles and the range of landscapes that the options produce.

### Examples

Generate a hillshaded map on a dark background:

```sh
./hexgrid contour \
  --background '#0b0b16' \
  --seed 1 \
  -o contour.svg
```

Generate a map of contour lines with depth contours in the water:

```sh
./hexgrid contour \
  --background '#0b0b16' \
  --land-style contours --water-style contours \
  --seed 1 \
  -o contour-lines.svg
```

### Options

The [package README](../../generators/contour/README.md#options) explains each option in more detail. Area flags use square inches.

| Flag | Default | Description |
| --- | ---: | --- |
| `-o, --output` | `contour.svg` | SVG file to write. |
| `-W, --width`, `-H, --height` | `10`, `8` | Canvas size. |
| `--top-width`, `--bottom-width` | `0`, `0` | Widths of the top and bottom edges of the design. A width of 0 uses the full canvas width. |
| `--orientation` | `pointy` | Hexagon orientation, either `pointy` or `flat`. |
| `--base-color`, `--accent-color` | `#F2B035`, `#3DF2FF` | Colors of the land, and of the water and the rivers. |
| `--background` | `none` | Canvas fill. |
| `--base-glow`, `--accent-glow` | `false`, `true` | Neon glow on the land, and on the water and the rivers. Pass `--accent-glow=false` to turn off the accent glow. |
| `--base-glow-blur-radius`, `--base-glow-opacity` | `0.03`, `0.3` | Settings of the base glow. The default opacity is low, because glow on filled hexagons is much stronger than glow on lines. |
| `--accent-glow-blur-radius`, `--accent-glow-opacity` | `0.04`, `0.35` | Settings of the accent glow. |
| `--feature-size` | `4` | Size of the largest hills and mountain ranges, from 0.5 to 100. |
| `--mountains` | `0.9` | Weight of the mountain ranges against the rolling hills, from 0 to 4. Pass `0` to leave only the hills. |
| `--warp` | `0.4` | How far the landforms bend, as a fraction of the feature size, from 0 to 2. |
| `--erosion` | `1` | How deeply the rivers cut their valleys, from 0 to 10. Pass `0` to turn the erosion off. |
| `--water-fraction` | `0.2` | Fraction of the cells that lie under the sea, from 0.01 to 0.9. The map always shows some water. |
| `--min-lake-area` | `0.1` | Area of the smallest lake or body of sea water, from 0 to 100. The largest body of sea water always stays. |
| `--river-area` | `1.3` | Area that must drain through a cell for a river to run through it, from 0 to 1000. Pass `0` to draw no rivers. |
| `--land-style` | `hillshade` | Style of the land: `contours`, `halftone`, or `hillshade`. |
| `--water-style` | `halftone` | Style of the water: `contours`, `rings`, or `halftone`. |
| `--contour-levels` | `36` | Number of contour intervals between the sea and the highest point, from 2 to 200. |
| `--index-every` | `5` | Make every nth contour line an index line, from 0 to 50. Pass `0` to draw no index lines. |
| `--contour-lines`, `--index-lines` | `1`, `2` | Number of parallel lines in each contour line and in each index line, from 1 to 4. |
| `--water-interval` | `1` | Depth interval of the depth contours and of the water halftone, as a multiple of the contour interval on land, from 0.1 to 10. |
| `--water-lines` | `8` | Greatest number of depth contours or rings, including the shore, from 1 to 100. |
| `--halftone-levels` | `8` | Number of dot sizes on land in the `halftone` land style, from 2 to 100. |
| `--halftone-min-scale` | `0.3` | Size of the smallest halftone dots, as a fraction of full size, from 0.1 to 1. |
| `--hillshade-relief` | `20` | Factor by which the `hillshade` land style exaggerates the slopes, from 1 to 200. |
| `--pitch` | `0.1` | Distance between neighboring lattice positions. The terrain does not depend on the pitch, so a smaller pitch draws the same landscape in more detail. |
| `--grout` | `0.01` | Width of the gap between the hexagons of neighboring cells. |
| `--component-stroke-width` | `0.005` | Hexagon outline width. |
| `--trace-stroke-width`, `--trace-spacing` | `0.006`, `0.016` | Width of each line of a contour and the distance between the lines of one contour. |
| `--seed` | `random` | Integer seed for reproducible output, or `random` for a new map on each run. |

## `hexgrid landscape`

`hexgrid landscape` draws a landscape in perspective with [`generators/landscape`](../../generators/landscape/README.md). The generator builds a world of hills and mountain ranges in memory, lets rivers cut valleys into it, and floods its lowest parts with a sea and lakes. It then casts rays from a camera through the cells of the lattice and draws each cell as a filled hexagon whose size shows how bright the land, the water, the sky, or the sun is behind it, like a dot of a printed photograph. The sun lights the land and casts shadows, the water reflects the land and the sky, and haze mixes the colors of distant land and water into the sky color. The [examples](../../generators/landscape/examples/README.md) show several scenes.

The canvas flags use inches. The world flags use kilometers for distances and meters for heights, and the camera and sun flags use degrees. The world's coordinates have their origin at the middle of the world, with x growing toward the east and y growing toward the north. A compass heading of 0 points north, and a heading of 90 points east.

### Examples

Generate a landscape on a dark background with the default camera, which stands 1,000 meters above the middle of the world and looks north:

```sh
./hexgrid landscape \
  --background '#0b0b16' \
  --seed 1 \
  -o landscape.svg
```

Turn the world into an island, stand on its southern coast, and look out to sea toward a low sun:

```sh
./hexgrid landscape \
  --background '#0b0b16' \
  --island 1 --camera-y -13 --camera-height 400 \
  --camera-heading 180 --camera-tilt -3 \
  --sun-azimuth 190 --sun-elevation 5 \
  --seed 3 \
  -o island-sunset.svg
```

### Options

The [package README](../../generators/landscape/README.md#options) explains each option in more detail.

| Flag | Default | Description |
| --- | ---: | --- |
| `-o, --output` | `landscape.svg` | SVG file to write. |
| `-W, --width`, `-H, --height` | `10`, `6` | Canvas size, in inches. |
| `--top-width`, `--bottom-width` | `0`, `0` | Widths of the top and bottom edges of the design. A width of 0 uses the full canvas width. |
| `--orientation` | `pointy` | Hexagon orientation, either `pointy` or `flat`. |
| `--land-color`, `--water-color` | `#F2B035`, `#3DF2FF` | Hex colors of the land and the water. |
| `--sky-color`, `--sun-color` | `#8C7BFF`, `#FFF4D6` | Hex colors of the sky and the sun. The haze mixes the colors of distant land and water into the sky color. |
| `--background` | `none` | Canvas fill. |
| `--land-glow`, `--water-glow`, `--sky-glow`, `--sun-glow` | `false`, `false`, `false`, `true` | Neon glow on the land, the water, the sky, and the sun. Pass `--sun-glow=false` to turn off the glow on the sun. |
| `--glow-blur-radius`, `--glow-opacity` | `0.03`, `0.35` | Settings of every glow. |
| `--world-width`, `--world-height` | `40`, `40` | Size of the world from west to east and from south to north, in kilometers, from 1 to 500. A larger world takes longer to build. |
| `--feature-size` | `8` | Size of the largest hills and mountain ranges, in kilometers, from 1 to 200. |
| `--mountains` | `0.9` | Weight of the mountain ranges against the rolling hills, from 0 to 4. Pass `0` to leave only the hills. |
| `--warp` | `0.4` | How far the landforms bend, as a fraction of the feature size, from 0 to 2. |
| `--erosion` | `1` | How deeply the rivers cut their valleys, from 0 to 10. Pass `0` to turn the erosion off. |
| `--relief` | `2500` | Height of the highest point above the sea, in meters, from 10 to 10,000. |
| `--water-fraction` | `0.2` | Fraction of the world that lies under the sea, from 0 to 0.9. |
| `--island` | `0` | How far the edges of the world sink toward the lowest point of the terrain, from 0 to 1. Pass `1` to make the world an island. |
| `--min-lake-area` | `0.5` | Area of the smallest lake, in square kilometers, from 0 to 1,000. |
| `--detail`, `--detail-size` | `250`, `0.8` | Height of the fine bumps on the land in meters, from 0 to 1,000, and size of the largest bumps in kilometers, from 0.05 to 10. Pass `--detail 0` to turn the detail off. |
| `--waves` | `0.1` | Steepness of the waves on the water, from 0 to 1. Pass `0` to make the water a flat mirror. |
| `--camera-x`, `--camera-y` | `0`, `0` | Position of the camera east and north of the middle of the world, in kilometers. Pass negative values to move the camera west or south. |
| `--camera-height` | `1000` | Height of the camera above the ground or the water under it, in meters, from 1 to 100,000. |
| `--camera-heading` | `0` | Compass direction in which the camera looks, from -360 to 360. |
| `--camera-tilt` | `-6` | Angle of the camera above the horizon, from -90 to 90. Pass a negative value to look down. |
| `--field-of-view` | `60` | Angle that the width of the canvas covers, from 1 to 150. |
| `--sun-azimuth` | `270` | Compass direction of the sun, from -360 to 360. |
| `--sun-elevation` | `20` | Angle of the sun above the horizon, from -10 to 90. If the sun lies below the horizon, it lights only the sky. |
| `--sun-size` | `2.5` | Angular radius of the sun's disc, from 0 to 20. Pass `0` to hide the disc but keep the light. |
| `--haze-distance` | `20` | Distance over which the haze replaces about 63% of the light from the land and the water, in kilometers, from 0 to 10,000. Pass `0` to turn the haze off. |
| `--haze-levels` | `8` | Number of colors from the land or water color to the sky color, from 2 to 32. |
| `--halftone-min-scale` | `0.15` | Size of the smallest dots, as a fraction of full size, from 0.1 to 1. |
| `--samples` | `3` | Number of rays through each cell along each axis, from 1 to 6. More samples make smoother edges and take longer. |
| `--pitch` | `0.05` | Distance between neighboring lattice positions. The world does not depend on the pitch, so a smaller pitch draws the same scene in more detail. |
| `--grout` | `0.01` | Width of the gap between the hexagons of neighboring cells. |
| `--component-stroke-width` | `0.005` | Hexagon outline width. |
| `--seed` | `random` | Integer seed for reproducible output, or `random` for a new landscape on each run. |

## `hexgrid fault`

`hexgrid fault` draws fractures in an ordered substrate with [`generators/fault`](../../generators/fault/README.md). The generator covers the canvas with a regular lattice of small components that straight traces connect. It then grows branching fractures from a few impact points. The fractures cut the substrate traces that they cross into stubs that end in terminal pads, and each substrate component that a fracture passes through either disappears or, with probability `--buckle-probability`, buckles into a larger component. The [examples](../../generators/fault/examples/README.md) show the range of images that the options produce.

### Examples

Generate fractures on a dark background:

```sh
./hexgrid fault \
  --background '#0b0b16' \
  --seed 1 \
  -o fault.svg
```

Shatter the substrate with many short, often-forking fractures:

```sh
./hexgrid fault \
  --background '#0b0b16' \
  --impacts 8 --crack-length 70 --fork-probability 0.12 \
  --seed 6 \
  -o shattered.svg
```

### Options

The [package README](../../generators/fault/README.md#options) explains each option in more detail. All probabilities range from 0 to 1.

| Flag | Default | Description |
| --- | ---: | --- |
| `-o, --output` | `fault.svg` | SVG file to write. |
| `-W, --width`, `-H, --height` | `10`, `8` | Canvas size. |
| `--top-width`, `--bottom-width` | `0`, `0` | Widths of the top and bottom edges of the design. A width of 0 uses the full canvas width. |
| `--orientation` | `pointy` | Hexagon orientation, either `pointy` or `flat`. |
| `--base-color`, `--accent-color` | `#2B7A8C`, `#FF4D6D` | Colors of the substrate and of the fractures and impact points. |
| `--grid-color`, `--background` | empty, `none` | Background grid color and canvas fill. An empty grid color uses `--base-color`. |
| `--base-glow`, `--accent-glow` | `false`, `true` | Neon glow on the substrate and on the fractures. |
| `--base-glow-blur-radius`, `--base-glow-opacity` | `0.03`, `0.55` | Settings of the base glow. |
| `--accent-glow-blur-radius`, `--accent-glow-opacity` | `0.05`, `0.6` | Settings of the accent glow. |
| `--substrate-spacing` | `3` | Number of lattice steps between neighboring substrate components, from 3 to 6. |
| `--substrate-axes` | `2` | Number of lattice axes along which the substrate traces run, from 1 to 3. |
| `--impacts` | `3` | Number of impact points from which fractures grow, from 0 to 20. |
| `--min-rays`, `--max-rays` | `3`, `5` | Range of the number of fractures that leave each impact point, from 1 to 6. |
| `--crack-length` | `45` | Typical number of lattice steps that a fracture travels from its impact point, from 1 to 500. |
| `--turn-probability` | `0.25` | Probability that a fracture turns 60 degrees away from or back to its heading at a step. |
| `--bend-probability` | `0.2` | Probability that a fracture keeps its new direction as its heading instead of turning back. |
| `--fork-probability` | `0.06` | Probability that a fracture forks at a step. |
| `--trunk-lines` | `2` | Number of parallel traces in each fracture that leaves an impact point, from 1 to 3. Every branch has one trace. |
| `--buckle-probability` | `0` | Probability that a substrate component that a fracture passes through buckles into a larger double or triple component. A component that does not buckle disappears, and the traces that led to it end in terminal pads beside the fracture. |
| `--pitch` | `0.1` | Distance between neighboring lattice positions. The component sizes scale with the pitch. |
| `--component-stroke-width` | `0.006` | Component outline width. |
| `--component-middle-hexagon-scale`, `--component-inner-hexagon-scale` | `0.6`, `0.34` | Sizes of the inner outlines, relative to the outer radius. |
| `--trace-stroke-width`, `--trace-spacing` | `0.005`, `0.016` | Trace width and the distance between parallel traces. |
| `--node-radius` | `0.011` | Radius of the terminal pads at the cut ends of the substrate traces and at the tips of the fractures. |
| `--show-background-grid`, `--grid-stroke-width` | `false`, `0.003` | Background hexagon grid. |
| `--seed` | `random` | Integer seed for reproducible output, or `random` for a new image on each run. |

## `hexgrid pulse`

`hexgrid pulse` draws interfering hexagonal wavefronts with [`generators/pulse`](../../generators/pulse/README.md). One accent emitter and several base emitters send out concentric hexagonal rings. Where two rings meet in phase, the generator joins them at a small filled junction and bundles their traces wherever they run along the same cells. Where two rings meet out of phase, the generator breaks the weaker ring and leaves terminal pads at the gap. The [examples](../../generators/pulse/examples/README.md) show the range of images that the options produce.

### Examples

Generate wavefronts on a dark background:

```sh
./hexgrid pulse \
  --background '#0b0b16' \
  --seed 1 \
  -o pulse.svg
```

Align the emitters, so that rings of different emitters run together along shared lattice lines:

```sh
./hexgrid pulse \
  --background '#0b0b16' \
  --align \
  --seed 2 \
  -o aligned.svg
```

### Options

The [package README](../../generators/pulse/README.md#options) explains each option in more detail.

| Flag | Default | Description |
| --- | ---: | --- |
| `-o, --output` | `pulse.svg` | SVG file to write. |
| `-W, --width`, `-H, --height` | `10`, `8` | Canvas size. |
| `--top-width`, `--bottom-width` | `0`, `0` | Widths of the top and bottom edges of the design. A width of 0 uses the full canvas width. |
| `--orientation` | `pointy` | Hexagon orientation, either `pointy` or `flat`. |
| `--base-color`, `--accent-color` | `#2B7A8C`, `#FF4D6D` | Colors of the base emitters and their rings and of the accent emitter and its rings. |
| `--grid-color`, `--background` | empty, `none` | Background grid color and canvas fill. An empty grid color uses `--base-color`. |
| `--base-glow`, `--accent-glow` | `false`, `true` | Neon glow on the base rings and on the accent rings. |
| `--base-glow-blur-radius`, `--base-glow-opacity` | `0.03`, `0.55` | Settings of the base glow. |
| `--accent-glow-blur-radius`, `--accent-glow-opacity` | `0.05`, `0.6` | Settings of the accent glow. |
| `--emitters` | `4` | Number of base emitters, from 0 to 12. The generator always places one accent emitter as well, and it places fewer base emitters if the canvas has no room for more. |
| `--ring-spacing` | `3` | Number of lattice steps between neighboring rings of one emitter, from 2 to 6. |
| `--min-rings`, `--max-rings` | `5`, `10` | Range of the number of rings of each base emitter, from 1 to 40. |
| `--accent-rings` | `12` | Number of rings of the accent emitter, from 1 to 40. |
| `--base-lines`, `--accent-lines` | `1`, `2` | Number of parallel traces in each base ring and in each accent ring, from 1 to 3. |
| `--gap-margin` | `1` | Number of extra cells, from 0 to 3, that a broken ring gives up on each side of the cell where it breaks. |
| `--align` | `false` | Places every emitter so that the sides of all the rings lie on shared lattice lines. |
| `--pitch` | `0.12` | Distance between neighboring lattice positions. The component sizes scale with the pitch. |
| `--junction-scale` | `0.3` | Radius of the filled junctions where rings meet in phase, as a fraction of the pitch. A smaller junction holds fewer parallel traces, so more of the weaker rings break where several rings meet. Junctions larger than about 0.58 overlap the junctions in neighboring cells. |
| `--component-stroke-width` | `0.006` | Component outline width. |
| `--component-middle-hexagon-scale`, `--component-inner-hexagon-scale` | `0.6`, `0.34` | Sizes of the inner outlines, relative to the outer radius. |
| `--trace-stroke-width`, `--trace-spacing` | `0.005`, `0.016` | Trace width and the distance between parallel traces. |
| `--node-radius` | `0.011` | Radius of the terminal pads at the ends of the broken rings. |
| `--show-background-grid`, `--grid-stroke-width` | `false`, `0.003` | Background hexagon grid. |
| `--seed` | `random` | Integer seed for reproducible output, or `random` for a new image on each run. |

## `hexgrid virus`

`hexgrid virus` simulates a computer virus spreading through a network with [`generators/virus`](../../generators/virus/README.md). The generator divides the canvas into subnets, fills each subnet with switches, servers, workstations, and smaller devices, and links the subnets to a core router with a backbone. It then infects one workstation and lets the virus spread for `--steps` steps. The image shows how long ago the virus infected each device, which links carried the virus, and the payloads that are still on their way. The [examples](../../generators/virus/examples/README.md) show the range of images that the options produce.

### Examples

Generate an outbreak on a dark background:

```sh
./hexgrid virus \
  --background '#0b0b16' \
  --seed 1 \
  -o virus.svg
```

Show the same outbreak 30 steps later, with the switches and databases labeled:

```sh
./hexgrid virus \
  --background '#0b0b16' \
  --steps 70 \
  --host-labels \
  --seed 1 \
  -o later.svg
```

### Options

The [package README](../../generators/virus/README.md#options) explains each option in more detail.

| Flag | Default | Description |
| --- | ---: | --- |
| `-o, --output` | `virus.svg` | SVG file to write. |
| `-W, --width`, `-H, --height` | `10`, `8` | Canvas size. |
| `--top-width`, `--bottom-width` | `0`, `0` | Widths of the top and bottom edges of the design. A width of 0 uses the full canvas width. |
| `--orientation` | `pointy` | Hexagon orientation, either `pointy` or `flat`. |
| `--base-color`, `--accent-color` | `#1C71D8`, `#E01B24` | Colors of the network and of the virus. If the accent color is a hex color, the generator derives a lighter color for recent infections and a darker color for old infections from it. |
| `--grid-color`, `--background` | empty, `none` | Background grid color and canvas fill. An empty grid color uses `--base-color`. |
| `--base-glow`, `--accent-glow` | `false`, `true` | Neon glow on the network and on the virus. |
| `--base-glow-blur-radius`, `--base-glow-opacity` | `0.03`, `0.5` | Settings of the base glow. |
| `--accent-glow-blur-radius`, `--accent-glow-opacity` | `0.025`, `0.5` | Settings of the accent glow. |
| `--subnets` | `12` | Number of subnets to place. The generator places fewer if the canvas has no room for more. |
| `--grow-from-center` | `false` | Grows the subnets outward from the core instead of spreading them over the whole canvas. Each subnet then claims the room that its devices need, so the network leaves empty space around itself. |
| `--min-devices`, `--max-devices` | `30`, `55` | Range of the number of devices in each subnet, including its firewall and its distribution switch. A subnet holds fewer devices if they do not fit into its room. |
| `--iot-reduction` | `0.7` | Fraction, from 0 to 1, of the printers, cameras, and sensors that the generator replaces with other devices. These devices are the small filled hexagons. |
| `--device-spacing` | `0.08` | Smallest extra clearance between the outlines of any two devices. With `--grow-from-center`, a larger value makes the subnets larger and keeps their device counts. Without it, a value that is too large for the subnets leaves fewer devices. |
| `--steps` | `40` | Number of simulation steps since the virus infected its first device. With the same seed, a larger value shows the same outbreak later on. |
| `--virulence` | `1` | Factor for every device's chance of infection in each step. |
| `--age-rings` | `true` | Sizes the overlay of each infected device by the age of the infection. |
| `--flow-lines` | `true` | Draws the links that carried the virus with more traces where the virus infected more devices through them. |
| `--packets` | `true` | Draws a stub beside each link that is carrying the virus toward a clean device. |
| `--heat` | `true` | Draws recent infections brighter, with a stronger glow, and old infections darker, without glow. |
| `--subnet-labels` | `true` | Labels the core, the routers, and the firewalls with address ranges that follow the backbone. Each firewall shows its subnet's own `/24`, such as `10.5.3.0/24`. A router joins subnets behind it and shows a range that contains their ranges, such as `10.5.0.0/16` for a router that links to the core or `10.5.2.0/23` for a router that joins `10.5.2.0/24` and `10.5.3.0/24`. |
| `--origin-label` | `ORIGIN` | Text of the label beside the device where the outbreak started. Pass `--origin-label ""` to leave that device unlabeled. |
| `--host-labels` | `false` | Labels the switches and the databases with host names that follow their subnet's own `/24`, such as `SW-5.4.1` or `DB-5.4.1` in `10.5.4.0/24`. |
| `--label-font` | `monospace` | Label font family. |
| `--label-font-size` | `5` | Label font size, in points. |
| `--pitch` | `0.18` | Distance between neighboring lattice positions. The device sizes scale with the pitch. |
| `--component-stroke-width` | `0.005` | Device outline width. |
| `--component-middle-hexagon-scale`, `--component-inner-hexagon-scale` | `0.6`, `0.34` | Sizes of the inner outlines, relative to the outer radius. |
| `--trace-stroke-width`, `--trace-spacing` | `0.004`, `0.014` | Trace width and the distance between parallel traces. |
| `--node-radius` | `0.018` | Radius of the terminal pads at the tips of the packet stubs, which mark the payloads. |
| `--show-background-grid`, `--grid-stroke-width` | `false`, `0.003` | Background hexagon grid. |
| `--seed` | `random` | Integer seed for reproducible output, or `random` for a new image on each run. |

The labels are best effort. The generator leaves out any label that would overlap a device, a trace, or another label.

## `hexgrid serve`

`hexgrid serve` runs a web server that lets you work with the generators interactively. Start it and open http://127.0.0.1:8080 in a browser:

```sh
./hexgrid serve
```

To listen on a different address, pass `--addr`:

```sh
./hexgrid serve --addr 0.0.0.0:8080
```

The landing page links to a page for each generator and to the editor.

### Generator pages

A generator page has a control for every option of the generator, and it redraws the preview shortly after you change a setting. The page keeps the seed fixed by default, so the design stays the same while you adjust the other settings. To get a new design, click the button next to the seed.

Save SVG downloads the image in the preview. Open in Editor opens the image in the [editor](#editor) in a new tab, where you can change the design by hand. The landscape page has no Open in Editor button, because a landscape holds more dots and layers than the editor can hold.

The Color preset menu fills in the page's color inputs from a palette, such as Neon or Blueprint, and leaves the other settings alone. The Default colors preset restores the generator's own colors. Every page offers the same palettes.

To zoom the preview, use the mouse wheel, a trackpad pinch, or the + and - keys. Drag the preview to pan it, and press 0 or double-click to fit the whole image in the view again.

### Editor

The editor lets you draw a design by hand with the same elements that the generators use. You place components on the cells of a hexagonal grid, connect them with traces, and label them. After each change, the page sends the drawing to the server, which renders it with `hexgrid.Render`. The image in the editor is therefore exactly the image that a Go program would get from the library for the same scene.

#### Drawing

Choose a tool in the toolbar, either with the mouse or with the key in parentheses. The toolbar also shows the options of the current tool, such as the style and size of new components.

| Tool | Use |
| --- | --- |
| Select (S) | Click a component, trace, or label to select it, or Ctrl+click (Command+click on a Mac) to add it to the selection or remove it from the selection. The toolbar then shows the options that the selected items share, and a change in the toolbar applies to every selected item. Press Delete to erase the selection. |
| Component (C) | Click a cell, or drag across cells, to place components with the chosen style and size. A new component replaces any component that the current layer already has on the cell. |
| Trace (T) | Click a component or an empty cell to start a trace, and then click to add each corner. A trace that starts at an empty cell starts at a terminal pad. Every segment of a trace follows one of the three grid axes, so the editor moves each corner to the nearest cell along an axis. To finish the trace, click a component, or double-click or press Enter to end the trace at a terminal pad. If you end a trace at the empty cell where it started, the editor draws a closed loop whose two ends join without terminal pads. Press Backspace to remove the last corner, or press Escape to discard the trace. |
| Label (L) | Point at a component, and click the side where the label goes, or the center of the component to put the label inside it. Then type the text, and press Enter to place the label or Escape to cancel. |
| Eraser (E) | Click a component, trace, or label, or drag across several, to erase them. Erasing a component also erases its label. When you erase the last component on a cell, the traces that start or end at the cell stay in the drawing, and they end at terminal pads on that cell. |
| Pan (H) | Drag to move a zoomed view. With any tool, you can also pan by dragging with the right or middle mouse button, or by dragging while you hold the space bar. |
| Move to layer (F) | Click a component or trace to move it to the current layer. |

A component's size is a multiple of the Component radius setting, which is independent of the grid's pitch. A large component can therefore cover several cells of a fine grid.

When a trace ends at a component, the trace tool's "End at a component" option decides how the trace ends. Pad ends the trace at a terminal pad inside the component, and Border stops every line of the trace at the component's border. The option does not change a trace that ends at a filled component, because the library always stops such a trace at the component's border.

Several traces can leave or enter the same side of a component, even if they belong to different layers. Their lines then form one bundle that is centered on that side. The traces in the bundle are ordered by where they go, so that they do not cross, and each trace moves to its place in the bundle at its other end at a turn, or with a short jog if it has no turn to use. Traces that start or end at the same empty cell, and that leave or enter it in the same direction, also form a bundle, so that their lines and terminal pads stay apart. If a trace runs through an empty cell where another trace starts or ends, the editor draws the two traces side by side. The longer trace then jogs back to the center of the grid line once the shorter trace has ended, so that it still arrives at the center of its destination. If a trace ends at an empty cell where another trace turns or crosses from a different direction, the editor moves the passing trace aside at that cell so that it does not touch the terminal pad. The traces of a hidden layer do not take up room in the bundles.

If the library rejects part of the drawing, for example because the lines of a trace do not fit inside a small component, the editor outlines the trace in red and shows the error. It keeps showing the last image that rendered until you fix the problem.

#### Labels

Each component can have one label, which belongs to the component's layer. While you point at a component with the label tool, the editor highlights the sextant of the component that faces the pointer, and a click puts the label beside that side. The pointer can also rest in the gap around the component. If you point at the center of the component instead, the editor highlights a small hexagon there, and a click puts the label inside the component. A filled component cannot hold a label inside it.

A click on another side of a labeled component moves its label there, and a click on a label opens its text for editing. If you clear the text, the editor erases the label. You can also select labels with the select tool and change their text in the toolbar.

The renderer places each label exactly where you put it, and it checks that the label does not come closer than the Label clearance setting to a component, a trace, another label, or the canvas edge. If a label does not fit, the renderer leaves it out of the image, and the editor marks the label's place in red and names the label below the canvas. The Labels settings also set the font family and size, the distance between a component and its label, the padding around the text, and an optional color for every label. If you do not set that color, each label uses the color of its layer. The SVG names the font family but does not embed the font, so the SVG viewer looks up the font on its own system.

A label's side is tied to the grid, so changing the hexagon orientation keeps each label on the side that faces the same neighboring cell.

#### Layers

Layers let you draw in more than one color and stack components on top of each other. A drawing can have up to 8 layers, and each layer has a name, a color, and an optional glow. The tools draw on the layer that you select in the Layers list.

The server renders each layer as one `hexgrid.Layer` of the scene, in order from the bottom layer to the top layer. Each layer can hold its own component on a cell, so you can draw a small component on a higher layer inside a larger one on a lower layer, in the same way that the PCB generator draws its power cores inside its contacts. A trace attaches to a cell rather than to a particular component, so a trace on one layer can end at a component on another layer.

The eye button hides a layer, and Save SVG leaves hidden layers out of the image. Deleting a layer erases its components, traces, and labels. If the deletion leaves a cell empty, the traces of other layers that end at that cell end at terminal pads there instead.

#### Saving and opening designs

Save SVG downloads the rendered image. The SVG also records the drawing itself, so Open SVG can load the file back into the editor later.

Open SVG can also open an image from any generator. A generator's SVG records the options and seed that produced it instead of a drawing, so the server runs the generator again with those options and converts the result into layers. The bottom layer holds the generator's base layer, and each layer above it holds one of the generator's accent layers, such as Power or Intrusion. The Open in Editor button of a generator page uses the same conversion. The conversion keeps each label of the generator's image on the side where the generator placed it, with its final text, such as `CAPACITOR 1`. The conversion has two limitations:

- If a different version of the generator made the SVG, the regenerated design can differ from the image. The editor still opens the design, and it shows a warning.
- Some generators attach traces to cells where no layer draws a component. The editor puts invisible components on those cells in a hidden layer named "Hidden anchors." The traces stop at the borders of those components, as they do in the generator's image. Without the components, the traces would start or end at terminal pads.

Opening a design replaces the current drawing and its settings. Undo brings back both the previous drawing and the previous settings.

#### Undo, clearing, and resetting

Undo (Ctrl+Z) and Redo (Ctrl+Y or Ctrl+Shift+Z) cover every change to the drawing and the layers, but they do not cover changes in the settings panel. Clear erases the drawing and keeps the settings. Reset starts over: it erases every component, trace, and label, deletes every layer except a default Base layer, and restores the default settings, such as the canvas size, the grid's pitch, and the colors. Undo reverses a reset, and it brings back both the drawing and the settings that were in place before the reset.

The editor saves the drawing and the settings in the browser's local storage, so you do not lose your work when you reload the page.

### HTTP API

The pages use the following routes. You can also call the APIs directly.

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
| `GET /hive` | The hive generator page. |
| `GET /contour` | The contour map generator page. |
| `GET /landscape` | The landscape generator page. |
| `GET /fault` | The fault generator page. |
| `GET /pulse` | The pulse generator page. |
| `GET /virus` | The virus generator page. |
| `GET /editor` | The editor. |
| `POST /api/circuit/generate` | The circuit generation API. |
| `POST /api/pcb/generate` | The PCB generation API. |
| `POST /api/district/generate` | The district map generation API. |
| `POST /api/truchet/generate` | The Truchet tile generation API. |
| `POST /api/drainage/generate` | The drainage network generation API. |
| `POST /api/dendrite/generate` | The dendrite generation API. |
| `POST /api/vault/generate` | The data vault generation API. |
| `POST /api/sigil/generate` | The sigil generation API. |
| `POST /api/hive/generate` | The hive generation API. |
| `POST /api/contour/generate` | The contour map generation API. |
| `POST /api/landscape/generate` | The landscape generation API. |
| `POST /api/fault/generate` | The fault generation API. |
| `POST /api/pulse/generate` | The pulse generation API. |
| `POST /api/virus/generate` | The virus generation API. |
| `POST /api/editor/render` | The editor's rendering API. |
| `POST /api/editor/import` | The API that converts a generator's SVG into an editor layout. |

Each API accepts one JSON object and returns an SVG string. A generator API takes the fields of the generator's `Options` type, such as `Width` or `BaseColor`, and the server matches the field names without regard to case. If a request leaves out a field, the server uses the value from the generator's `DefaultOptions`. The server rejects a request that contains an unknown field.

A generator request has two more fields that control the seed. `Seed` holds the seed as a string, and `SeedSet` tells the server to use that seed instead of a random one. The circuit API also differs from the other APIs in two ways. It takes `TrackCountWeights` as a comma-separated string, and it uses `FontColor` only if the request sets `FontColorSpecified` to true.

### Limits

The server limits how much work one request can cause. It rejects a request with status `400` in the following cases:

- The request body is larger than 1 MiB.
- The canvas is wider or taller than 100 inches, or a contour map's canvas covers more than 2,500 square inches. The contour generator builds its terrain at a fixed resolution, so its cost grows with the area of the canvas, whatever the pitch.
- A landscape's world covers more than 6,400 square kilometers, or a landscape would cast more than 1,500,000 rays. The landscape generator builds its terrain at a fixed resolution, so its cost grows with the area of the world, and it casts the square of `Samples` rays through each lattice cell.
- The canvas would hold more than about 250,000 lattice cells at the requested pitch, or building the lattice would require examining more than 4,000,000 positions. The second limit applies mainly to long, narrow canvases.
- A count option, such as the number of components, clusters, connections, power sources, or districts, exceeds the server's limit for that option.
- An editor layout has more than 8 layers, 10,000 components, 10,000 traces, or 10,000 labels, or it has a trace with more than 8 lines, a component larger than 10 times the component radius, or a label longer than 256 characters.

The server runs at most one generation per CPU at a time, across all generators. Each request has 30 seconds to wait for its turn and to finish generating. The server returns status `503` if the time runs out while the request waits, and status `504` if the time runs out during generation.

## Working on the program

### Source layout

The program keeps each subcommand in its own package under `internal/`:

| Path | Contents |
| --- | --- |
| [`main.go`](main.go) | The root command, which adds every subcommand. |
| `internal/<name>cmd/` | One package for each generator subcommand, such as [`internal/circuitcmd/`](internal/circuitcmd). Each package defines its subcommand's flags, passes the options to the generator, and writes the SVG file. |
| [`internal/servecmd/`](internal/servecmd) | The `serve` subcommand. It holds the HTTP routes, the handlers and request type of each page, and the editor's render and import APIs. |
| [`internal/servecmd/web/`](internal/servecmd/web) | The HTML templates of the pages, the pages' scripts in `static/`, and the card images of the landing page. The program embeds these files when you build it. |
| [`internal/flagvalue/`](internal/flagvalue) | The parsers for seeds and comma-separated lists, which the generator subcommands and the circuit page share. |

### How the web pages are built

The server renders each page from a Go template in [`web/`](internal/servecmd/web) and serves the page's script from [`web/static/`](internal/servecmd/web/static). The server's content security policy forbids inline scripts, so the templates contain no JavaScript. When a script needs data from the server, such as the page's default request or its color presets, the template writes the data into a JSON block in the page, and the script reads the block.

All generator pages share one layout. [`layout.html`](internal/servecmd/web/layout.html) holds the markup, [`page.html`](internal/servecmd/web/page.html) holds the style, and [`static/generator.js`](internal/servecmd/web/static/generator.js) holds the script that sends the settings to the generator's API and shows the result. A page's own template, such as `pcb.html`, defines only the parts that differ from page to page, such as the title and the settings sections, and the comment at the top of `layout.html` lists those parts. The page's script, such as `static/pcb.js`, passes the page's own settings to `createGeneratorPage` in `generator.js`.

The color presets that every page shares are defined in `sharedColorPresets` in [`presets.go`](internal/servecmd/presets.go). Each page builds its Default colors preset from its generator's `DefaultOptions`.

### Adding a generator page

To add a page for a new generator, follow the pattern of an existing page, such as the PCB page:

1. Add `internal/servecmd/<name>.go` with the page's request type and its page and generation handlers, and register both routes in [`serve.go`](internal/servecmd/serve.go).
2. Add the page's template as `web/<name>.html` and its script as `web/static/<name>.js`.
3. Add an entry to `generatorPages` in [`landing.go`](internal/servecmd/landing.go), so that the landing page and the navigation bar list the page.
4. Add a command that writes `<name>.svg` to the card-image script that the next section describes, and run the script.

### Card images

The cards on the landing page show example images, which are SVG files in [`web/images/`](internal/servecmd/web/images). The program embeds these files, so after you change a generator's output, regenerate the images with [`generate.sh`](internal/servecmd/web/images/generate.sh) and rebuild `hexgrid`:

```sh
cmd/hexgrid/internal/servecmd/web/images/generate.sh
```

Run `make images` in the repository root to regenerate these images together with the example images of every generator.

The script does not regenerate `editor.svg`, because no generator draws that image. It is a drawing that was saved from the editor. To change it, open it in the editor with Open SVG, edit it, and save it back to `editor.svg`.
