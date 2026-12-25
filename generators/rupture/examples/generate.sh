#!/bin/sh
# Regenerates the example ruptures in the directory that holds this script. You can
# run the script from any directory.
set -eu

cd "$(dirname "$0")"
go build -o hexgrid ../../../cmd/hexgrid

dark='#07070f'

# laser draws a rupture with the tight laser glow that several examples share.
laser() {
  ./hexgrid rupture --background "$dark" \
    --base-glow --base-glow-style laser --base-glow-blur-radius 0.01 --base-glow-opacity 0.25 \
    --accent-glow --accent-glow-style laser --accent-glow-blur-radius 0.02 \
    "$@"
}

./hexgrid rupture --seed 42 -o 01-defaults.svg

laser --seed 9 --kind cluster --count 1 \
  --base-color '#7f74ff' --accent-color '#ff3a94' --second-color '#35e6e0' \
  -o 02-cluster.svg

laser --seed 2 --kind tear --count 1 \
  --base-color '#3a8dff' --accent-color '#ff7a1a' --second-color '#7ff0ff' \
  -o 03-tear.svg

laser --seed 5 --kind tear --count 3 \
  --base-color '#2fd86a' --accent-color '#ff5a1f' --second-color '#d2ffb4' \
  -o 04-several-tears.svg

laser --seed 2 --kind cluster --count 1 --min-line-spacing 6 --max-line-spacing 6 \
  -o 05-wide-spacing.svg

laser --seed 4 --kind cluster --count 1 --size 0.8 --orientation pointy \
  --base-color '#ffa62e' --accent-color '#ff3322' --second-color '#ffe08a' \
  -o 06-large-cluster.svg

laser --seed 11 -W 16 -H 9 --kind cluster --count 4 \
  --background-tiles regions --tile-opacity 0.3 \
  -o 07-wallpaper.svg

./hexgrid rupture --seed 6 -W 18 -H 24 --scale 1.8 --line-weight 1.3 --kind tear --count 1 \
  --background '#f2ead8' --base-color '#16213f' --accent-color '#cf2f1f' --second-color '#0a6a72' \
  -o 08-paper.svg

rm hexgrid
