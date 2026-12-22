#!/bin/sh
# Regenerates the example images in the directory that holds this script. You
# can run the script from any directory.
set -eu

cd "$(dirname "$0")"
go build -o hexgrid ../../cmd/hexgrid

# The same design in all three views.
sigil() {
  ./hexgrid sigil --seed 3 -W 10 -H 10 --pitch 0.17 --background '#0b0620' \
    --base-color '#22d3ff' --accent-color '#ff2fa8' --base-glow --accent-glow \
    --component-stroke-width 0.015 --trace-stroke-width 0.012 --trace-spacing 0.02 \
    --node-radius 0.015 --show-background-grid --grid-color '#5a2f8f' \
    --grid-scale 1 "$@"
}
sigil -o 01-flat.svg
sigil --view tilted -o 02-tilted.svg
sigil --view city --view-tower-height 0.8 -o 03-city.svg

./hexgrid district --seed 3 -W 9 -H 12 --pitch 0.2 --view city --view-sky paper \
  --base-color '#24566a' --accent-color '#e2483d' --view-fog 0.25 \
  --view-light-height 35 -o 04-paper.svg

./hexgrid vault --seed 3 -W 9 -H 12 --view city --view-sky acid --view-sun=false \
  --base-glow --accent-glow -o 05-acid.svg

rm hexgrid
