#!/bin/sh
# Regenerates the example boards in the directory that holds this script. You can
# run the script from any directory.
set -eu

cd "$(dirname "$0")"
go build -o hexgrid ../../../cmd/hexgrid

dark='#0b0b16'

# laser draws a board with the tight laser glow that several examples share.
laser() {
  ./hexgrid breakout --background "$dark" \
    --base-glow --base-glow-style laser --base-glow-blur-radius 0.01 --base-glow-opacity 0.25 \
    --accent-glow --accent-glow-style laser --accent-glow-blur-radius 0.02 \
    "$@"
}

./hexgrid breakout --seed 42 -o 01-defaults.svg

laser --seed 3 -W 12 -H 9 \
  --base-color '#ff2e63' --accent-color '#ffe14c' \
  -o 02-neon.svg

laser --seed 6 --min-chips 1 --max-chips 1 --min-chip-size 6 \
  --base-color '#ffb02e' --accent-color '#3df2ff' --accent-share 0.35 \
  -o 03-one-chip.svg

laser --seed 8 -W 12 -H 9 --min-chips 14 --max-chips 14 --max-chip-size 4 \
  --base-color '#2bd9e6' --accent-color '#ff5a36' --accent-share 0.3 \
  -o 04-many-chips.svg

laser --seed 4 --connector-count 8 --min-pad-spacing 5 --max-pad-spacing 9 \
  --base-color '#b56cff' --accent-color '#7dff6a' \
  -o 05-connectors.svg

laser --seed 5 --wander 0 --orientation flat \
  --base-color '#4c9be8' --accent-color '#ff3fb4' \
  -o 06-straight.svg

laser --seed 11 -W 18 -H 24 --scale 2 --min-chips 4 \
  --base-color '#3ddc97' --accent-color '#ff9d2e' \
  --background-tiles regions --tile-opacity 0.35 \
  -o 07-territories-poster.svg

./hexgrid breakout --seed 9 -W 18 -H 24 --scale 2 --line-weight 1.4 --min-chips 3 \
  --background '#f5eedf' --base-color '#0a4a52' --accent-color '#d63f17' \
  --frame schematic \
  -o 08-paper-schematic.svg

laser --seed 2 -W 16 -H 9 --min-chips 5 \
  --base-color '#ff2e63' --accent-color '#3df2ff' \
  -o 09-wallpaper.svg

# The back of a jacket is narrower at the waist. This patch has no glow, and its
# scale keeps the lines and the gaps between them wide enough to print.
./hexgrid breakout --seed 1 -W 11 -H 14 --bottom-width 9.5 --scale 2 --line-weight 1.1 \
  --min-chips 1 --max-chips 3 --connector-count 0 --max-trace-lines 3 \
  --background "$dark" --base-color '#e8e4d8' --accent-color '#ff3b30' \
  -o 10-back-patch.svg

# short has the options that several boards with short trees share.
short() {
  laser --reach 0.42 --filled-chips --ring-count 5 --scatter 0.5 \
    --min-pad-spacing 4 --max-pad-spacing 6 --part-share 0 "$@"
}

short --seed 3 -W 10 -H 14 --min-chips 1 --max-chips 1 --min-chip-size 8 --max-chip-size 11 --accent-share 0 \
  --base-color '#ff5a2a' --accent-color '#2fd86a' \
  -o 11-short-tree.svg

short --seed 7 -W 16 -H 9 --reach 0.3 --min-chips 4 --max-chips 6 --min-chip-size 3 --max-chip-size 8 --accent-share 0.3 \
  --base-color '#ff3a94' --accent-color '#7f74ff' \
  -o 12-several-short-trees.svg

rm hexgrid
