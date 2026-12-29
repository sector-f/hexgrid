#!/bin/sh
# Regenerates the card images of the serve subcommand's landing page in the
# directory that holds this script. You can run the script from any directory.
# The hexgrid program embeds these images, so rebuild it after you run the
# script.
#
# Each image uses its generator's default colors on a dark background, so that
# it matches the accent color of the generator's page. The circuit and PCB
# pages share a copper accent color, so the PCB image draws its components in
# that copper color instead of the generator's default blue.
#
# This script does not write editor.svg, because no generator draws it. That
# image is a layout that was saved from the editor of "hexgrid serve".
# To change it, open it in the editor with Open SVG and save it again.
set -eu

cd "$(dirname "$0")"
go build -o hexgrid github.com/sector-f/hexgrid/cmd/hexgrid

dark='#0b0b16'

./hexgrid circuit --seed 42 -W 10 -H 6 --background "$dark" \
  --color '#d2915c' \
  -o circuit.svg

./hexgrid pcb --seed 42 -W 10 -H 6 --background "$dark" \
  --base-color '#d2915c' --accent-color '#ff6a00' --accent-glow \
  --inter-cluster-traces \
  -o pcb.svg

# The motherboard image draws its components in the green accent color of the
# motherboard page instead of the generator's default blue.
./hexgrid motherboard --seed 42 -W 10 -H 6 --background "$dark" \
  --base-color '#6cc04a' --accent-color '#ff6a00' --accent-glow \
  --inter-cluster-traces 6 \
  -o motherboard.svg

./hexgrid breakout --seed 6 -W 10 -H 6 --background "$dark" \
  --base-color '#ff2e63' --accent-color '#ffe14c' --accent-glow \
  -o breakout.svg

./hexgrid district --seed 42 -W 10 -H 6 --background "$dark" \
  --base-color '#396cf8' --accent-color '#e0399a' --accent-glow \
  -o district.svg

# The city image uses a coarser pitch than the default, so that its buildings
# are large enough to read on a small card.
./hexgrid city --seed 7 -W 10 -H 6 --background "$dark" \
  --base-color '#2bd9e6' --accent-color '#ff3fb4' --accent-glow \
  --pitch 0.18 --park-weight 4 \
  -o city.svg

# The console image names a specific font for its labels, like the virus image
# below.
./hexgrid console --seed 3 -W 10 -H 6 --background "$dark" \
  --base-color '#ffb02e' --accent-color '#ff3b30' --accent-glow \
  --scale 1.25 --label-font 'DejaVu Sans Mono' \
  -o console.svg

# The kowloon image has a coarse pitch and no reflections, because they would make it
# far larger than the other cards.
./hexgrid kowloon --seed 3 -W 10 -H 6 --background "$dark" --place courtyard \
  --pitch 0.09 --trace-stroke-width 0.016 --reflections none --accent-glow \
  -o kowloon.svg

./hexgrid stack --seed 2 -W 10 -H 6 --background "$dark" \
  --base-color '#a48bff' --accent-color '#3df2b4' --accent-glow \
  --structure pair --layer-count 3 \
  -o stack.svg

./hexgrid truchet --seed 42 -W 10 -H 6 --background "$dark" \
  --base-color '#20c4b0' --accent-color '#f2a541' --accent-glow \
  -o truchet.svg

./hexgrid drainage --seed 42 -W 10 -H 6 --background "$dark" \
  --base-color '#4c9be8' --accent-color '#e8e04c' --accent-glow \
  -o drainage.svg

./hexgrid dendrite --seed 3 -W 10 -H 6 --background "$dark" \
  --base-color '#a66cff' --accent-color '#7df9ff' --accent-glow \
  -o dendrite.svg

./hexgrid vault --seed 7 -W 10 -H 6 --background "$dark" \
  --base-color '#3ddc97' --accent-color '#ff2e63' --accent-glow \
  --vault-count 3 --walls 3 \
  -o vault.svg

./hexgrid sigil --seed 2 -W 10 -H 6 --background "$dark" \
  --base-color '#f2c14e' --accent-color '#b15eff' --accent-glow \
  --breaches 3 --breach-color '#ff2e63' --breach-glow \
  -o sigil.svg

