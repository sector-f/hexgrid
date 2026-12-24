#!/bin/sh
# Regenerates the example neighborhoods in the directory that holds this script. You
# can run the script from any directory.
set -eu

cd "$(dirname "$0")"
go build -o hexgrid ../../../cmd/hexgrid

# night draws a neighborhood on a dark background with a tight glow on the lights.
night() {
  ./hexgrid kowloon --background '#07070f' --accent-glow "$@"
}

./hexgrid kowloon --seed 42 -o 01-defaults.svg

night --seed 11 --place alley -W 8 -H 11.2 -o 02-alley.svg

night --seed 13 --place courtyard -W 8 -H 11.2 \
  --base-color '#8c3350' --accent-color '#ff2b4e' --second-color '#38dfff' --third-color '#ff5a34' --lamp-color '#ff9d5c' \
  -o 03-courtyard.svg

night --seed 14 --place canal -W 8 -H 11.2 \
  --base-color '#2f8088' --accent-color '#ff3b30' --second-color '#35e8c8' --third-color '#ff8a2a' --lamp-color '#ffe08a' \
  -o 04-canal.svg

night --seed 15 --place railway -W 8 -H 11.2 \
  --base-color '#6a58b0' --accent-color '#3df2b4' --second-color '#ff5fd2' --third-color '#5ab8ff' --lamp-color '#ffd23f' \
  -o 05-railway.svg

night --seed 16 --place stairs -W 8 -H 11.2 --reflections none \
  --words HEXAGON,GRID,TRACE,NODE,PITCH,SEED \
  -o 06-own-words.svg

night --seed 12 --place market -W 8 -H 11.2 --busyness 0.2 --sign-count 6 -o 07-quiet-market.svg

night --seed 5 --place inside-corner -W 12.8 -H 7.2 -o 08-wallpaper.svg

./hexgrid kowloon --seed 21 --place street-corner -W 8 -H 11.2 --background '#f4ecd8' \
  --base-color '#2f3a56' --accent-color '#c2185b' --second-color '#00707f' --third-color '#c62f1d' --lamp-color '#b36b00' \
  --reflections none \
  -o 09-paper.svg

night --seed 2 --place cutaway -W 8 -H 11.2 \
  --base-color '#6a58b0' --accent-color '#3df2b4' --second-color '#ff5fd2' --third-color '#5ab8ff' --lamp-color '#ffd23f' \
  -o 10-cutaway.svg

rm hexgrid
