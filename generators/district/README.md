# District generator

![A district map](../../cmd/hexgrid/internal/servecmd/web/images/district.svg)

The district generator draws a map of an imaginary city. It divides the canvas into districts, draws the border between each pair of neighboring districts in the accent color, and fills each district with buildings and streets in the base color.

This README assumes that you know the terms that the [repository README](../../README.md#what-every-generator-has-in-common) introduces, such as *component*, *trace*, *pitch*, and *accent color*.

## Make an image

Run `hexgrid serve` and open the District page to change the options and see the result immediately. To write an SVG file from the command line, run the following command:

```sh
hexgrid district --seed 42 -o district.svg
```

## How the generator builds the picture

The generator first scatters `--district-count` points over the canvas and gives each point the part of the canvas that lies nearer to it than to any other point. Each of these parts becomes a district. The borders between the districts follow the lines of the grid, so they run straight for a while and then turn by 60 degrees. The generator draws each border as a bundle of parallel accent-colored traces, and it places a small component wherever three districts meet or a border reaches the edge of the canvas.

Next, the generator gives each district one of four styles and fills it to match. Components stand for buildings, and traces stand for streets:

| Style | Contents |
| --- | --- |
| Grid | A regular street grid with small buildings in the blocks. |
| Hub | A large landmark with avenues that radiate from it. |
| Industrial | A few large buildings that bundles of traces connect. |
| Park | A monument inside a ring path, a few winding trails, and a few small buildings. |

Nothing inside a district touches its border, and no two traces cross.

## Options to try first

| Flag | Default | Effect |
| --- | --- | --- |
| `--district-count` | `9` | Sets the number of districts. |
| `--grid-weight`, `--hub-weight`, `--industrial-weight`, `--park-weight` | `4`, `2`, `2`, `1` | Set how often each style appears. A weight of 0 turns a style off, so `--grid-weight 0 --hub-weight 0 --park-weight 0` gives a map of industrial districts only. |
| `--border-lines` | `2` | Sets the number of parallel traces in each border, from 1 to 3. |
| `--border-step` | `3` | Sets how far a border must run before it can turn, from 1 to 4. A larger step gives straighter borders. |
| `--building-density` | `0.55` | Sets how full the blocks of the grid districts are, from 0 to 1. |
| `--pitch` | `0.22` | Scales the whole map. A larger pitch gives fewer, larger buildings and streets. |

`--background-tiles` accepts `regions`, `shield`, and `holo` to show the parts of the design behind the lines. Here, they show the districts, and those with a hub have the accent color. `--tile-damage` breaks some of the `holo` tiles.

The [`hexgrid district` reference](../../cmd/hexgrid/README.md#hexgrid-district) lists every flag, and the [examples](examples/README.md) show the commands for several maps.

## Use the package from Go

```go
options := district.DefaultOptions()
options.Background = "#0b0b16"
options.AccentGlow = true
options.DistrictCount = 12
options.Seed = new(int64(42))

svg, err := district.Generate(options)
```

`Generate` returns the SVG document as a string. Start from `DefaultOptions` and change only the fields that you need. [`options.go`](options.go) documents every field.