./hexgrid core --seed 9 -W 10 -H 6 --background "$dark" --layout page --shape hexagon --fill halftone \
  --base-color '#3df2ff' --accent-color '#ff5a36' --accent-glow \
  -o core.svg

# The serpent image shows a short dragon at a coarse pitch, because a card is small.
./hexgrid serpent --seed 5 -W 10 -H 6 --background "$dark" --pose wave --head dragon \
  --base-color '#ff4b5c' --accent-color '#ffc93d' --accent-glow \
  -o serpent.svg

./hexgrid hive --seed 1 -W 10 -H 6 --background "$dark" \
  --base-color '#f2b035' --accent-color '#3df2ff' \
  -o hive.svg

# The contour image draws lines instead of the default halftone, which fills
# every cell with a bright dot and would hide the text of the card.
./hexgrid contour --seed 1 -W 10 -H 6 --background "$dark" \
  --land-style contours --water-style rings \
  --base-color '#f2b035' --accent-color '#3df2ff' \
  -o contour.svg

# The landscape image uses a coarse pitch, because the default pitch draws
# about 24,000 dots, which would make the image far larger than the other
# cards. It shows a sunset, whose shaded foreground keeps the text of the card
# readable.
./hexgrid landscape --seed 3 -W 10 -H 6 --background "$dark" \
  --pitch 0.25 --grout 0.035 --component-stroke-width 0.012 --samples 4 \
  --island 1 --camera-y -13 --camera-height 400 \
  --camera-heading 180 --camera-tilt -3 \
  --sun-azimuth 190 --sun-elevation 5 \
  -o landscape.svg

# The fault image uses a coarser pitch than the default, with traces and pads
# scaled to match, because the default pitch would make the image about three
# times as large as the other cards.
./hexgrid fault --seed 1 -W 10 -H 6 --background "$dark" \
  --pitch 0.16 --trace-spacing 0.024 --trace-stroke-width 0.007 \
  --node-radius 0.016 --component-stroke-width 0.008 --crack-length 30 \
  -o fault.svg

./hexgrid pulse --seed 3 -W 10 -H 6 --background "$dark" \
  -o pulse.svg

./hexgrid rupture --seed 9 -W 10 -H 6 --background "$dark" \
  --pitch 0.09 --trace-stroke-width 0.016 --accent-glow --accent-glow-blur-radius 0.03 \
  -o rupture.svg

./hexgrid containment --seed 6 -W 10 -H 6 --background "$dark" \
  --size 0.75 --trace-stroke-width 0.014 --accent-glow --accent-glow-blur-radius 0.03 \
  --base-color '#8f5cff' --accent-color '#ffc23a' --second-color '#ff3fa4' \
  -o containment.svg

./hexgrid collision --seed 8 -W 10 -H 6 --background "$dark" \
  --trace-stroke-width 0.014 --accent-glow --accent-glow-blur-radius 0.03 \
  -o collision.svg

./hexgrid hardware --seed 5 -W 10 -H 6 --background "$dark" \
  --panel-size 2.4 --trace-stroke-width 0.016 --trace-spacing 0.027 \
  --accent-glow --accent-glow-blur-radius 0.03 \
  -o hardware.svg

./hexgrid void --seed 11 -W 10 -H 6 --background "$dark" \
  --size 0.6 --breaches 2 --trace-stroke-width 0.011 --trace-spacing 0.023 --pitch 0.105 \
  --accent-glow --accent-glow-blur-radius 0.03 \
  -o void.svg

# The virus card uses a larger pitch than the default, so that its devices
# are large enough to read on a small card. Its labels name a specific font,
# because Fontconfig resolves the default family, monospace, to a different
# font on each machine. The CI workflow installs DejaVu Sans Mono.
./hexgrid virus --seed 1 -W 10 -H 6 --background "$dark" \
  --pitch 0.24 --steps 35 --label-font 'DejaVu Sans Mono' \
  -o virus.svg

rm hexgrid
