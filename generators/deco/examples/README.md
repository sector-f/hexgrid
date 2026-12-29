# Deco examples

These images show the `deco` generator. `generate.sh` builds `hexgrid` and regenerates every image in this directory, and you can run it from any directory. Read the script for the exact flags of each image.

## Default options

`hexgrid deco --seed 42` draws a signal with the default colors and a transparent background.

![Default options](01-defaults.svg)

## Poster

A tall canvas of 12 × 18 inches leaves room for more panels above and below the image.

![Poster](02-poster.svg)

## Processor

With `--image processor`, the lit panels show a processor and the buses that leave it.

![Processor](03-processor.svg)

## No image

With `--image none`, every lit panel has a display of its own.

![No image](04-no-image.svg)

## Flat panels

With `--orientation flat`, the panels have flat tops.

![Flat panels](05-flat.svg)

## Fully lit

With `--lit 1 --image-share 1`, every panel shows a part of the image.

![Fully lit](06-fully-lit.svg)

## Phone

Smaller panels suit the screen of a phone, so this image has `--scale 0.8`. The metal is gray here.

![Phone](07-phone.svg)

## Laser

With `--accent-glow-style laser`, the lines of the displays have white cores.

![Laser](08-laser.svg)

## Schematic

The shield tiles give each display a glowing background. The frame is a schematic one.

![Schematic](09-schematic.svg)

## Paper

Dark lines on a light background suit a print on paper. `--scale` makes the panels and their lines larger.

![Paper](10-paper.svg)

## Corner

With `--position top-left`, the middle of the image is near one corner.

![Corner](11-corner.svg)

## Rows

With `--metal-pattern rows`, all metal panels of a row have the same design.

![Rows](12-rows.svg)

## Rings

With `--metal-pattern rings`, the metal designs form hexagonal rings around the image.

![Rings](13-rings.svg)
