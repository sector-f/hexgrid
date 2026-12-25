# Containment examples

These images show the `containment` generator. `generate.sh` builds `hexgrid` and regenerates every image in this directory, and you can run it from any directory. Read the script for the exact flags of each image.

## Default options

`hexgrid containment --seed 42` uses the default colors and a transparent background.

![Default options](01-defaults.svg)

## Mirrored creature

By default, the left and right sides of the specimen match.

![Mirrored creature](02-mirrored.svg)

## Six-way creature

With `--specimen six-way`, the creature looks the same from all six sides. The magnets are on the corners.

![Six-way creature](03-six-way.svg)

## Crystal

With `--specimen crystal --magnets none`, the machine holds a crystal and has no magnets.

![Crystal](04-crystal.svg)

## Heavy damage

With `--damaged 4`, only two of the six sections still work.

![Heavy damage](05-damaged.svg)

## Large opening

`--size 0.8` leaves less room for the machine.

![Large opening](06-large-opening.svg)

## Wallpaper

This canvas has the shape of a computer screen. The region tiles show the opening and the bands of the machine.

![Wallpaper](07-wallpaper.svg)

## Paper

Dark lines without a glow suit a print on paper. `--scale` and `--line-weight` make them thick enough to print.

![Paper](08-paper.svg)
