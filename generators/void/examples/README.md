# Void examples

These images show the `void` generator. `generate.sh` builds `hexgrid` and regenerates every image in this directory, and you can run it from any directory. Read the script for the exact flags of each image.

## Default options

`hexgrid void --seed 42` draws an eclipse with the default colors and a transparent background.

![Default options](01-defaults.svg)

## Breaches

With `--breaches 2`, two bundles have reached the eclipse.

![Breaches](02-breaches.svg)

## Rift

With `--kind rift`, the board is torn open.

![Rift](03-rift.svg)

## Traces that stop

With `--kind nothing --shape hexagon`, the traces end at pads around an empty hexagon.

![Traces that stop](04-traces-stop.svg)

## Traces that are cut off

With `--ending cut`, the traces end at the edge of the shape, as if someone had erased the rest.

![Traces that are cut off](05-traces-cut-off.svg)

## Phone

A tall canvas with an empty triangle suits the screen of a phone.

![Phone](06-phone.svg)

## Schematic

The shield tiles show the area around the eclipse and the areas of the bundles. The frame is a schematic one.

![Schematic](07-schematic.svg)

## Paper

Dark lines without a glow suit a print on paper. `--scale` and `--line-weight` make them thick enough to print.

![Paper](08-paper.svg)

## Power failure

With `--drain 20`, the traces lose their power on the way to the eclipse. The two bundles that have reached it keep theirs.

![Power failure](09-drain.svg)

## Blackout

With `--kind full --from top`, there is no void, and the traces run down from the top. With `--drain-from edge`, they lose their power on the way. The dark traces in the lower half come from the sides.

![Blackout](10-blackout.svg)

## Blackout around a void

This picture has the same board as the previous one. An empty circle has broken the traces in its way, and the broken ends have pads.

![Blackout around a void](11-blackout-void.svg)

## From a corner

With `--from top-left --ending cut`, the traces run across the canvas from one corner, and a hexagon cuts them off.

![From a corner](12-corner.svg)

## From the void

With `--from void`, the traces start at the rings of the eclipse and spread over the canvas.

![From the void](13-from-void.svg)

## From the void, with a sparse board

With `--fill 0.3`, fewer traces branch off, so the bundles that leave the hexagon stand out.

![From the void, with a sparse board](14-from-void-sparse.svg)
