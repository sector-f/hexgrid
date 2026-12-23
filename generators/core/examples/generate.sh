#!/bin/sh
# Regenerates the example cores in the directory that holds this script. You can run
# the script from any directory.
set -eu

cd "$(dirname "$0")"
go build -o hexgrid ../../../cmd/hexgrid

dark='#0b0b16'

# laser draws a core with the tight laser glow that several examples share.
laser() {
  ./hexgrid core --background "$dark" \
    --base-glow --base-glow-style laser --base-glow-blur-radius 0.01 --base-glow-opacity 0.25 \
    --accent-glow --accent-glow-style laser --accent-glow-blur-radius 0.02 \
    "$@"
}

./hexgrid core --seed 42 -o 01-defaults.svg

laser --seed 9 --layout emblem --shape hexagon --fill halftone --tangle 0.8 \
  --base-color '#ff2e63' --accent-color '#ffe14c' \
  -o 02-halftone-emblem.svg

laser --seed 29 --layout page --shape row \
  --base-color '#b56cff' --accent-color '#3df2b4' \
  -o 03-full-page.svg

laser --seed 13 --layout emblem --shape flower --symmetry 6 --rim line \
  --base-color '#3df2ff' --accent-color '#ff5a36' \
  -o 04-six-fold.svg

laser --seed 5 --layout emblem --shape triangle --fill nested --rim dots \
  --base-color '#ffb02e' --accent-color '#ff3b30' \
  -o 05-triangle.svg

laser --seed 16 --layout page --shape bar --fill meters --tangle 1 --min-wire-spacing 2 --max-wire-spacing 2 \
  --base-color '#7dff6a' --accent-color '#ff3fb4' \
  -o 06-tangled.svg

laser --seed 22 -W 18 -H 24 --scale 1.6 --layout page --shape triad \
  --base-color '#4c9be8' --accent-color '#ffb02e' \
  --background-tiles regions --tile-opacity 0.3 \
  -o 07-poster.svg

./hexgrid core --seed 4 -W 18 -H 24 --scale 1.8 --line-weight 1.3 --layout emblem --shape split \
  --background '#f5eedf' --base-color '#0a4a52' --accent-color '#d63f17' \
  --frame schematic \
  -o 08-paper-schematic.svg

laser --seed 31 -W 16 -H 9 --layout page \
  --base-color '#ff3fb4' --accent-color '#3df2ff' \
  -o 09-wallpaper.svg

# The back of a jacket is narrower at the waist. This patch has no glow, and its
# scale keeps the lines and the gaps between them wide enough to print.
./hexgrid core --seed 7 -W 11 -H 14 --bottom-width 9.5 --scale 1.8 --line-weight 1.2 \
  --layout emblem --shape diamond --fill sectors --rim line --min-wire-spacing 3 \
  --background "$dark" --base-color '#e8e4d8' --accent-color '#ff3b30' \
  -o 10-back-patch.svg

rm hexgrid
