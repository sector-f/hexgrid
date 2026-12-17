#!/bin/sh
# Regenerates the example landscapes in the directory that holds this script.
# You can run the script from any directory.
set -eu

cd "$(dirname "$0")"
go build -o hexgrid ../../../cmd/hexgrid

dark='#0b0b16'

./hexgrid landscape --seed 1 -o 01-defaults.svg

./hexgrid landscape --seed 1 --background "$dark" \
  -o 02-dark.svg

./hexgrid landscape --seed 3 --background "$dark" \
  --island 1 --camera-y -13 --camera-height 400 \
  --camera-heading 180 --camera-tilt -3 \
  --sun-azimuth 190 --sun-elevation 5 \
  -o 03-island-sunset.svg

./hexgrid landscape --seed 5 --background "$dark" \
  --min-lake-area 0.2 --camera-height 4000 --camera-tilt -25 \
  --field-of-view 70 \
  -o 04-lakes-from-above.svg

./hexgrid landscape --seed 6 --background "$dark" \
  --camera-height 30 --camera-tilt 3 --field-of-view 50 \
  -o 05-low-camera.svg

./hexgrid landscape --seed 2 --background "$dark" \
  --haze-distance 0 \
  -o 06-clear-air.svg

./hexgrid landscape --seed 4 --background '#120824' \
  --land-color '#ff6ad5' --water-color '#2bd9e6' \
  --sky-color '#b967ff' --sun-color '#f7e65c' \
  --island 1 --camera-y -16 --camera-height 600 \
  --camera-heading 160 --camera-tilt -4 \
  --sun-azimuth 150 --sun-elevation 8 \
  -o 07-synthwave.svg

./hexgrid landscape --seed 4 --background '#120824' \
  --land-color '#ff6ad5' --water-color '#2bd9e6' \
  --sky-color '#b967ff' --sun-color '#f7e65c' \
  --bottom-width 6 \
  -o 08-narrow-bottom.svg

rm hexgrid
