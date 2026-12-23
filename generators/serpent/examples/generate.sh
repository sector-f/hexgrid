#!/bin/sh
# Regenerates the example dragons in the directory that holds this script. You can run
# the script from any directory.
set -eu

cd "$(dirname "$0")"
go build -o hexgrid ../../../cmd/hexgrid

dark='#0b0b16'

# laser draws a dragon with the tight laser glow that several examples share.
laser() {
  ./hexgrid serpent --background "$dark" \
    --base-glow --base-glow-style laser --base-glow-blur-radius 0.015 --base-glow-opacity 0.3 \
    --accent-glow --accent-glow-style laser --accent-glow-blur-radius 0.03 \
    "$@"
}

./hexgrid serpent --seed 42 -o 01-defaults.svg

laser --seed 4 --pose wave --head dragon --skin lights --cloud-style contours \
  --base-color '#ff3b4e' --accent-color '#ffb02e' \
  -o 02-wave.svg

laser --seed 12 --pose bends --head skull --skin lights --cloud-style stripes \
  --base-color '#f2b84b' --accent-color '#ff4a2e' \
  -o 03-bends.svg

laser --seed 6 --pose loop --head viper --cloud-style halftone \
  --base-color '#19d3a2' --accent-color '#ff8a3d' \
  -o 04-viper.svg

laser --seed 3 -W 11 -H 14 --pose coiled --head machine --skin rings \
  --base-color '#4c9be8' --accent-color '#ff3fb4' \
  -o 05-machine-coil.svg

laser --seed 8 -W 18 -H 24 --scale 1.6 --pose coiled --head dragon --skin lights --cloud-style halftone \
  --base-color '#b56cff' --accent-color '#3df2ff' \
  --background-tiles regions --tile-opacity 0.3 \
  -o 06-poster.svg

./hexgrid serpent --seed 5 -W 18 -H 24 --scale 1.5 --line-weight 1.2 --pose coiled --head wyrm --cloud-style contours \
  --background '#f5eedf' --base-color '#0a4a52' --accent-color '#d63f17' \
  --frame schematic \
  -o 07-paper-schematic.svg

laser --seed 2 --orientation flat --pose bends --head wyrm --legs 6 --cloud-style stripes \
  --base-color '#7dff6a' --accent-color '#ff3fb4' \
  -o 08-slanted-wind.svg

laser --seed 12 -W 21 -H 9 --head dragon --cloud-cover 0.9 --cloud-style contours \
  --base-color '#3df2ff' --accent-color '#ff5a36' \
  -o 09-ultrawide.svg

# The back of a jacket is narrower at the waist. This patch has no glow and no clouds,
# and its scale keeps the lines wide enough to print.
./hexgrid serpent --seed 9 -W 11 -H 14 --bottom-width 9.5 --scale 1.2 --line-weight 1.3 \
  --pose coiled --head dragon --skin lights --cloud-cover 0 \
  --background "$dark" --base-color '#ff3b4e' --accent-color '#ffd23d' \
  -o 10-back-patch.svg

rm hexgrid
