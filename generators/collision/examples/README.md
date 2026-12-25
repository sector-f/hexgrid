# Collision examples

These images show the `collision` generator. `generate.sh` builds `hexgrid` and regenerates every image in this directory, and you can run it from any directory. Read the script for the exact flags of each image.

## Default options

`hexgrid collision --seed 42` uses the default colors and a transparent background.

![Default options](01-defaults.svg)

## Two jets

With `--jets 2`, most of the energy goes in two directions.

![Two jets](02-two-jets.svg)

## One jet

With `--jets 1`, one side of the detector gets most of the energy.

![One jet](03-one-jet.svg)

## Many tracks

`--tracks 1` fills the detector with tracks.

![Many tracks](04-many-tracks.svg)

## Low bars

With `--size 1 --bar-height 0.1`, the detector is as large as possible.

![Low bars](05-low-bars.svg)

## Pointy

With `--orientation pointy`, two of the corners of the wall are at the top and the bottom.

![Pointy](06-pointy.svg)

## Wallpaper

This canvas has the shape of a computer screen. The region tiles show the rings and the jets.

![Wallpaper](07-wallpaper.svg)

## Paper

Dark lines without a glow suit a print on paper. `--scale` and `--line-weight` make them thick enough to print.

![Paper](08-paper.svg)
