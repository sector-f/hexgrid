# hexgrid

`hexgrid` is a Go library for describing hexagonal-grid artwork and rendering it as SVG. It provides a grid-coordinate scene API for manually authored artwork. The lower-level inch-based geometry and SVG toolkit is available separately in `hexgrid/geometry`.

The repository separates three concerns:

- **`hexgrid`** provides the axial grid, grid-oriented scene model, validation, and rendering entry points. It does not decide what an illustration should contain.
- **`hexgrid/geometry`** provides the lower-level inch-based geometry types, collision checks, and SVG renderer for applications that need to work directly with physical coordinates.
- **`generators/`** contains procedural composition algorithms that use `hexgrid` to create particular kinds of artwork. See [`generators/circuit`](generators/circuit/README.md), [`generators/pcb`](generators/pcb/README.md), [`generators/district`](generators/district/README.md), [`generators/truchet`](generators/truchet/README.md), [`generators/drainage`](generators/drainage/README.md), [`generators/dendrite`](generators/dendrite/README.md), [`generators/vault`](generators/vault/README.md), [`generators/sigil`](generators/sigil/README.md), [`generators/hive`](generators/hive/README.md), [`generators/contour`](generators/contour/README.md), [`generators/landscape`](generators/landscape/README.md), [`generators/fault`](generators/fault/README.md), [`generators/pulse`](generators/pulse/README.md), and [`generators/virus`](generators/virus/README.md). The [`generators/genopts`](generators/genopts/genopts.go) package holds the option types that the generators share, such as the canvas size, the colors, and the sizes of the components and traces.
- **`cmd/hexgrid`** is the [`hexgrid` program](cmd/hexgrid/README.md), which exposes those generators through the `circuit`, `pcb`, `district`, `truchet`, `drainage`, `dendrite`, `vault`, `sigil`, `hive`, `contour`, `landscape`, `fault`, `pulse`, and `virus` command-line subcommands. The `serve` subcommand provides a web interface for each generator, and its editor lets you draw components and traces by hand and render them with the scene API.

The package produces vector graphics. Its output is SVG, which can be displayed in a browser or edited in a vector-graphics application such as Inkscape. Each layer of a scene can enable an optional neon glow on its traces, components, and terminal pads. The background grid and the labels never glow.

## Requirements

- Go 1.26 or later.

Import the library with:

```go
import "github.com/sector-f/hexgrid"
```

## The hexagonal grid

A grid is a regular lattice of equally sized hexagons. Each cell has a center, and the distance between neighboring centers is the **grid pitch**. The visible hexagons are drawn around those centers using the configured radius and stroke width.

The `geometry.Grid` type describes this lattice:

| Field | Meaning |
| --- | --- |
| `Pitch` | Center-to-center distance between neighboring cells, in inches. |
| `Radius` | Distance from a hexagon's center to one of its vertices, in inches. |
| `StrokeWidth` | Width of the background hexagon outlines, in inches. A width of zero omits the grid from the SVG. |
| `OmitPartial` | When true, omit background hexagons whose stroked outlines would extend beyond the canvas, or beyond `Options.Outline` if the outline is narrower than the canvas. |

Grid pitch and hexagon radius are independent. The pitch determines the spacing of the coordinate lattice; the radius determines the size of the visible background hexagons. The radius, pitch, and stroke width should be chosen so neighboring outlines do not overlap unless that appearance is intentional.

The grid can use either `pointy` or `flat` hexagons. A pointy hexagon has a vertex at the top; a flat hexagon has a side at the top and vertices pointing left and right.

## Coordinate system

Grid positions use **axial coordinates**, represented by the pair `(Q, R)` in `hexgrid.GridPosition`. The origin `(0, 0)` is at the center of the canvas. Coordinates describe lattice locations, not distances in inches or SVG pixels.

For the pointy-top layout, increasing `Q` moves east and increasing `R` moves southeast. The third cube coordinate is implied:

```text
S = -Q - R
```

The six adjacent-cell directions are:

| `ΔQ` | `ΔR` | Direction |
| ---: | ---: | --- |
| 1 | 0 | east |
| 0 | 1 | southeast |
| -1 | 1 | southwest |
| -1 | 0 | west |
| 0 | -1 | northwest |
| 1 | -1 | northeast |

