# Serpent generator

![A dragon chases a pearl through clouds](../../cmd/hexgrid/internal/servecmd/web/images/serpent.svg)

The serpent generator draws a dragon in the style of the embroidery on Japanese souvenir jackets. Its body is a bundle of traces that runs between chips along the spine. It flies through clouds, stretched out or coiled over and under itself, and it chases a glowing pearl.

This README assumes that you know the terms that the [repository README](../../README.md#what-every-generator-has-in-common) introduces, such as *component*, *trace*, *pitch*, and *accent color*.

## Make an image

Run `hexgrid serve` and open the Serpent page to change the options and see the result immediately. To write an SVG file from the command line, run the following command:

```sh
hexgrid serpent --seed 42 -o serpent.svg
```

## How the generator builds the picture

1. The seed chooses a pose, a head, a pattern for the spine, and a style for the clouds.
2. The generator draws 20,000 random paths and keeps the best one. A good path suits the pose, fills the canvas, keeps the back of the dragon above its belly, and leaves space for the head and the pearl.
3. Each row of the body follows the path beside the others. Where the body crosses itself, it goes over and under in turn. The tail becomes thinner toward its end.
4. Chips go along the spine, with traces between them. The back gets fins, and the belly gets plates.
5. The head goes to the end of the neck, with its horns and its mane. Each leg is five traces that leave the belly and splay into claws, and a leg only grows where there is enough free space.
6. Clouds fill the space that is left. Each cloud is a row of overlapping hexagons on one line, and the wind runs below it.

A loop always turns part of the body upside down, so only the poses without a crossing keep the back up almost everywhere.

## Poses and heads

| Pose | Description |
| --- | --- |
| `wave` | A gentle wave from one end of the canvas to the other. |
| `bends` | Deeper bends, some of which lead back. |
| `loop` | Stretched out, with one loop. |
| `coiled` | Several loops. |

With `auto`, the first three poses are the most likely on a wide canvas, and `coiled` is the most likely on others.

| Head | Description |
| --- | --- |
| `dragon` | A raised nose, whiskers, a beard, and a mane. |
| `viper` | A closed mouth with fangs and a forked tongue. The body has no legs and ends in a rattle. |
| `wyrm` | Two long horns and a heavy jaw with spikes. |
| `machine` | A visor instead of eyes, round teeth, and a mane of cables. |
| `skull` | A hollow eye and bare teeth. |

## Options to try first

| Flag | Default | Effect |
| --- | --- | --- |
| `--pose`, `--head` | `auto` | Choose the pose and the head. |
| `--skin` | `auto` | Chooses the pattern along the spine: `rings`, `links`, or `lights`. |
| `--pitch` | `0.065` | Sets the size of the dragon. The body always has the same width in lattice steps, so a larger pitch gives a thicker and shorter dragon. |
| `--cloud-cover` | `0.6` | Sets how much of the free space the clouds fill, from 0 to 1. |
| `--cloud-style` | `auto` | Chooses the style of the clouds: `contours`, `halftone`, or `stripes`. |

A few combinations are worth knowing:

- For a wallpaper, keep the default canvas, or use the proportions of your screen.
- For a back patch, use `--pose coiled --cloud-cover 0` with a tall canvas and `--scale 1.2`, so that the lines are thick enough to print.
- For clouds and wind that slant, use `--orientation flat`.

The [`hexgrid serpent` reference](../../cmd/hexgrid/README.md#hexgrid-serpent) lists every flag, and the [examples](examples/README.md) show the commands for several dragons.

## Use the package from Go

```go
options := serpent.DefaultOptions()
options.Background = "#0b0b16"
options.AccentGlow = true
options.Pose = serpent.PoseCoiled
options.Seed = new(int64(42))

svg, err := serpent.Generate(options)
```

`Generate` returns the SVG document as a string. Start from `DefaultOptions` and change only the fields that you need. [`options.go`](options.go) documents every field.
