#!/bin/sh
# Regenerates the example hives in the directory that holds this script.
# You can run the script from any directory.
set -eu

cd "$(dirname "$0")"
go build -o hexgrid ../../../cmd/hexgrid

dark='#0b0b16'

./hexgrid hive --seed 1 -o 01-defaults.svg

./hexgrid hive --seed 1 --background "$dark" \
  -o 02-dark.svg

./hexgrid hive --seed 1 --background "$dark" --traces=false \
  -o 03-no-traces.svg

./hexgrid hive --seed 4 --background "$dark" \
  --cluster-count 16 --large-clusters 0 --min-cluster-cells 20 --max-cluster-cells 90 \
  -o 04-swarm.svg

./hexgrid hive --seed 5 --background "$dark" \
  --cluster-count 3 --large-clusters 3 --min-large-cluster-cells 500 --max-large-cluster-cells 800 \
  -o 05-colony.svg

./hexgrid hive --seed 6 --background "$dark" --halftone-weight 0 \
  -o 06-honey.svg

./hexgrid hive --seed 6 --background "$dark" --honey-weight 0 \
  -o 07-halftone.svg

./hexgrid hive --seed 8 --background "$dark" \
  --infected-clusters 4 --infection-fraction 0.6 \
  -o 08-outbreak.svg

./hexgrid hive --seed 9 --background "$dark" \
  --ribbon-traces 8 --ribbon-lines 1 \
  -o 09-wide-ribbons.svg

./hexgrid hive --seed 10 --background "$dark" --orientation flat \
  -o 10-flat-orientation.svg

./hexgrid hive --seed 11 --background '#0e2a5c' \
  --base-color '#dfe9ff' --accent-color '#ffffff' --accent-glow=false \
  -o 11-blueprint.svg

./hexgrid hive --seed 12 --background '#120824' \
  --base-color '#b967ff' --accent-color '#ff6ad5' --base-glow \
  -o 12-synthwave.svg

./hexgrid hive --seed 13 --background "$dark" \
  --pitch 0.08 --component-stroke-width 0.004 --trace-stroke-width 0.004 --trace-spacing 0.012 \
  --min-large-cluster-cells 600 --max-large-cluster-cells 900 --min-cluster-cells 40 --max-cluster-cells 150 \
  -o 13-fine.svg

for grout in 0.006 0.012 0.024; do
  ./hexgrid hive --seed 14 --background "$dark" --traces=false --grout "$grout" \
    -o "14-grout-$grout.svg"
done

for fill in 0.25 0.5 1; do
  ./hexgrid hive --seed 1 --background "$dark" --loop-fill "$fill" \
    -o "15-loops-$fill.svg"
done

./hexgrid hive --seed 1 --background "$dark" --loop-fill 1 --bottom-width 6 \
  -o 16-narrow-bottom.svg

./hexgrid hive --seed 10 --background "$dark" --orientation flat --loop-fill 1 --bottom-width 6 \
  -o 16-narrow-bottom-flat.svg

./hexgrid hive --seed 2 --background "$dark" \
  --base-color '#f2b035' --accent-color '#ff2e63' \
  --base-glow --accent-glow --base-glow-style laser --accent-glow-style laser \
  --base-glow-blur-radius 0.011 --accent-glow-blur-radius 0.011 \
  --base-glow-opacity 0.16 --accent-glow-opacity 0.41 \
  --background-tiles holo --tile-opacity 0.5 --tile-damage 0.2 \
  -o 17-holo.svg

rm hexgrid
