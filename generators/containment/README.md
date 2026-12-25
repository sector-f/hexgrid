# Containment

The `containment` generator draws a strict machine that surrounds something from all six sides. Everything points at the thing in the middle, and nothing touches it.

![A containment](examples/02-mirrored.svg)

```sh
hexgrid containment --seed 42 -o containment.svg
```

## What it draws

- **The machine** has six sections. In each one, parallel lines run toward the middle and end in dots. Rows of hexagons, the *emitters*, lie across the lines. The machine is brightest around the opening. All sections can have the same design, or the seed can use two designs in turn.
- **The specimen** is in the opening. `--specimen` chooses its kind:
  - `mirrored`, the default, is a creature with a body, joints, and limbs. Its left and right sides are mirror images of each other.
  - `three-way` and `six-way` are creatures that look the same from three or six directions.
  - `crystal` has no limbs. It consists of shells around a bright core.
  - `auto` lets the seed choose.
- **The magnets** are six large hexagons, on the sides of the opening or on its corners. Thick cables connect the ones above and below the middle to the edge of the canvas. `--magnets` chooses their places, and `--cables=false` leaves out the cables. The generator leaves out the magnets if there is no room for them.
- **A damaged section** is mostly dark, and some of its lines have the color of the specimen. In two thirds of the pictures, the seed damages one section. `--damaged` sets the number.

`--size` sets how much of the canvas the opening spans. `--min-line-spacing` and `--max-line-spacing` set how far apart the lines are. The generator always uses the flat orientation, because only then can the specimen have a left and a right side that match.

See the [`hexgrid containment` reference](../../cmd/hexgrid/README.md#hexgrid-containment) for every flag. The [examples](examples/README.md) show the commands for several pictures.

## Light

The generator also records how bright each part of the picture is. The normal image does not show this, but `--light-output` writes it to a second SVG, in the same place on a black canvas:

```sh
hexgrid containment --seed 5 --background '#07070f' -o containment.svg --light-output light.svg
```

The [`hexgrid screen`](../../cmd/hexgrid/README.md#hexgrid-screen) subcommand combines the two images into a picture of a lit screen. The Containment page of `hexgrid serve` shows this picture if you choose Screen above the preview, and it shows the light alone if you also turn on *Preview only the light*. The machine gets darker toward the edges of the canvas in both images.

These flags set how bright the parts are, from 0 for no light to 1 for fully lit:

| Flag | Default | Parts |
| --- | --- | --- |
| `--line-light` | `1` | The lines of the machine, and the large, faint hexagons around the middle. |
| `--tip-light` | `1` | The dots at the inner ends of the lines. |
| `--emitter-light` | `1` | The hexagons on the lines. |
| `--magnet-light` | `1` | The largest hexagons. |
| `--cable-light` | `1` | The thick cables. |
| `--body-light` | `1` | The body and the joints of the specimen. |
| `--limb-light` | `1` | The limbs of the specimen and the dots at their ends. |
| `--tile-light` | `0.35` | The background tiles, which are darker behind the machine. Only the `shield` and `holo` tiles give off light. |

The light does not affect the normal image, but the metadata records these settings if you change them. If all eight are 0, the defaults apply.

From Go, pass the scene that `containment.GenerateScene` returns to `hexgrid.RenderLight`.

## Use the package from Go

```go
options := containment.DefaultOptions()
options.Background = "#07070f"
options.AccentGlow = true
options.Specimen = containment.SpecimenCrystal
options.Seed = new(int64(42))

svg, err := containment.Generate(options)
```

`Generate` returns the SVG document as a string. Start from `DefaultOptions` and change only the fields that you need. [`options.go`](options.go) documents every field.