For example, `GridPosition{Q: -1, R: 0}` is one cell west of the origin. `GridPosition{Q: 0, R: 2}` is two cells southeast. The renderer converts axial positions into physical drawing coordinates internally.

The same axial positions remain valid when changing the orientation. The orientation changes the rendered hexagon geometry; callers do not need to redesign their coordinate layout.

## Components

A `hexgrid.GridComponent` places a component at one grid position. Components are rendered as larger hexagons centered on their assigned cells. They are visual elements and connection anchors; the library does not assign them electrical meanings.

`ComponentStyle` controls the number of concentric outlines, or whether the component is filled:

- `ComponentStyleSingle` draws one hexagon.
- `ComponentStyleDouble` draws two concentric hexagons.
- `ComponentStyleTriple` draws three concentric hexagons.
- `ComponentStyleFilled` draws one hexagon that is filled with the layer's color. Its outer edge lies where the outer edge of a single outline would lie.

A trace that ends at a filled component looks the same whether or not it hides its terminal, because `Render` stops the trace at the component's boundary in both cases instead of drawing a terminal pad that the fill would cover. `Render` never places a label inside a filled component, so a label request whose outside placements all fail places no label at a filled component, even if the request allows an inside fallback.

`Options.ComponentRadius` sets the outer radius for components. A component's optional `RadiusScale` multiplies that base radius; a zero value uses a scale of `1`. Component outline width and the scales of the inner outlines are configurable through `Options`.

A component is identified in a grid layout by its `GridPosition`.

If a component's `Hidden` field is true, `Render` does not draw it, but the traces of the same layer can still start and end at it, and `Render` clips them at its outline. Use a hidden component when one layer connects traces to a component that another layer draws, such as a trace of the first layer that ends at a component that a later layer draws. Only one layer then draws the component and its glow. Each layer draws its traces beneath its own components, so a component's wall normally covers the ends of the traces that meet it. A trace that meets a component that only a lower layer draws would cover that component's wall, so `Render` stops the trace flush with the outside of the wall instead. It does so by ending the trace at the outside of the wall and drawing it with flat line caps. A label request cannot name a hidden component.

## Traces

A `hexgrid.GridTrace` describes a connection that starts at `Start` and follows a series of grid-axis segments. Its `Path` contains one or more waypoints after `Start`. Each end of a trace can be a component of the trace's layer or a free cell, which is a cell that holds no component of that layer. `Render` clips the lines of a trace at the outline of a component at the trace's start, and it draws a terminal pad at a free start.

Each segment must follow one of the three axial grid axes. A segment can span more than one cell, so intermediate cells do not need to be listed. A turn is introduced by adding another waypoint. For two successive positions `a` and `b`, the segment is axis-aligned when one of these conditions holds:

```text
b.Q - a.Q == 0
b.R - a.R == 0
(b.Q - a.Q) + (b.R - a.R) == 0
```

For example, a trace can move directly from `(0, 0)` to `(0, -2)` without listing `(0, -1)`. A trace that changes direction must include the location of the turn as a waypoint. A segment cannot point in the direction exactly opposite to the previous segment, so the renderer rejects a path that doubles back on itself.

`Lines` controls how many parallel tracks make up the trace bundle. A value of `1` draws a single track. Larger values draw parallel tracks separated by `Options.TraceSpacing`, measured perpendicular to the route centerline. The renderer checks that the bundle and its offsets fit within the source and destination components.

### Closed loops

A trace whose final `Path` position equals `Start` at a free cell is a closed loop. The renderer draws each line of a closed loop without terminal pads, and it joins the line's last segment to its first segment at the start cell in the same way that it joins two segments at any other turn. If the last segment continues in the direction of the first segment, the line runs straight through the start cell without a visible seam. `HideTerminal` must be `true` for a closed loop, and `Render` returns an error if it is `false`. The last segment of a loop must not point in the direction exactly opposite to the first segment.

For example, this trace draws a triangle that closes at `(0, 0)`:

