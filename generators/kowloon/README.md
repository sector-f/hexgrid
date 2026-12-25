# Kowloon generator

![A temple in a courtyard under neon signs](../../cmd/hexgrid/internal/servecmd/web/images/kowloon.svg)

The kowloon generator draws a crowded neighborhood at night. It takes after the Walled City of Kowloon, a district of Hong Kong whose buildings had grown together into a single block before the city tore it down in the 1990s. Caged balconies, air conditioners, and pipes cover the walls, and neon signs in an invented alphabet hang above the shops.

This README assumes that you know the terms that the [repository README](../../README.md#what-every-generator-has-in-common) introduces, such as *component*, *trace*, *pitch*, and *accent color*.

## Make an image

Run `hexgrid serve` and open the Kowloon page to change the options and see the result immediately. To write an SVG file from the command line, run the following command:

```sh
hexgrid kowloon --seed 42 --background '#07070f' --accent-glow -o kowloon.svg
```

## Places

By default, the seed chooses one of ten places. `--place` sets it:

| Place | What you see |
| --- | --- |
| `alley` | A narrow passage between tall buildings, with lanterns above it and a row of shacks in front. |
| `market` | A square with stalls, tables with parasols, and strings of lanterns. |
| `courtyard` | A small temple and its gate, with towers around them. |
| `canal` | Boats between stone quays, and a footbridge. |
| `railway` | An elevated train that comes out of a building and passes a street. |
| `stairs` | A stairway along a wall, with shops on its landings. |
| `side-alley` | An alley that opens between two buildings on a street, with covered bridges across it. |
| `inside-corner` | A street that turns in front of two walls. |
| `street-corner` | A building with a street on each side. |
| `cutaway` | A block that is cut open like a dollhouse, with rooms, shops, and narrow alleys inside. The side that is not cut has balconies and signs. |

About half of the pictures are mirrored. The traffic keeps to the left, as in Hong Kong, in all of them.

## The signs

Each seed invents an alphabet of 26 letters. Every letter has a bar along one side and a few straight strokes that hang from it, and it stands for a letter from A to Z. The bar is at the top, on the left, or on the right, and every alphabet mixes all three. The signs spell real words, such as HOTEL or NOODLES, so you can decipher them. A square sign shows only the first letter of a word. Some signs show a picture instead, such as a fish, a bowl of noodles, or a cocktail.

`--words` replaces the built-in list with your own words of up to 10 letters:

```sh
hexgrid kowloon --words HEXAGON,GRID,TRACE -o kowloon.svg
```

Only words of up to four letters fit above the shops. If you pass no word that short, most shops have no sign. The metadata of the SVG records your words as plain text.

## How the generator builds the picture

The three directions of the grid match the three edges of a cube in isometric perspective, so single traces can draw the edges of walls, signs, and stairs. Nothing is filled in. The generator builds the place from boxes, finds out which of them you can see at each point of the grid, and draws a trace wherever a visible side ends.

A trace near a sign or a lamp takes its color. The lights also reflect on the ground as a halftone of small dots, which `--reflections none` turns off.

## Options to try first

| Flag | Default | Effect |
| --- | --- | --- |
| `--place` | `auto` | Sets the place. |
| `--sign-count` | `14` | Sets how many signs the generator tries to hang on the walls. It hangs fewer if there is no room. In the cutaway, a third of them hang on the outside wall, and the rest hang in the alleys. |
| `--busyness` | `0.6` | Sets how much of the walls is lit and open, from 0 to 1. |
| `--reflections` | `faint` | Sets the reflections on the ground, `faint` or `none`. |
| `--words` | built-in list | Sets the words on the signs. |
| `--second-color`, `--third-color`, `--lamp-color` | `#27E0F0`, `#FF4A3A`, `#FFB02E` | Set the other colors. The signs use the accent color and all three of these, and most windows have the lamp color. |

A few combinations are worth knowing:

- For a smaller part of the neighborhood with larger parts, increase `--pitch` and `--trace-stroke-width` together, or use `--scale`.
- To zoom out, use a `--scale` below 1. The street stays where it is in the picture, and the buildings above it show more floors. Increase `--sign-count` as well, because the walls have more room.
- For a computer wallpaper, use `-W 16 -H 9`. A low canvas shows less of the walls, so it has fewer signs.
- For a print on paper, use a light background, dark colors, and `--reflections none`.

The generator supports only the flat orientation, because the walls need vertical grid lines, so it has no `--orientation` flag. The `regions`, `shield`, and `holo` background tiles show the walls, signs, and other surfaces in the colors that light them.

The [`hexgrid kowloon` reference](../../cmd/hexgrid/README.md#hexgrid-kowloon) lists every flag, and the [examples](examples/README.md) show the commands for several neighborhoods.

## Light

The picture also records how bright each of its parts is. The normal image does not show this, but `--light-output` writes it to a second SVG, in the same place on a black canvas:

```sh
hexgrid kowloon --seed 5 --background '#07070f' --accent-glow -o kowloon.svg --light-output light.svg
```

The [`hexgrid screen`](../../cmd/hexgrid/README.md#hexgrid-screen) subcommand combines the two images into a picture of a lit screen. The Kowloon page of `hexgrid serve` shows this picture if you choose Screen above the preview, and it shows the light alone if you also turn on *Preview only the light*. A few signs and letters are almost burnt out, and the seed chooses which.

These flags set how bright the parts are, from 0 for no light to 1 for fully lit:

| Flag | Default | Parts |
| --- | --- | --- |
| `--sign-light` | `1` | The signs, including those above the shops. |
| `--window-light` | `0.45` | The lit windows. |
| `--shop-light` | `0.6` | The open shops and the doors. |
| `--lamp-light` | `1` | The lampposts, lanterns, and headlights. |
| `--scenery-light` | `1` | The stalls, vans, boats, trains, and landmarks, and the furniture in the cutaway. |
| `--edge-light` | `0.5` | The edges of the buildings. |
| `--detail-light` | `0.5` | The pipes, balconies, aerials, and dark windows. |
| `--ground-light` | `0.5` | The paving, the road markings, and the ripples. |
| `--reflection-light` | `0.25` | The reflections on the ground. |
| `--tile-light` | `0.35` | The background tiles. Only the `shield` and `holo` tiles give off light. |

The light does not affect the normal image, but the metadata records these settings if you change them. If all ten are 0, the defaults apply.

From Go, pass the scene that `kowloon.GenerateScene` returns to `hexgrid.RenderLight`.

## Use the package from Go

```go
options := kowloon.DefaultOptions()
options.Background = "#07070f"
options.AccentGlow = true
options.Place = kowloon.PlaceCanal
options.Seed = new(int64(42))

svg, err := kowloon.Generate(options)
```

`Generate` returns the SVG document as a string. Start from `DefaultOptions` and change only the fields that you need. [`options.go`](options.go) documents every field.
