# Landscape generator

![A landscape](../../cmd/hexgrid/internal/servecmd/web/images/landscape.svg)

The landscape generator draws a view of an imaginary landscape, as a camera standing in it would see it. It draws the view as a halftone: every cell of the grid holds one hexagonal dot, and the size of the dot shows how bright the scene is at that point, like the dots of a printed newspaper photo.

This README assumes that you know the terms that the [repository README](../../README.md#what-every-generator-has-in-common) introduces, such as *pitch* and *glow*.

## Make an image

Run `hexgrid serve` and open the Landscape page to change the options and see the result immediately. To write an SVG file from the command line, run the following command:

```sh
hexgrid landscape --seed 1 -o landscape.svg
```

Generation takes a few seconds with the default options, and the SVG is a few megabytes large.

## How the generator builds the picture

The generator first invents a world, which is a square of land 40 kilometers on a side by default. It raises hills and mountain ranges, lets rivers cut valleys into them, and floods the lowest ground with a sea and lakes. Beyond the edges of the world, the sea continues to the horizon.

It then places a camera in the world. The camera stands at a point on the map, at a height above the ground, and it looks in a compass direction. The sun shines from another direction and lights the slopes that face it, and the hills cast shadows. The water reflects the land, the sky, and the sun. Haze makes distant land fade into the color of the sky.

Finally, the generator looks through every cell of the grid and draws a dot whose size matches the brightness behind it. Each dot uses one of four colors, depending on whether the cell shows land, water, sky, or the sun.

| `--island 1`, looking toward a low sun | `--camera-height 4000 --camera-tilt -25` |
| --- | --- |
| ![An island at sunset](examples/03-island-sunset.svg) | ![Lakes seen from above](examples/04-lakes-from-above.svg) |

The landscape generator measures its world in kilometers and meters and its angles in degrees. Compass directions count clockwise from north, so 0 is north, 90 is east, 180 is south, and 270 is west.

## Options to try first

| Flag | Default | Effect |
| --- | --- | --- |
| `--camera-x`, `--camera-y` | `0`, `0` | Move the camera east and north of the middle of the world, in kilometers. |
| `--camera-height` | `1000` | Sets the camera's height above the ground, in meters. |
| `--camera-heading`, `--camera-tilt` | `0`, `-6` | Set the direction in which the camera looks and how far it looks up or down, in degrees. A negative tilt looks down. |
| `--sun-azimuth`, `--sun-elevation` | `270`, `20` | Set the direction of the sun and its height above the horizon, in degrees. A low sun gives long shadows. |
| `--island` | `0` | Sinks the edges of the world into the sea. A value of 1 makes the world an island. |
| `--water-fraction`, `--relief` | `0.2`, `2500` | Set the share of the world under the sea and the height of the highest peak, in meters. |
| `--haze-distance` | `20` | Sets how quickly distant land fades into the sky, in kilometers. A value of 0 turns the haze off. |
| `--land-color`, `--water-color`, `--sky-color`, `--sun-color` | gold, cyan, violet, pale yellow | Set the four colors. Each one must be a hex color, such as `#3df2ff`, because the generator mixes them. |
| `--pitch` | `0.05` | Sets the size of the dots. A larger pitch gives fewer, larger dots and a smaller file. |

Each of the four colors has its own glow flag, such as `--sun-glow`, and only the sun glows by default. The [`hexgrid landscape` reference](../../cmd/hexgrid/README.md#hexgrid-landscape) lists every flag, and the [examples](examples/README.md) show the commands for several scenes.

A landscape holds too many dots for the editor, so its page in `hexgrid serve` has no Open in Editor button.

## Use the package from Go

```go
options := landscape.DefaultOptions()
options.Background = "#0b0b16"
options.Island = 1
options.SunElevation = 5
options.Seed = new(int64(1))

svg, err := landscape.Generate(options)
```

`Generate` returns the SVG document as a string. Start from `DefaultOptions` and change only the fields that you need. [`options.go`](options.go) documents every field.
