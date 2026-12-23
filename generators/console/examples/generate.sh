#!/bin/sh
# Regenerates the example consoles in the directory that holds this script. You
# can run the script from any directory.
#
# The labels name a specific font, because Fontconfig resolves the default family,
# monospace, to a different font on each machine. The CI workflow installs DejaVu
# Sans Mono.
set -eu

cd "$(dirname "$0")"
go build -o hexgrid ../../../cmd/hexgrid

console() {
  ./hexgrid console --label-font 'DejaVu Sans Mono' "$@"
}

# laser draws a console with the tight laser glow that several examples share.
laser() {
  console \
    --base-glow --base-glow-style laser --base-glow-blur-radius 0.015 \
    --accent-glow --accent-glow-style laser --accent-glow-blur-radius 0.015 \
    "$@"
}

console --seed 42 -o 01-defaults.svg

laser --seed 2 -W 16 -H 9 --arrangement mosaic \
  --background '#07070c' --base-color '#ffb02e' --accent-color '#ff3b30' \
  --background-tiles shield \
  -o 02-mosaic.svg

laser --seed 2 -W 16 -H 9 --scale 1.1 --arrangement hero --main-display diagram \
  --background '#050a07' --base-color '#5dff9b' --accent-color '#ffd23f' \
  --background-tiles shield \
  -o 03-hero.svg

laser --seed 2 -W 12 -H 16 --arrangement core --main-display radar \
  --background '#07070c' --base-color '#2bd9e6' --accent-color '#ff3fb4' \
  --background-tiles holo --tile-damage 0.2 \
  -o 04-core-poster.svg

laser --seed 2 -W 16 -H 9 --arrangement cockpit --main-display scopes --wiring all \
  --background '#060912' --base-color '#6fb7ff' --accent-color '#ff8a3d' \
  --background-tiles shield \
  -o 05-cockpit.svg

laser --seed 3 -W 12 -H 16 --arrangement rack --wiring none \
  --background '#0a0712' --base-color '#a98bff' --accent-color '#3dffc0' \
  --background-tiles holo --tile-damage 0.3 \
  -o 06-rack-poster.svg

laser --seed 2 -W 16 -H 9 --arrangement cockpit \
  --min-accent-share 0.85 --max-accent-share 0.9 --max-unpowered-share 0 \
  --background '#0a0405' --base-color '#5a6a80' --accent-color '#ff2a2a' \
  --background-tiles shield \
  -o 07-red-alert.svg

laser --seed 1 -W 16 -H 9 --arrangement mosaic \
  --min-unpowered-share 0.6 --max-unpowered-share 0.6 \
  --background '#07070c' --base-color '#2bd9e6' --accent-color '#ff3fb4' \
  --background-tiles holo --tile-damage 0.2 \
  -o 08-blackout.svg

console --seed 2 -W 18 -H 24 --scale 1.6 --line-weight 1.2 \
  --background '#f3ead6' --base-color '#0a4a52' --accent-color '#c8330f' \
  --background-tiles regions --tile-color '#ece0c6' --tile-variation 0.08 \
  -o 09-paper-poster.svg

# The back of a jacket is narrower at the waist. This patch has no glow, and its
# scale keeps the lines and the gaps between parallel lines at least 0.02 inches
# wide.
console --seed 5 -W 12 -H 14 --bottom-width 9 --scale 1.7 --max-unpowered-share 0 \
  --background '#0b0b16' --base-color '#e8e4d8' --accent-color '#ff3b30' \
  -o 10-back-patch.svg

rm hexgrid
