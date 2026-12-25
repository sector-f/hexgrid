# Rupture examples

These images show the `rupture` generator. `generate.sh` builds `hexgrid` and regenerates every image in this directory, and you can run it from any directory. Read the script for the exact flags of each image.

## Default options

`hexgrid rupture --seed 42` uses the default colors and a transparent background.

![Default options](01-defaults.svg)

## Cluster

A single cluster of hexagons, with `--kind cluster --count 1`.

![Cluster](02-cluster.svg)

## Tear

With `--kind tear`, nothing is in the gap except splinters.

![Tear](03-tear.svg)

## Several tears

With `--count 3`, the ruptures are smaller and lie apart from each other.

![Several tears](04-several-tears.svg)

## Wide spacing

With both line spacings at 6, the lines are three times as far apart as in the closest pictures.

![Wide spacing](05-wide-spacing.svg)

## Large cluster

`--size 0.8` makes the cluster almost as wide as the canvas. With `--orientation pointy`, the lines can run horizontally.

![Large cluster](06-large-cluster.svg)

## Wallpaper

This canvas has the shape of a computer screen. The region tiles color the bundles and the ruptures.

![Wallpaper](07-wallpaper.svg)

## Paper

Dark lines without a glow suit a print on paper. `--scale` and `--line-weight` make them thick enough to print.

![Paper](08-paper.svg)