```go
hexgrid.GridTrace{
	Start:        hexgrid.GridPosition{Q: 0, R: 0},
	Path:         []hexgrid.GridPosition{{Q: 2, R: 0}, {Q: 0, R: 2}, {Q: 0, R: 0}},
	Lines:        2,
	HideTerminal: true,
}
```

A closed loop stays centered on the lattice line at its start cell, and it belongs to no bundle there. `Render` therefore returns an error if another trace starts or ends at the free cell where a loop starts. A loop can still join a bundle where it passes the free end of another trace elsewhere on its path, but it must have room to move back to the center of the lattice line before it reaches its start cell. A trace that starts and ends at the same component is not a closed loop, because it leaves the component and enters it again.

### Traces that share a component side

Several traces can leave or enter the same side of a component. This applies to traces of the same layer and to traces of different layers. The renderer combines the lines of all those traces into one bundle that is centered on that side, and it orders the traces within the bundle by where they go so that they do not cross:

- Where two traces separate, the trace that turns further left takes the lines on the left, as seen in the direction in which the traces leave the side.
- A trace that ends before it separates from the others counts as continuing straight ahead.
- Traces that never separate keep the order in which the scene lists them. The traces of the first layer come first, followed by the traces of each later layer in order.

A trace's position in the bundle at its start can differ from its position in the bundle at its end. The renderer moves the trace from one position to the other at a turn when the trace has a turn between the point where it leaves its source bundle and the point where it joins its destination bundle. Otherwise, the renderer inserts a short jog that runs 60 degrees away from the trace's direction of travel. Traces that start or end at the same free cell, and that leave or enter it in the same direction, also form a bundle there, so that their lines and terminal pads do not overlap. This rule applies to a trace that starts at a free cell together with a trace that ends there. If one end of a trace is a free cell that no other trace shares, the trace has no bundle at that end, so it keeps its position from the bundle at its other end for its whole length. A trace can also pass through a free cell where another trace starts or ends, in the direction in which the other trace leaves or enters that cell. If the two traces do not already share a bundle, the passing trace joins the bundle at that cell, so that the two traces run side by side instead of on top of each other. After the other trace ends, or before it starts, the passing trace moves back to its own position at a turn or with a jog, so that it still reaches the center of its destination. If the other trace leaves or enters the free cell along a different grid axis, such as at a turn of the passing trace, the passing trace moves aside at that cell, away from the other trace, so that it clears the other trace's terminal pads. The passing trace stays where it is if free ends lie on both of its sides at the same cell. A trace that shares no side with another trace, and that passes no free end of another trace, stays centered on its grid path.

`Render` returns an error if a combined bundle does not fit inside its component, if `Options.TraceSpacing` is zero, if a trace has to move but shares every cell of its path with other traces of its bundles, or if the stretch where a trace could jog is too short to hold the jog. Every error that concerns one trace is a `*hexgrid.TraceError`, which names the trace's layer and the trace's index within that layer. Every other error that concerns one layer is a `*hexgrid.LayerError`, which names the layer.

The high-level layout API validates coordinate paths and bundle dimensions, but it does not find routes, enforce a circuit topology, or perform general collision avoidance. Those decisions belong to a generator or to the application constructing the layout.

## Terminal pads

By default, each track in a `GridTrace` ends in a hollow circular terminal pad. `Options.NodeRadius` controls the pad radius. The track is shortened so that it meets the edge of the pad rather than continuing underneath it.

A terminal can be placed at a grid position that does not contain a component. When the endpoint is a component position, the terminal pad is drawn inside that component.

