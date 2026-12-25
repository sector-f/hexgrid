#!/bin/sh
# Regenerates the example images in the directory that holds this script. You can run the
# script from any directory.
set -eu

cd "$(dirname "$0")"
go build -o hexgrid ../../../cmd/hexgrid

dark='#07070f'

# laser draws a picture with the tight laser glow that several examples share.
laser() {
  ./hexgrid collision --background "$dark" \
    --base-glow --base-glow-style laser --base-glow-blur-radius 0.01 --base-glow-opacity 0.25 \
    --accent-glow --accent-glow-style laser --accent-glow-blur-radius 0.02 \
    "$@"
}

./hexgrid collision --seed 42 -o 01-defaults.svg

laser --seed 6 --jets 2 \
  --base-color '#8f5cff' --accent-color '#ffc23a' --second-color '#ff3fa4' \
  -o 02-two-jets.svg

laser --seed 3 --jets 1 \
  --base-color '#ff3b4e' --accent-color '#2ef2ff' --second-color '#ff9a2e' \
  -o 03-one-jet.svg

laser --seed 2 --tracks 1 \
  --base-color '#1fe08a' --accent-color '#ff35c8' --second-color '#2a8cf0' \
  -o 04-many-tracks.svg

laser --seed 9 --size 1 --bar-height 0.1 \
  --base-color '#c8f52e' --accent-color '#ff2a6d' --second-color '#12b8d0' \
  -o 05-low-bars.svg

laser --seed 8 --orientation pointy -o 06-pointy.svg

laser --seed 4 -W 16 -H 9 --background-tiles regions --tile-opacity 0.3 \
  --base-color '#ffa01e' --accent-color '#5dff6a' --second-color '#ff5a2e' \
  -o 07-wallpaper.svg

./hexgrid collision --seed 2 -W 18 -H 24 --scale 1.8 --line-weight 1.3 \
  --background '#f2ead8' --base-color '#16213f' --accent-color '#cf2f1f' --second-color '#0a6a72' \
  -o 08-paper.svg

rm hexgrid
