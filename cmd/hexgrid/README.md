# The `hexgrid` program

`hexgrid` is the command-line program of this repository. It has one subcommand for each generator, which writes one SVG file. The `screen` subcommand renders a design as a photo of a lit screen, and the `serve` subcommand runs the web interface and the editor.

This document is the reference for the program. It lists the flags of every subcommand, describes the web interface and its API, and explains how the program's source is organized. If you are new to hexgrid, start with the [repository README](../../README.md), which explains the ideas that the flags refer to, and then read the README of the generator that you want to use.

## Run the program

Build the program from the root of the repository, and then run a subcommand:

```sh
go build -o hexgrid ./cmd/hexgrid
./hexgrid sigil --seed 42 -o sigil.svg
```

You can also run the program without building it first, as in `go run ./cmd/hexgrid sigil -o sigil.svg`.

Run `hexgrid help <subcommand>` to print a subcommand's flags with their defaults. The program builds that list from the same values that it uses, so the list is always current.

A few rules apply to every subcommand:

- Every length is in inches, unless the flag's description names another unit.
- A Boolean flag that is on by default turns off when you pass it with `=false`, as in `--traces=false`.
- `--seed` takes an integer. It also accepts `random`, which is the default and picks a new seed for each run.
- The program exits with status 1 for every error, including an invalid flag, a failed generation, and a file that it cannot write.

## Shared flags

