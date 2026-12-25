#!/bin/sh
# Regenerates the example images in the directory that holds this script. You can run the
# script from any directory.
set -eu

cd "$(dirname "$0")"
go build -o hexgrid ../../../cmd/hexgrid

dark='#07070f'

# laser draws a picture with the tight laser glow that several examples share.
laser() {
  ./hexgrid containment --background "$dark" \
    --base-glow --base-glow-style laser --base-glow-blur-radius 0.01 --base-glow-opacity 0.25 \
    --accent-glow --accent-glow-style laser --accent-glow-blur-radius 0.02 \
    "$@"
}

./hexgrid containment --seed 42 -o 01-defaults.svg

laser --seed 17 --damaged 0 \
  --base-color '#ff3b4e' --accent-color '#2ef2ff' --second-color '#ff9a2e' \
  -o 02-mirrored.svg

laser --seed 7 --specimen six-way --magnets corners \
  --base-color '#1fe08a' --accent-color '#ff35c8' --second-color '#2a8cf0' \
  -o 03-six-way.svg

laser --seed 15 --specimen crystal --magnets none \
  --base-color '#8f5cff' --accent-color '#ffc23a' --second-color '#ff3fa4' \
  -o 04-crystal.svg

laser --seed 19 --damaged 4 \
  --base-color '#7fb4d0' --accent-color '#ff7a1a' --second-color '#ff4a3a' \
  -o 05-damaged.svg

laser --seed 21 --size 0.8 -o 06-large-opening.svg

laser --seed 25 -W 16 -H 9 --size 0.7 --background-tiles regions --tile-opacity 0.3 \
  --base-color '#c8f52e' --accent-color '#ff2a6d' --second-color '#12b8d0' \
  -o 07-wallpaper.svg

./hexgrid containment --seed 24 -W 18 -H 24 --scale 1.8 --line-weight 1.3 \
  --background '#f2ead8' --base-color '#16213f' --accent-color '#cf2f1f' --second-color '#0a6a72' \
  -o 08-paper.svg

rm hexgrid
