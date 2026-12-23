#!/bin/sh
# Regenerates the example virus images in the directory that holds this script.
# You can run the script from any directory.
set -eu

cd "$(dirname "$0")"
go build -o hexgrid ../../../cmd/hexgrid

dark='#0b0b16'
# The labels name a specific font, because Fontconfig resolves the default
# family, monospace, to a different font on each machine, and the font decides
# where the labels go. The CI workflow installs DejaVu Sans Mono.
font='DejaVu Sans Mono'

./hexgrid virus --label-font "$font" --seed 1 -o 01-defaults.svg

./hexgrid virus --label-font "$font" --seed 1 --background "$dark" \
  -o 02-dark.svg

./hexgrid virus --label-font "$font" --seed 1 --background "$dark" \
  --steps 30 \
  -o 03-early.svg

./hexgrid virus --label-font "$font" --seed 1 --background "$dark" \
  --steps 70 \
  -o 04-late.svg

./hexgrid virus --label-font "$font" --seed 1 --background "$dark" \
  --host-labels \
  -o 05-host-labels.svg

./hexgrid virus --label-font "$font" --seed 1 --background "$dark" \
  --age-rings=false --flow-lines=false --packets=false --heat=false \
  -o 06-plain.svg

./hexgrid virus --label-font "$font" --seed 2 --background "$dark" \
  --iot-reduction 0 --device-spacing 0 --steps 50 \
  -o 07-dense.svg

./hexgrid virus --label-font "$font" --seed 3 --background "$dark" \
  --subnets 6 --device-spacing 0.2 --steps 50 \
  -o 08-sparse.svg

./hexgrid virus --label-font "$font" --seed 3 --background "$dark" \
  --grow-from-center --subnets 6 --min-devices 15 --max-devices 25 \
  --device-spacing 0.1 --steps 50 \
  -o 09-grown.svg

./hexgrid virus --label-font "$font" --seed 1 --background "$dark" \
  --min-devices 10 --max-devices 15 \
  -o 10-few-devices.svg

./hexgrid virus --label-font "$font" --seed 4 --background "$dark" \
  --virulence 3 --steps 15 \
  -o 11-virulent.svg

./hexgrid virus --label-font "$font" --seed 6 --background "$dark" \
  --orientation flat --steps 55 --show-background-grid --grid-color '#141b30' \
  --base-glow --base-color '#2bd9e6' --accent-color '#ff3fb4' \
  -o 12-neon.svg

./hexgrid virus --label-font "$font" --seed 1 --background "$dark" \
  --bottom-width 6 \
  -o 13-narrow-bottom.svg

./hexgrid virus --label-font "$font" --seed 3 --background '#07070c' \
  --base-color '#2bd9e6' --accent-color '#ff2fa0' \
  --base-glow --accent-glow --base-glow-style laser --accent-glow-style laser \
  --background-tiles holo --tile-damage 0.3 \
  -o 14-holo.svg

./hexgrid virus --label-font "$font" --seed -944243871706888597 --background "$dark" \
  --base-color '#1c71d8' --accent-color '#e01b24' \
  --base-glow --accent-glow --base-glow-style laser --accent-glow-style laser \
  --base-glow-blur-radius 0.011 --accent-glow-blur-radius 0.011 \
  --base-glow-opacity 0.16 --accent-glow-opacity 0.41 \
  --iot-reduction 0.7 --device-spacing 0.08 \
  --background-tiles holo --tile-opacity 0.2 \
  -o 15-tight-glow.svg

./hexgrid virus --label-font "$font" --seed 7 --background "$dark" \
  --width 18 --height 24 --scale 2.4 --line-weight 2 \
  --base-color '#2bd9e6' --accent-color '#ff3fb4' \
  --base-glow --base-glow-style laser --accent-glow-style laser \
  --base-glow-blur-radius 0.011 --accent-glow-blur-radius 0.011 --base-glow-opacity 0.2 \
  --background-tiles holo --tile-opacity 0.4 --tile-damage 0.2 \
  --frame schematic \
  -o 16-schematic.svg

./hexgrid virus --label-font "$font" --seed 7 --background "$dark" \
  --width 18 --height 24 --scale 2.4 --line-weight 2 \
  --base-color '#2bd9e6' --accent-color '#ff3fb4' \
  --base-glow --base-glow-style laser --accent-glow-style laser \
  --base-glow-blur-radius 0.011 --accent-glow-blur-radius 0.011 --base-glow-opacity 0.2 \
  --background-tiles holo --tile-opacity 0.4 --tile-damage 0.2 \
  --frame hud --frame-title 'Zero day' --frame-label STEP= \
  -o 17-hud.svg

./hexgrid virus --label-font "$font" --seed 7 --background '#f2ead8' \
  --width 18 --height 24 --scale 2.4 --line-weight 2 \
  --base-color '#16213f' --accent-color '#cf2f1f' --accent-glow=false \
  --background-tiles regions --tile-color '#ece3cf' --tile-variation 0.08 \
  --frame schematic --wear 0.4 \
  -o 18-worn-print.svg

rm hexgrid
