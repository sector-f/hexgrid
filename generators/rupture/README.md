# Rupture generator

![Clusters of bright hexagons that push through parallel lines](../../cmd/hexgrid/internal/servecmd/web/images/rupture.svg)

The rupture generator draws calm, parallel lines that cross the whole canvas, and something that breaks through them. The lines near a rupture bend around it and light up. The lines in its way snap, and their loose ends glow.

This README assumes that you know the terms that the [repository README](../../README.md#what-every-generator-has-in-common) introduces, such as *component*, *trace*, *pitch*, and *accent color*.

## Make an image

Run `hexgrid serve` and open the Rupture page to change the options and see the result immediately. To write an SVG file from the command line, run the following command:

```sh
hexgrid rupture --seed 42 -o rupture.svg
```

## How the generator builds the picture

1. The seed chooses the kind and the number of the ruptures, the distance between the lines, and one of the three directions of the grid for the lines.
2. The generator places the ruptures. It tries several places for each of them and takes the one that is farthest from the others. If they do not all fit, it makes them smaller.
3. It draws the lines from each rupture outward, in bundles of a few lines each. A line that would run through the middle of a rupture snaps. The next ones go around it, and each keeps its distance from the one before. Lines never cross or touch each other.
4. It scatters splinters, which are small hexagons, around the ruptures.

In most pictures, all lines also step aside together in one or two places.

## Kinds of ruptures

| Kind | Description |
| --- | --- |
| `cluster` | A group of hexagons of different sizes with bright cores. |
| `tear` | An empty gap with a ragged edge. Only splinters are inside it. |

## Colors

The base color draws most of the lines, in several shades, and `--second-color` draws the other bundles. The accent color draws everything that is hot: the parts of the lines near a rupture, their broken ends, the hexagons of a cluster, and the splinters. The shades are mixtures with the background, so the design also works on a light background.

## Options to try first

| Flag | Default | Effect |
| --- | --- | --- |
| `--kind` | `auto` | Chooses between `cluster` and `tear`. |
| `--count` | `0` | Sets the number of ruptures, up to 8. With 0, the seed chooses between 1 and 4. |
| `--size` | `0.4` | Sets about how much of the shorter side of the canvas a rupture spans. Several ruptures are smaller. |
| `--min-line-spacing`, `--max-line-spacing` | `2`, `4` | Set the range of the distance between the lines. Give both the same value to choose the distance yourself. |
| `--second-share` | `0.12` | Sets how many of the lines have the second color. |
| `--splinters` | `0.5` | Sets how many splinters there are. |

A few combinations are worth knowing:

- For a dramatic picture, use `--count 1 --min-line-spacing 2 --max-line-spacing 2`. Close lines make the bend easy to see.
- For a calm picture, use `--count 1 --min-line-spacing 6 --max-line-spacing 6`.
- For a wallpaper, use a wide canvas and `--count 4`.

The [`hexgrid rupture` reference](../../cmd/hexgrid/README.md#hexgrid-rupture) lists every flag, and the [examples](examples/README.md) show the commands for several pictures.

## Light

The generator also records how bright each part of the picture is. The normal image does not show this, but `--light-output` writes it to a second SVG, in the same place on a black canvas:

```sh
hexgrid rupture --seed 9 --background '#07070f' -o rupture.svg --light-output light.svg
```

The [`hexgrid screen`](../../cmd/hexgrid/README.md#hexgrid-screen) subcommand combines the two images into a picture of a lit screen. The Rupture page of `hexgrid serve` shows this picture if you choose Screen above the preview, and it shows the light alone if you also turn on *Preview only the light*. The bundles of lines and the splinters differ in brightness, and the seed chooses these differences.

These flags set how bright the parts are, from 0 for no light to 1 for fully lit:

| Flag | Default | Parts |
| --- | --- | --- |
| `--line-light` | `1` | The calm lines. |
| `--hot-line-light` | `1` | The parts of the lines near a rupture. |
| `--end-light` | `1` | The dots at the broken ends of the lines. |
| `--body-light` | `1` | The outlines of the hexagons of a cluster. |
| `--core-light` | `0.6` | The insides of these hexagons. Large cores look white if they are fully lit. |
| `--splinter-light` | `0.85` | The splinters. |
| `--tile-light` | `0.35` | The background tiles, which are darker behind the lines. Only the `shield` and `holo` tiles give off light. |

The light does not affect the normal image, but the metadata records these settings if you change them. If all seven are 0, the defaults apply.

From Go, pass the scene that `rupture.GenerateScene` returns to `hexgrid.RenderLight`.

## Use the package from Go

```go
options := rupture.DefaultOptions()
options.Background = "#07070f"
options.AccentGlow = true
options.Kind = rupture.KindTear
options.Seed = new(int64(42))

svg, err := rupture.Generate(options)
```

`Generate` returns the SVG document as a string. Start from `DefaultOptions` and change only the fields that you need. [`options.go`](options.go) documents every field.
