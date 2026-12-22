# Drainage examples

These images show the `drainage` generator. `generate.sh` builds `hexgrid` and regenerates every image in this directory, and you can run it from any directory. Read the script for the exact flags of each image. The [generator's README](../README.md) explains how the terrain, the channels, and the main stems work.

## Default options

`hexgrid drainage --seed 42` uses the default colors and a transparent background. The canvas drains to three outlets on its edges, and the main stem of each basin uses the accent color.

![Default options](01-defaults.svg)

## Neon

This image uses the same seed as the first image, with a dark background and glowing main stems.

![Neon](02-neon.svg)

## Coast

With `--outlet-edge bottom --outlet-count 5`, the whole canvas drains to five outlets on the bottom edge, like rivers that run down to a coastline. `--accent-rivers 5` accents the main stem of every basin.

![Coast](03-coast.svg)

## Single outlet

With `--outlet-count 1`, the whole canvas drains to one outlet, so the network forms one large tree with one main stem. This image enables both glows.

![Single outlet](04-single-outlet.svg)

## Dense network

With `--channel-threshold 1`, every drainage cell holds a channel, so the channels fill the canvas.

![Dense network](05-dense.svg)

## Long runs

With `--channel-step 4`, a channel can turn or branch only every four lattice steps, which gives long straight runs and a more angular, engineered look. A threshold of 2 keeps the network dense at this coarser step.

![Long runs](06-long-runs.svg)

## Fine channels

With `--channel-step 1`, a channel can turn at every lattice position. A smaller pitch and thinner traces pack many more drainage cells onto the canvas, and a threshold of 12 keeps the smallest tributaries out of the image.

![Fine channels](07-fine-channels.svg)

## Flat orientation

With `--orientation flat`, the lattice has vertical lines instead of horizontal ones, so the straight runs of the channels are vertical.

![Flat orientation](08-flat-orientation.svg)

## Blueprint

This image shows the background grid and limits the largest channels to two traces with `--max-lines 2`.

![Blueprint](09-blueprint.svg)

## Roughness

These three images use the same seed with `--roughness` set to 0, 0.5, and 1. Smooth terrain gives straight channels that run directly to the outlets. Rough terrain gives winding channels and more unequal basins.

![Roughness 0](10-roughness-0.svg)

![Roughness 0.5](10-roughness-0.5.svg)

![Roughness 1](10-roughness-1.svg)

## Channel threshold

These three images use the same seed with `--channel-threshold` set to 2, 6, and 16. The terrain and the drainage are the same in all three images, and a larger threshold draws only the channels that collect more flow.

![Channel threshold 2](11-channel-threshold-2.svg)

![Channel threshold 6](11-channel-threshold-6.svg)

![Channel threshold 16](11-channel-threshold-16.svg)

## Narrower bottom

`--bottom-width 6` narrows the bottom edge of the image to 6 inches, so the network fills a trapezoid, such as the shape of the back panel of a jacket. This image uses the settings of the neon image. The generator places the outlets on the edge of the trapezoid, and the background fills only the trapezoid.

![Narrower bottom](12-narrow-bottom.svg)

## Holo tiles

`--background-tiles holo` gives the land around each tributary a glowing border and scan lines. The land that drains straight into a main stem has the accent color. `--tile-damage 0.3` breaks some of the tiles, and `--base-glow-style laser` and `--accent-glow-style laser` turn the lines white with a glowing edge.

![Holo tiles](13-holo.svg)
