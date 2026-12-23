#!/bin/sh
# Regenerates the example district maps in the directory that holds this
# script. You can run the script from any directory.
set -eu

cd "$(dirname "$0")"
go build -o hexgrid ../../../cmd/hexgrid

dark='#0b0b16'

./hexgrid district --seed 42 -o 01-defaults.svg

./hexgrid district --seed 42 --background "$dark" \
  --base-color '#2bd9e6' --accent-color '#ff3fb4' --accent-glow \
  -o 02-neon.svg

./hexgrid district --seed 7 --background "$dark" \
  --base-color '#7cf7c4' --accent-color '#f7e65c' --accent-glow \
  --district-count 16 --border-lines 3 \
  --grid-weight 6 --hub-weight 2 --industrial-weight 0 --park-weight 0 \
  -o 03-downtown.svg

./hexgrid district --seed 1234 --background "$dark" \
  --base-color '#8fa8ff' --accent-color '#ff6a3d' --accent-glow --base-glow \
  --width 16 --height 10 --district-count 22 \
  --grid-weight 1 --hub-weight 1 --industrial-weight 1 --park-weight 1 \
  -o 04-sprawl.svg

./hexgrid district --seed 99 --background "$dark" --orientation flat \
  --base-color '#ffb347' --accent-color '#39d0ff' --accent-glow \
  -o 05-flat-orientation.svg

./hexgrid district --seed 5 --background '#07140d' \
  --base-color '#76e39a' --accent-color '#e8f06b' --accent-glow \
  --hub-weight 3 --park-weight 3 --grid-weight 1 --industrial-weight 1 \
  -o 06-parks-and-hubs.svg

./hexgrid district --seed 11 --background "$dark" \
  --base-color '#ff8a3d' --accent-color '#c64bff' --accent-glow \
  --grid-weight 0 --hub-weight 0 --industrial-weight 1 --park-weight 0 \
  --district-count 7 \
  -o 07-industrial.svg

./hexgrid district --seed 3 --background '#0e2a5c' \
  --base-color '#dfe9ff' --accent-color '#ffffff' --grid-color '#2a4f8f' \
  --show-background-grid --border-lines 1 \
  -o 08-blueprint.svg

for step in 1 2 3 4; do
  ./hexgrid district --seed 21 --background "$dark" \
    --base-color '#2bd9e6' --accent-color '#ff3fb4' \
    --border-step "$step" -o "09-border-step-$step.svg"
done

./hexgrid district --seed 8 --background "$dark" \
  --base-color '#2bd9e6' --accent-color '#ff3fb4' --accent-glow \
  --pitch 0.32 --trace-spacing 0.036 --district-count 6 \
  -o 10-large-pitch.svg

./hexgrid district --seed 8 --background "$dark" \
  --base-color '#2bd9e6' --accent-color '#ff3fb4' --accent-glow \
  --bottom-width 6 \
  -o 11-narrow-bottom.svg

./hexgrid district --seed 3 --background "$dark" \
  --base-color '#2bd9e6' --accent-color '#ff3fb4' \
  --base-glow --accent-glow --base-glow-style laser --accent-glow-style laser \
  --base-glow-blur-radius 0.011 --accent-glow-blur-radius 0.011 \
  --base-glow-opacity 0.16 --accent-glow-opacity 0.41 \
  --background-tiles holo --tile-opacity 0.5 --tile-damage 0.2 \
  -o 12-holo.svg

./hexgrid district --seed 5 --background "$dark" \
  --width 18 --height 24 --scale 2.4 --line-weight 2 \
  --base-color '#ffb000' --accent-color '#ff4d2e' \
  --base-glow --accent-glow --base-glow-style laser --accent-glow-style laser \
  --base-glow-blur-radius 0.011 --accent-glow-blur-radius 0.011 --base-glow-opacity 0.2 \
  --background-tiles shield --tile-opacity 0.4 \
  --frame hud \
  -o 13-hud.svg

rm hexgrid
