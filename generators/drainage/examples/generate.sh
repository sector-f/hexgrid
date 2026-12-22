#!/bin/sh
# Regenerates the example drainage networks in the directory that holds this
# script. You can run the script from any directory.
set -eu

cd "$(dirname "$0")"
go build -o hexgrid ../../../cmd/hexgrid

dark='#0b0b16'

./hexgrid drainage --seed 42 -o 01-defaults.svg

./hexgrid drainage --seed 42 --background "$dark" \
  --base-color '#2bd9e6' --accent-color '#ff3fb4' --accent-glow \
  -o 02-neon.svg

./hexgrid drainage --seed 8 --background "$dark" \
  --base-color '#ffb347' --accent-color '#39d0ff' --accent-glow \
  --outlet-edge bottom --outlet-count 5 --accent-rivers 5 \
  -o 03-coast.svg

./hexgrid drainage --seed 3 --background '#120824' \
  --base-color '#b967ff' --accent-color '#ff6ad5' --base-glow --accent-glow \
  --outlet-count 1 \
  -o 04-single-outlet.svg

./hexgrid drainage --seed 11 --background '#07140d' \
  --base-color '#76e39a' --accent-color '#e8f06b' --accent-glow \
  --channel-threshold 1 \
  -o 05-dense.svg

./hexgrid drainage --seed 5 --background "$dark" \
  --base-color '#ff8a3d' --accent-color '#c64bff' --accent-glow \
  --channel-step 4 --channel-threshold 2 \
  -o 06-long-runs.svg

./hexgrid drainage --seed 6 --background '#111315' \
  --base-color '#9aa3ad' --accent-color '#ffffff' \
  --channel-step 1 --channel-threshold 12 --pitch 0.12 \
  --trace-spacing 0.015 --trace-stroke-width 0.005 --node-radius 0.007 \
  --component-stroke-width 0.005 \
  -o 07-fine-channels.svg

./hexgrid drainage --seed 21 --background "$dark" --orientation flat \
  --base-color '#8fa8ff' --accent-color '#ff6a3d' --accent-glow \
  -o 08-flat-orientation.svg

./hexgrid drainage --seed 4 --background '#0e2a5c' \
  --base-color '#dfe9ff' --accent-color '#ffffff' --grid-color '#2a4f8f' \
  --show-background-grid --max-lines 2 \
  -o 09-blueprint.svg

for roughness in 0 0.5 1; do
  ./hexgrid drainage --seed 17 --background "$dark" \
    --base-color '#4c9be8' --accent-color '#e8e04c' --accent-glow \
    --roughness "$roughness" \
    -o "10-roughness-$roughness.svg"
done

for threshold in 2 6 16; do
  ./hexgrid drainage --seed 17 --background "$dark" \
    --base-color '#4c9be8' --accent-color '#e8e04c' --accent-glow \
    --channel-threshold "$threshold" \
    -o "11-channel-threshold-$threshold.svg"
done

./hexgrid drainage --seed 42 --background "$dark" \
  --base-color '#2bd9e6' --accent-color '#ff3fb4' --accent-glow \
  --bottom-width 6 \
  -o 12-narrow-bottom.svg

./hexgrid drainage --seed 42 --background '#07070c' \
  --base-color '#7a5cff' --accent-color '#ff9d2e' \
  --base-glow --accent-glow --base-glow-style laser --accent-glow-style laser \
  --background-tiles holo --tile-damage 0.3 \
  -o 13-holo.svg

rm hexgrid
