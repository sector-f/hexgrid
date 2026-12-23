# Console examples

These images show the `console` generator. `generate.sh` builds `hexgrid` and regenerates every image in this directory, and you can run it from any directory. Read the script for the exact flags of each image.

## Default options

`hexgrid console --seed 42` uses the default colors and a transparent background.

![Default options](01-defaults.svg)

## Mosaic

The panels have many sizes, and the `shield` tiles make them glow at their edges.

![Mosaic](02-mosaic.svg)

## Hero

`--arrangement hero` draws one huge display, and `--main-display diagram` fills it with a network of components, part of which has failed.

![Hero](03-hero.svg)

## Core poster

`--arrangement core` puts a hexagonal radar display in the middle of this 12 by 16 inch poster.

![Core poster](04-core-poster.svg)

## Cockpit

The left half of a cockpit is a mirror image of the right half. `--wiring all` runs a ribbon between all neighbors.

![Cockpit](05-cockpit.svg)

## Rack poster

Each row of a rack repeats one kind of instrument. This rack has no ribbons.

![Rack poster](06-rack-poster.svg)

## Red alert

Most of this console is on alert, and the base color is a dull gray.

![Red alert](07-red-alert.svg)

## Blackout

More than half of the panels have no power.

![Blackout](08-blackout.svg)

## Paper poster

Light region tiles and dark lines without a glow suit a print on paper.

![Paper poster](09-paper-poster.svg)

## Back patch

This patch for the back of a jacket gets narrower toward the bottom. It has no glow, and its lines are wide enough for a DTF print.

![Back patch](10-back-patch.svg)
