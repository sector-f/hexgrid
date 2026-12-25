# City generator

![An isometric city](../../cmd/hexgrid/internal/servecmd/web/images/city.svg)

The city generator draws an imaginary city from above and from the side, in isometric perspective. Highways divide the city into districts, and each district is a downtown, a housing estate, an industrial zone, a data center, or a park. You choose how much of the ground each kind covers.

This README assumes that you know the terms that the [repository README](../../README.md#what-every-generator-has-in-common) introduces, such as *component*, *trace*, *pitch*, and *accent color*.

## Make an image

Run `hexgrid serve` and open the City page to change the options and see the result immediately. To write an SVG file from the command line, run the following command:

```sh
hexgrid city --seed 42 -o city.svg
```

## How the generator builds the picture

The three directions of the grid match the three edges of a cube in isometric perspective. The generator uses this to draw solid buildings with only components and traces: traces follow the edges of the buildings, small components mark the corners, and other components stand for the windows. Nothing is filled in. A building hides what is behind it because the generator leaves out the parts that you could not see.

The generator first divides the ground into districts and runs a highway between each two of them. It gives each district one of five kinds, and it fills the district to match:

| Kind | Contents |
| --- | --- |
| Downtown | The tallest towers, with many windows. Some have a power line up one side in the accent color. |
| Housing | Blocks of similar height, with regular rows of windows. Some stand around a courtyard. |
| Industrial | Low halls, chimneys, and tanks that pipes connect. |
| Data | Rows of identical windowless racks with status lights. |
| Park | Ponds with small waves, groups of trees, and no buildings. |

A bundle of parallel traces marks the edges where one building stands in front of something else. The highways use the accent color, and you can see them only where no building stands in front of them, so parks and low buildings reveal more of them. The remaining space in the streets holds cables.

With `--layout page`, the city fills the canvas and continues beyond it. With `--layout block`, the generator draws one square piece of the city on a base.

## Options to try first

| Flag | Default | Effect |
| --- | --- | --- |
| `--downtown-weight`, `--housing-weight`, `--industrial-weight`, `--data-weight`, `--park-weight` | `3`, `3`, `2`, `1`, `2` | Set the share of the ground that each kind of district covers. A weight of 0 turns a kind off. |
| `--layout` | `page` | Fills the canvas with `page`, or draws a square piece of the city with `block`. |
| `--district-count` | `8` | Sets the approximate number of districts. |
| `--min-buildings`, `--max-buildings` | `2`, `6` | Set how many buildings the generator tries to fit in each district. |
| `--min-height`, `--max-height` | `4`, `30` | Set the range of the building heights, in grid steps. Only downtown uses the whole range. |
| `--window-density` | `0.6` | Sets how many of the windows exist, from 0 to 1. |
| `--highway-lines` | `3` | Sets the number of parallel traces in each highway. With 0, there are no highways. |

A few combinations are worth knowing:

- For a single building, use `--layout block --district-count 1 --min-buildings 1 --max-buildings 1`, and set every weight except `--downtown-weight` to 0.
- For a poster, use `--scale 2`, so that the city has fewer and larger buildings.
- For walls that look solid, use `--background-tiles regions`. The tiles are brighter on the roofs than on the walls, and the towers with a power line and the data racks have the accent color. Ponds have tiles too, but the rest of the ground has none. The `shield` and `holo` tiles give each building one region.

The width of the canvas and the pitch limit the size of a block, so a block has room for only a few districts. The program tells you if some of them do not fit. A block is wider than its buildings are tall, so it leaves part of a tall canvas empty unless `--max-height` is large.

The generator supports only the flat orientation, because walls need vertical grid lines, so it has no `--orientation` flag.

The [`hexgrid city` reference](../../cmd/hexgrid/README.md#hexgrid-city) lists every flag, and the [examples](examples/README.md) show the commands for several cities.

## Light

The city also records how bright each of its parts is. The normal image does not show this, but `--light-output` writes it to a second SVG, in the same place on a black canvas:

```sh
hexgrid city --seed 5 --background '#0b0b16' --background-tiles holo -o city.svg --light-output light.svg
```

The [`hexgrid screen`](../../cmd/hexgrid/README.md#hexgrid-screen) subcommand combines the two images into a picture of a lit screen. The City page of `hexgrid serve` shows this picture if you choose Screen above the preview, and it shows the light alone if you also turn on *Preview only the light*. Every building and every lit window has its own brightness, and about one building in seven is almost dark. The seed chooses all of this.

These flags set how bright the parts are, from 0 for no light to 1 for fully lit:

| Flag | Default | Part |
| --- | --- | --- |
| `--window-light` | `1` | The solid windows, where somebody is at home. |
| `--dark-window-light` | `0.1` | The other windows. |
| `--lamp-light` | `0.6` | The small solid hexagons at the ends of the lines on the walls and of the cables. |
| `--power-line-light` | `1` | The power lines up the sides of the towers. |
| `--highway-light` | `0.9` | The highways. |
| `--edge-light` | `0.3` | The edges of the buildings. |
| `--detail-light` | `0.2` | The lines on the walls and the equipment on the roofs. |
| `--ground-light` | `0.1` | The cables, pipes, tanks, trees, and ponds. |
| `--tile-light` | `0.4` | The background tiles. Only the `shield` and `holo` tiles give off light. |

The light does not affect the normal image, but the metadata records these settings if you change them. If all nine are 0, the defaults apply.

From Go, pass the scene that `city.GenerateScene` returns to `hexgrid.RenderLight`.

## Use the package from Go

```go
options := city.DefaultOptions()
options.Background = "#0b0b16"
options.AccentGlow = true
options.ParkWeight = 4
options.Seed = new(int64(42))

svg, err := city.Generate(options)
```

`Generate` returns the SVG document as a string. Start from `DefaultOptions` and change only the fields that you need. [`options.go`](options.go) documents every field.
