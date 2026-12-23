# Virus examples

These images show the `virus` generator. `generate.sh` builds `hexgrid` and regenerates every image in this directory, and you can run it from any directory. Read the script for the exact flags of each image. Every command also passes `--label-font 'DejaVu Sans Mono'`, so that the labels land in the same places on every machine, and the descriptions below leave that flag out. The [generator's README](../README.md) explains how the generator builds the network and simulates the outbreak.

## Default options

`hexgrid virus --seed 1` uses the default colors and a transparent background. Patient zero is the filled hexagon in the top-right corner. After 40 steps, the virus has spread across the top half of the network, and the links that carried it form a trunk that leads back to patient zero.

![Default options](01-defaults.svg)

## Dark background

This image uses the same seed as the first image, on a dark background. The front of the outbreak glows, and the subnet where it started has burned out to a dark red.

![Dark background](02-dark.svg)

## Early and late

These images use the same seed and options as the second image, with `--steps 30` and `--steps 70`. Because the generator draws the network and the outbreak from separate random sources, the network stays the same, and a larger step count shows the same outbreak later on. After 30 steps, the virus has worked its way back up its branch of the backbone to the device next to the core, and the packet stubs show the payloads on their way to the core and to the neighboring subnets. After 70 steps, most of the network has burned out, and the front has moved to the far corner.

![After 30 steps](03-early.svg)

![After 70 steps](04-late.svg)

## Host labels

With `--host-labels`, the generator also names the switches and the databases after their subnet's own `/24`, where the names fit. In `10.1.4.0/24`, for example, the distribution switch is `SW-1.4`, and an access switch is `SW-1.4.1`.

![Host labels](05-host-labels.svg)

## Plain outbreak

With `--age-rings=false --flow-lines=false --packets=false --heat=false`, every infected device gets the same overlay, every link that carried the virus keeps its own number of traces, and every infection uses the accent color. The image then shows only which devices the virus has reached.

![Plain outbreak](06-plain.svg)

## Dense network

With `--iot-reduction 0 --device-spacing 0`, the generator keeps every printer, camera, and sensor and packs the devices as tightly as their sizes allow. The camera networks and labs then appear as fields of small filled hexagons.

![Dense network](07-dense.svg)

## Sparse network

With `--subnets 6 --device-spacing 0.2`, the canvas holds fewer and larger subnets, and the devices keep more room between them. The subnets cannot grow beyond their share of the canvas, so the wider spacing leaves each subnet with fewer devices than its target.

![Sparse network](08-sparse.svg)

## Grown from the center

With `--grow-from-center --subnets 6 --min-devices 15 --max-devices 25 --device-spacing 0.1`, the six subnets grow outward from the core, and each subnet claims only the room that its 15 to 25 devices need. The network forms a blob in the middle of the canvas, and the edges stay empty. A larger spacing would make each subnet larger and keep its devices.

![Grown from the center](09-grown.svg)

## Few devices

With `--min-devices 10 --max-devices 15`, each subnet holds only 10 to 15 devices. The subnets still fill the canvas, so their devices spread out over the whole subnet instead of crowding around the distribution switch.

![Few devices](10-few-devices.svg)

## Virulent outbreak

With `--virulence 3 --steps 15`, every device is three times as likely to catch the virus in each step, so the virus crosses most of the network in 15 steps.

![Virulent outbreak](11-virulent.svg)

## Neon

This image uses flat hexagons, cyan and magenta, a glow on the network, and a dim background grid.

![Neon](12-neon.svg)

## Narrower bottom

`--bottom-width 6` narrows the bottom edge of the network to 6 inches, so the network fills a trapezoid, such as the shape of the back panel of a jacket. The generator places everything inside the trapezoid, and the background fills only the trapezoid.

![Narrower bottom](13-narrow-bottom.svg)

## Holo tiles

`--background-tiles holo` gives each subnet a glowing border and scan lines. A subnet that the virus has reached has the accent color, and the subnets that fell first have burnt out and are darker. `--tile-damage 0.3` breaks some of the tiles, and `--base-glow-style laser` and `--accent-glow-style laser` turn the lines white with a glowing edge.

![Holo tiles](14-holo.svg)

## Tight glow over faint tiles

This image puts a clear design in front of quiet tiles. `--tile-opacity 0.2` makes the `holo` tiles faint. Both glows have the `laser` style and a blur radius of only 0.011 inches, so the lines stay sharp. The accent glow has an opacity of 0.41 and the base glow only 0.16, so the infection stands out from the clean network.

![Tight glow over faint tiles](15-tight-glow.svg)

## Schematic frame

`--frame schematic` puts the design into a technical drawing whose title block describes the outbreak. The design keeps its layout and shrinks to fit. This image and the next two are 18 by 24 inches, and `--scale 2.4 --line-weight 2` sizes the design for a poster.

![Schematic frame](16-schematic.svg)

## HUD frame

This is the same design with `--frame hud`. `--frame-title 'Zero day'` replaces the title, and `--frame-label STEP=` hides the step.

![HUD frame](17-hud.svg)

## Worn print

This is the same design again, in ink colors on cream paper. `--wear 0.4` chips and scratches the drawing and its frame.

![Worn print](18-worn-print.svg)
