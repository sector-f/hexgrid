# District map examples

These images show the `district` generator. `generate.sh` builds `hexgrid` and regenerates every image in this directory, and you can run it from any directory. Read the script for the exact flags of each image.

## Default options

`hexgrid district --seed 42` uses the default colors and a transparent background.

![Default options](01-defaults.svg)

## Neon

This image uses the same seed as the first image, with a dark background and glowing borders.

![Neon](02-neon.svg)

## Downtown

This image has sixteen districts in only the grid and hub styles, and its borders have three traces.

![Downtown](03-downtown.svg)

## Sprawl

This 16 by 10 inch canvas has 22 districts, and all four styles have equal weights.

![Sprawl](04-sprawl.svg)

## Flat orientation

With `--orientation flat`, the lattice has vertical lines instead of horizontal ones, so the borders and streets run vertically.

![Flat orientation](05-flat-orientation.svg)

## Parks and hubs

This image favors the hub style, which has a landmark and radiating avenues, and the park style, which has a ringed plaza and trails.

![Parks and hubs](06-parks-and-hubs.svg)

## Industrial

Every district in this image uses the industrial style, in which bundles of one to three traces connect large buildings.

![Industrial](07-industrial.svg)

## Blueprint

This image uses single-trace borders and shows the background grid.

![Blueprint](08-blueprint.svg)

## Border step

These four images use `--border-step` values of 1, 2, 3, and 4. A larger step makes each border turn less often. The default step is 3.

| 1 | 2 |
| --- | --- |
| ![Border step 1](09-border-step-1.svg) | ![Border step 2](09-border-step-2.svg) |
| **3** | **4** |
| ![Border step 3](09-border-step-3.svg) | ![Border step 4](09-border-step-4.svg) |

## Larger pitch

A larger `--pitch` enlarges every component and street, so the map shows fewer, larger features.

![Larger pitch](10-large-pitch.svg)

## Narrower bottom

`--bottom-width 6` narrows the bottom edge of the map to 6 inches, so the map fills a trapezoid, such as the shape of the back panel of a jacket. The generator places everything inside the trapezoid, and the background fills only the trapezoid.

![Narrower bottom](11-narrow-bottom.svg)

## Holo tiles

`--background-tiles holo` gives each district a glowing border and scan lines. The districts with a hub have the accent color. `--tile-damage 0.2` breaks some of the tiles. `--base-glow-style laser` and `--accent-glow-style laser` turn the lines white with a glowing edge, and the small blur radius keeps the glow tight. The base glow is fainter than the accent glow, so the accent color stands out.

![Holo tiles](12-holo.svg)

## HUD frame

`--frame hud` puts corner brackets and a few lines of text around the city, which is 18 by 24 inches here.

![HUD frame](13-hud.svg)
