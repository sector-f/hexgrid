#!/bin/sh
# Regenerates the card images of the serve subcommand's landing page in the
# directory that holds this script. You can run the script from any directory.
# The hexgrid program embeds these images, so rebuild it after you run the
# script.
set -eu

cd "$(dirname "$0")"
go build -o hexgrid ..

dark='#0b0b16'

./hexgrid circuit --seed 42 -W 10 -H 6 --background "$dark" \
  --color '#2bd9e6' \
  -o circuit.svg

./hexgrid pcb --seed 42 -W 10 -H 6 --background "$dark" \
  --base-color '#b967ff' --accent-color '#ff6ad5' --accent-glow \
  --inter-cluster-traces \
  -o pcb.svg

./hexgrid district --seed 42 -W 10 -H 6 --background "$dark" \
  --base-color '#8fa8ff' --accent-color '#ff6a3d' --accent-glow \
  -o district.svg

./hexgrid truchet --seed 42 -W 10 -H 6 --background "$dark" \
  --base-color '#2bd9e6' --accent-color '#ff3fb4' --accent-glow \
  -o truchet.svg

./hexgrid drainage --seed 42 -W 10 -H 6 --background "$dark" \
  --base-color '#7cf7c4' --accent-color '#f7e65c' --accent-glow \
  -o drainage.svg

./hexgrid vault --seed 7 -W 10 -H 6 --background "$dark" \
  --base-color '#ffb347' --accent-color '#39d0ff' --accent-glow \
  --vault-count 3 --walls 3 \
  -o vault.svg

./hexgrid sigil --seed 2 -W 10 -H 6 --background "$dark" \
  --base-color '#f2c14e' --accent-color '#b15eff' --accent-glow \
  --breaches 3 --breach-color '#ff2e63' --breach-glow \
  -o sigil.svg

rm hexgrid
