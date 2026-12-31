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

# blackout draws traces from the top that lose their power on the way down.
blackout() {
  ./hexgrid void -W 12 -H 18 --orientation flat --from top --drain 110 --drain-from edge \
    --background '#050506' --base-color '#fff4e2' --accent-color '#c23a12' --dead-color '#8a93a6' \
    --pitch 0.08 --trace-spacing 0.016 --wander 0.25 "$@"
}

blackout --seed 1 --kind full -o 10-blackout.svg

blackout --seed 1 --kind nothing --shape circle -o 11-blackout-void.svg

glowing --seed 4 --from top-left --kind nothing --shape hexagon --ending cut \
  --base-color '#4d86a3' --accent-color '#ff7a10' \
  -o 12-corner.svg

glowing --seed 1 --from void --position center --max-bundle 8 --spill 18 -o 13-from-void.svg

glowing --seed 4 --from void --fill 0.3 --kind nothing --shape hexagon \
  --position center --max-bundle 8 --spill 18 \
  --base-color '#3f7fa6' --accent-color '#e2f6ff' \
  -o 14-from-void-sparse.svg

rm hexgrid
