# Fault examples

These images show the `fault` generator. `generate.sh` builds `hexgrid` and regenerates every image in this directory, and you can run it from any directory. Read the script for the exact flags of each image. The [generator's README](../README.md) explains how the generator builds the substrate and grows the fractures.

## Default options

`hexgrid fault --seed 1` uses the default colors and a transparent background. Three impact points each send three to five fractures through a substrate whose traces run along two lattice axes. The fractures cut the substrate traces that they cross, and they remove the substrate components that they pass through. Each cut trace ends in a terminal pad beside the fracture.

![Default options](01-defaults.svg)

## Dark background

This image uses the same seed as the first image, on a dark background.

![Dark background](02-dark.svg)

## Single impact

With `--impacts 1 --min-rays 5 --max-rays 6 --crack-length 90`, one impact point sends five or six long fractures across the canvas.

![Single impact](03-single-impact.svg)

## Shattered

With `--impacts 8 --crack-length 70 --fork-probability 0.12`, eight impact points send fractures that fork often. The fractures run into each other and stop, so they divide the substrate into small fragments.

![Shattered](04-shattered.svg)

## One substrate axis

With `--substrate-axes 1`, the substrate traces run only from west to east, so the substrate reads as rows of components.

![One substrate axis](05-one-axis.svg)

## Three substrate axes

With `--substrate-axes 3 --substrate-spacing 4`, the substrate traces run along all three lattice axes and connect components that lie four steps apart, so the substrate forms a mesh of triangles.

![Three substrate axes](06-three-axes.svg)

## Cleavage

With `--turn-probability 0`, the fractures never turn, so each fracture runs in a straight line until it forks or stops. With `--fork-probability 0.1`, the fractures fork more often than they do by default, and the branches form a crystalline pattern of 60-degree angles.

![Cleavage](07-cleavage.svg)

## Neon

This image uses flat hexagons, a glow on the substrate as well as on the fractures, and three parallel traces in each fracture that leaves an impact point.

![Neon](08-neon.svg)

## Buckled components

This image uses the same seed as the second image. With `--buckle-probability 0.4`, each substrate component that a fracture passes through has a 40% chance to stay in place and buckle into a larger double or triple component. The other components that the fractures pass through disappear, as they do in the second image.

![Buckled components](09-buckled.svg)

## Narrower bottom

`--bottom-width 6` narrows the bottom edge of the image to 6 inches, so the substrate fills a trapezoid, such as the shape of the back panel of a jacket. This image uses the settings of the neon image. The generator places the substrate and the impact points inside the trapezoid, and the background fills only the trapezoid.

![Narrower bottom](10-narrow-bottom.svg)

## Holo tiles

`--background-tiles holo` gives the ground around the cracks a glowing border and scan lines in the accent color, and it gives each intact piece of the substrate its own region in the base color. `--tile-damage 0.2` breaks some of the tiles. `--base-glow-style laser` and `--accent-glow-style laser` turn the lines white with a glowing edge, and the small blur radius keeps the glow tight. The base glow is fainter than the accent glow, so the accent color stands out.

![Holo tiles](11-holo.svg)
