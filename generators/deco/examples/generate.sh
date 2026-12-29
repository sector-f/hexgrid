#!/bin/sh
# Regenerates the example images in the directory that holds this script. You can run the
# script from any directory.
set -eu

cd "$(dirname "$0")"
go build -o hexgrid ../../../cmd/hexgrid

dark='#04050a'

./hexgrid deco --seed 42 -o 01-defaults.svg

./hexgrid deco --seed 5 -W 12 -H 18 --background "$dark" -o 02-poster.svg

./hexgrid deco --seed 2 -W 12 -H 18 --background "$dark" --image processor -o 03-processor.svg

./hexgrid deco --seed 1 -W 12 -H 18 --background "$dark" --image none -o 04-no-image.svg

./hexgrid deco --seed 11 -W 12 -H 18 --background "$dark" --orientation flat -o 05-flat.svg

./hexgrid deco --seed 8 -W 12 -H 18 --background "$dark" \
  --lit 1 --image-share 1 --scale 0.7 \
  -o 06-fully-lit.svg

./hexgrid deco --seed 9 -W 9 -H 16 --background "$dark" --scale 0.8 \
  --base-color '#8e9db0' --accent-color '#28d7f0' --second-color '#ff4438' \
  --third-color '#f4f1e6' --fourth-color '#3f86ff' \
  -o 07-phone.svg

./hexgrid deco --seed 4 -W 12 -H 18 --background "$dark" --position top-left -o 11-corner.svg

./hexgrid deco --seed 5 -W 12 -H 18 --background "$dark" \
  --scale 0.7 --lit 0.2 --metal-pattern rows \
  -o 12-rows.svg

./hexgrid deco --seed 8 -W 12 -H 18 --background "$dark" \
  --scale 0.7 --lit 0.1 --metal-pattern rings \
  -o 13-rings.svg

./hexgrid deco --seed 14 --background "$dark" \
  --base-glow --accent-glow --accent-glow-style laser \
  -o 08-laser.svg

./hexgrid deco --seed 5 --background "$dark" \
  --background-tiles shield --tile-opacity 0.35 --frame schematic \
  -o 09-schematic.svg

./hexgrid deco --seed 6 -W 18 -H 24 --scale 1.6 --background '#f2ead8' \
  --base-color '#4a4334' --accent-color '#cf2f1f' --second-color '#0a6a72' \
  --third-color '#c07a10' --fourth-color '#16213f' \
  -o 10-paper.svg

rm hexgrid