Most generators share the following flags. The sections about the individual generators list only the flags that are particular to each generator, and the [defaults table](#defaults-of-the-shared-flags) after this one lists the defaults that differ from generator to generator.

| Flag | Default | Description |
| --- | --- | --- |
| `-o`, `--output` | `<generator>.svg` | File to write. The circuit generator writes `circuit_motif.svg` by default. |
| `-W`, `--width`, `-H`, `--height` | varies | Canvas size. |
| `--top-width`, `--bottom-width` | `0`, `0` | Widths of the top and bottom edges of the design. A width of 0 uses the full canvas width. |
| `--orientation` | `pointy` | Hexagon orientation, either `pointy` or `flat`. |
| `--background` | `none` | Canvas fill. `none` and `transparent` leave the canvas transparent. |
| `--base-color`, `--accent-color` | varies | Colors of most of the design and of the feature that the generator highlights. |
| `--base-glow`, `--accent-glow` | varies | Turn on the neon glow of the base-color parts and of the accent-color parts. |
| `--base-glow-blur-radius`, `--base-glow-opacity` | varies | Blur radius and opacity, from 0 to 1, of the base glow. |
| `--accent-glow-blur-radius`, `--accent-glow-opacity` | varies | Blur radius and opacity, from 0 to 1, of the accent glow. |
| `--base-glow-style`, `--accent-glow-style` | `soft` | How each glow looks: `soft` puts a blur behind the lines, `laser` draws white lines with a glowing colored edge, and `crisp` is `laser` without the blur, so it ignores the blur radius and the opacity. |
| `--pitch` | varies | Distance between the centers of neighboring cells. Most generators size their components in proportion to it. |
| `--component-stroke-width` | varies | Outline width of the components. |
| `--component-middle-hexagon-scale`, `--component-inner-hexagon-scale` | `0.6`, `0.34` | Sizes of the inner outlines of double and triple components, relative to the outer outline. They must satisfy 0 < inner < middle < 1. |
| `--trace-stroke-width`, `--trace-spacing` | varies | Width of each trace, and the distance between the centers of neighboring parallel traces. |
| `--node-radius` | varies | Radius of the terminal pads. |
| `--terminal-style` | `hollow` | How the terminal pads look: `hollow`, `solid`, or `none`, which ends the traces without pads. |
| `--show-background-grid` | `false` | Draws the cells of the grid faintly behind the design. |
| `--grid-color`, `--grid-stroke-width` | `--base-color`, varies | Color and outline width of the background grid. |
| `--grid-scale` | `0.92`, or `0.9` for pcb and motherboard | Size of the background hexagons, as a fraction of a full cell. At 1, neighboring hexagons share their edges. |
| `--background-tiles` | `none` | Tiles behind the design: `none`; `mosaic`, which fills each cell with a random shade of `--tile-color`; or `regions`, `shield`, or `holo`, which show the parts of the design. `--seed` also selects the shades and the damage. |
| `--tile-color`, `--tile-variation` | `#20202a`, `0.45` | Color that the shades of the `mosaic` and `regions` tiles vary around, and how far their lightness varies, greater than 0 and at most 1. |
| `--tile-scale` | `0.95` | Size of the `mosaic` and `regions` tiles, as a fraction of a full cell. At 1, neighboring tiles touch. |
| `--tile-opacity` | `0.6` | Opacity of the `shield` and `holo` tiles, greater than 0 and at most 1. |
| `--tile-damage` | `0` | How much of the `holo` tiles is broken, from 0 to 1. |
| `--frame` | `none` | Border with text around the design: `none`; `schematic`, a technical drawing with a title block; or `hud`, corner brackets with lines of text. |
| `--frame-title`, `--frame-subtitle` | from the design | Title and subtitle of the frame. An empty text hides them. |
| `--frame-label` | none | Text of one label of the frame, as `NAME=TEXT`. You can repeat the flag. An empty text hides the label, and a new name adds one. The frame has room for 8 facts. |
| `--wear` | `0` | How worn the print looks, from 0 to 1. |
| `--seed` | `random` | Seed of the random choices. |

Not every generator has every shared flag:

- Every generator has the output, canvas, outline, background, frame, wear, and seed flags. Every generator except the PCB, motherboard, city, kowloon, console, stack, and containment generators can use both orientations. The city, kowloon, stack, and containment generators always use the flat orientation, and the other three always use the pointy one. The rupture and collision generators use the flat orientation by default.
- The circuit generator draws in one color and always draws its background grid, so it has its own color and size flags instead of the shared ones.
- The motherboard, breakout, kowloon, console, stack, core, rupture, containment, collision, serpent, void, and deco generators draw no terminal pads, so `--terminal-style` has no effect there. The kowloon, stack, core, rupture, collision, and serpent generators draw no bundles either, so `--trace-spacing` has no effect there. The PCB generator draws pads only at the ends of its pad branches and its stub traces.
- The kowloon generator has three more colors than the others, with the flags `--second-color`, `--third-color`, and `--lamp-color`. Its accent glow applies to everything that is lit.
- The rupture generator has a third color with the flag `--second-color`, for some of the lines. The base glow also applies to it. It draws no double or triple components, so `--component-middle-hexagon-scale` and `--component-inner-hexagon-scale` have no effect there.
- The containment and collision generators also have a third color with the flag `--second-color`, to which the base glow applies, and no double or triple components.
- The void generator draws no double or triple components, so `--component-middle-hexagon-scale` and `--component-inner-hexagon-scale` have no effect there. It mixes the base color and the accent color where the light of the void reaches the traces.
- The deco generator has three more colors than the others, with the flags `--second-color`, `--third-color`, and `--fourth-color`. Its accent glow applies to all displays. It draws no double or triple components, so `--component-middle-hexagon-scale` and `--component-inner-hexagon-scale` have no effect there. Its panels do not follow the grid, so `--pitch` affects only the background grid and the tiles.
- The landscape generator has four colors instead of a base color and an accent color, and it has no glow styles and no background tiles. Of the size flags, it has only `--pitch` and `--component-stroke-width`.
- The hive and contour generators have no terminal pads, no double or triple components, and no background grid. Of the size flags, they have only `--pitch`, `--component-stroke-width`, `--trace-stroke-width`, and `--trace-spacing`.

### Defaults of the shared flags

| Generator | Canvas | Base color | Accent color | Glow on by default | Pitch |
| --- | --- | --- | --- | --- | --- |
| circuit | 10 × 8 | `#C7834A` (`--color`) | none | none | `0.62` (`--routing-pitch`) |
| pcb | 10 × 8 | `#396CF8` | `#FF6A00` | none | `0.5` |
| motherboard | 10 × 8 | `#396CF8` | `#FF6A00` | none | `0.5` |
| breakout | 10 × 8 | `#D6336C` | `#F2C230` | none | `0.1` |
| district | 10 × 8 | `#396CF8` | `#E0399A` | none | `0.22` |
| city | 10 × 8 | `#2BB3C0` | `#FF3FB4` | none | `0.15` |
| kowloon | 10 × 14 | `#4F6FB0` | `#FF2F92` | none | `0.09` |
| console | 10 × 8 | `#E8961E` | `#FF3B30` | none | `0.1` |
| stack | 8 × 12 | `#7B5CF0` | `#2FD6A3` | none | `0.1` |
| truchet | 10 × 8 | `#20C4B0` | `#F2A541` | none | `0.16` |
| drainage | 10 × 8 | `#4C9BE8` | `#E8E04C` | none | `0.16` |
| dendrite | 10 × 8 | `#A66CFF` | `#7DF9FF` | none | `0.16` |
| vault | 10 × 8 | `#3DDC97` | `#FF2E63` | none | `0.16` |
| sigil | 10 × 10 | `#F2C14E` | `#B15EFF` | none | `0.18` |
| core | 10 × 10 | `#1FA7C9` | `#FF6B2C` | none | `0.1` |
| serpent | 16 × 9 | `#E8364B` | `#F2A922` | none | `0.065` |
| hive | 10 × 8 | `#F2B035` | `#3DF2FF` | accent | `0.12` |
| contour | 10 × 8 | `#F2B035` | `#3DF2FF` | accent | `0.1` |
| landscape | 10 × 6 | four colors | | sun | `0.05` |
| fault | 10 × 8 | `#2B7A8C` | `#FF4D6D` | accent | `0.1` |
| rupture | 10 × 14 | `#22C4D6` | `#FF3A30` | none | `0.08` |
| containment | 10 × 14 | `#1FD0F0` | `#FF2A86` | none | `0.08` |
| collision | 10 × 14 | `#1FD0F0` | `#FF2A86` | none | `0.08` |
| void | 16 × 9 | `#6468C8` | `#FFC070` | none | `0.085` |
| deco | 16 × 9 | `#CDB284` | `#FF2F7E` | none | `0.1` |
| pulse | 10 × 8 | `#2B7A8C` | `#FF4D6D` | accent | `0.12` |
| virus | 10 × 8 | `#1C71D8` | `#E01B24` | accent | `0.18` |

The sizes of the lines, the glow settings, and the other shared defaults that this table leaves out differ slightly between generators. Run `hexgrid help <generator>` to see them.

## Generator flags

Each of the following sections names the generator's README, which explains how the generator works, and lists the generator's own flags.

### `hexgrid circuit`

Draws a circuit board in one color. See the [circuit README](../../generators/circuit/README.md).

| Flag | Default | Description |
| --- | --- | --- |
| `--color` | `#C7834A` | Color of the components, traces, and terminal pads. |
| `--grid-color` | `--color` | Color of the background grid. |
| `--component-count` | `18` | Number of components. |
| `--component-radius` | `0.4` | Radius of the largest components. Other components are smaller. |
| `--detail-prob` | `0.48` | Probability, from 0 to 1, that a large component receives nested hexagons. |
| `--connections` | `18` | Target number of trace bundles. |
| `--max-parallel` | `3` | Largest number of traces in a bundle. |
| `--track-count-weights` | `11.1111,44.44445,44.44445` | Percentage weights of bundles of 1 through `--max-parallel` traces. The list needs one value for each size, and the values must add up to 100. |
| `--parallel-spacing` | `0.035` | Distance between neighboring traces in a bundle. |
| `--stroke-width`, `--trace-width` | `0.012`, `0.008` | Outline width of the components, and width of the traces. |
| `--node-radius` | `0.014` | Radius of the terminal pads. |
| `--terminal-style` | `hollow` | How the terminal pads look: `hollow`, `solid`, or `none`, which ends the traces without pads. |
| `--trace-clearance` | `0.025` | Extra space that the router keeps between a trace and other traces or components. |
| `--routing-pitch` | `0.62` | Distance between the centers of neighboring cells. |
| `--grid-radius`, `--grid-gap`, `--grid-width` | `0.33255`, `0.04`, `0.004` | Radius of the background hexagons, gap between them, and width of their outlines. |
| `--omit-partial-grid-hexagons` | `false` | Leaves out the background hexagons that the canvas edge would cut. |
| `--max-route-steps`, `--route-attempts` | `24`, `12` | Longest route that the router searches, in grid steps, and number of attempts for each pair of components. |
| `--generation-attempts` | `4` | Number of seeds, from 1 to 20, that the generator tries before it gives up. |
| `--show-labels` | `false` | Adds labels beside some of the components. Labels need Fontconfig. |
| `--label-words` | built-in list | Comma-separated words that the labels use. |
| `--label-probability` | `0.35` | Probability that a component receives a label. |
| `--label-font`, `--label-font-size` | `monospace`, `8` | Font family of the labels, and their size in points. |
| `--font-color` | `--color` | Color of the labels. |
| `--label-distance` | `0.025` | Gap between a component and its label. |
| `--label-inside-components` | `false` | Lets a label go inside its component if it fits nowhere outside. |

The routing pitch must leave room for the background hexagons and the gap between them. If you leave out `--routing-pitch`, the program raises the pitch as far as the grid flags require. If you pass `--routing-pitch`, the program uses your value and reports an error if it is too small.

### `hexgrid pcb`

Draws a circuit board with power feeds. See the [PCB README](../../generators/pcb/README.md).

| Flag | Default | Description |
| --- | --- | --- |
| `--component-count`, `--cluster-count` | `38`, `6` | Number of components, not counting the power contacts, and number of clusters. |
| `--min-components-per-cluster` | `1` | Fewest components in a cluster. |
| `--component-radius` | `0.26` | Radius of the components. |
| `--component-min-radius`, `--component-max-radius` | `0`, `0` | Range of random component radii. A bound of 0 uses `--component-radius`. |
| `--connections` | `18` | Target number of extra signal traces inside the clusters. |
| `--max-parallel` | `3` | Largest number of traces in a bundle, from 1 to 3. |
| `--top-power-source-count`, `--bottom-power-source-count` | `10`, `10` | Number of power contacts along the top and bottom edges. |
| `--min-power-sources-per-cluster`, `--max-power-sources-per-cluster` | `1`, `1` | Range of the number of power feeds that each cluster receives, from 0 to 6. |
| `--power-source-spacing` | `separated` | `separated` leaves an empty cell between neighboring contacts, and `adjacent` packs them together. |
| `--power-source-style` | `single` | Outline of the contacts, either `single` or `double`. |
| `--power-source-component-radius` | `0.26` | Radius of the contacts. |
| `--connector-inset` | `0.25` | Gap between each row of contacts and its edge of the canvas. |
| `--constrain-components-to-power-source-span` | `false` | Keeps the components and traces between the leftmost and rightmost contacts that receive a feed. |
| `--inter-cluster-traces` | `false` | Adds accent-colored traces between clusters. |
| `--component-branch-count`, `--pad-branch-count` | `0`, `0` | Target numbers of branches that end at components and at terminal pads. |
| `--decorative-trace-count` | `0` | Target number of short traces that run beside a power feed or an inter-cluster trace. |
| `--decorative-trace-min-length`, `--decorative-trace-max-length` | `4`, `10` | Range of the length of a decorative trace, in grid steps. |
| `--decorative-trace-max-bends` | `3` | Most bends in a decorative trace. |
| `--omit-partial-grid-hexagons` | `false` | Leaves out the background hexagons that the canvas edge would cut. |
| `--route-attempts` | `12` | Number of passes at routing every power feed for each arrangement of the components. |
| `--generation-attempts` | `4` | Number of seeds, from 1 to 20, that the generator tries before it gives up. |

The two rows of contacts together must hold at least `--cluster-count` × `--min-power-sources-per-cluster` contacts, because every feed needs its own contact.

### `hexgrid motherboard`

Draws a circuit board whose clusters of components cover the whole board. See the [motherboard README](../../generators/motherboard/README.md).

| Flag | Default | Description |
| --- | --- | --- |
| `--cluster-count` | `6` | Number of clusters. |
| `--min-components-per-cluster`, `--max-components-per-cluster` | `8`, `14` | Range of the number of components in each cluster. |
| `--component-min-size`, `--component-max-size` | `0.39`, `0.494` | Range of the random radius of each component, as fractions of `--pitch`. |
| `--cluster-hue-variation` | `12` | Largest hue rotation of a cluster's color from the base color, in degrees. |
| `--top-power-source-count`, `--bottom-power-source-count` | `10`, `10` | Number of contacts along the top and bottom edges. |
| `--min-power-sources-per-cluster`, `--max-power-sources-per-cluster` | `1`, `1` | Range of the number of power feeds that each cluster receives. |
| `--power-source-size` | `0.52` | Radius of the contacts, as a fraction of `--pitch`. |
| `--separate-power-sources` | `true` | Leaves at least one empty cell between neighboring contacts. |
| `--connections` | `12` | Target number of extra signal traces inside the clusters. |
| `--inter-cluster-traces` | `0` | Target number of accent-colored traces between neighboring clusters. |
| `--max-parallel` | `3` | Largest number of lines in a trace. |
| `--filler-density` | `0` | Share, from 0 to 1, of the filler traces that fit to add. |
| `--filler-max-lines` | `3` | Largest number of lines in a filler trace. |
| `--filler-via-size` | `0.182` | Radius of the vias at the ends of the filler traces, as a fraction of `--pitch`. |
| `--filler-color` | `--base-color` | Color of the filler before its hue variation. |
| `--filler-hue-variation` | `12` | Largest hue rotation of the filler color, in degrees. All the filler shares one rotation. |

### `hexgrid breakout`

Draws a circuit board whose traces branch out from a few chips. See the [breakout README](../../generators/breakout/README.md). One step is the length of `--pitch`.

| Flag | Default | Description |
| --- | --- | --- |
| `--min-chips`, `--max-chips` | `2`, `8` | Range of the number of chips, from 1 to 100. The board has fewer if there is no room. |
| `--min-chip-size`, `--max-chip-size` | `2`, `6` | Range of the distance from the center of a chip to its sides, from 2 to 30 steps. |
| `--connector-count` | `2` | Number of connectors that the generator tries to place along the edges, from 0 to 50. |
| `--min-pad-spacing`, `--max-pad-spacing` | `3`, `5` | Range of the distance between neighboring pads, from 3 to 12 steps. Each area of the board has its own distance. |
| `--part-share` | `0.07` | Share of the pads that are larger parts, from 0 to 1. |
| `--wander` | `0.5` | How much the traces wander on their way, from 0 to 1. |
| `--max-trace-lines` | `4` | Largest number of parallel traces in a bundle, from 1 to 5. |
| `--accent-share` | `0.2` | Approximate share of the pads that connect to an accent-colored branch, from 0 to 1. |
| `--reach` | `0` | About how far the branches grow from a chip, as a share of the shorter side of the canvas, from 0.05 to 3. With 0, they fill the board. On a tall or wide canvas, the branches need more than 1 to get to all edges. With a reach, the board has no connectors. |
| `--center-chip` | `false` | Puts the first chip at the center of the canvas. If there are several chips, it is the largest one. |
| `--filled-chips` | `false` | Fills the chips and the junctions with light. |
| `--ring-count` | `0` | Number of large rings around the first chip, from 0 to 12. |
| `--scatter` | `0` | How many small hexagons lie in the empty parts of the board, from 0 to 1. |
| `--light-output` | none | Also writes an SVG that shows only the light that each part gives off, to this file. See [Light](../../generators/breakout/README.md#light). |
| `--trace-light`, `--signal-light`, `--pad-light`, `--chip-light`, `--core-light`, `--ring-light`, `--scatter-light`, `--tile-light` | `0.8`, `1`, `1`, `1`, `0.65`, `0.9`, `0.8`, `0.35` | Brightness of the parts of the board in `--light-output`, from 0 to 1. |

### `hexgrid district`

Draws a map of a city. See the [district README](../../generators/district/README.md).

| Flag | Default | Description |
| --- | --- | --- |
| `--district-count` | `9` | Number of districts. |
| `--grid-weight`, `--hub-weight`, `--industrial-weight`, `--park-weight` | `4`, `2`, `2`, `1` | Relative frequencies of the four district styles. |
| `--border-lines` | `2` | Number of parallel traces in each border, from 1 to 3. |
| `--border-step` | `3` | Shortest run of a border between two turns, from 1 to 4 grid steps. |
| `--building-density` | `0.55` | Probability that a free cell in a street-grid district holds a building. |
| `--min-street-spacing`, `--max-street-spacing` | `2`, `4` | Range of the distance between streets in a street-grid district, from 2 to 8 grid steps. |
| `--light-output` | none | Also writes an SVG that shows only the light that each part gives off, to this file. See [Light](../../generators/district/README.md#light). |
| `--border-light`, `--junction-light`, `--landmark-light`, `--building-light`, `--avenue-light`, `--street-light`, `--node-light`, `--tile-light` | `1`, `1`, `1`, `0.8`, `0.8`, `0.4`, `0.5`, `0.35` | Brightness of the parts of the city in `--light-output`, from 0 to 1. The district README says which parts each flag sets. |

### `hexgrid city`

Draws an isometric city. See the [city README](../../generators/city/README.md). One step is the length of `--pitch`.

| Flag | Default | Description |
| --- | --- | --- |
| `--layout` | `page` | `page` fills the canvas, and `block` draws a square piece of the city on a base. |
| `--district-count` | `8` | Approximate number of districts. With `page`, it is the number that the ground on the canvas would hold if no building hid any of it. |
| `--downtown-weight`, `--housing-weight`, `--industrial-weight`, `--data-weight`, `--park-weight` | `3`, `3`, `2`, `1`, `2` | Relative shares of the ground that the five kinds of districts cover. |
| `--min-buildings`, `--max-buildings` | `2`, `6` | Range of the number of buildings that the generator tries to fit in each district. |
| `--min-height`, `--max-height` | `4`, `30` | Range of the building heights, from 2 to 120 steps. |
| `--street-width` | `3` | Width of the streets inside the districts, from 2 to 8 steps. The highways are wider. |
| `--window-density` | `0.6` | How many of the windows exist, from 0 to 1. |
| `--outline-lines` | `2` | Number of parallel traces along the edges where a building stands in front of something else, from 1 to 3. |
| `--highway-lines` | `3` | Number of parallel traces in each highway, from 0 to 3. |
| `--light-output` | none | Also writes an SVG that shows only the light that each part gives off, to this file. See [Light](../../generators/city/README.md#light). |
| `--window-light`, `--dark-window-light`, `--lamp-light`, `--power-line-light`, `--highway-light`, `--edge-light`, `--detail-light`, `--ground-light`, `--tile-light` | `1`, `0.1`, `0.6`, `1`, `0.9`, `0.3`, `0.2`, `0.1`, `0.4` | Brightness of the parts of the city in `--light-output`, from 0 to 1. The city README says which parts each flag sets. |

### `hexgrid kowloon`

Draws a crowded neighborhood under neon signs. See the [kowloon README](../../generators/kowloon/README.md).

| Flag | Default | Description |
| --- | --- | --- |
| `--place` | `auto` | `alley`, `market`, `courtyard`, `canal`, `railway`, `stairs`, `side-alley`, `inside-corner`, `street-corner`, or `cutaway`. With `auto`, the seed chooses one of them. |
| `--sign-count` | `14` | Number of signs that the generator tries to hang on the walls and in the alleys, from 0 to 200. |
| `--busyness` | `0.6` | How much of the walls is lit and open, from 0 to 1. |
| `--reflections` | `faint` | `faint` puts a halftone of small dots on the ground around each light, and `none` leaves it out. |
| `--words` | built-in list | Words that the signs spell in their invented alphabet, separated by commas. You can repeat the flag. Each word has 1 to 10 letters from A to Z. |
| `--second-color`, `--third-color` | `#27E0F0`, `#FF4A3A` | The other two colors of the signs. |
| `--lamp-color` | `#FFB02E` | Color of most lit windows and of some of the signs. |
| `--light-output` | none | Also writes an SVG that shows only the light that each part gives off, to this file. See [Light](../../generators/kowloon/README.md#light). |
| `--sign-light`, `--window-light`, `--shop-light`, `--lamp-light`, `--scenery-light`, `--edge-light`, `--detail-light`, `--ground-light`, `--reflection-light`, `--tile-light` | `1`, `0.45`, `0.6`, `1`, `1`, `0.5`, `0.5`, `0.5`, `0.25`, `0.35` | Brightness of the parts of the picture in `--light-output`, from 0 to 1. The kowloon README says which parts each flag sets. |

### `hexgrid console`

Draws the control console of an unknown machine. See the [console README](../../generators/console/README.md).

| Flag | Default | Description |
| --- | --- | --- |
| `--light-output` | none | Also writes an SVG that shows only the light that each part gives off, to this file. See [Light](../../generators/console/README.md#light). |
| `--arrangement` | `auto` | `mosaic`, `hero`, `core`, `cockpit`, or `rack`. With `auto`, the seed chooses one of them. |
| `--main-display` | `auto` | What the largest panel shows: `radar`, `diagram`, or `scopes`. With `auto`, the seed chooses. A rack has no main display. |
| `--panel-count` | `22` | Approximate number of panels, from 1 to 1000. |
| `--gap` | `4` | Distance between the panels, from 2 to 10 grid rows. |
| `--wiring` | `patch-bays` | `patch-bays` wires the panels to patch bays, `all` wires every panel to its neighbors, and `none` draws no ribbons. |
| `--ribbon-lines` | `3` | Number of traces in each ribbon, from 1 to 6. A ribbon has fewer if there is no room. |
| `--min-accent-share`, `--max-accent-share` | `0.15`, `0.6` | Range of the share of the powered area that uses the accent color, from 0 to 1. |
| `--min-unpowered-share`, `--max-unpowered-share` | `0`, `0.45` | Range of the share of the panels that have no power, from 0 to 1. About half of the seeds use the minimum. |
| `--button-weight`, `--keypad-weight`, `--lamp-weight`, `--meter-weight` | `2`, `3`, `2`, `3` | How often these instruments appear, relative to the others, from 0 to 1000. |
| `--bar-weight`, `--slider-weight`, `--scope-weight`, `--radar-weight` | `2`, `2`, `3`, `1` | The same for these instruments. |
| `--diagram-weight`, `--log-weight`, `--vent-weight` | `2`, `2`, `1` | The same for these instruments. |
| `--patch-weight` | `2` | The same for panels with loose patch cords. `--wiring patch-bays` ignores it and places its own patch bays. |
| `--labels` | `true` | Gives most of the larger panels a name. Pass `--labels=false` to turn the labels off. |
| `--label-font`, `--label-font-size` | `monospace`, `7` | Font family and size, in points, of the labels. |
| `--lamp-light`, `--connector-light` | `1`, `1` | Brightness of the solid hexagons in `--light-output`, from 0 to 1. Lamps belong to the instruments and labels, and connectors are where the ribbons meet the panels. |
| `--panel-light`, `--edge-light`, `--line-light` | `0.6`, `1`, `0.85` | Brightness of the shield or holo tiles, of the edges of the panels, and of the other lines in `--light-output`, from 0 to 1. |
| `--unpowered-light` | `0.4` | Brightness of the panels without power in `--light-output`, from 0 to 1. Their color is dim, so even at 1 they are darker than the others. |

### `hexgrid stack`

Draws an exploded view of a machine. See the [stack README](../../generators/stack/README.md).

| Flag | Default | Description |
| --- | --- | --- |
| `--structure` | `auto` | `tower`, `tiles`, `stairs`, `pyramid`, `pair`, or `slabs`. With `auto`, the seed chooses one of them. |
| `--layer-count` | `5` | Number of layers, from 2 to 12. The stack has fewer if they do not fit on the canvas. |
| `--link-count` | `7` | Number of vertical links that the generator tries to draw from each layer, or from each tile of a layer, to the one above, from 0 to 100. |
| `--processor-weight`, `--memory-weight`, `--block-weight` | `2`, `2`, `3` | How often these raised kinds of layers appear, relative to the other kinds, from 0 to 1000. |
| `--heat-weight`, `--ribbon-weight`, `--mesh-weight`, `--routing-weight` | `2`, `2`, `2`, `2` | The same for the flat kinds of layers. |
| `--light-output` | none | Also writes an SVG that shows only the light that each part gives off, to this file. See [Light](../../generators/stack/README.md#light). |
| `--link-light`, `--hot-light`, `--signal-light`, `--lamp-light`, `--edge-light`, `--detail-light`, `--tile-light` | `1`, `0.6`, `0.9`, `0.6`, `0.5`, `0.5`, `0.4` | Brightness of the parts of the stack in `--light-output`, from 0 to 1. |

### `hexgrid truchet`

Draws winding curves and loops from Truchet tiles. See the [Truchet README](../../generators/truchet/README.md). Every probability ranges from 0 to 1.

| Flag | Default | Description |
| --- | --- | --- |
| `--straight-probability` | `0.3` | Probability that a tile has a straight line through its center. |
| `--outer-arc-probability` | `0.35` | Probability that an arc follows the tile's edge. |
| `--empty-tile-probability` | `0.04` | Probability that a tile has no routes. |
| `--min-lines`, `--max-lines` | `1`, `3` | Range of the number of parallel traces in a curve, from 1 to 3. |
| `--accent-loop-probability` | `0.25` | Probability that a closed loop uses the accent color. |
| `--via-probability` | `0.04` | Probability that a cell on a curve holds a small component. |
| `--center-probability` | `0.6` | Probability that a free tile center holds a component. |

### `hexgrid drainage`

Draws a network of streams. See the [drainage README](../../generators/drainage/README.md).

| Flag | Default | Description |
| --- | --- | --- |
| `--outlet-count` | `3` | Number of outlets, from 1 to 12. |
| `--outlet-edge` | `any` | Edge that holds the outlets: `any`, `top`, `bottom`, `left`, or `right`. |
| `--channel-threshold` | `4` | Area that must drain through a cell before it holds a stream, from 1 to 1000 cells. |
| `--channel-step` | `2` | Run of a stream between two places where it can turn or split, from 1 to 4 grid steps. |
| `--roughness` | `0.5` | Roughness of the terrain, from 0 to 1. |
| `--max-lines` | `3` | Number of parallel traces in the largest streams, from 1 to 3. |
| `--accent-rivers` | `3` | Number of basins, largest first, whose main stem uses the accent color, from 0 to 12. |

### `hexgrid dendrite`

Grows branching trees. See the [dendrite README](../../generators/dendrite/README.md).

| Flag | Default | Description |
| --- | --- | --- |
| `--growth` | `aggregation` | Growth algorithm, either `aggregation` or `colonization`. |
| `--root-count` | `1` | Number of roots, from 1 to 12. One tree grows from each root. |
| `--root-placement` | `center` | Where the roots go: `center`, `scattered`, `edge`, `top`, `bottom`, `left`, or `right`. |
| `--density` | `0.3` | Share of the canvas that the trees fill with `aggregation`, or density of the target points with `colonization`. |
| `--stickiness` | `1` | Probability, from 0.01 to 1, that a wandering particle sticks to a tree. Only `aggregation` uses it. |
| `--reach` | `5` | Distance at which a target point pulls on a branch, from 2 to 16. Only `colonization` uses it. |
| `--branch-threshold` | `4` | Size below which the generator removes a twig, from 1 to 1000 cells. |
| `--growth-step` | `1` | Run of a branch between two places where it can turn or fork, from 1 to 4 grid steps. |
| `--max-lines` | `3` | Number of parallel traces in the thickest branches, from 1 to 3. |
| `--accent-trees` | `1` | Number of trees, largest first, whose main branch uses the accent color, from 0 to 12. |

### `hexgrid vault`

Draws mazes inside concentric walls. See the [vault README](../../generators/vault/README.md).

| Flag | Default | Description |
| --- | --- | --- |
| `--vault-count` | `1` | Number of vaults, from 1 to 8. |
| `--walls` | `4` | Number of walls around each core, from 1 to 8. |
| `--gates-per-wall` | `2` | Number of gaps in each wall, from 1 to 4. |
| `--wall-lines` | `3` | Number of parallel traces in each wall, from 1 to 3. |
| `--corridor-step` | `2` | Width of the maze's passages, from 2 to 4 grid steps. |
| `--straightness` | `0.6` | Probability, from 0 to 1, that a passage continues straight ahead. |
| `--intrusion-routes` | `1` | Number of vaults, from 0 to 8, that receive an intrusion route. |
| `--trunks-per-vault` | `2` | Target number of trunk lines at each vault, from 0 to 6. |
| `--trunk-lines` | `2` | Number of parallel traces in each trunk line, from 1 to 3. |

### `hexgrid sigil`

Draws a symmetric emblem. See the [sigil README](../../generators/sigil/README.md).

| Flag | Default | Description |
| --- | --- | --- |
| `--symmetry` | `d6` | Symmetry of the design: `d6`, `d3`, `d2`, or `mirror`. |
| `--component-groups` | `8` | Number of groups of symmetric components, from 1 to 40. |
| `--center-radius` | `2.2` | Radius of the central component in pitches, from 0 to 6. A value of 0 leaves out the central component. |
| `--min-component-radius`, `--max-component-radius` | `0.4`, `1.6` | Range of the radii of the other components in pitches, from 0.3 to 4. |
| `--extra-connections` | `2` | Number of extra groups of traces that form loops, from 0 to 20. |
| `--min-lines`, `--max-lines` | `1`, `3` | Range of the number of parallel traces in a connection, from 1 to 3. |
| `--ray-probability` | `0.4` | Probability that a group of components sends out rays. |
| `--accent-probability` | `0.25` | Probability that a group of traces uses the accent color. |
| `--accent-center` | `true` | Draws the central component in the accent color. |
| `--component-branch-groups`, `--pad-branch-groups` | `0`, `0` | Target numbers of symmetric groups of branches that end at components and at terminal pads, from 0 to 20. |
| `--corruption` | `0` | Probability, from 0 to 1, that the generator removes each component and cuts each trace. |
| `--breaches` | `0` | Number of breach routes from the rim to the center, from 0 to 8. |
| `--breach-color` | `#FF2E63` | Color of the breach routes. |
| `--breach-glow` | `false` | Turns on the glow of the breach routes. |
| `--breach-glow-blur-radius`, `--breach-glow-opacity` | `0.05`, `0.7` | Blur radius and opacity of the breach glow. |
| `--breach-glow-style` | `soft` | How the breach glow looks: `soft`, `laser`, or `crisp`, like `--base-glow-style`. |
| `--overgrowth` | `0` | Probability, from 0 to 1, that each trace grows one branch without symmetry. |

### `hexgrid core`

Draws a processor core inside a tangle of wires. See the [core README](../../generators/core/README.md). One step is the length of `--pitch`.

| Flag | Default | Description |
| --- | --- | --- |
| `--layout` | `auto` | `emblem`, which stands in the middle of the canvas, or `page`, whose wires cover the canvas and run off its edges. With `auto`, the seed chooses. |
| `--shape` | `auto` | Shape of the core: `hexagon`, `triangle`, `bar`, `diamond`, `row`, `triad`, `flower`, or `split`. With `auto`, the seed chooses. |
| `--fill` | `auto` | Pattern inside the core: `halftone`, `honeycomb`, `parts`, `rings`, `sectors`, `nested`, or `meters`. With `auto`, the seed chooses, and the parts of a core can have different patterns. |
| `--rim` | `auto` | Rim around an emblem: `none`, `line`, or `dots`. With `auto`, the seed chooses. |
| `--symmetry` | `0` | How often the wiring repeats around the core: 1, 2, 3, or 6. With 0, the seed chooses. If the shape does not repeat that often, the generator uses the largest number that fits. |
| `--min-core-size`, `--max-core-size` | `0.28`, `0.48` | Range of the size of the core, as a share of the emblem or of the shorter side of a page, from 0.1 to 0.8. |
| `--min-wire-spacing`, `--max-wire-spacing` | `2`, `4` | Range of the distance between neighboring pins of the core, from 2 to 12 steps. |
| `--tangle` | `0.5` | How far the wires run around the core, from 0 to 1. |
| `--accent-share` | `0.25` | Approximate share of the wires that have the accent color, from 0 to 1. |
| `--light-output` | none | Also writes an SVG that shows only the light that each part gives off, to this file. See [Light](../../generators/core/README.md#light). |
| `--signal-light`, `--wire-light`, `--pad-light`, `--hot-light`, `--warm-light`, `--cold-light`, `--edge-light`, `--tile-light` | `1`, `0.3`, `0.5`, `0.7`, `0.45`, `0.15`, `0.6`, `0.35` | Brightness of the parts of the core in `--light-output`, from 0 to 1. |

### `hexgrid serpent`

Draws a dragon that chases a pearl through clouds. See the [serpent README](../../generators/serpent/README.md). The body always has the same width in steps of the grid, so a larger `--pitch` gives a thicker and shorter dragon.

| Flag | Default | Description |
| --- | --- | --- |
| `--pose` | `auto` | `wave`, `bends`, `loop`, or `coiled`. With `auto`, the dragon stretches out on a wide canvas and usually coils on others. |
| `--head` | `auto` | `dragon`, `viper`, `wyrm`, `machine`, or `skull`. With `auto`, the seed chooses. |
| `--skin` | `auto` | Pattern along the spine: `rings`, `links`, or `lights`. With `auto`, the seed chooses. |
| `--legs` | `4` | Largest number of legs, from 0 to 8. There are fewer if they have no room, and a viper has none. |
| `--pearl` | `true` | Draws a pearl in front of the head. |
| `--cloud-cover` | `0.6` | How much of the space around the dragon the clouds fill, from 0 to 1. With 0, there are no clouds. |
| `--cloud-style` | `auto` | `contours`, `halftone`, or `stripes`. With `auto`, the seed chooses. |

### `hexgrid hive`

Draws clusters of honeycomb. See the [hive README](../../generators/hive/README.md).

| Flag | Default | Description |
| --- | --- | --- |
| `--cluster-count`, `--large-clusters` | `8`, `2` | Number of clusters, from 1 to 16, and how many of them are large. |
| `--min-large-cluster-cells`, `--max-large-cluster-cells` | `260`, `420` | Range of the number of cells in a large cluster. |
| `--min-cluster-cells`, `--max-cluster-cells` | `20`, `70` | Range of the number of cells in a small cluster. |
| `--honey-weight`, `--halftone-weight` | `1`, `1` | Relative frequencies of the two cluster styles, from 0 to 100. |
| `--honey-fill` | `0.45` | Share of the cells of a honey cluster that its patches fill. |
| `--fringe-rings` | `2` | Width in cells of the shrinking edge of a honey cluster, from 0 to 8. |
| `--halftone-min-scale` | `0.3` | Size of the smallest cells, as a fraction of full size, from 0.1 to 1. |
| `--infected-clusters` | `1` | Number of clusters that the infection reaches, from 0 to 16. |
| `--infection-fraction` | `0.35` | Share of an infected cluster that the infection covers. |
| `--traces` | `true` | Draws the ribbons between the clusters. |
| `--ribbon-traces`, `--ribbon-lines` | `4`, `2` | Most traces in a ribbon, from 2 to 8, and parallel lines in each trace, from 1 to 4. |
| `--loop-fill` | `0` | Share of the empty space that loops fill, from 0 to 1. |
| `--loop-lines` | `3` | Number of parallel lines in each loop, from 1 to 4. |
| `--grout` | `0.012` | Width of the gap between neighboring cells. |

### `hexgrid contour`

Draws a topographic map. See the [contour README](../../generators/contour/README.md). The area flags use square inches.

| Flag | Default | Description |
| --- | --- | --- |
| `--land-style` | `hillshade` | Style of the land: `contours`, `halftone`, or `hillshade`. |
| `--water-style` | `halftone` | Style of the water: `contours`, `rings`, or `halftone`. |
| `--river-style` | `auto` | Style of the rivers: `auto`, `dots`, or `traces`. With `auto`, the rivers are traces if `--land-style` is `contours` and dots otherwise. |
| `--feature-size` | `4` | Size of the largest hills and mountain ranges, from 0.5 to 100. |
| `--mountains` | `0.9` | Strength of the mountain ranges against the rolling hills, from 0 to 4. |
| `--warp` | `0.4` | How far the landforms bend, as a fraction of the feature size, from 0 to 2. |
| `--erosion` | `1` | How deeply the rivers cut their valleys, from 0 to 10. |
| `--water-fraction` | `0.2` | Share of the cells under the sea, from 0.01 to 0.9. |
| `--min-lake-area` | `0.1` | Area of the smallest lake or body of sea water. |
| `--river-area` | `1.3` | Area that must drain through a cell before a river runs through it. A value of 0 draws no rivers. |
| `--contour-levels` | `36` | Number of contour intervals between the sea and the highest point, from 2 to 200. |
| `--index-every` | `5` | Makes every nth contour line an index line. A value of 0 draws no index lines. |
| `--contour-lines`, `--index-lines` | `1`, `2` | Number of parallel lines in a contour line and in an index line, from 1 to 4. |
| `--water-interval` | `1` | Depth between two depth contours, as a multiple of the height between two contour lines on land. |
| `--water-lines` | `8` | Most depth contours or rings, including the shore. |
| `--halftone-levels` | `8` | Number of dot sizes on land in the `halftone` style. |
| `--halftone-min-scale` | `0.3` | Size of the smallest dots, as a fraction of full size, from 0.1 to 1. |
| `--hillshade-relief` | `20` | Factor by which the `hillshade` style exaggerates the slopes. |
| `--grout` | `0.01` | Width of the gap between neighboring cells. |

### `hexgrid landscape`

Draws a landscape as a halftone. See the [landscape README](../../generators/landscape/README.md).

The world flags use kilometers for distances and meters for heights, and the angle flags use degrees. The middle of the world is the origin, and a compass direction of 0 points north and 90 points east.

| Flag | Default | Description |
| --- | --- | --- |
| `--land-color`, `--water-color`, `--sky-color`, `--sun-color` | `#F2B035`, `#3DF2FF`, `#8C7BFF`, `#FFF4D6` | Colors of the four parts of the scene. Each must be a hex color. |
| `--land-glow`, `--water-glow`, `--sky-glow`, `--sun-glow` | `false`, `false`, `false`, `true` | Turn on the glow of each part. |
| `--glow-blur-radius`, `--glow-opacity` | `0.03`, `0.35` | Blur radius and opacity of every glow. |
| `--world-width`, `--world-height` | `40`, `40` | Size of the world from west to east and from south to north. |
| `--feature-size` | `8` | Size of the largest hills and mountain ranges. |
| `--mountains`, `--warp`, `--erosion` | `0.9`, `0.4`, `1` | Shape of the terrain, as in the contour generator. |
| `--relief` | `2500` | Height of the highest point above the sea. |
| `--water-fraction` | `0.2` | Share of the world under the sea. |
| `--island` | `0` | How far the edges of the world sink below the sea, from 0 to 1. A value of 1 makes the world an island. |
| `--min-lake-area` | `0.5` | Area of the smallest lake, in square kilometers. |
| `--detail`, `--detail-size` | `250`, `0.8` | Height and size of the fine bumps on the land. |
| `--waves` | `0.1` | Steepness of the waves, from 0 to 1. A value of 0 makes the water a flat mirror. |
| `--camera-x`, `--camera-y` | `0`, `0` | Position of the camera east and north of the middle of the world. |
| `--camera-height` | `1000` | Height of the camera above the ground or the water. |
| `--camera-heading`, `--camera-tilt` | `0`, `-6` | Direction in which the camera looks, and its angle above the horizon. |
| `--field-of-view` | `60` | Angle that the width of the canvas covers. |
| `--sun-azimuth`, `--sun-elevation` | `270`, `20` | Direction of the sun, and its angle above the horizon. |
| `--sun-size` | `2.5` | Angular radius of the sun's disc. A value of 0 hides the disc. |
| `--haze-distance` | `20` | Distance at which the haze hides about 63% of the land. A value of 0 turns the haze off. |
| `--haze-levels` | `8` | Number of colors between the land or water color and the sky color. |
| `--halftone-min-scale` | `0.15` | Size of the smallest dots, as a fraction of full size. |
| `--samples` | `3` | Number of rays through each cell along each axis, from 1 to 6. More rays give smoother edges and take longer. |
| `--grout` | `0.01` | Width of the gap between neighboring dots, in inches. |

### `hexgrid fault`

Draws cracks that break a regular pattern. See the [fault README](../../generators/fault/README.md). Every probability ranges from 0 to 1.

| Flag | Default | Description |
| --- | --- | --- |
| `--substrate-spacing` | `3` | Distance between neighboring substrate components, from 3 to 6 grid steps. |
| `--substrate-axes` | `2` | Number of directions in which the substrate traces run, from 1 to 3. |
| `--impacts` | `3` | Number of impact points, from 0 to 20. |
| `--min-rays`, `--max-rays` | `3`, `5` | Range of the number of fractures that leave each impact point, from 1 to 6. |
| `--crack-length` | `45` | Typical length of a fracture, in grid steps. |
| `--turn-probability` | `0.25` | Probability that a fracture turns at each step. |
| `--bend-probability` | `0.2` | Probability that a fracture keeps its new direction after a turn instead of turning back. |
| `--fork-probability` | `0.06` | Probability that a fracture forks at each step. |
| `--trunk-lines` | `2` | Number of parallel traces in a fracture where it leaves an impact point, from 1 to 3. |
| `--buckle-probability` | `0` | Probability that a damaged substrate component buckles instead of disappearing. |

### `hexgrid rupture`

Draws calm, parallel lines that something breaks through. See the [rupture README](../../generators/rupture/README.md).

| Flag | Default | Description |
| --- | --- | --- |
| `--second-color` | `#FFB43A` | Color of the other lines. |
| `--second-share` | `0.12` | Approximate share of the lines that have the second color, from 0 to 1. |
| `--kind` | `auto` | `cluster`, a group of bright hexagons, or `tear`, an empty gap. With `auto`, the seed chooses. |
| `--count` | `0` | Number of ruptures, from 1 to 8. With 0, the seed chooses. The generator draws fewer if there is no room for all of them. |
| `--size` | `0.4` | About how much of the shorter side of the canvas a rupture spans, from 0.1 to 1. Several ruptures are smaller. |
| `--min-line-spacing`, `--max-line-spacing` | `2`, `4` | Range of the distance between neighboring lines, from 2 to 12 lines of the lattice, which are 0.87 times `--pitch` apart. The seed chooses one distance for the whole picture. |
| `--splinters` | `0.5` | How many small hexagons drift away from the ruptures, from 0 to 1. |
| `--light-output` | none | Also writes an SVG that shows only the light that each part gives off, to this file. See [Light](../../generators/rupture/README.md#light). |
| `--line-light`, `--hot-line-light`, `--end-light`, `--body-light`, `--core-light`, `--splinter-light`, `--tile-light` | `1`, `1`, `1`, `1`, `0.6`, `0.85`, `0.35` | Brightness of the parts of the picture in `--light-output`, from 0 to 1. |

### `hexgrid containment`

Draws a machine that surrounds something without touching it. See the [containment README](../../generators/containment/README.md).

| Flag | Default | Description |
| --- | --- | --- |
| `--second-color` | `#7D5CFF` | Color of the magnets, their cables, and some of the emitters. |
| `--specimen` | `mirrored` | What the machine holds: `mirrored`, `three-way`, or `six-way`, which are creatures with different symmetries, or `crystal`. With `auto`, the seed chooses. |
| `--size` | `0.5` | About how much of the shorter side of the canvas the opening in the middle spans, from 0.2 to 0.9. |
| `--magnets` | `auto` | Places of the six largest hexagons: `sides`, `corners`, or `none`. With `auto`, the seed chooses. The generator draws none if there is no room for them. |
| `--cables` | `true` | Draws thick cables from the magnets to the edge of the canvas. |
| `--damaged` | `-1` | Number of damaged sections, from 0 to 6. With -1, the seed chooses none or one. |
| `--min-line-spacing`, `--max-line-spacing` | `2`, `4` | Range of the distance between neighboring lines, from 2 to 8 lines of the lattice, which are 0.87 times `--pitch` apart. The seed chooses one distance for each kind of section. |
| `--light-output` | none | Also writes an SVG that shows only the light that each part gives off, to this file. See [Light](../../generators/containment/README.md#light). |
| `--line-light`, `--tip-light`, `--emitter-light`, `--magnet-light`, `--cable-light`, `--body-light`, `--limb-light`, `--tile-light` | `1`, `1`, `1`, `1`, `1`, `1`, `1`, `0.35` | Brightness of the parts of the picture in `--light-output`, from 0 to 1. |

### `hexgrid void`

Draws a circuit board around an empty area. See the [void README](../../generators/void/README.md). One step is the length of `--pitch`.

| Flag | Default | Description |
| --- | --- | --- |
| `--kind` | `eclipse` | What is in the void: `eclipse`, `rift`, or `nothing`. With `auto`, the seed chooses. With `full`, there is no void. |
| `--breaches` | `0` | Number of bundles that have reached the eclipse, from 0 to 6. It has no effect with `--from void`. |
| `--shape` | `rectangle` | Shape of the void with `--kind nothing`: `rectangle`, `square`, `circle`, `hexagon`, or `triangle`. With `auto`, the seed chooses. |
| `--ending` | `stop` | How the traces end with `--kind nothing`: `stop`, at pads around the void, or `cut`, at its edge. |
| `--from` | `edges` | Where the traces come from: all `edges`, the `void`, one edge (`top`, `bottom`, `left`, or `right`), or one corner (`top-left`, `top-right`, `bottom-left`, or `bottom-right`). |
| `--fill` | `1` | How full the board is with `--from void`, from 0, for only the traces that start at the void, to 1, for a full board. |
| `--sides` | `true` | Adds traces from the edges beside `--from`. They have no power if `--drain` is not 0 and `--drain-from` is `edge`. |
| `--position` | `auto` | Place of the void: `center`, `left`, `right`, `top`, or `bottom`. With `auto`, the seed chooses. |
| `--size` | `0.46` | About how much of the shorter side of the canvas the void spans, greater than 0 and at most 1. It sets the width of a rift. |
| `--moat` | `0` | Distance between the traces and the thing in the void, in steps. With 0, it depends on the kind. With `--kind nothing`, it has an effect only with `--from edges` and `--ending stop`. With `--from void`, it has no effect. |
| `--spill` | `7` | How far the accent color reaches into the traces, in steps. |
| `--drain` | `0` | About how far from the void the traces lose their power, in steps. With 0, they keep it. |
| `--drain-from` | `void` | Where `--drain` is measured from: the `void`, or the `edge` or corner where the traces come from. With `void`, `--spill` has no effect if `--drain` is not 0. With `--from void`, the distance is always measured from the void, and `--spill` keeps its effect. |
| `--dead-color` | none | Color of the traces without power, which are faint. By default, they have the base color. |
| `--pad-spacing` | `3` | Smallest distance between two pads, at least 2 steps. |
| `--max-bundle` | `14` | Largest number of traces that run side by side. |
| `--wander` | `0.35` | How much the traces wander from the straightest way, 0 or greater. |
| `--light-output` | none | Also writes an SVG that shows only the light that each part gives off, to this file. See [Light](../../generators/void/README.md#light). |
| `--trace-light`, `--pad-light`, `--object-light`, `--tile-light` | `0.6`, `0.8`, `0.8`, `0.35` | Brightness of the parts of the picture in `--light-output`, from 0 to 1. |

### `hexgrid deco`

Draws a wall of art deco panels and lit displays. See the [deco README](../../generators/deco/README.md).

| Flag | Default | Description |
| --- | --- | --- |
| `--second-color`, `--third-color`, `--fourth-color` | `#22D3E8`, `#FFAB2E`, `#8A5CFF` | The other colors of the displays. |
| `--image` | `signal` | What the lit panels show together: `signal`, `processor`, or `none`. With `auto`, the seed chooses. |
| `--position` | `auto` | Place of the middle of the image: `center`, `top`, `bottom`, `left`, `right`, `top-left`, `top-right`, `bottom-left`, or `bottom-right`. With `auto`, the seed chooses a place near the center. |
| `--lit` | `0.34` | About how many of the panels are lit, from 0 to 1. The panels in the middle of an image are always lit, and those that are mostly outside the canvas usually stay dark. |
| `--image-share` | `0.5` | About how many of the lit panels far from the middle of the image show a part of it, from 0 to 1. |
| `--metal` | `0.68` | How strongly the metal stands out from the background, from 0 to 1. |
| `--metal-pattern` | `random` | Which panels have the same art deco design: `random`, `uniform`, `rows`, `columns`, `chevrons`, or `rings` around the middle of the image. With `auto`, the seed chooses. |
| `--light-output` | none | Also writes an SVG that shows only the light that each part gives off, to this file. See [Light](../../generators/deco/README.md#light). |
| `--metal-light`, `--display-light`, `--tile-light` | `0.35`, `0.95`, `0.3` | Brightness of the parts of the picture in `--light-output`, from 0 to 1. |

### `hexgrid collision`

Draws a particle collision inside a detector. See the [collision README](../../generators/collision/README.md).

| Flag | Default | Description |
| --- | --- | --- |
| `--second-color` | `#7D5CFF` | Color of the middle parts of the bars and of the chambers. |
| `--size` | `0.7` | About how much of the shorter side of the canvas the wall of the detector spans, from 0.3 to 1. |
| `--jets` | `0` | Number of directions in which most of the energy goes, from 1 to 3. With 0, the seed chooses. |
| `--tracks` | `0.5` | How many tracks there are, from 0 to 1. |
| `--bar-height` | `0.3` | About how high the tallest bars can be, as a share of the shorter side of the canvas, from 0 to 0.6. |
| `--curl` | `true` | Draws a track that curls up inside the detector. Pictures with three jets have none. |
| `--chambers` | `3` | Number of rows of faint hexagons outside of the wall, from 0 to 5. |
| `--light-output` | none | Also writes an SVG that shows only the light that each part gives off, to this file. See [Light](../../generators/collision/README.md#light). |
| `--track-light`, `--hot-track-light`, `--vertex-light`, `--wall-light`, `--bar-light`, `--chamber-light`, `--tile-light` | `1`, `1`, `1`, `1`, `1`, `1`, `0.35` | Brightness of the parts of the picture in `--light-output`, from 0 to 1. |

### `hexgrid pulse`

Draws colliding ripples. See the [pulse README](../../generators/pulse/README.md).

| Flag | Default | Description |
| --- | --- | --- |
| `--emitters` | `4` | Number of base emitters, from 0 to 12. The generator always adds one accent emitter. |
| `--ring-spacing` | `3` | Distance between neighboring rings of one emitter, from 2 to 6 grid steps. |
| `--min-rings`, `--max-rings` | `5`, `10` | Range of the number of rings of each base emitter, from 1 to 40. |
| `--accent-rings` | `12` | Number of rings of the accent emitter, from 1 to 40. |
| `--base-lines`, `--accent-lines` | `1`, `2` | Number of parallel traces in each base ring and in each accent ring, from 1 to 3. |
| `--align` | `false` | Places the emitters so that the sides of all the rings lie on shared grid lines. |
| `--gap-margin` | `1` | Extra cells, from 0 to 3, that a broken ring gives up on each side of a gap. |
| `--junction-scale` | `0.3` | Radius of the junctions, as a fraction of the pitch. Rings of three traces need about 0.41 or more. |

### `hexgrid virus`

Draws a virus that spreads through a network. See the [virus README](../../generators/virus/README.md).

| Flag | Default | Description |
| --- | --- | --- |
| `--subnets` | `12` | Number of subnets that the generator tries to place. |
| `--grow-from-center` | `false` | Grows the subnets outward from the core instead of spreading them over the canvas. |
| `--min-devices`, `--max-devices` | `30`, `55` | Range of the number of devices in each subnet. The minimum must be at least 2. |
| `--device-spacing` | `0.08` | Extra space between the outlines of neighboring devices. |
| `--iot-reduction` | `0.7` | Share of the printers, cameras, and sensors that the generator replaces with larger devices. |
| `--steps` | `40` | Number of steps since the first infection. |
| `--virulence` | `1` | Factor for every device's chance of infection. |
| `--age-rings` | `true` | Sizes the mark of each infected device by the age of its infection. |
| `--flow-lines` | `true` | Adds traces to the links that carried the virus to more devices. |
| `--packets` | `true` | Draws a stub beside each link that is carrying the virus. |
| `--heat` | `true` | Draws recent infections brighter and old infections darker. |
| `--subnet-labels` | `true` | Labels the core, the routers, and the firewalls with address ranges. |
| `--origin-label` | `ORIGIN` | Text of the label beside the first infected device. An empty text leaves out the label. |
| `--host-labels` | `false` | Labels the switches and the databases with host names. |
| `--label-font`, `--label-font-size` | `monospace`, `5` | Font family of the labels, and their size in points. |

The labels need Fontconfig. The generator leaves out any label that would overlap a device, a trace, or another label.

## `hexgrid screen`

`hexgrid screen` renders a design as if it were a photo of a lit screen behind glass, and it writes a JPEG or PNG file. It needs two SVGs: the design, and the light that its parts give off. Only the console, district, city, kowloon, breakout, stack, core, rupture, containment, collision, void, and deco generators write the second one:

```sh
./hexgrid console --seed 6 --background '#07070c' --background-tiles holo -o console.svg --light-output light.svg
./hexgrid screen console.svg light.svg -o screen.jpg
```

The subcommand runs `rsvg-convert`, which is part of [librsvg](https://gitlab.gnome.org/GNOME/librsvg). Debian and Ubuntu package it as `librsvg2-bin`, Fedora as `librsvg2-tools`, and Arch Linux and Homebrew as `librsvg`.

A picture of 12.6 by 17.6 inches at 300 DPI takes several seconds and up to about 1.5 GB of memory. At 600 DPI, the same picture needs up to about 5 GB. A picture can have at most 200 megapixels, and each side can have at most 32,767 pixels. While you adjust the settings, use `--dpi 75` or `--dpi 150`. The picture looks the same apart from the finest details.

| Flag | Default | Description |
| --- | --- | --- |
| `-o`, `--output` | `screen.jpg` | File to write, which must end in `.jpg` or `.png`. It records the resolution. |
| `--dpi` | `300` | Resolution, a multiple of 75 up to 600. |
| `--seed` | `1` | Selects where the picture is brighter and darker, and where the marks on the glass are. |

These flags set the faults of the picture tube. Each fault is independent of the others, and 0 turns it off:

| Flag | Default | Description |
| --- | --- | --- |
| `--tube-area` | `image` | What has the faults: `image` for the whole picture, or `screens` for each screen in the design. See [Screens in a design](#screens-in-a-design). |
| `--aberration` | `0` | Distance between the red or blue light and its place at the left and right edges. A value of `0.008` is visible but subtle. |
| `--scan-lines` | `0` | How dark the gaps between the scan lines are, from 0 to 1. |
| `--scan-line-pitch` | `0.033` | Distance between scan lines, at least 2 pixels. |
| `--blur` | `0.003` | Blur of the picture. |

These flags set the light, the glass, and the camera:

| Flag | Default | Description |
| --- | --- | --- |
| `--glow` | `0.6` | Strength of the light around the lit parts. |
| `--glow-reach` | `0.6` | How far the glow spreads. A lower value keeps it closer to the lit parts. |
| `--glow-saturation` | `0` | How much more colorful the glow is than the lit parts. |
| `--black-depth` | `2` | How much the faint parts of the glow darken, which keeps the empty areas black. |
| `--lines` | `0.9` | Extra light of thin lines, which would otherwise look weak beside the lamps. |
| `--line-size` | `0.125` | Size of the largest solid hexagon that looks like a line, from its center to a corner. Lines are almost white, and larger shapes keep their color. An area of dense parallel lines counts as one shape. With 0, every solid shape keeps its color, and some small hexagons have darker centers. |
| `--all-lines` | `false` | Makes every solid shape look like a line. `--line-size` then has no effect. |
| `--exposure` | `1` | Brightness of the lit parts. The brightest parts turn white. |
| `--uneven` | `1` | How much the brightness drifts across the picture, from 0 to 2. |
| `--background` | `0` | Light that the background gives off in its own color, from 0 to 1. The background grid and the mosaic and regions tiles belong to the background. A value of about `0.5` looks similar to the flat design. |
| `--ambient` | `1` | Light of the room, which shows the parts that give off little or no light, such as the background, the grid, and the frame. |
| `--glass-area` | `image` | What is behind glass: `image` or `screens`. It applies to the reflections and the grime. |
| `--reflection` | `1` | Strength of the reflections on the glass. One is a second, faint picture of the screen, and the other is a sheen from the room. |
| `--reflection-angle` | `55` | Direction in which the glass shifts the second picture, in degrees from 0 to 360. An angle of 0 is to the right, and 90 is down. |
| `--reflection-distance` | `0.105` | How far the glass shifts the second picture. |
| `--grime` | `1` | Amount of dirt, hairlines, and specks on the glass, from 0 to 2. |
| `--grain` | `1` | Strength of the noise of the camera. |

### Screens in a design

By default, the whole picture is one screen. The console and deco generators also record where the displays in their designs are, so you can apply the effects of the tube and the glass to the displays alone:

```sh
./hexgrid deco --seed 5 --background '#04050a' -o deco.svg --light-output light.svg
./hexgrid screen deco.svg light.svg --tube-area screens --glass-area screens --aberration 0.02 --reflection 3 -o deco.jpg
```

Each display then has a tube and a glass of its own. The color separation grows from the middle of a display to its sides, and a display reflects only its own picture. The glow, the light of the room, and the grain still apply to the whole picture. The light SVG holds the places of the displays, so you do not need another file.

## `hexgrid serve`

`hexgrid serve` runs the web interface. Start it with this command:

```sh
./hexgrid serve
```

Then open http://127.0.0.1:8080 in a browser.

To listen on a different address, pass `--addr`, as in `--addr 0.0.0.0:8080`. The first page links to a page for each generator and to the editor.

### Generator pages

The [guide to the web interface](../../docs/web-interface.md) shows how to make a picture step by step. This section describes the controls.

A generator page redraws the preview shortly after you change a setting. Click one of the buttons on the left to open a group of settings:

- **Start** has a menu with canvas sizes and the examples of the generator. When you click an example, the page replaces all of your settings with the settings of the example. Click Undo to get your own settings back. Click *Reset to defaults* to restore the default settings.
- **Shape** has the options of the generator. The Detail and Advanced sections at the end of the group contain the pitch, the widths of the lines, and similar sizes. If a generator accepts a shared flag but never uses it, the page leaves out that setting.
- **Color** has the palette and the glow of the drawing. When you choose a **Color preset**, the page replaces its colors and keeps the other settings. The Paper and Print presets have a cream background. They also give the mosaic and regions tiles a light color with little variation. The Black board, Blue board, and Green board presets look like a circuit board with white silkscreen and gold contacts. They also set the color of these tiles. The Default colors preset restores the generator's own colors. The kowloon page has its own presets because it has five colors.
- **Backdrop** has the background, the grid, and the tiles.
- **Canvas** has the size, the frame, and the wear. The **Made for** menu sets the size for a monitor, a phone, or a poster. A size for a screen also selects its number of pixels in the Export menu. Click *Turn the canvas* to swap the width and the height.
- **Screen** has the brightness of the parts and the settings of [`hexgrid screen`](#hexgrid-screen). When you choose a look, the page replaces all of these settings except for the brightness of the parts, the background light, the pattern number, and the **Applies to** menus. On the console and deco pages, these menus choose whether the picture tube and the glass apply to the whole image or to each display. Only the console, district, city, kowloon, breakout, stack, core, rupture, containment, collision, void, and deco pages and the [editor](#editor) have this group. The first page marks these generators with a Screen badge.

When you change a setting, the page colors the name of the setting and shows a button that resets it. The page also puts a dot on the button of every group that contains a changed setting. If a setting has no effect at the moment, the page grays it out. For example, the page grays out the color of the grid while the grid is off. Each slider covers only the range of values that is usually useful. You can type a larger number into the field beside the slider. If the generator rejects a setting, the page shows the error below that setting.

The bar at the top has these controls:

- **Undo** and **Redo** work for every change of the settings and of the seed.
- **Seed** is the seed of the preview. While the lock is closed, the page keeps the seed when you change a setting. While the lock is open, the page chooses a new seed after every change of a setting. When you type a seed, the page closes the lock.
- **New** chooses a new seed, whether the lock is open or closed.
- **Variations** draws the current settings with nine other seeds. Click one of these designs to use its seed.
- **Open** loads the seed and all of the settings that an SVG records. You can open SVGs from the web interface and from the command line. If the SVG comes from another generator or from the editor, the browser goes to the page that can open it. SVGs from the command line and from older versions of the program do not record the settings under Screen. When you open such an SVG, the page keeps its current screen settings. If a different version of the generator made the SVG, the page warns you that the result can differ from the image.
- **Open in editor** opens the image in the [editor](#editor) in a new tab. If the editor already has a drawing, it first stages that drawing as a version. The landscape, void, and deco pages do not have this button. A landscape holds more dots than the editor can hold. The editor also cannot hold a void, because the traces of a void change color along the way, and its arcs do not follow the grid. The lines of a deco image do not follow the grid either.
- **Export** opens a menu that saves the drawing as an SVG or as a PNG or JPG picture. If the page has the Screen group, the menu can also save a picture of the lit screen, and the light of the parts as the same SVG that `--light-output` writes. You can save each of these files no matter which preview you have chosen. The **Size** menu lists the common screens that have the shape of the canvas, four resolutions from 75 to 600 DPI, and *Other width*. The screen effect works at up to 600 DPI, so the menu turns off *Save screen* for a larger picture. A JPG file cannot be transparent, so the server gives a flat drawing without a background a dark one. The menu shows about how much memory the server uses at most while it renders the screen. The name of each file contains the seed.

Drag the right edge of the settings to make them wider or narrower. Double-click the edge to restore the usual width. To hide the settings, click the button with the two arrows beside the search field, or drag the edge to the left side of the window. A thin bar then takes their place. Click it to show the settings again. The browser remembers the width for all pages.

If the server needs more than a moment for an image or a file, the page shows a **Cancel** button above the preview. When you click it, the server stops the work, and the preview keeps the previous image. If you cancelled an image, you can click **Try again** to generate it after all. The server also stops when you close the page.

If the page has the Screen group, you can use the switch above the preview to choose between the flat drawing and the lit screen. The switch does not change any setting. If you turn on *Preview only the light* under Screen, the preview shows the light of the parts and leaves out the glow and the glass. The screen preview needs `rsvg-convert` on the computer that runs the server. The server renders this preview at 75, 150, or 300 DPI depending on the canvas size. When you zoom in, the server renders the visible part again at up to 600 DPI, so the preview is blurry for a moment after each movement and then becomes sharp.

Click **Stage** to keep the current settings as a version in the list on the right of the preview. If the window is narrow, the list is a row below the preview. Each version lists its own values of the settings that differ between the versions. A value is bold if it differs from the value of the version that the page shows. If more than ten settings differ, the list shows the ten that changed last. Click the button below the list to see the others. When you click a version or press an arrow key, the page loads the settings of that version and keeps the zoom. If you leave a design that you have not staged, the list keeps it as *Not staged* until you change a setting. If you press Undo, the page goes back to the design from before you looked at the versions.

Click **Wipe** to compare two versions with a divider. Choose the version on its left in the *Left* menu. The right side always shows the current settings. Drag the divider or the slider below the preview to move it.

The browser stores the staged versions of each page until you delete them. To delete a version, show it and click the × in its corner. The page then shows the next version in the list. If you delete the last one in the list, the page shows the one before it.

Each time a page shows a new image, the browser saves the settings of that page and restores them when you come back. The address of the page also contains the seed and every setting that differs from its default, as in `/breakout#Seed=7&MinChips=3`. If you open an address that contains settings, the page uses them instead of the saved ones.

| Key | Action |
| --- | --- |
| N | Choose a new seed. |
| V | Switch between the flat preview and the screen preview. |
| K | Stage the current version. |
| Left arrow, right arrow | Show the previous or the next version. |
| W | Turn the divider between two versions on or off. |
| / | Find a setting. |
| Ctrl+Z, Ctrl+Shift+Z or Ctrl+Y | Undo and redo. |
| +, -, 0 | Zoom in, zoom out, and fit the image. |

You can also zoom with the mouse wheel or a trackpad pinch. Drag the preview to pan it. Double-click it to fit the whole image in the view again.

### Editor

The editor lets you draw a design by hand with the components, traces, and labels that the generators use. After each change, the server renders the drawing with `hexgrid.Render`. The editor therefore shows exactly the image that a Go program would get from the library.

#### Tools

Choose a tool in the toolbar, either with the mouse or with the key in parentheses. The toolbar also shows the settings of the current tool, such as the style and size of new components.

| Tool | Use |
| --- | --- |
| Select (S) | Click an item to select it. Drag a box to select several components and traces. Ctrl+click an item (Command+click on a Mac) to add it to the selection or to remove it. Hold Ctrl while you drag a box to add the items inside the box to the selection. Drag the selection to move it. When you change a setting in the toolbar, the editor applies the change to every selected item. Press Delete to erase the selection. |
| Component (C) | Click a cell to place a component. Drag across several cells to place a component on each of them. A new component replaces the component that the current layer already has on that cell. |
| Trace (T) | Click a component or an empty cell to start a trace. Click again to add each corner. The editor moves each corner onto one of the grid's three directions. Click a component to finish the trace there. Double-click or press Enter to end it at a terminal pad. Ending a trace at the empty cell where it started draws a closed loop. Press Backspace to remove the last corner. Press Escape to discard the trace. |
| Label (L) | Click the side of a component where you want the label. Click the center of the component to put the label inside it. Type the text and press Enter to place the label. Press Escape to cancel. |
| Eraser (E) | Click an item to erase it. Drag across several items to erase all of them. When you erase a component, the editor also erases its label and ends its traces at terminal pads. |
| Pan (H) | Drag to move the view. While you use another tool, you can pan by dragging with the right or middle mouse button. You can also hold the space bar while you drag. |
| Move to layer (F) | Click a component or trace to move it to the current layer. |

When you move a component, the editor also moves its label and the ends of the traces that are connected to it. If you move the component at only one end of a trace, the editor keeps the rest of the route and adds a corner if the trace needs one. If you move or paste a component onto a cell where its layer already has a component, the editor replaces that component. If you paste components from a hidden or deleted layer, the editor adds them to the current layer. It keeps only one component if several of them would share a cell. The editor does not move an item past the edge of the canvas.

These keys work with every tool:

| Key | Action |
| --- | --- |
| Ctrl+A | Select every component and trace of the visible layers. |
| Ctrl+C, Ctrl+X | Copy or cut the selection. The editor includes the labels of the selected components. |
| Ctrl+V | Paste the copy at the position of the pointer. |
| Ctrl+D | Duplicate the selection and place the duplicate beside the original. |

A component's size is a multiple of the Component radius setting. This radius does not depend on the pitch of the grid. A large component can therefore cover several cells of a fine grid.

When a trace ends at a component, the trace tool's "End at a component" setting decides how it ends. Choose Pad to end the trace at a terminal pad inside the component. Choose Border to stop the trace at the component's outline.

Traces that leave the same side of a component form one bundle. The renderer orders them so that they do not cross. `go doc github.com/sector-f/hexgrid.GridTrace` prints the rules. If you make a change that the renderer cannot draw, for example because a trace has more lines than a small component can hold, the editor takes the change back and shows the reason. Click the × to dismiss the message.

A setting, such as the trace spacing, can also make a trace impossible to draw. The editor keeps the setting in that case, because you may still be typing. It outlines the trace in red and shows the last image that rendered until you correct the setting or the trace.

#### Labels

Each component can have one label. Click another side of a labeled component to move the label there. Click the label to edit its text. Clear the text to erase the label. A filled component cannot hold a label inside it.

The renderer places each label exactly where you put it. It leaves out a label that would come closer than the Label clearance setting to another item or the canvas edge. The editor then marks the label's place in red and names the label below the canvas. The Labels settings also set the font, the size, the distance from the component, and an optional color for every label. If you set no color, each label uses the color of its layer.

#### Layers

Layers let you draw in more than one color and stack components on top of each other. A drawing can have up to 32 layers. Each layer has a name, a color, and an optional glow in one of the glow styles. The tools draw on the layer that you select in the Layers list. The server draws the layers in order from the bottom of the list to the top. A small component on a higher layer can therefore sit inside a larger component on a lower layer. A trace attaches to a cell instead of a component. A trace on one layer can end at a component on another layer.

Click the eye button to hide a layer. The editor leaves hidden layers out of the images that you export. When you delete a layer, the editor also erases the components, traces, and labels of that layer.

#### Brightness

The screen preview shows how much light each part of the drawing gives off. The tools work in this preview too. Set a brightness to 0 for no light or to 1 for full light. You can set the brightness in four places:

- **Components and traces:** Select items with the Select tool and set their Brightness in the toolbar. To set the brightness of new items, use the same setting of the Component and Trace tools. The renderer gives a label the same brightness as its component.
- **Layers:** Set the brightness of a layer under Layers. The renderer multiplies the brightness of everything on the layer by this number.
- **Tiles:** Set the brightness of the tiles under Backdrop. The renderer multiplies the brightness of every region of an imported design by this number. This setting affects only the Shield and Holo background tiles.
- **Background:** Set the background light under Screen. The background grid and the Mosaic and Regions background tiles have the same brightness as the background.

The brightness does not change how the flat drawing looks when you export it. The SVG still records the brightness and the settings under Screen. The editor restores them when you open the file.

#### Saving and opening

The Frame and wear settings put a [frame](../../README.md#frame-and-wear) around any drawing. You edit the drawing, not the lines of the frame. The frame of an imported image shows the facts that its generator knows, such as the number of infected hosts in a virus image. If you change the components or the traces, the editor cannot check those facts anymore. The frame then shows the number of parts and the new trace length instead. If you undo the change, the editor shows the facts again. The editor always keeps text that you typed.

The editor has the same Export menu as the pages of the generators. You can also stage and compare versions of a drawing in the same way. The SVG that you export also records the drawing. Click Open to load it back into the editor.

You can also open an image from any generator except the landscape, void, and deco generators. If you open an SVG from one of these three, the browser goes to the page of that generator instead. The server runs the generator again with the options and the seed that the SVG records. It then converts the result into layers. If a different version of the generator made the SVG, the editor warns you that the result can differ from the image. Some generators end traces at cells that hold no visible component. The editor then puts invisible components on those cells so that the traces still end where they ended in the image. These components are on a hidden layer named "Hidden anchors".

Undo (Ctrl+Z) and Redo (Ctrl+Y or Ctrl+Shift+Z) work for every change to the drawing, the layers, and the settings. Click Clear to erase the drawing and keep the settings. Click Reset to also restore the default settings and layers. You can undo both of these actions. The editor keeps the drawing in the browser's local storage. You can reload the page without losing it.

### HTTP API

The pages call the following routes, and you can call them directly:

| Route | Purpose |
| --- | --- |
| `GET /` | The first page. |
| `GET /<generator>`, `GET /editor` | The page of a generator, such as `/sigil`, and the editor. |
| `GET /images/<name>`, `GET /static/<name>` | The card images of the first page and the pages' scripts. |
| `GET /api/<generator>/examples`, `GET /examples/<generator>/<name>.jpg` | The first route returns the title and the generation record of each example of a generator. The second route returns the picture of an example. |
| `POST /api/<generator>/generate` | Generates an image. |
| `POST /api/<generator>/open` | Converts the generation record of the generator's SVG into a generate request. |
| `POST /api/editor/render` | Renders an editor drawing. |
| `POST /api/picture` | Converts an SVG into a PNG or JPEG file. |
| `POST /api/screen/part` | Renders a sharp part of a preview of the lit screen. |
| `POST /api/editor/import` | Converts the generation record of a generator's SVG into an editor drawing. |

A generate request is a JSON object that holds fields of the generator's `Options` type, such as `Width` or `BaseColor`. The server matches field names without regard to case, uses the generator's default for every field that the request leaves out, and rejects a field that it does not know. To choose the seed, set `Seed` to the seed as a string and `SeedSet` to `true`. The response is a JSON object whose `svg` field holds the image:

```sh
curl -X POST http://127.0.0.1:8080/api/pcb/generate \
  -d '{"Seed": "42", "SeedSet": true, "AccentGlow": true}'
```

The body of an open request is the JSON text in the `<metadata>` element of an SVG. The `settings` field of the response holds a generate request that makes the same design, and the `warnings` field lists ways in which the result can differ from the SVG. If `hasScreen` is `false`, the SVG does not record the settings of the screen view, and `settings` has the default ones.

The circuit API differs in two ways. It takes `TrackCountWeights` as a comma-separated string, and it uses `FontColor` only if the request also sets `FontColorSpecified` to `true`.

The response can also have a `notices` field, which lists the adjustments that the generator made, and a `frame` field, which lists the name and the automatic text of each label of the frame.

The console, district, city, kowloon, breakout, stack, core, rupture, containment, collision, void, and deco APIs and `POST /api/editor/render` also have these fields:

- `View` is `design`, `light`, or `screen`. The `light` view adds a `light` field to the response, which holds the SVG of the light. The `screen` view adds an `image` field, which holds a JPEG file in base64. The `svg` field always holds the design.
- `Screen` is an object with the settings of the screen view, which have the names of the fields of `screen.Options`. If its `DPI` is 0, which is the default, the server chooses a resolution for a preview. The response then also has a `picture` field, which holds a name for the preview.

To get a picture of the lit screen with an exact size, add the parameters `format` and `width` to the address, and set `View` to `screen`. `format` is `png` or `jpg`, and `width` is the width in pixels. The response is then the file itself:

```sh
curl -X POST 'http://127.0.0.1:8080/api/kowloon/generate?format=png&width=3840' \
  -d '{"Width": 12.8, "Height": 7.2, "Seed": "42", "SeedSet": true, "View": "screen"}' -o screen.png
```

`POST /api/picture` has the same two parameters. The body of the request is the SVG.

The page uses the name of a preview to get a sharper part of the preview from `POST /api/screen/part`. The request has these fields:

- `picture` is the name of the preview.
- `part` is an object with the fields `x`, `y`, `width`, and `height`. They are shares of the size of the picture from 0 to 1.
- `pixels` is how many pixels the whole width of the picture would have at the resolution that you want. The server uses the next higher resolution that it supports, but at most 600 DPI.

The `image` field of the response holds a JPEG file in base64, and the `part` field describes what the file shows, which can be slightly more than you asked for. The server remembers up to 64 previews. If it does not remember the preview anymore, it returns status `404`, and the page then renders the preview again.

If a request fails, the response holds a JSON object whose `error` field describes the problem. The server returns status `400` for an invalid request or a request that exceeds a [limit](#limits), and status `422` if the generator cannot produce an image from valid options.

### Limits

The server limits how much work one request can cause. It rejects a request with status `400` if any of these limits is exceeded:

- The request body is larger than 1 MiB. An SVG for `POST /api/picture` can have up to 100 MiB.
- The canvas is wider or taller than 100 inches, or a contour map covers more than 2,500 square inches.
- A landscape's world covers more than 6,400 square kilometers, or a landscape casts more than 1,500,000 rays.
- The canvas holds more than about 250,000 cells at the requested pitch, or building the grid would examine more than 4,000,000 positions. The second limit affects mainly long, narrow canvases.
- A count, such as the number of components or districts, exceeds the server's limit for that count.
- An editor drawing has more than 32 layers or more than 10,000 components, traces, or labels, or it has a trace with more than 8 lines, a component larger than 1,000 times the component radius, or a label longer than 256 characters.

A picture can have at most 200 megapixels, and each side can have at most 32,767 pixels. The server rejects a larger one with status `422`. The server uses up to about 0.6 GB of memory plus 60 bytes for each pixel while it renders a picture of the lit screen. For example, it uses up to about 3.6 GB for a picture of 10 by 14 inches at 600 DPI.

The server runs at most one generation per CPU at a time, across all generators, and it renders one picture of the screen view at a time. A request has no time limit. To cancel a request, close its connection. The server then stops the work.

## Work on the program

### Source layout

| Path | Contents |
| --- | --- |
| [`main.go`](main.go) | The root command, which adds every subcommand. |
| `internal/<name>cmd/` | One package for each generator subcommand, such as [`internal/circuitcmd/`](internal/circuitcmd). Each package defines its subcommand's flags, passes the options to the generator, and writes the SVG file. |
| [`internal/sceneoutput/`](internal/sceneoutput) | The `--output` and `--light-output` flags of the generators that record how bright their parts are, and the code that writes both files. |
| [`internal/optflags/`](internal/optflags) | The definitions of the shared flags, which every generator subcommand uses. |
| [`internal/flagvalue/`](internal/flagvalue) | The parsers for seeds and comma-separated lists. |
| [`internal/screencmd/`](internal/screencmd) | The `screen` subcommand. The effect itself is in the [`screen`](../../screen) package. |
| [`internal/screenimage/`](internal/screenimage) | The steps from an SVG and its light to a JPEG or PNG file, which the `screen` subcommand and the web interface share. |
| [`internal/rasterize/`](internal/rasterize) | The conversion of SVGs to pixels, which runs `rsvg-convert`. |
| [`internal/servecmd/`](internal/servecmd) | The `serve` subcommand: the HTTP routes, the handlers and request type of each page, and the editor's render and import APIs. |
| [`internal/servecmd/web/`](internal/servecmd/web) | The HTML templates, the scripts in `static/`, and the card images in `images/`. The program embeds these files when you build it. |

### How the web pages are built

The server renders each page from a Go template in [`web/`](internal/servecmd/web) and serves the page's script from [`web/static/`](internal/servecmd/web/static). The server's content security policy forbids inline scripts, so the templates contain no JavaScript. When a script needs data from the server, such as the page's default request or its color presets, the template writes the data into a JSON block in the page, and the script reads the block.

All generator pages share one layout. [`layout.html`](internal/servecmd/web/layout.html) holds the markup, [`page.html`](internal/servecmd/web/page.html) holds the style, and [`static/generator.js`](internal/servecmd/web/static/generator.js) holds the script that sends the settings to the API and shows the result. A page's own template, such as `pcb.html`, defines only the parts that differ between pages, which the comment at the top of `layout.html` lists. The server parses the page's template last. If the page defines a template that the shared files also define, the server uses the definition of the page. The page's own script, such as `static/pcb.js`, passes the page's settings to `createGeneratorPage` in `generator.js`.

[`fields.html`](internal/servecmd/web/fields.html) holds the templates of the settings. These templates contain only the plain inputs. The script [`static/panel.js`](internal/servecmd/web/static/panel.js) adds the sliders, the reset buttons, the explanations, and the search to the page. The editor has its own markup and script. It shares these templates, the panel, and scripts such as [`static/views.js`](internal/servecmd/web/static/views.js), which runs the preview switch, and [`static/export.js`](internal/servecmd/web/static/export.js), which runs the Export menu.

[`static/sidebar.js`](internal/servecmd/web/static/sidebar.js) resizes and hides the settings. It is a classic script that runs before the first paint, so the settings never appear with the wrong width.

[`static/picture.js`](internal/servecmd/web/static/picture.js) shows the design in the preview and in the editor. A browser can need seconds to draw a large SVG, especially if it glows, so the script draws the SVG into canvases. While you zoom or pan, the browser only scales these canvases. When you stop, the script draws the visible part again at full sharpness. [`static/crop.js`](internal/servecmd/web/static/crop.js) makes an SVG of only that part for it.

The lit screen is a JPEG file with a fixed resolution, so `picture.js` asks the server for the visible part instead. The server cannot render that part alone, because the wide glow and the dirt on the glass depend on the whole picture. It therefore keeps these parts of the effect from the preview, and it renders only the fine details again. [`parts.go`](internal/servecmd/parts.go) handles the request, and `RenderPart` in the [`screen`](../../screen) package renders the part.

[`static/versions.js`](internal/servecmd/web/static/versions.js) runs the list of the staged versions and the divider. A version is only the text of its settings, and the browser stores it in IndexedDB. [`static/responses.js`](internal/servecmd/web/static/responses.js) remembers the last responses of the server, so a version that you saw before appears at once. The server also remembers the last designs and their pixels. If you change only a setting under Screen, the server calculates only the effect again.

The looks of the Screen group are in `screenLooks` in [`looks.go`](internal/servecmd/looks.go).

The color presets that the pages share are defined in `sharedColorPresets` in [`presets.go`](internal/servecmd/presets.go). The kowloon and rupture pages have their own in [`kowloon.go`](internal/servecmd/kowloon.go) and [`rupture.go`](internal/servecmd/rupture.go), and the containment and collision pages share theirs in [`containment.go`](internal/servecmd/containment.go). The void page has its own in [`void.go`](internal/servecmd/void.go), and the deco page has its own in [`deco.go`](internal/servecmd/deco.go). Each page builds its Default colors preset from its generator's `DefaultOptions`.

### Add a generator

A new generator package in `generators/` needs these additions to the program:

1. Add a package `internal/<name>cmd/` that defines the subcommand, and add the subcommand to the root command in [`main.go`](main.go).
2. Add `internal/servecmd/<name>.go` with the page's request type and its page and generation handlers, and register both routes in [`serve.go`](internal/servecmd/serve.go).
3. Add the page's template as `web/<name>.html`. Define `shapeSettings` in the template with the options of the generator. Add the page's script as `web/static/<name>.js`.
4. Add an entry to `generatorCategories` in [`landing.go`](internal/servecmd/landing.go), so that the first page and the navigation bar list the page.
5. Add the generator to `sceneImporters` in [`editor_import.go`](internal/servecmd/editor_import.go), so that the editor can open its SVGs, and to `settingsReaders` in [`open.go`](internal/servecmd/open.go), so that its own page can.
6. Add a command that writes `<name>.svg` to the card-image script, and run the script.
7. If the generator has examples, run `make example-pictures` in the repository root to create the pictures for the Start group.

If the generator sets the `Dimming` of its parts, embed `sceneoutput.Files` in the options of its subcommand to add the `--light-output` flag. Its page can also have the Screen group:

1. Embed `viewOptions` in the page's request type, and set it to `defaultViewOptions()` in the default request.
2. Call `serveView` instead of `serveScene` in the generation handler, and pass it `request.viewOptions`.
3. Define the `lightFields` and `lightHint` templates in the page's template. The names of the inputs start with `Light.`, as in `Light.Edges`, because `Light` is the field of the generator's `Options` that holds the brightness of the parts.
4. Set `Screen` in the entry of `generatorCategories`, so that the first page marks the generator.

If the designs contain screens, such as displays, set `Screens` in the scene to their outlines, and define the `screenAreaField` template as in [`deco.html`](internal/servecmd/web/deco.html). The page then has menus that apply the tube and the glass to these screens. If the screens are not displays, also define `screensName`, which is the name that the menus show.

The shared layout and scripts do the rest. [`console.go`](internal/servecmd/console.go) and [`console.html`](internal/servecmd/web/console.html) are an example.

### Card images

The cards on the first page show SVG files from [`web/images/`](internal/servecmd/web/images). The program embeds these files, so after you change a generator's output, regenerate them with [`generate.sh`](internal/servecmd/web/images/generate.sh) and rebuild `hexgrid`. `make images` in the repository root regenerates these images together with the examples of every generator. After the examples change, run `make example-pictures` to regenerate their small pictures in [`web/examples/`](internal/servecmd/web/examples). That command needs `rsvg-convert`.

The script does not regenerate `editor.svg`, because no generator draws that image. It is a drawing that was saved from the editor. To change it, open it in the editor, edit it, and save it back to `editor.svg`.
