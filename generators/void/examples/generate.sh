#!/bin/sh
# Regenerates the example images in the directory that holds this script. You can run the
# script from any directory.
set -eu

cd "$(dirname "$0")"
go build -o hexgrid ../../../cmd/hexgrid

dark='#07070b'

# glowing draws a picture with the soft glow that several examples share.
glowing() {
  ./hexgrid void --background "$dark" \
    --base-glow --base-glow-blur-radius 0.02 --base-glow-opacity 0.4 \
    --accent-glow --accent-glow-blur-radius 0.05 --accent-glow-opacity 0.6 \
    "$@"
}

./hexgrid void --seed 42 -o 01-defaults.svg

glowing --seed 1 --breaches 2 -o 02-breaches.svg

glowing --seed 2 --kind rift \
  --base-color '#2f9ea6' --accent-color '#ff2a6d' \
  -o 03-rift.svg

glowing --seed 3 --kind nothing --shape hexagon \
  --base-color '#3f7fa6' --accent-color '#e2f6ff' \
  -o 04-traces-stop.svg

glowing --seed 5 --kind nothing --ending cut \
  --base-color '#3f7fa6' --accent-color '#e2f6ff' \
  -o 05-traces-cut-off.svg

glowing --seed 4 -W 9 -H 16 --kind nothing --shape triangle --size 0.55 \
  --base-color '#7d78b8' --accent-color '#c6ff2e' \
  -o 06-phone.svg

glowing --seed 8 --breaches 3 --background-tiles shield --tile-opacity 0.35 --frame schematic \
  --base-color '#2f9e74' --accent-color '#b8f4ff' \
  -o 07-schematic.svg

./hexgrid void --seed 6 -W 18 -H 24 --scale 1.8 --line-weight 1.2 --kind rift \
  --background '#f2ead8' --base-color '#16213f' --accent-color '#cf2f1f' \
  -o 08-paper.svg

glowing --seed 1 --breaches 2 --drain 20 \
  --base-color '#dfe3ea' --accent-color '#ff3b1f' \
  -o 09-drain.svg

rm hexgrid
