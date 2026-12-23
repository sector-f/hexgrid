# Serpent examples

These images show the `serpent` generator. `generate.sh` builds `hexgrid` and regenerates every image in this directory, and you can run it from any directory. Read the script for the exact flags of each image.

## Default options

`hexgrid serpent --seed 42` uses the default colors and a transparent background.

![Default options](01-defaults.svg)

## Gentle wave

With `--pose wave`, the dragon stretches from one end of the canvas to the other. `--skin lights` puts a row of lights along its spine.

![Gentle wave](02-wave.svg)

## Deep bends

`--pose bends` with the head of a skull. The clouds consist of stripes.

![Deep bends](03-bends.svg)

## Viper

A viper has no legs, and its tail ends in a rattle. `--pose loop` makes it cross itself once.

![Viper](04-viper.svg)

## Coiled machine

On a tall canvas, a dragon usually coils. `--head machine` gives it a visor and a mane of cables.

![Coiled machine](05-machine-coil.svg)

## Poster

This 18 by 24 inch poster uses `--scale 1.6`. The region tiles color the body, the pearl, and the clouds.

![Poster](06-poster.svg)

## Paper schematic

`--frame schematic` and dark lines without a glow suit a print on paper.

![Paper schematic](07-paper-schematic.svg)

## Slanted wind

With `--orientation flat`, the grid has no horizontal lines, so the clouds and the wind slant.

![Slanted wind](08-slanted-wind.svg)

## Ultrawide wallpaper

This canvas has the shape of an ultrawide screen. `--cloud-cover 0.9` fills more of the sky.

![Ultrawide wallpaper](09-ultrawide.svg)

## Back patch

This patch narrows toward the bottom, like the back of a jacket. It has no glow and no clouds, and its lines are wide enough to print.

![Back patch](10-back-patch.svg)
