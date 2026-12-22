#!/bin/sh
# Regenerates the example Truchet patterns in the directory that holds this
# script. You can run the script from any directory.
set -eu

cd "$(dirname "$0")"
go build -o hexgrid ../../../cmd/hexgrid

dark='#0b0b16'

./hexgrid truchet --seed 42 -o 01-defaults.svg

./hexgrid truchet --seed 42 --background "$dark" \
  --base-color '#2bd9e6' --accent-color '#ff3fb4' --accent-glow \
  -o 02-neon.svg

./hexgrid truchet --seed 5 --background "$dark" \
  --base-color '#ffb347' --accent-color '#39d0ff' --accent-glow \
  --straight-probability 0 --outer-arc-probability 0 \
  -o 03-honeycomb.svg

./hexgrid truchet --seed 5 --background "$dark" \
  --base-color '#76e39a' --accent-color '#e8f06b' --accent-glow \
  --straight-probability 0 --outer-arc-probability 1 \
  -o 04-triangles.svg

./hexgrid truchet --seed 9 --background "$dark" \
  --base-color '#8fa8ff' --accent-color '#ff6a3d' --accent-glow \
  --straight-probability 0.8 --min-lines 2 --max-lines 3 \
  -o 05-ribbons.svg

./hexgrid truchet --seed 12 --background '#120824' \
  --base-color '#b967ff' --accent-color '#ff6ad5' --base-glow --accent-glow \
  --accent-loop-probability 0.5 \
  -o 06-synthwave.svg

./hexgrid truchet --seed 3 --background "$dark" \
  --base-color '#2bd9e6' --accent-color '#ff3fb4' \
  --pitch 0.1 --max-lines 1 --trace-spacing 0.012 --trace-stroke-width 0.005 \
  --node-radius 0.006 --component-stroke-width 0.005 \
  -o 07-fine-maze.svg

./hexgrid truchet --seed 21 --background "$dark" --orientation flat \
  --base-color '#ffb347' --accent-color '#39d0ff' --accent-glow \
  -o 08-flat-orientation.svg

./hexgrid truchet --seed 33 --background '#111315' \
  --base-color '#9aa3ad' --accent-color '#ffffff' \
  --empty-tile-probability 0.15 --via-probability 0.12 --center-probability 1 \
  -o 09-circuit-board.svg

./hexgrid truchet --seed 4 --background '#0e2a5c' \
  --base-color '#dfe9ff' --accent-color '#ffffff' --grid-color '#2a4f8f' \
  --show-background-grid --max-lines 1 \
  -o 10-blueprint.svg

for probability in 0 0.35 0.7 1; do
  ./hexgrid truchet --seed 17 --background "$dark" \
    --base-color '#20c4b0' --accent-color '#f2a541' \
    --straight-probability 0 --outer-arc-probability "$probability" \
    -o "11-outer-arcs-$probability.svg"
done

./hexgrid truchet --seed 17 --background "$dark" \
  --base-color '#20c4b0' --accent-color '#f2a541' --accent-glow \
  --bottom-width 6 \
  -o 12-narrow-bottom.svg

./hexgrid truchet --seed 4 --background "$dark" \
  --base-color '#20c4b0' --accent-color '#ff3fb4' \
  --base-glow --accent-glow --base-glow-style laser --accent-glow-style laser \
  --base-glow-blur-radius 0.011 --accent-glow-blur-radius 0.011 \
  --base-glow-opacity 0.16 --accent-glow-opacity 0.41 \
  --accent-loop-probability 0.5 \
  --background-tiles holo --tile-opacity 0.5 \
  -o 13-holo.svg

rm hexgrid
