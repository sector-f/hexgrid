# Breakout examples

These images show the `breakout` generator. `generate.sh` builds `hexgrid` and regenerates every image in this directory, and you can run it from any directory. Read the script for the exact flags of each image.

## Default options

`hexgrid breakout --seed 42` uses the default colors and a transparent background.

![Default options](01-defaults.svg)

## Neon

The laser glow gives each line a pale core.

![Neon](02-neon.svg)

## One chip

A single chip connects to every pad, so its branches grow into large trees.

![One chip](03-one-chip.svg)

## Many chips

The generator tries to place 14 small chips, and each of them has only short branches.

![Many chips](04-many-chips.svg)

## Connectors

More connectors line the edges, and the pads are farther apart.

![Connectors](05-connectors.svg)

## Straight

With `--wander 0`, the traces take the most direct way. `--orientation flat` puts the connectors on the left and the right.

![Straight](06-straight.svg)

## Territories poster

This 18 by 24 inch poster uses `--scale 2`, and the region tiles show the area around each branch.

![Territories poster](07-territories-poster.svg)

## Paper schematic

`--frame schematic` and dark lines without a glow suit a print on paper.

![Paper schematic](08-paper-schematic.svg)

## Wallpaper

This canvas has the shape of a computer screen.

![Wallpaper](09-wallpaper.svg)

## Back patch

This patch narrows toward the bottom, like the back of a jacket. It has no glow and no connectors, and its lines are wide enough to print.

![Back patch](10-back-patch.svg)

## Short tree

With `--reach 0.42`, the branches of a single chip stop before they reach the edges. The chip has lit cells, and rings and small hexagons fill the empty space.

![Short tree](11-short-tree.svg)

## Several short trees

The first chip lies near the middle, and the rings surround it.

![Several short trees](12-several-short-trees.svg)
