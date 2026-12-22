#!/bin/sh
# Regenerates the example boards in the directory that holds this script.
# You can run the script from any directory.
set -eu

cd "$(dirname "$0")"
go build -o hexgrid ../../../cmd/hexgrid

dark='#0b0b16'

# The first two boards use the same seed and options, except that the second
# adds branches. The generator places branches after everything else, so the
# rest of the board stays the same.
./hexgrid pcb --seed 11 --background "$dark" --accent-glow \
  --max-power-sources-per-cluster 2 \
  -o 01-without-branches.svg

./hexgrid pcb --seed 11 --background "$dark" --accent-glow \
  --max-power-sources-per-cluster 2 \
  --component-branch-count 6 --pad-branch-count 8 \
  -o 02-with-branches.svg

./hexgrid pcb --seed 7 --background "$dark" --base-glow \
  --connections 30 --component-branch-count 10 --pad-branch-count 10 \
  -o 03-signal-buses.svg

./hexgrid pcb --seed 7 --background "$dark" --accent-glow \
  --max-power-sources-per-cluster 2 --inter-cluster-traces \
  --decorative-trace-count 8 \
  --component-branch-count 8 --pad-branch-count 8 \
  -o 04-all-trace-kinds.svg

./hexgrid pcb --seed 7 --background "$dark" --accent-glow \
  --bottom-width 6 --bottom-power-source-count 5 \
  -o 05-narrow-bottom.svg

./hexgrid pcb --seed 7 --background "$dark" \
  --base-color '#1c71d8' --accent-color '#e01b24' \
  --base-glow --accent-glow --base-glow-style laser --accent-glow-style laser \
  --base-glow-blur-radius 0.011 --accent-glow-blur-radius 0.011 \
  --base-glow-opacity 0.16 --accent-glow-opacity 0.41 \
  --max-power-sources-per-cluster 2 \
  --background-tiles holo --tile-opacity 0.5 \
  -o 06-holo.svg

rm hexgrid