Set `GridTrace.HideTerminal` to `true` when the trace should end at a component boundary instead. In this mode, the final `Path` position must contain a component, the terminal pad is omitted, and every track is clipped at the outer boundary of that destination component. This is useful when the trace should visually connect directly to the component outline. If the destination component is filled, `Render` clips the tracks at its boundary even if `HideTerminal` is `false`. A [closed loop](#closed-loops) is the only trace that can hide its terminal without ending at a component.

A trace that starts at a free cell also starts in a terminal pad, and each track is shortened so that it begins at the edge of the pad. `HideTerminal` affects only the end of a trace, so a trace that starts at a free cell has a terminal pad at its start even if it hides the terminal at its end.

The lower-level geometry API represents terminals explicitly as `geometry.Terminal` values in `geometry.Scene`.

## Rendering a layout

For a manually authored composition, use `hexgrid.Scene` and `hexgrid.Render`:

1. Start with `DefaultOptions` and set the canvas, grid, component, and trace styling.
2. Add at least one `Layer` to `Scene.Layers`.
3. Add `GridComponent` values at the desired axial positions to the layers.
4. Add `GridTrace` values that connect those components or that start or end at free cells.
5. Pass the scene to `Render` to receive an SVG string.

### Layers

A `hexgrid.Scene` holds its components, traces, and label requests in `Layers`, and `Render` returns an error if the scene has no layers. Each `hexgrid.Layer` has its own components, traces, label requests, color, and glow settings. `Render` draws the layers in order, so that each layer appears above the layers before it. Within a layer, it draws the traces, the components, the labels, and then the terminal pads.

Each layer needs a unique `Name`, which must start with a lowercase letter and contain only lowercase letters, digits, and hyphens. `Render` uses the name as the prefix of the IDs of the layer's SVG groups, so a layer named `base` draws its traces in the group `base-traces`. The generators name their first layer `base`.

If a layer's `Color` is empty, the layer uses `Options.Color`. To make a layer glow, set its `GlowEnabled` field to `true`, and set its `GlowBlurRadius` and `GlowOpacity` fields to values greater than zero. The constants `DefaultGlowBlurRadius` and `DefaultGlowOpacity` hold useful starting values.

The `Color`, `GridColor`, `Background`, and `LabelColor` options and the `Color` of each layer accept a `#RGB` or `#RRGGBB` hex color, or a color name of 1 to 32 ASCII letters, which includes `none` and `transparent`. `Render` does not check that a name is a real CSS color. `GridColor`, `Background`, `LabelColor`, and the color of a layer may also be empty. `Render` returns an error for any other value, including `rgb()`, `hsl()`, `url()`, and 8-digit hex values.

### Outline

`Options.Outline` narrows the top or the bottom of the area that the design fills, for example to fit the back panel of a jacket. The outline is a trapezoid that spans the full height of the canvas and is centered horizontally. Its `TopWidth` and `BottomWidth` fields are the widths of its top and bottom edges, in inches, and a width of zero means the full width of the canvas. The zero `geometry.Outline` therefore covers the whole canvas, and `Render` draws the scene exactly as it would without an outline. `Render` returns an error if either width is negative or greater than the canvas width.

If the outline is narrower than the canvas, `Render` fills only the outline with `Background`, and it clips the background grid and every layer to the outline. A trace that runs past a slanted side therefore ends at that side, in the same way that the canvas edge crops a trace that runs past it. `Render` places labels only inside the outline, and `Grid.OmitPartial` omits the background hexagons that extend beyond the outline. `Render` does not move components or traces into the outline, so a scene that should fill the outline must place them inside it.

Every generator in `generators/` takes the outline widths through the `TopWidth` and `BottomWidth` fields of `genopts.Canvas`, and it places its design inside the outline. The `hexgrid` program sets those fields with `--top-width` and `--bottom-width`.

### Labels

Each layer can hold grid-oriented label requests in its `Labels` field. Each request identifies a component of the same layer by axial position and supplies ordered text candidates, preferred sides, spacing, and an optional inside-component fallback. A request whose `Inside` field is true places its label only inside the component. Each placed `geometry.Label` records the side where `Render` placed it. `Render` measures the text, places labels without collisions, and renders them. It places the labels of the first layer first, followed by the labels of each later layer, and each label avoids the components, traces, terminal pads, and labels of every layer. If a request asks for a numbered label, `Render` counts the labels of each text across all layers.

Label font family, size, and color are configured through `Options`. If `Options.LabelColor` is empty, each layer draws its labels in the layer's color. `Options.LabelFontSize` is measured in physical points (1/72 inch), so an 8 pt label is about 0.11 inch tall regardless of the canvas size, and `DefaultOptions` sets it to 8.

### Low-level geometry

Applications that need arbitrary inch-based geometry can import `github.com/sector-f/hexgrid/geometry` and use `geometry.Scene`, `geometry.Render`, and the lower-level geometry label-placement APIs. The low-level renderer draws supplied geometry without rearranging objects or preventing overlaps. It draws the background fill and the background grid first, and then each layer in `Scene.Layers`, in the same order as `hexgrid.Render`. `geometry.Scene.GridColor` controls the background grid independently of `geometry.Scene.Color`. If the grid color or a layer's color is empty, the renderer uses `Color` instead.

## Generation metadata

Every SVG that the `circuit`, `pcb`, `district`, `truchet`, `drainage`, `dendrite`, `vault`, `sigil`, `hive`, `contour`, `landscape`, `fault`, `pulse`, and `virus` generators produce records how it was made, so you can recover the options and seed of an image from the file alone. The record is JSON in a `<metadata id="hexgrid-generation">` element directly after the opening `<svg>` tag. It holds the generator's name, its algorithm version, the seed, and the complete options. The seed is recorded even if you did not choose one. The JSON is XML-escaped, so quotation marks appear as `&#34;` if you open the file in a text editor.

`hexgrid.ReadGenerationMetadata` decodes the record, and the `OptionsFromMetadata` function of the matching generator package turns it back into options. The following code regenerates a circuit image:

```go
data, err := os.ReadFile("circuit.svg")
if err != nil {
    log.Fatal(err)
}
metadata, err := hexgrid.ReadGenerationMetadata(data)
if err != nil {
    log.Fatal(err)
}
fmt.Println(metadata.Generator, metadata.Seed)

options, err := circuit.OptionsFromMetadata(metadata)
if err != nil {
    log.Fatal(err)
}
svg, _, _, err := circuit.Generate(options)
```

Each generator package also has a `GenerateScene` function, which returns the `hexgrid.Scene` that `Generate` would render instead of the SVG. You can change that scene or add your own components to it before you call `hexgrid.Render`. The editor of `hexgrid serve` uses `GenerateScene` to open the SVGs of the generators for editing.

Each generator package declares an `AlgorithmVersion`, which increases when a code change causes the same options and seed to produce a different SVG. If the record has a different version, `OptionsFromMetadata` returns the recorded options together with an error that wraps `ErrAlgorithmVersionMismatch`. You can still generate an image from those options, but it may differ from the original.

Labelled output also depends on the installed fonts, because Fontconfig chooses the font file that the generator measures. Two labelled images are guaranteed to be byte-identical only if Fontconfig resolves the label font family to the same font file both times.

## Use `hexgrid` directly for manually-authored artwork

The `hexgrid` package exposes a grid-based API for creating a fixed composition without using the randomized circuit generator. Components and trace waypoints use axial grid coordinates instead of inch-based `X`/`Y` values.

```go
package main

import (
    "log"
    "os"

    "github.com/sector-f/hexgrid"
)

func main() {
    options := hexgrid.DefaultOptions()
    options.Width = 8
    options.Height = 6
    options.Color = "#396cf8"
    base := hexgrid.Layer{
        Name: "base",
        Components: []hexgrid.GridComponent{
            {Position: hexgrid.GridPosition{Q: -2, R: 0}, Style: hexgrid.ComponentStyleSingle},
            {Position: hexgrid.GridPosition{Q: 2, R: 0}, Style: hexgrid.ComponentStyleTriple},
            {Position: hexgrid.GridPosition{Q: -2, R: 3}, Style: hexgrid.ComponentStyleDouble},
        },
        Traces: []hexgrid.GridTrace{
            {
                Start:        hexgrid.GridPosition{Q: -2, R: 0},
                Path:         []hexgrid.GridPosition{{Q: 2, R: 0}},
                Lines:        2,
                HideTerminal: true,
            },
            {
                Start: hexgrid.GridPosition{Q: -2, R: 3},
                Path: []hexgrid.GridPosition{
                    {Q: 0, R: 3},
                    {Q: 0, R: 1},
                },
                Lines: 1,
            },
        },
    }
    layout := hexgrid.Scene{Options: options, Layers: []hexgrid.Layer{base}}

    svg, err := hexgrid.Render(layout)
    if err != nil {
        log.Fatal(err)
    }
    if err := os.WriteFile("manual-circuit.svg", []byte(svg), 0644); err != nil {
        log.Fatal(err)
    }
}
```
