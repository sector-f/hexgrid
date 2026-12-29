# Console generator

![A control console](../../cmd/hexgrid/internal/servecmd/web/images/console.svg)

The console generator draws the control console of an unknown machine. Slanted panels of many sizes hold meters, scopes, radar displays, keypads, and other instruments. Ribbons of traces run through the gaps between the panels and wire them to patch bays.

This README assumes that you know the terms that the [repository README](../../README.md#what-every-generator-has-in-common) introduces, such as *component*, *trace*, *pitch*, and *accent color*.

## Make an image

Run `hexgrid serve` and open the Console page to change the options and see the result immediately. To write an SVG file from the command line, run the following command:

```sh
hexgrid console --seed 42 -o console.svg
```

## How the generator builds the picture

The generator divides the canvas into panels. The edges of the panels follow the lines of the grid, so the tops and bottoms are horizontal and the sides lean. `--arrangement` selects how it divides the canvas:

| Arrangement | Result |
| --- | --- |
| `mosaic` | Panels of many sizes, one of which is the main display. |
| `hero` | One huge display with small panels beside it. |
| `core` | A hexagonal display in the middle, with the other panels around it. |
| `cockpit` | The left half is a mirror image of the right half. |
| `rack` | Rows of panels. All panels of a row show the same instrument. |

By default, the seed chooses the arrangement. It also chooses what the main display shows, how much of the console is on alert, and whether some of the panels have no power, so different seeds look very different.

Each panel shows one instrument, and all instruments consist of components and traces. The generator then chooses a few panels as patch bays and runs a ribbon from each of them to its neighbors. Inside a bay, every trace of a ribbon ends at a socket, and cords join the sockets of different ribbons. A bay and the panels that it serves have the same color, so each color shows which panels belong together. In a rack, each row has its own color instead.

Panels on alert use the accent color, and the others use the base color. Panels without power are dim, have no glow, and have no ribbons.

## Options to try first

| Flag | Default | Effect |
| --- | --- | --- |
| `--arrangement` | `auto` | Selects one of the arrangements above. |
| `--main-display` | `auto` | Shows a `radar`, a `diagram`, or `scopes` in the largest panel. |
| `--panel-count` | `22` | Sets the approximate number of panels. |
| `--wiring` | `patch-bays` | Wires the panels to patch bays, or `all` neighbors to each other, or `none`. |
| `--gap` | `4` | Sets the distance between the panels, in grid rows. Ribbons need at least 3 or 4. |
| `--min-accent-share`, `--max-accent-share` | `0.15`, `0.6` | Set the range from which the seed chooses the share of the console that is on alert. |
| `--min-unpowered-share`, `--max-unpowered-share` | `0`, `0.45` | Set the range from which the seed chooses the share of the panels that have no power. |
| `--scope-weight` and the other weights | varies | Set how often each instrument appears. A weight of 0 turns it off. |
| `--labels` | `true` | Gives most of the larger panels a name, such as COOLANT. |

A few combinations are worth knowing:

- To fix a share, set its minimum and its maximum to the same value. For example, `--min-accent-share 0.9 --max-accent-share 0.9` puts almost the whole console on alert.
- For a blackout, use `--min-unpowered-share 0.6 --max-unpowered-share 0.6`.
- For panels that glow from within, use `--background-tiles shield` or `holo`. Each powered panel is one region in its own color.
- For a poster or a patch, use `--scale 1.5` or more, so that the instruments are large enough to see from a distance.

Changing `--wiring` keeps the panels, their colors, and their instruments, except that patch bays take the place of some instruments.

Some canvases have no room for an arrangement. The generator then draws a mosaic, and the program tells you so if you chose the arrangement yourself.

The generator supports only the pointy orientation, because the panels need horizontal grid lines, so it has no `--orientation` flag. It draws no terminal pads, so `--terminal-style` and `--node-radius` have no effect.

The [`hexgrid console` reference](../../cmd/hexgrid/README.md#hexgrid-console) lists every flag, and the [examples](examples/README.md) show the commands for several consoles.

## Light

The console also records how bright each of its parts is. The normal image does not show this, but `--light-output` writes it to a second SVG, in the same place on a black canvas:

```sh
hexgrid console --seed 42 --background-tiles holo -o console.svg --light-output light.svg
```

The [`hexgrid screen`](../../cmd/hexgrid/README.md#hexgrid-screen) subcommand combines the two images into a picture of a lit screen. With `--tube-area screens --glass-area screens`, only the panels that show a display, such as a scope or a text log, look like screens, and the buttons and the wiring stay sharp. The main display is the brightest panel. The brightness of the others varies, about one panel in eight is failing, and a few lamps are about to fail. The seed chooses all of this.

These flags set how bright the parts of a panel are, from 0 for no light to 1 for fully lit:

| Flag | Default | Part |
| --- | --- | --- |
| `--lamp-light` | `1` | The solid hexagons of the instruments and labels. The text of a label is as bright as its lamp. |
| `--connector-light` | `1` | The solid hexagons where the ribbons between the panels meet their edges. |
| `--panel-light` | `0.6` | The tiles behind the instruments. Only the `shield` and `holo` tiles give off light. Lower it if the panels look washed out. |
| `--edge-light` | `1` | The edges of the panels. |
| `--line-light` | `0.85` | The other lines, and the ribbons. |
| `--unpowered-light` | `0.4` | The panels without power. Their color is dim, so even at 1 they are darker than the others. |

The light does not affect the normal image, but the metadata records these settings if you change them. If all six are 0, the defaults apply.

From Go, pass the scene that `console.GenerateScene` returns to `hexgrid.RenderLight`.

## Use the package from Go

```go
options := console.DefaultOptions()
options.Background = "#07070c"
options.Arrangement = console.ArrangementCockpit
options.Seed = new(int64(42))

svg, err := console.Generate(options)
```

`Generate` returns the SVG document as a string. Start from `DefaultOptions` and change only the fields that you need. [`options.go`](options.go) documents every field.
