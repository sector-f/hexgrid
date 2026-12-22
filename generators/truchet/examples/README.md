# Truchet examples

These images show the `truchet` generator. `generate.sh` builds `hexgrid` and regenerates every image in this directory, and you can run it from any directory. Read the script for the exact flags of each image. The [generator's README](../README.md) explains how the tiles, curves, and decorations work.

## Default options

`hexgrid truchet --seed 42` uses the default colors and a transparent background. Most tiles have three arcs, about a third of the tiles have a straight line through the center, and each curve has one to three parallel traces.

![Default options](01-defaults.svg)

## Neon

This image uses the same seed as the first image, with a dark background and glowing accent loops.

![Neon](02-neon.svg)

## Honeycomb

With `--straight-probability 0 --outer-arc-probability 0`, every tile has three inner arcs. The arcs join into the regular rings and chains of the classic hexagonal Truchet pattern.

![Honeycomb](03-honeycomb.svg)

## Triangles

With `--straight-probability 0 --outer-arc-probability 1`, every arc follows the tile's edge wherever the turn allows it. The outer arcs line up into long straight lines and large triangles. The generator still uses an inner arc wherever an outer arc would make a sharp turn.

![Triangles](04-triangles.svg)

## Ribbons

With `--straight-probability 0.8`, most tiles have a straight line through the center. Every curve in this image has two or three parallel traces, so the curves become long, winding ribbons.

![Ribbons](05-ribbons.svg)

## Synthwave

This image enables both glows and draws half of the closed loops in the accent color.

![Synthwave](06-synthwave.svg)

## Fine maze

A pitch of 0.1 inch with single traces packs more than twice as many tiles onto the canvas, which makes a dense maze.

![Fine maze](07-fine-maze.svg)

## Flat orientation

With `--orientation flat`, the lattice has vertical lines instead of horizontal ones, so the straight runs of the curves are vertical.

![Flat orientation](08-flat-orientation.svg)

## Circuit board

This image uses more empty tiles, more vias, and a component at every free tile center. The empty tiles hold large components, and the curves that reach them end at terminal pads.

![Circuit board](09-circuit-board.svg)

## Blueprint

This image uses single traces and shows the background grid.

![Blueprint](10-blueprint.svg)

## Outer-arc probability

These four images use the same seed and `--outer-arc-probability` values of 0, 0.35, 0.7, and 1. No tile in them has a straight line. As the probability rises, the small rings around the tile centers give way to longer straight lines along the tile edges.

| 0 | 0.35 |
| --- | --- |
| ![Outer-arc probability 0](11-outer-arcs-0.svg) | ![Outer-arc probability 0.35](11-outer-arcs-0.35.svg) |
| **0.7** | **1** |
| ![Outer-arc probability 0.7](11-outer-arcs-0.7.svg) | ![Outer-arc probability 1](11-outer-arcs-1.svg) |

## Narrower bottom

`--bottom-width 6` narrows the bottom edge of the pattern to 6 inches, so the pattern fills a trapezoid, such as the shape of the back panel of a jacket. The generator places everything inside the trapezoid, and the background fills only the trapezoid.

![Narrower bottom](12-narrow-bottom.svg)

## Holo tiles

`--background-tiles holo` gives each area between the curves a glowing border and scan lines. An area inside an accent-color loop has the accent color. `--base-glow-style laser` and `--accent-glow-style laser` turn the lines white with a glowing edge, and the small blur radius keeps the glow tight. The base glow is fainter than the accent glow, so the accent color stands out.

![Holo tiles](13-holo.svg)
