#!/bin/sh
# Regenerates the example vault maps in the directory that holds this script.
# You can run the script from any directory.
set -eu

cd "$(dirname "$0")"
go build -o hexgrid ../../../cmd/hexgrid

dark='#0b0b16'

./hexgrid vault --seed 42 -o 01-defaults.svg

./hexgrid vault --seed 42 --background "$dark" \
  --base-color '#2bd9e6' --accent-color '#ff3fb4' --accent-glow \
  -o 02-neon.svg

./hexgrid vault --seed 7 --background '#120824' \
  --base-color '#b967ff' --accent-color '#ff6ad5' --base-glow --accent-glow \
  --vault-count 4 --walls 3 --intrusion-routes 4 \
  -o 03-network.svg

./hexgrid vault --seed 8 --background "$dark" \
  --base-color '#8fa8ff' --accent-color '#ff6a3d' --accent-glow \
  --vault-count 8 --walls 2 --gates-per-wall 3 --intrusion-routes 3 \
  -o 04-sprawl.svg

./hexgrid vault --seed 5 --background "$dark" \
  --base-color '#ffb347' --accent-color '#39d0ff' --accent-glow \
  --walls 8 --gates-per-wall 1 \
  -o 05-fortress.svg

./hexgrid vault --seed 6 --background "$dark" \
  --base-color '#76e39a' --accent-color '#ff3fb4' --accent-glow \
  --walls 6 --straightness 0.3 --pitch 0.08 \
  --trace-spacing 0.01 --trace-stroke-width 0.004 --node-radius 0.005 \
  --component-stroke-width 0.004 \
  -o 06-labyrinth.svg

./hexgrid vault --seed 9 --background "$dark" \
  --base-color '#ff8a3d' --accent-color '#c64bff' --accent-glow \
  --corridor-step 4 --walls 2 --gates-per-wall 3 \
  -o 07-blocks.svg

./hexgrid vault --seed 21 --background "$dark" --orientation flat \
  --base-color '#7cf7c4' --accent-color '#f7e65c' --accent-glow \
  --vault-count 2 --intrusion-routes 2 --trunks-per-vault 3 \
  -o 08-flat-orientation.svg

./hexgrid vault --seed 4 --background '#0e2a5c' \
  --base-color '#dfe9ff' --accent-color '#ffffff' --grid-color '#2a4f8f' \
  --show-background-grid --wall-lines 2 \
  -o 09-blueprint.svg

./hexgrid vault --seed 11 --background '#111315' \
  --base-color '#9aa3ad' --accent-color '#ffffff' \
  --vault-count 3 --intrusion-routes 0 --trunks-per-vault 4 --trunk-lines 3 \
  -o 10-no-intrusion.svg

for straightness in 0 0.5 1; do
  ./hexgrid vault --seed 17 --background "$dark" \
    --base-color '#3ddc97' --accent-color '#ff2e63' --accent-glow \
    --straightness "$straightness" \
    -o "11-straightness-$straightness.svg"
done

./hexgrid vault --seed 17 --background "$dark" \
  --base-color '#3ddc97' --accent-color '#ff2e63' --accent-glow \
  --vault-count 3 --bottom-width 6 \
  -o 12-narrow-bottom.svg

./hexgrid vault --seed 17 --background '#07070c' \
  --base-color '#22e6a8' --accent-color '#ff2e63' \
  --base-glow --accent-glow --base-glow-style laser --accent-glow-style laser \
  --background-tiles holo --tile-damage 0.3 \
  -o 13-holo.svg

./hexgrid vault --seed 3 --background "$dark" \
  --width 18 --height 24 --scale 1.5 --line-weight 1.8 --vault-count 4 \
  --base-color '#39d98a' --accent-color '#ff3b5c' \
  --base-glow --accent-glow --base-glow-style laser --accent-glow-style laser \
  --base-glow-blur-radius 0.011 --accent-glow-blur-radius 0.011 --base-glow-opacity 0.2 \
  --background-tiles holo --tile-opacity 0.4 --tile-damage 0.2 \
  --frame schematic \
  -o 14-schematic.svg

rm hexgrid
