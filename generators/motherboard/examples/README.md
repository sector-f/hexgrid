# Motherboard examples

These images show the `motherboard` generator. `generate.sh` builds `hexgrid` and regenerates every image in this directory, and you can run it from any directory. Read the script for the exact flags of each image. The [generator's README](../README.md) explains how the generator builds a board.

## Default options

`hexgrid motherboard --seed 1` uses the default colors and a transparent background. Six clusters cover the board, and each cluster receives one power feed from the nearest edge.

![Default options](01-defaults.svg)

## Dark background

This image uses the same seed as the first image, with `--background '#0b0b16' --accent-glow`. The next two images change one more option each, so they show the same board.

![Dark background](02-dark.svg)

## Inter-cluster traces

With `--inter-cluster-traces 8`, the generator adds eight accent-colored traces between components of neighboring clusters. The generator adds these traces last, so the rest of the board matches the previous image.

![Inter-cluster traces](03-inter-cluster-traces.svg)

## Stronger hue variation

With `--cluster-hue-variation 30`, the colors of the clusters range from violet to cyan, so the clusters are easy to tell apart. The contacts keep the exact base color.

![Stronger hue variation](04-hue-variation.svg)

## Two feeds per cluster

With `--max-power-sources-per-cluster 2`, each cluster receives one or two power feeds. All the feeds of a cluster start at the contacts beside its region.

![Two feeds per cluster](05-two-feeds.svg)

## Large contacts and small components

This board uses a finer grid, with `--pitch 0.32`, so every component is smaller. It also has contacts with a radius 1.275 times the pitch, five contacts on each edge, and 18 to 28 components in each cluster. The generator spaces the contacts far enough apart for their size, and it keeps every trace clear of them.

![Large contacts and small components](06-large-contacts.svg)

## Many small clusters

With `--cluster-count 12` and 3 to 7 components in each cluster, the board has many small clusters. Each cluster still has its own region and its own power feed.

![Many small clusters](07-many-small-clusters.svg)

## Narrow bottom edge

With `--bottom-width 6 --bottom-power-source-count 5`, the board is a trapezoid. The bottom row holds fewer contacts, so fewer clusters take their power from the bottom edge.

![Narrow bottom edge](08-narrow-bottom.svg)

## Contacts on one edge only

With `--top-power-source-count 0`, every cluster takes its power from the bottom edge. The regions then run from the bottom edge up to the top of the board, and the signal traces reach the components near the top.

![Contacts on one edge only](09-bottom-contacts-only.svg)

## Filler

These images use a sparse board, with `--cluster-count 4` and 4 to 8 components in each cluster, which leaves room for filler. The first image has no filler.

![A sparse board](10-sparse.svg)

With `--filler-density 1`, the generator fills the empty space with filler traces. Each filler trace runs between two small vias and connects no components. The filler traces have one to three lines, run in all three directions of the grid, and bend up to four times. The generator adds the filler last, so the rest of the board matches the previous image.

![Filler](11-filler.svg)

With `--filler-color '#8a5cff'`, the filler has its own color. The filler shares one random hue rotation of up to `--filler-hue-variation` degrees, so its color differs slightly from the color that you pass.

![Filler in its own color](12-filler-color.svg)

## Holo tiles

`--background-tiles holo` gives the part of the board that belongs to each cluster a glowing border and scan lines in the color of the cluster. The surroundings of the contacts that supply power have the accent color. `--base-glow-style laser` and `--accent-glow-style laser` turn the lines white with a glowing edge, and the small blur radius keeps the glow tight. The base glow is fainter than the accent glow, so the accent color stands out.

![Holo tiles](13-holo.svg)
