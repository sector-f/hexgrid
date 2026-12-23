# City examples

These images show the `city` generator. `generate.sh` builds `hexgrid` and regenerates every image in this directory, and you can run it from any directory. Read the script for the exact flags of each image.

## Default options

`hexgrid city --seed 42` uses the default colors and a transparent background.

![Default options](01-defaults.svg)

## Neon

The laser glow gives each line a pale core. The park in the middle leaves the highways around it visible.

![Neon](02-neon.svg)

## Shaded poster

This 18 by 24 inch poster uses `--scale 2`, and the region tiles shade the roofs and walls.

![Shaded poster](03-shaded-poster.svg)

## Paper poster

Light region tiles and dark lines without a glow suit a print on paper.

![Paper poster](04-paper-poster.svg)

## Downtown

Only downtown has a positive weight, and the towers are up to 50 steps tall.

![Downtown](05-downtown.svg)

## Garden city

Parks cover more of the ground than housing, and the buildings are low, so most of the highways are visible.

![Garden city](06-garden-city.svg)

## Works

Industrial districts and data centers share this city, and damaged holo tiles cover the buildings.

![Works](07-works.svg)

## Block

`--layout block` draws a square piece of the city on a base.

![Block](08-block.svg)

## One building

A block with one district and one building shows a single tower.

![One building](09-one-building.svg)

## Back patch

This patch narrows toward the bottom, like the back of a jacket. It has no glow, and its lines and the gaps in its bundles are 0.02 inches wide.

![Back patch](10-back-patch.svg)
