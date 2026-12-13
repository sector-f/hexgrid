# Vault examples

These images show the `vault` generator. `generate.sh` builds `hexgrid` and regenerates every image in this directory, and you can run it from any directory. Read the script for the exact flags of each image. The [generator's README](../README.md) explains how the vaults, the mazes, the intrusion route, and the trunk lines work.

## Default options

`hexgrid vault --seed 42` uses the default colors and a transparent background. One vault with four walls fills the canvas. The intrusion route runs from an access port on the canvas edge, through an opening in the outer wall and along the passages of the maze, to the core.

![Default options](01-defaults.svg)

## Neon

This image uses the same seed as the first image, with a dark background and a glowing intrusion route.

![Neon](02-neon.svg)

## Network

With `--vault-count 4 --walls 3`, the map holds four smaller vaults, and trunk lines connect them. This image enables both glows.

![Network](03-network.svg)

## Sprawl

With `--vault-count 8 --walls 2 --gates-per-wall 3`, the generator places as many small vaults as fit on the canvas. The extra gates give each wall more openings, so the mazes have more ways in.

![Sprawl](04-sprawl.svg)

## Fortress

With `--walls 8 --gates-per-wall 1`, every wall has a single gate, so the intrusion route has only one way through each wall and winds through every band of the maze.

![Fortress](05-fortress.svg)

## Labyrinth

A smaller pitch and thinner traces pack many more triangles into the vault, and a straightness of 0.3 makes the passages twist.

![Labyrinth](06-labyrinth.svg)

## Blocks

With `--corridor-step 4`, the triangles of the maze are four lattice steps on a side, which gives a coarse maze of wide passages.

![Blocks](07-blocks.svg)

## Flat orientation

With `--orientation flat`, the lattice has vertical lines instead of horizontal ones, so the walls have vertical sides. This image holds two vaults.

![Flat orientation](08-flat-orientation.svg)

## Blueprint

This image shows the background grid and draws each wall with two traces.

![Blueprint](09-blueprint.svg)

## No intrusion route

With `--intrusion-route=false`, nothing marks a path through the mazes, so each vault looks like an ordinary maze. This image draws each trunk line with three traces.

![No intrusion route](10-no-intrusion.svg)

## Straightness

These three images use the same seed with `--straightness` set to 0, 0.5, and 1. At 0, the maze picks a random direction at every step, so the passages twist. At 1, the maze continues straight ahead wherever it can, so the passages run in long lines that follow the walls.

![Straightness 0](11-straightness-0.svg)

![Straightness 0.5](11-straightness-0.5.svg)

![Straightness 1](11-straightness-1.svg)
