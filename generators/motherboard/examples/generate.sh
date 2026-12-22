#!/bin/sh
# Regenerates the example motherboard images in the directory that holds this
# script. You can run the script from any directory.
set -eu

cd "$(dirname "$0")"
go build -o hexgrid ../../../cmd/hexgrid

dark='#0b0b16'

./hexgrid motherboard --seed 1 -o 01-defaults.svg

# The next three images use the same seed and options as the second image,
# with one change each, so that they show the same board.
./hexgrid motherboard --seed 1 --background "$dark" --accent-glow \
  -o 02-dark.svg

./hexgrid motherboard --seed 1 --background "$dark" --accent-glow \
  --inter-cluster-traces 8 \
  -o 03-inter-cluster-traces.svg

./hexgrid motherboard --seed 1 --background "$dark" --accent-glow \
  --cluster-hue-variation 30 \
  -o 04-hue-variation.svg

./hexgrid motherboard --seed 4 --background "$dark" --accent-glow \
  --max-power-sources-per-cluster 2 \
  -o 05-two-feeds.svg

./hexgrid motherboard --seed 5 --background "$dark" --accent-glow \
  --pitch 0.32 \
  --component-min-size 0.31875 --component-max-size 0.425 --power-source-size 1.275 \
  --top-power-source-count 5 --bottom-power-source-count 5 \
  --min-components-per-cluster 18 --max-components-per-cluster 28 \
  --connections 30 --inter-cluster-traces 8 \
  -o 06-large-contacts.svg

./hexgrid motherboard --seed 7 --background "$dark" --accent-glow \
  --cluster-count 12 \
  --min-components-per-cluster 3 --max-components-per-cluster 7 \
  -o 07-many-small-clusters.svg

./hexgrid motherboard --seed 5 --background "$dark" --accent-glow \
  --bottom-width 6 --bottom-power-source-count 5 \
  --inter-cluster-traces 6 \
  -o 08-narrow-bottom.svg

./hexgrid motherboard --seed 10 --background "$dark" --accent-glow \
  --top-power-source-count 0 \
  -o 09-bottom-contacts-only.svg

# The filler examples use a sparse board, so that the filler has room.
./hexgrid motherboard --seed 1 --background "$dark" --accent-glow \
  --cluster-count 4 \
  --min-components-per-cluster 4 --max-components-per-cluster 8 \
  -o 10-sparse.svg

./hexgrid motherboard --seed 1 --background "$dark" --accent-glow \
  --cluster-count 4 \
  --min-components-per-cluster 4 --max-components-per-cluster 8 \
  --filler-density 1 \
  -o 11-filler.svg

./hexgrid motherboard --seed 1 --background "$dark" --accent-glow \
  --cluster-count 4 \
  --min-components-per-cluster 4 --max-components-per-cluster 8 \
  --filler-density 1 --filler-color '#8a5cff' \
  -o 12-filler-color.svg

./hexgrid motherboard --seed 2 --background "$dark" \
  --base-color '#2f7bff' --accent-color '#ff6a00' \
  --base-glow --accent-glow --base-glow-style laser --accent-glow-style laser \
  --base-glow-blur-radius 0.011 --accent-glow-blur-radius 0.011 \
  --base-glow-opacity 0.16 --accent-glow-opacity 0.41 \
  --cluster-hue-variation 50 \
  --background-tiles holo --tile-opacity 0.5 \
  -o 13-holo.svg

rm hexgrid
