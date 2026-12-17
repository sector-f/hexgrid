# Landscape examples

These images show the `landscape` generator. `generate.sh` builds `hexgrid` and regenerates every image in this directory, and you can run it from any directory. Read the script for the exact flags of each image. The [generator's README](../README.md) explains how the generator builds the world, casts the rays, and lights the scene.

Each image holds about 24,000 dots at the default pitch of 0.05 inches, so each file is about 2.7 MB, and a browser may take a moment to draw it.

## Default options

`hexgrid landscape --seed 1` uses the default colors and a transparent background. The camera stands 1,000 meters above the middle of the world and looks north, 6 degrees below the horizon. The sun shines from the west, 20 degrees above the horizon, so the slopes that face west are bright and the slopes that face east lie in shadow. The haze turns the distant ridges toward the color of the sky.

![Default options](01-defaults.svg)

## Dark background

This image uses the same seed as the first image, on a dark background.

![Dark background](02-dark.svg)

## Island at sunset

With `--island 1`, the generator lowers the edges of the world under the sea, so the world becomes an island. The camera stands on the southern coast and looks south toward a low sun. The waves break up the reflection of the sun into a path of light on the water, and the land in front of the camera lies in shadow.

![Island at sunset](03-island-sunset.svg)

## Lakes from above

With `--camera-height 4000 --camera-tilt -25`, the camera looks down into the valleys from 4,000 meters. With `--min-lake-area 0.2`, the generator keeps each basin of at least 0.2 square kilometers as a lake, so the valleys hold more lakes.

![Lakes from above](04-lakes-from-above.svg)

## Low camera

With `--camera-height 30 --camera-tilt 3`, the camera stands 30 meters above the ground and looks slightly upward across low hills toward a lake. The fine detail of the ground fills the foreground, and a narrower field of view of 50 degrees makes the distant hills larger.

![Low camera](05-low-camera.svg)

## Clear air

With `--haze-distance 0`, the generator draws no haze, so the distant ridges keep the land color and stand out sharply against the sky.

![Clear air](06-clear-air.svg)

## Synthwave colors

This image sets the land, water, sky, sun, and background colors to the synthwave palette of the web interface. The camera stands on the coast of an island and looks out to sea toward a low sun.

![Synthwave colors](07-synthwave.svg)

## Narrower bottom

`--bottom-width 6` narrows the bottom edge of the image to 6 inches, so the image fills a trapezoid, such as the shape of the back panel of a jacket. The generator places everything inside the trapezoid, and the background fills only the trapezoid.

![Narrower bottom](08-narrow-bottom.svg)
