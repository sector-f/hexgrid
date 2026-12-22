#!/bin/sh
# Regenerates the example pulse images in the directory that holds this script.
# You can run the script from any directory.
set -eu

cd "$(dirname "$0")"
go build -o hexgrid ../../../cmd/hexgrid

dark='#0b0b16'

./hexgrid pulse --seed 1 -o 01-defaults.svg

./hexgrid pulse --seed 1 --background "$dark" \
  -o 02-dark.svg

./hexgrid pulse --seed 2 --background "$dark" \
  --align \
  -o 03-aligned.svg

./hexgrid pulse --seed 3 --background "$dark" \
  --ring-spacing 2 --min-rings 8 --max-rings 14 --accent-rings 18 \
  -o 04-dense.svg

./hexgrid pulse --seed 4 --background "$dark" \
  --emitters 2 --ring-spacing 4 --min-rings 10 --max-rings 14 --accent-rings 16 \
  --base-lines 2 --accent-lines 3 --junction-scale 0.42 \
  -o 05-wide.svg

./hexgrid pulse --seed 5 --background "$dark" \
  --align --emitters 5 --base-glow \
  --base-color '#2bd9e6' --accent-color '#ff3fb4' \
  -o 06-neon.svg

./hexgrid pulse --seed 6 --background "$dark" \
  --orientation flat --gap-margin 0 \
  --base-color '#8fa8ff' --accent-color '#ffd23f' \
  -o 07-flat.svg

./hexgrid pulse --seed 1 --background "$dark" \
  --show-background-grid \
  -o 08-grid.svg

./hexgrid pulse --seed 1 --background "$dark" \
  --junction-scale 0.5 \
  -o 09-large-junctions.svg

./hexgrid pulse --seed 5 --background "$dark" \
  --align --emitters 5 --base-glow --bottom-width 6 \
  --base-color '#2bd9e6' --accent-color '#ff3fb4' \
  -o 10-narrow-bottom.svg

./hexgrid pulse --seed 5 --background "$dark" \
  --base-color '#7a5cff' --accent-color '#ff9d2e' \
  --base-glow --accent-glow --base-glow-style laser --accent-glow-style laser \
  --base-glow-blur-radius 0.011 --accent-glow-blur-radius 0.011 \
  --base-glow-opacity 0.16 --accent-glow-opacity 0.41 \
  --background-tiles holo --tile-opacity 0.5 --tile-damage 0.2 \
  -o 11-holo.svg

rm hexgrid
