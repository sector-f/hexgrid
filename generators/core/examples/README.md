# Core examples

These images show the `core` generator. `generate.sh` builds `hexgrid` and regenerates every image in this directory, and you can run it from any directory. Read the script for the exact flags of each image.

## Default options

`hexgrid core --seed 42` uses the default colors and a transparent background.

![Default options](01-defaults.svg)

## Halftone emblem

A halftone hexagon in the middle of an emblem. `--tangle 0.8` makes the wires run farther around it.

![Halftone emblem](02-halftone-emblem.svg)

## Full page

With `--layout page`, the wires cover the canvas and run off its edges. This core is a row of three hexagons.

![Full page](03-full-page.svg)

## Six-fold symmetry

With `--symmetry 6`, the wiring repeats on every side.

![Six-fold symmetry](04-six-fold.svg)

## Triangle

The wires follow the outline of the core, so a triangular core gives a triangular emblem.

![Triangle](05-triangle.svg)

## Tangled

The pins are as close together as possible, and `--tangle 1` makes the wires run far around the core. The meters show different levels.

![Tangled](06-tangled.svg)

## Poster

This 18 by 24 inch poster uses `--scale 1.6`. The region tiles color the parts of the core and the stages of the wiring.

![Poster](07-poster.svg)

## Paper schematic

`--frame schematic` and dark lines without a glow suit a print on paper. Each part of the split core has its own pattern.

![Paper schematic](08-paper-schematic.svg)

## Wallpaper

This canvas has the shape of a computer screen.

![Wallpaper](09-wallpaper.svg)

## Back patch

This patch narrows toward the bottom, like the back of a jacket. It has no glow, and its lines are wide enough to print.

![Back patch](10-back-patch.svg)
