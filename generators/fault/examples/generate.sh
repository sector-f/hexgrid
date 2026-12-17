#!/bin/sh
# Regenerates the example fault images in the directory that holds this script.
# You can run the script from any directory.
set -eu

cd "$(dirname "$0")"
go build -o hexgrid ../../../cmd/hexgrid

dark='#0b0b16'

./hexgrid fault --seed 1 -o 01-defaults.svg

./hexgrid fault --seed 1 --background "$dark" \
  -o 02-dark.svg

./hexgrid fault --seed 5 --background "$dark" \
  --impacts 1 --min-rays 5 --max-rays 6 --crack-length 90 \
  -o 03-single-impact.svg

./hexgrid fault --seed 6 --background "$dark" \
  --impacts 8 --crack-length 70 --fork-probability 0.12 \
  -o 04-shattered.svg

./hexgrid fault --seed 3 --background "$dark" \
  --substrate-axes 1 \
  -o 05-one-axis.svg

./hexgrid fault --seed 4 --background "$dark" \
  --substrate-axes 3 --substrate-spacing 4 \
  -o 06-three-axes.svg

./hexgrid fault --seed 7 --background "$dark" \
  --turn-probability 0 --fork-probability 0.1 --crack-length 60 \
  --base-color '#8fa8ff' --accent-color '#ffd23f' \
  -o 07-cleavage.svg

./hexgrid fault --seed 9 --background "$dark" \
  --orientation flat --base-glow --trunk-lines 3 \
  --base-color '#2bd9e6' --accent-color '#ff3fb4' \
  -o 08-neon.svg

./hexgrid fault --seed 1 --background "$dark" \
  --buckle-probability 0.4 \
  -o 09-buckled.svg

./hexgrid fault --seed 9 --background "$dark" \
  --orientation flat --base-glow --trunk-lines 3 --bottom-width 6 \
  --base-color '#2bd9e6' --accent-color '#ff3fb4' \
  -o 10-narrow-bottom.svg

rm hexgrid
