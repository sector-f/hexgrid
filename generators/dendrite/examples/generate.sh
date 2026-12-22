#!/bin/sh
# Regenerates the example dendrites in the directory that holds this script.
# You can run the script from any directory.
set -eu

cd "$(dirname "$0")"
go build -o hexgrid ../../../cmd/hexgrid

dark='#0b0b16'

./hexgrid dendrite --seed 1 -o 01-defaults.svg

./hexgrid dendrite --seed 1 --background "$dark" \
  --base-color '#a66cff' --accent-color '#7df9ff' --accent-glow \
  -o 02-neon.svg

./hexgrid dendrite --seed 3 --background '#070b1a' \
  --base-color '#6f8cff' --accent-color '#f4f7ff' --base-glow --accent-glow \
  --root-placement top \
  -o 03-lightning.svg

./hexgrid dendrite --seed 7 --background '#0a1418' \
  --base-color '#ff7f6a' --accent-color '#ffd166' --accent-glow \
  --stickiness 0.2 --density 0.4 \
  -o 04-coral.svg

./hexgrid dendrite --seed 4 --background "$dark" \
  --base-color '#2bd9e6' --accent-color '#ff3fb4' --accent-glow \
  --root-count 4 --root-placement edge --accent-trees 4 \
  -o 05-four-roots.svg

./hexgrid dendrite --seed 6 --background '#07140d' \
  --base-color '#76e39a' --accent-color '#e8f06b' --accent-glow \
  --growth colonization --density 0.1 \
  --root-count 3 --root-placement bottom --accent-trees 3 \
  -o 06-roots.svg

./hexgrid dendrite --seed 5 --background '#120824' \
  --base-color '#b967ff' --accent-color '#ff6ad5' --base-glow --accent-glow \
  --growth colonization --density 0.1 \
  -o 07-neuron.svg

./hexgrid dendrite --seed 9 --background "$dark" \
  --base-color '#ff8a3d' --accent-color '#c64bff' --accent-glow \
  --growth colonization --density 0.3 --growth-step 2 \
  --root-count 5 --root-placement scattered --accent-trees 5 \
  -o 08-step-2.svg

./hexgrid dendrite --seed 21 --background "$dark" --orientation flat \
  --base-color '#8fa8ff' --accent-color '#ff6a3d' --accent-glow \
  -o 09-flat-orientation.svg

./hexgrid dendrite --seed 2 --background '#0e2a5c' \
  --base-color '#dfe9ff' --accent-color '#ffffff' --grid-color '#2a4f8f' \
  --show-background-grid --max-lines 2 --growth-step 2 --branch-threshold 2 \
  -o 10-blueprint.svg

for stickiness in 1 0.3 0.05; do
  ./hexgrid dendrite --seed 17 --background "$dark" \
    --base-color '#a66cff' --accent-color '#7df9ff' --accent-glow \
    --stickiness "$stickiness" \
    -o "11-stickiness-$stickiness.svg"
done

for threshold in 1 4 16; do
  ./hexgrid dendrite --seed 17 --background "$dark" \
    --base-color '#a66cff' --accent-color '#7df9ff' --accent-glow \
    --branch-threshold "$threshold" \
    -o "12-branch-threshold-$threshold.svg"
done

for reach in 3 6 12; do
  ./hexgrid dendrite --seed 17 --background "$dark" \
    --base-color '#76e39a' --accent-color '#e8f06b' --accent-glow \
    --growth colonization --density 0.2 --reach "$reach" \
    -o "13-reach-$reach.svg"
done

./hexgrid dendrite --seed 4 --background "$dark" \
  --base-color '#2bd9e6' --accent-color '#ff3fb4' --accent-glow \
  --root-count 4 --root-placement edge --accent-trees 4 --bottom-width 6 \
  -o 14-narrow-bottom.svg

./hexgrid dendrite --seed 4 --background "$dark" \
  --base-color '#76e39a' --accent-color '#ff3fb4' \
  --base-glow --accent-glow --base-glow-style laser --accent-glow-style laser \
  --base-glow-blur-radius 0.011 --accent-glow-blur-radius 0.011 \
  --base-glow-opacity 0.16 --accent-glow-opacity 0.41 \
  --background-tiles holo --tile-opacity 0.5 --tile-damage 0.2 \
  -o 15-holo.svg

rm hexgrid
