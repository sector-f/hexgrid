# Hive examples

These images show the `hive` generator. `generate.sh` builds `hexgrid` and regenerates every image in this directory, and you can run it from any directory. Read the script for the exact flags of each image. The [generator's README](../README.md) explains how the clusters, the styles, the ribbons, and the infection work.

## Default options

`hexgrid hive --seed 1` uses the default colors and a transparent background. Eight clusters, two of them large, are honey or halftone clusters. Ribbons connect the neighboring clusters, and the infection spreads into one cluster from the place where a ribbon enters it.

![Default options](01-defaults.svg)

## Dark background

This image uses the same seed as the first image, on a dark background.

![Dark background](02-dark.svg)

## No traces

With `--traces=false`, the hive has no ribbons, so the clusters stand alone. The infection starts at a random cell on the rim of its cluster, because no ribbon marks where it enters.

![No traces](03-no-traces.svg)

## Swarm

With `--cluster-count 16 --large-clusters 0`, the canvas holds sixteen small clusters of similar size, and the ribbons form a dense network between them.

![Swarm](04-swarm.svg)

## Colony

With `--cluster-count 3 --large-clusters 3` and large clusters of 500 to 800 cells, three big clusters fill most of the canvas.

![Colony](05-colony.svg)

## Honey

With `--halftone-weight 0`, every cluster is a honey cluster. Each one fills a few patches of its cells, draws the other cells as outlines, and fades out at its fringe.

![Honey](06-honey.svg)

## Halftone

With `--honey-weight 0`, every cluster is a halftone cluster, so every cluster fades from full-size cells at its center to small dots at its edge. This image uses the same seed as the previous image.

![Halftone](07-halftone.svg)

## Outbreak

With `--infected-clusters 4 --infection-fraction 0.6`, the infection spreads into four clusters and covers more of each one.

![Outbreak](08-outbreak.svg)

## Wide ribbons

With `--ribbon-traces 8 --ribbon-lines 1`, the generator tries ribbons of up to eight single-line traces. A ribbon needs a straight row of rim cells at each end, so most ribbons come out narrower than eight traces.

![Wide ribbons](09-wide-ribbons.svg)

## Flat orientation

With `--orientation flat`, the hexagons have flat tops, and the lattice lines that the ribbons follow include vertical lines instead of horizontal ones.

![Flat orientation](10-flat-orientation.svg)

## Blueprint

This image uses the colors of the blueprint preset and turns off the infection's glow.

![Blueprint](11-blueprint.svg)

## Synthwave

This image uses the colors of the synthwave preset and turns on the glow of the clusters.

![Synthwave](12-synthwave.svg)

## Fine

A pitch of 0.08 inch, with thinner outlines and traces, packs more cells onto the canvas. The cluster sizes are larger to match.

![Fine](13-fine.svg)

## Grout

These images use the same seed with a grout of 0.006, 0.012, and 0.024 inch and no traces. The generator shrinks the hexagons to keep the grout, so a wider grout turns the honeycomb into a pattern of separate tiles.

![Grout 0.006](14-grout-0.006.svg)
![Grout 0.012](14-grout-0.012.svg)
![Grout 0.024](14-grout-0.024.svg)

## Loops

These images use the seed of the defaults with a loop fill of 0.25, 0.5, and 1. Concentric loops of three lines fill each empty space from its edge inward, and a loop fill of 1 fills each space until no room is left.

![Loop fill 0.25](15-loops-0.25.svg)
![Loop fill 0.5](15-loops-0.5.svg)
![Loop fill 1](15-loops-1.svg)

## Narrower bottom

`--bottom-width 6` narrows the bottom edge of the image to 6 inches, so the hive fills a trapezoid, such as the shape of the back panel of a jacket. Both images fill the empty space with loops. The slanted sides are open edges in both orientations, so the loops run off them. In the flat orientation, the top and bottom edges are open as well, so the loops run off all four edges.

![Narrower bottom](16-narrow-bottom.svg)

![Narrower bottom, flat orientation](16-narrow-bottom-flat.svg)

## Holo tiles

`--background-tiles holo` gives each cluster a region with a glowing border and scan lines, which holds the cells that are closer to it than to any other cluster. The surroundings of the infected cluster have the accent color. `--tile-damage 0.2` breaks some of the tiles. `--base-glow-style laser` and `--accent-glow-style laser` turn the lines white with a glowing edge, and the small blur radius keeps the glow tight. The base glow is fainter than the accent glow, so the accent color stands out.

![Holo tiles](17-holo.svg)
