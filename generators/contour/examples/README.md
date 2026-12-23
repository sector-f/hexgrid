# Contour examples

These images show the `contour` generator. `generate.sh` builds `hexgrid` and regenerates every image in this directory, and you can run it from any directory. Read the script for the exact flags of each image. The [generator's README](../README.md) explains how the generator builds the terrain, finds the water, and draws the styles.

## Default options

`hexgrid contour --seed 1` uses the default colors and a transparent background. The land is a hillshade, whose dots are largest on the slopes that face the light from the northwest, and the water is a halftone, whose dots grow with the depth. Rivers of accent-colored dots run downhill into the sea and the lakes.

![Default options](01-defaults.svg)

## Dark background

This image uses the same seed as the first image, on a dark background.

![Dark background](02-dark.svg)

## Contours

With `--land-style contours --water-style contours`, the generator draws the same map as contour lines. Every fifth contour line on land is an index line with two lines, and the shore is an index line too. The contour lines end at the rivers, so they bend upstream into a V where they cross a valley.

![Contours](03-contours.svg)

## Contours with halftone water

With `--land-style contours --water-style halftone`, the land has contour lines and the water has halftone dots.

![Contours with halftone water](04-contours-halftone-water.svg)

## Contours with rings

With `--water-style rings`, the water has rings that follow the shore, like the water lines on an old chart, instead of depth contours.

![Contours with rings](05-contours-rings.svg)

## Halftone with rings

With `--land-style halftone --water-style rings`, the dots on land grow with the height in eight steps, from the lowlands by the shore to the highest peaks.

![Halftone with rings](06-halftone-rings.svg)

## No rivers

With `--river-area 0`, the map has no rivers, so the contour lines run unbroken across the valleys. This image uses the same seed as the contours image.

![No rivers](07-no-rivers.svg)

## Archipelago

With `--water-fraction 0.55`, the sea covers more than half of the map and leaves islands and peninsulas.

![Archipelago](08-archipelago.svg)

## Alpine

With `--mountains 2.5 --feature-size 6`, broad mountain ranges dominate the map, and the hillshade shows their ridges and valleys.

![Alpine](09-alpine.svg)

## Lowlands

With `--mountains 0`, the map has only rolling hills. `--contour-levels 24` spaces the contour lines farther apart.

![Lowlands](10-lowlands.svg)

## Erosion

These images use the same seed with an erosion of 0, 1, and 4. Without erosion, the terrain is the raw noise, and its slopes are rough and unorganized. With more erosion, the rivers cut deeper valleys, and the slopes between them form branching networks of ridges and gullies.

![Erosion 0](11-erosion-0.svg)
![Erosion 1](11-erosion-1.svg)
![Erosion 4](11-erosion-4.svg)

## Flat orientation

With `--orientation flat`, the hexagons have flat tops, and the contour lines follow the axes of the flat lattice, which include vertical lines instead of horizontal ones.

![Flat orientation](12-flat-orientation.svg)

## Fine

A pitch of 0.06 inch, with thinner outlines and traces, draws the same kind of landscape in more detail. The terrain does not depend on the pitch, so a finer pitch shows smaller valleys and ridges without changing the shape of the land.

![Fine](13-fine.svg)

## Blueprint

This image uses the colors of the blueprint preset and turns off the glow of the water.

![Blueprint](14-blueprint.svg)

## Narrower bottom

`--bottom-width 6` narrows the bottom edge of the map to 6 inches, so the map fills a trapezoid, such as the shape of the back panel of a jacket. This image uses the settings of the image with contours and rings. The contour lines run past the slanted sides, the renderer crops them there, and the background fills only the trapezoid.

![Narrower bottom](15-narrow-bottom.svg)

## River traces

With `--river-style traces`, which is the default for contour lines, the generator draws each river as a line that follows the water down its course instead of as a row of dots. The tributaries join the main river where they meet, the lines end in the lakes and the sea, and the contour lines on land still bend upstream where they cross a valley.

![River traces](16-river-traces.svg)

## Holo tiles

`--background-tiles holo` gives the land and the water glowing borders and scan lines. The land has five regions, which get brighter from the shore to the peaks, and the water gets brighter where it is deeper. `--base-glow-style laser` and `--accent-glow-style laser` turn the lines white with a glowing edge, and the small blur radius keeps the glow tight. The base glow is fainter than the accent glow, so the accent color stands out.

![Holo tiles](17-holo.svg)

## Worn map

This poster of 18 by 24 inches puts a map on cream paper into a frame with `--frame schematic`. The title block shows how much of the map is water and how many lakes, peaks, and rivers it has. `--wear 0.3` chips and scratches the print.

![Worn map](18-worn-map.svg)
