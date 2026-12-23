#!/bin/sh
# Regenerates the example maps in the directory that holds this script.
# You can run the script from any directory.
set -eu

cd "$(dirname "$0")"
go build -o hexgrid ../../../cmd/hexgrid

dark='#0b0b16'

./hexgrid contour --seed 1 -o 01-defaults.svg

./hexgrid contour --seed 1 --background "$dark" \
  -o 02-dark.svg

./hexgrid contour --seed 1 --background "$dark" \
  --land-style contours --water-style contours \
  -o 03-contours.svg

./hexgrid contour --seed 1 --background "$dark" \
  --land-style contours --water-style halftone \
  -o 04-contours-halftone-water.svg

./hexgrid contour --seed 1 --background "$dark" \
  --land-style contours --water-style rings \
  -o 05-contours-rings.svg

./hexgrid contour --seed 1 --background "$dark" \
  --land-style halftone --water-style rings \
  -o 06-halftone-rings.svg

./hexgrid contour --seed 1 --background "$dark" \
  --land-style contours --water-style contours --river-area 0 \
  -o 07-no-rivers.svg

./hexgrid contour --seed 8 --background "$dark" \
  --land-style contours --water-fraction 0.55 \
  -o 08-archipelago.svg

./hexgrid contour --seed 9 --background "$dark" \
  --mountains 2.5 --feature-size 6 \
  -o 09-alpine.svg

./hexgrid contour --seed 10 --background "$dark" \
  --land-style contours --mountains 0 --contour-levels 24 \
  -o 10-lowlands.svg

for erosion in 0 1 4; do
  ./hexgrid contour --seed 11 --background "$dark" --erosion "$erosion" \
    -o "11-erosion-$erosion.svg"
done

./hexgrid contour --seed 12 --background "$dark" --orientation flat \
  --land-style contours --water-style rings \
  -o 12-flat-orientation.svg

./hexgrid contour --seed 13 --background "$dark" \
  --pitch 0.06 --grout 0.006 --component-stroke-width 0.003 \
  --trace-stroke-width 0.004 --trace-spacing 0.01 \
  -o 13-fine.svg

./hexgrid contour --seed 14 --background '#0e2a5c' \
  --base-color '#dfe9ff' --accent-color '#ffffff' --accent-glow=false \
  --land-style contours --water-style rings \
  -o 14-blueprint.svg

./hexgrid contour --seed 1 --background "$dark" \
  --land-style contours --water-style rings --bottom-width 6 \
  -o 15-narrow-bottom.svg

./hexgrid contour --seed 8 --background "$dark" \
  --land-style contours --water-style rings --river-style traces \
  -o 16-river-traces.svg

./hexgrid contour --seed 4 --background "$dark" \
  --base-color '#2fbf9f' --accent-color '#ff3fb4' \
  --base-glow --accent-glow --base-glow-style laser --accent-glow-style laser \
  --base-glow-blur-radius 0.011 --accent-glow-blur-radius 0.011 \
  --base-glow-opacity 0.16 --accent-glow-opacity 0.41 \
  --land-style contours --water-style contours --contour-levels 18 \
  --background-tiles holo --tile-opacity 0.6 \
  -o 17-holo.svg

./hexgrid contour --seed 5 --background '#f5eedf' \
  --width 18 --height 24 --scale 2.4 --line-weight 1.4 \
  --base-color '#0a4a52' --accent-color '#d63f17' --accent-glow=false \
  --land-style contours --water-style rings \
  --background-tiles regions --tile-color '#ece3cf' --tile-variation 0.08 \
  --frame schematic --wear 0.3 \
  -o 18-worn-map.svg

rm hexgrid
