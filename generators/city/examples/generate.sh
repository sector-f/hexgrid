#!/bin/sh
# Regenerates the example cities in the directory that holds this script. You
# can run the script from any directory.
set -eu

cd "$(dirname "$0")"
go build -o hexgrid ../../../cmd/hexgrid

dark='#0b0b16'

# laser draws a city with the tight laser glow that several examples share.
laser() {
  ./hexgrid city --background "$dark" \
    --base-glow --base-glow-style laser --base-glow-blur-radius 0.01 --base-glow-opacity 0.25 \
    --accent-glow --accent-glow-style laser --accent-glow-blur-radius 0.015 \
    "$@"
}

./hexgrid city --seed 42 -o 01-defaults.svg

laser --seed 4 -W 12 -H 16 --scale 1.3 \
  --base-color '#2bd9e6' --accent-color '#ff3fb4' \
  -o 02-neon.svg

laser --seed 4 -W 18 -H 24 --scale 2 \
  --base-color '#2bd9e6' --accent-color '#ff3fb4' \
  --background-tiles regions \
  -o 03-shaded-poster.svg

./hexgrid city --seed 5 -W 18 -H 24 --scale 2 --line-weight 1.5 --background '#f5eedf' \
  --base-color '#0a4a52' --accent-color '#d63f17' \
  --background-tiles regions --tile-color '#e4d9c0' --tile-variation 0.1 \
  -o 04-paper-poster.svg

laser --seed 1 -W 12 -H 16 --scale 1.3 \
  --base-color '#ff8a3d' --accent-color '#39d0ff' \
  --downtown-weight 1 --housing-weight 0 --industrial-weight 0 --data-weight 0 --park-weight 0 \
  --max-height 50 \
  -o 05-downtown.svg

laser --seed 6 -W 16 -H 10 --scale 1.3 \
  --base-color '#76e39a' --accent-color '#e8f06b' \
  --downtown-weight 0 --housing-weight 2 --industrial-weight 0 --data-weight 0 --park-weight 3 \
  --max-height 14 \
  -o 06-garden-city.svg

laser --seed 3 -W 12 -H 16 --scale 1.3 \
  --base-color '#f2c14e' --accent-color '#ff4d3d' \
  --downtown-weight 0 --housing-weight 0 --industrial-weight 3 --data-weight 1 --park-weight 0 \
  --background-tiles holo --tile-damage 0.3 --tile-opacity 0.5 \
  -o 07-works.svg

laser --seed 1 -W 12 -H 12 --scale 1.1 \
  --base-color '#2bd9e6' --accent-color '#ff3fb4' \
  --layout block --max-height 44 --background-tiles regions \
  -o 08-block.svg

laser --seed 2 -W 9 -H 12 --scale 1.6 \
  --base-color '#b9a2ff' --accent-color '#ffd23f' \
  --layout block --district-count 1 --min-buildings 1 --max-buildings 1 \
  --downtown-weight 1 --housing-weight 0 --industrial-weight 0 --data-weight 0 --park-weight 0 \
  -o 09-one-building.svg

# The back of a jacket is narrower at the waist. This patch has no glow, and its
# scale keeps the lines and the gaps between them wide enough to print.
./hexgrid city --seed 3 -W 12 -H 14 --bottom-width 9 --scale 2 --line-weight 1.25 \
  --background '#0b0b16' --base-color '#e8e4d8' --accent-color '#ff3b30' \
  --district-count 5 \
  -o 10-back-patch.svg

rm hexgrid
