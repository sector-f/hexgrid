#!/bin/sh
# Regenerates the example sigils in the directory that holds this script. You
# can run the script from any directory.
set -eu

cd "$(dirname "$0")"
go build -o hexgrid ../../../cmd/hexgrid

dark='#0b0b16'

./hexgrid sigil --seed 42 -o 01-defaults.svg

./hexgrid sigil --seed 42 --background "$dark" \
  --base-color '#2bd9e6' --accent-color '#ff3fb4' --accent-glow \
  -o 02-neon.svg

./hexgrid sigil --seed 4 --background '#07140d' \
  --base-color '#76e39a' --accent-color '#e8f06b' --accent-glow \
  --symmetry d3 --component-groups 10 \
  -o 03-triangle.svg

./hexgrid sigil --seed 1 --background "$dark" \
  --base-color '#ffb347' --accent-color '#39d0ff' --accent-glow \
  --symmetry d2 --component-groups 12 \
  -o 04-insignia.svg

./hexgrid sigil --seed 7 --background '#120824' \
  --base-color '#b967ff' --accent-color '#ff6ad5' --base-glow --accent-glow \
  --symmetry mirror --component-groups 16 --extra-connections 4 \
  -o 05-mirror.svg

./hexgrid sigil --seed 6 --background "$dark" \
  --base-color '#8fa8ff' --accent-color '#ff6a3d' --accent-glow \
  --component-groups 24 --extra-connections 8 \
  -o 06-dense.svg

./hexgrid sigil --seed 8 --background "$dark" \
  --base-color '#7cf7c4' --accent-color '#f7e65c' --accent-glow \
  --center-radius 0 --component-groups 12 \
  -o 07-no-center.svg

./hexgrid sigil --seed 21 --background "$dark" --orientation flat \
  --base-color '#f2c14e' --accent-color '#b15eff' --accent-glow \
  -o 08-flat-orientation.svg

./hexgrid sigil --seed 9 --background '#0e2a5c' \
  --base-color '#dfe9ff' --accent-color '#ffffff' --grid-color '#2a4f8f' \
  --show-background-grid --max-lines 2 \
  -o 09-blueprint.svg

./hexgrid sigil --seed 2 --background "$dark" \
  --base-color '#f2c14e' --accent-color '#b15eff' --accent-glow \
  --breaches 3 --breach-color '#ff2e63' --breach-glow \
  -o 10-breaches.svg

./hexgrid sigil --seed 3 --background "$dark" \
  --base-color '#9aa3ad' --accent-color '#ff6a3d' --accent-glow \
  --corruption 0.15 \
  -o 11-corruption.svg

./hexgrid sigil --seed 4 --background "$dark" \
  --base-color '#2bd9e6' --accent-color '#ff3fb4' --accent-glow \
  --corruption 0.12 --breaches 2 --breach-color '#f7e65c' --breach-glow \
  -o 12-breached-and-corrupted.svg

# A design for a DTF patch about 11 inches across. Every line and gap is at
# least 0.02 inch (0.5 mm), the background is transparent so that the fabric
# shows through, and the design has no glow.
./hexgrid sigil --seed 12 -W 11 -H 11 \
  --base-color '#f2c14e' --accent-color '#ff3fb4' --breach-color '#ff3fb4' \
  --pitch 0.3 --component-stroke-width 0.02 --trace-stroke-width 0.02 \
  --trace-spacing 0.05 --node-radius 0.025 \
  --component-groups 10 --breaches 2 --accent-probability 0 \
  -o 13-patch.svg

for groups in 4 12 24; do
  ./hexgrid sigil --seed 17 --background "$dark" \
    --base-color '#f2c14e' --accent-color '#b15eff' --accent-glow \
    --component-groups "$groups" \
    -o "14-groups-$groups.svg"
done

for corruption in 0 0.1 0.25; do
  ./hexgrid sigil --seed 17 --background "$dark" \
    --base-color '#f2c14e' --accent-color '#b15eff' --accent-glow \
    --component-groups 12 --corruption "$corruption" \
    -o "15-corruption-$corruption.svg"
done

# The same sigil as 02-neon.svg, with symmetric branches.
./hexgrid sigil --seed 42 --background "$dark" \
  --base-color '#2bd9e6' --accent-color '#ff3fb4' --accent-glow \
  --component-branch-groups 4 --pad-branch-groups 4 \
  -o 16-branches.svg

./hexgrid sigil --seed 4 --background '#07140d' \
  --base-color '#76e39a' --accent-color '#e8f06b' --accent-glow \
  --symmetry d3 --component-groups 10 \
  --component-branch-groups 10 --pad-branch-groups 10 \
  -o 17-triangle-branches.svg

# The same sigil as 05-mirror.svg, with overgrowth.
./hexgrid sigil --seed 7 --background '#120824' \
  --base-color '#b967ff' --accent-color '#ff6ad5' --base-glow --accent-glow \
  --symmetry mirror --component-groups 16 --extra-connections 4 \
  --overgrowth 0.5 \
  -o 18-overgrowth.svg

./hexgrid sigil --seed 2 --background "$dark" \
  --base-color '#f2c14e' --accent-color '#b15eff' --accent-glow \
  --breaches 3 --breach-color '#ff2e63' --breach-glow \
  --component-branch-groups 4 --pad-branch-groups 4 --overgrowth 0.5 \
  -o 19-overgrown-breaches.svg

./hexgrid sigil --seed 42 --background "$dark" \
  --base-color '#2bd9e6' --accent-color '#ff3fb4' --accent-glow \
  --bottom-width 6 \
  -o 20-narrow-bottom.svg

./hexgrid sigil --seed 3 --background "$dark" \
  --base-color '#2bd9e6' --accent-color '#ff3fb4' \
  --base-glow --accent-glow --base-glow-style laser --accent-glow-style laser \
  --base-glow-blur-radius 0.011 --accent-glow-blur-radius 0.011 \
  --base-glow-opacity 0.16 --accent-glow-opacity 0.41 \
  --background-tiles holo --tile-opacity 0.6 \
  -o 21-holo.svg

rm hexgrid
