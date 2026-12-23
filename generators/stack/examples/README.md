# Stack examples

These images show the `stack` generator. `generate.sh` builds `hexgrid` and regenerates every image in this directory, and you can run it from any directory. Read the script for the exact flags of each image.

## Default options

`hexgrid stack --seed 42` uses the default colors and a transparent background.

![Default options](01-defaults.svg)

## Tower

The laser glow gives each line a pale core.

![Tower](02-tower.svg)

## Tiles

Two of the layers are split into four tiles.

![Tiles](03-tiles.svg)

## Stairs

Each layer moves to the side, so this structure suits a square canvas.

![Stairs](04-stairs.svg)

## Pyramid

The layers become smaller toward the top.

![Pyramid](05-pyramid.svg)

## Pair

Two smaller stacks stand on one large layer.

![Pair](06-pair.svg)

## Slabs

Six long layers cross each other.

![Slabs](07-slabs.svg)

## Shaded poster

This 18 by 24 inch poster uses `--scale 2`, and the region tiles shade the layers.

![Shaded poster](08-shaded-poster.svg)

## Paper schematic

`--frame schematic` and dark lines without a glow turn the stack into a technical drawing on paper.

![Paper schematic](09-paper-schematic.svg)

## Wallpaper

This canvas has the shape of a computer screen, and three layers fill its height.

![Wallpaper](10-wallpaper.svg)

## Back patch

This patch narrows toward the bottom, like the back of a jacket. It has no glow, and its lines are wide enough to print.

![Back patch](11-back-patch.svg)
