#!/bin/sh
# Regenerates the example stacks in the directory that holds this script. You
# can run the script from any directory.
set -eu

cd "$(dirname "$0")"
go build -o hexgrid ../../../cmd/hexgrid

dark='#0b0b16'

# laser draws a stack with the tight laser glow that several examples share.
laser() {
  ./hexgrid stack --background "$dark" \
    --base-glow --base-glow-style laser --base-glow-blur-radius 0.01 --base-glow-opacity 0.25 \
    --accent-glow --accent-glow-style laser --accent-glow-blur-radius 0.015 \
    "$@"
}

./hexgrid stack --seed 42 -o 01-defaults.svg

laser --seed 2 --structure tower \
  --base-color '#2bd9e6' --accent-color '#ff3fb4' \
  -o 02-tower.svg

laser --seed 2 --structure tiles \
  --base-color '#a48bff' --accent-color '#3df2b4' \
  -o 03-tiles.svg

laser --seed 3 --structure stairs -W 12 -H 12 --scale 1.2 \
  --base-color '#f2c14e' --accent-color '#ff4d3d' \
  -o 04-stairs.svg

laser --seed 3 --structure pyramid \
  --base-color '#ff8a3d' --accent-color '#39d0ff' \
  -o 05-pyramid.svg

laser --seed 3 --structure pair \
  --base-color '#76e39a' --accent-color '#e8f06b' \
  -o 06-pair.svg

laser --seed 2 --structure slabs --layer-count 6 \
  --base-color '#ff5c8a' --accent-color '#ffd23f' \
  -o 07-slabs.svg

laser --seed 5 -W 18 -H 24 --scale 2 --structure tower --layer-count 6 \
  --base-color '#2bd9e6' --accent-color '#ff3fb4' \
  --background-tiles regions \
  -o 08-shaded-poster.svg

./hexgrid stack --seed 7 -W 18 -H 24 --scale 2 --line-weight 1.5 --structure pyramid \
  --background '#f5eedf' --base-color '#0a4a52' --accent-color '#d63f17' \
  --frame schematic \
  -o 09-paper-schematic.svg

# A wallpaper has the shape of a screen, and three layers fill its height.
laser --seed 2 -W 16 -H 9 --structure pair --layer-count 3 \
  --base-color '#a48bff' --accent-color '#3df2b4' --show-background-grid --grid-color '#2a2450' \
  -o 10-wallpaper.svg

# The back of a jacket is narrower at the waist. This patch has no glow, and its
# scale keeps the lines wide enough to print.
./hexgrid stack --seed 1 -W 11 -H 14 --bottom-width 9.5 --scale 2 --line-weight 1.25 \
  --structure tower --layer-count 4 \
  --background '#0b0b16' --base-color '#e8e4d8' --accent-color '#ff3b30' \
  -o 11-back-patch.svg

rm hexgrid
