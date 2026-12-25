# Collision

The `collision` generator draws what a particle detector records when two particles collide. The detector is seen from the front, so its layers are rings around the middle.

![A collision](examples/02-two-jets.svg)

```sh
hexgrid collision --seed 42 -o collision.svg
```

## What it draws

- **The tracks** start at the bright hexagon in the middle. Each one runs outward to the wall and leaves a dot where it crosses a ring. `--tracks` sets how many there are.
- **The bars** on the wall show how much energy arrives there. Their color changes from the base color to the second color and, in the tallest ones, to the accent color.
- **The jets** are one to three directions in which most of the energy goes. The tallest bars are in front of them, and the tracks that lead to these bars have the accent color. `--jets` sets their number.
- **One light particle** curls up inside the detector. `--curl=false` leaves it out, and pictures with three jets never have it.
- **The chambers** are rows of faint hexagons outside of the wall. The ones in front of a jet can light up. `--chambers` sets the number of rows.

`--size` sets how much of the canvas the wall spans, and `--bar-height` sets how high the bars can be. The seed makes both up to a quarter larger or smaller.

See the [`hexgrid collision` reference](../../cmd/hexgrid/README.md#hexgrid-collision) for every flag. The [examples](examples/README.md) show the commands for several pictures.

## Light

The generator also records how bright each part of the picture is. The normal image does not show this, but `--light-output` writes it to a second SVG, in the same place on a black canvas:

```sh
hexgrid collision --seed 2 --background '#07070f' -o collision.svg --light-output light.svg
```

The [`hexgrid screen`](../../cmd/hexgrid/README.md#hexgrid-screen) subcommand combines the two images into a picture of a lit screen. The Collision page of `hexgrid serve` shows this picture if you choose Screen above the preview, and it shows the light alone if you also turn on *Preview only the light*. The tracks that carry little energy are darker in both images.

These flags set how bright the parts are, from 0 for no light to 1 for fully lit:

| Flag | Default | Parts |
| --- | --- | --- |
| `--track-light` | `1` | The tracks and the dots on them. |
| `--hot-track-light` | `1` | The tracks that lead to the tallest bars, the one that curls up, and the dots on them. |
| `--vertex-light` | `1` | The hexagon in the middle. |
| `--wall-light` | `1` | The wall and the rings inside it. |
| `--bar-light` | `1` | The bars around the wall. |
| `--chamber-light` | `1` | The faint hexagons outside of the wall. |
| `--tile-light` | `0.35` | The background tiles, which are darker outside of the wall. Only the `shield` and `holo` tiles give off light. |

The light does not affect the normal image, but the metadata records these settings if you change them. If all seven are 0, the defaults apply.

From Go, pass the scene that `collision.GenerateScene` returns to `hexgrid.RenderLight`.

## Use the package from Go

```go
options := collision.DefaultOptions()
options.Background = "#07070f"
options.AccentGlow = true
options.Jets = 2
options.Seed = new(int64(42))

svg, err := collision.Generate(options)
```

`Generate` returns the SVG document as a string. Start from `DefaultOptions` and change only the fields that you need. [`options.go`](options.go) documents every field.
