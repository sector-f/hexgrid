# Pulse examples

These images show the `pulse` generator. `generate.sh` builds `hexgrid` and regenerates every image in this directory, and you can run it from any directory. Read the script for the exact flags of each image. The [generator's README](../README.md) explains how the generator places the emitters and how their rings interfere.

## Default options

`hexgrid pulse --seed 1` uses the default colors and a transparent background. One accent emitter and four base emitters send out rings. Where the rings meet in phase, small filled junctions join them. Where the rings meet out of phase, the weaker ring breaks and ends in terminal pads, so a base ring that crosses the accent rings becomes a row of short stubs.

![Default options](01-defaults.svg)

## Dark background

This image uses the same seed as the first image, on a dark background.

![Dark background](02-dark.svg)

## Aligned emitters

With `--align`, every emitter sits on the same coarse lattice, so the sides of all the rings lie on shared lattice lines. Rings of different emitters run along the same cells for long stretches, and where they are in phase, their traces form one bundle between two junctions.

![Aligned emitters](03-aligned.svg)

## Dense rings

With `--ring-spacing 2 --min-rings 8 --max-rings 14 --accent-rings 18`, the rings lie close together and reach farther, so more of them meet.

![Dense rings](04-dense.svg)

## Wide rings

With `--emitters 2 --ring-spacing 4`, two base emitters and the accent emitter send widely spaced rings across the whole canvas. With `--base-lines 2 --accent-lines 3`, each base ring has two parallel traces and each accent ring has three. Such wide rings fit inside the junctions only if the junctions are larger than the default, so the image also uses `--junction-scale 0.42`.

![Wide rings](05-wide.svg)

## Neon

This image aligns five base emitters, adds a glow to the base rings, and uses cyan and magenta.

![Neon](06-neon.svg)

## Flat hexagons

This image uses flat hexagons. With `--gap-margin 0`, a broken ring gives up only the positions where it meets a stronger ring, so the gaps are as narrow as possible.

![Flat hexagons](07-flat.svg)

## Background grid

This image uses the same seed as the second image. With `--show-background-grid`, the generator draws the background hexagon grid in the base color.

![Background grid](08-grid.svg)

## Large junctions

This image uses the same seed as the second image. With `--junction-scale 0.5`, the filled junctions where rings meet in phase are two thirds wider than the default junctions, so the junctions stand out as a pattern of bright dots across the rings.

![Large junctions](09-large-junctions.svg)

## Narrower bottom

`--bottom-width 6` narrows the bottom edge of the image to 6 inches, so the image fills a trapezoid, such as the shape of the back panel of a jacket. This image uses the settings of the neon image. The generator places the emitters inside the trapezoid, the renderer crops the rings at the slanted sides, and the background fills only the trapezoid.

![Narrower bottom](10-narrow-bottom.svg)

## Holo tiles

`--background-tiles holo` gives each emitter a region with a glowing border and scan lines, which holds the cells that its waves reach first. The regions fade toward the last ring. `--tile-damage 0.2` breaks some of the tiles. `--base-glow-style laser` and `--accent-glow-style laser` turn the lines white with a glowing edge, and the small blur radius keeps the glow tight. The base glow is fainter than the accent glow, so the accent color stands out.

![Holo tiles](11-holo.svg)
