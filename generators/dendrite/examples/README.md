# Dendrite examples

These images show the `dendrite` generator. `generate.sh` builds `hexgrid` and regenerates every image in this directory, and you can run it from any directory. Read the script for the exact flags of each image. The [generator's README](../README.md) explains how the two growth algorithms, the pruning, and the main branches work.

## Default options

`hexgrid dendrite --seed 1` uses the default colors and a transparent background. One tree grows from the center of the canvas by diffusion-limited aggregation, and its main branch uses the accent color.

![Default options](01-defaults.svg)

## Neon

This image uses the same seed as the first image, with a dark background and a glowing main branch.

![Neon](02-neon.svg)

## Lightning

With `--root-placement top`, the tree grows down from a root on the top edge, so the main branch reads as a lightning bolt. This image enables both glows.

![Lightning](03-lightning.svg)

## Coral

With `--stickiness 0.2`, the random walkers usually slip past a branch that they touch and settle deeper in the gaps between the branches. The tree comes out denser and fuzzier, like coral. `--density 0.4` lets the tree fill more of the canvas.

![Coral](04-coral.svg)

## Four roots

With `--root-count 4 --root-placement edge`, four trees grow inward from the canvas edges and compete for the space between them. `--accent-trees 4` accents the main branch of every tree.

![Four roots](05-four-roots.svg)

## Roots

With `--growth colonization`, the trees grow toward scattered attractors instead of collecting random walkers. Three trees grow up from the bottom edge, and `--density 0.1` scatters few attractors, which gives long, sparse branches like roots or plants.

![Roots](06-roots.svg)

## Neuron

This image uses space colonization from a single root at the center, which gives an arbor like the dendrites of a nerve cell.

![Neuron](07-neuron.svg)

## Growth step 2

With `--growth-step 2`, a branch can turn or fork only every two lattice steps, which gives longer straight runs and a more engineered look. Five trees grow by space colonization from scattered roots.

![Growth step 2](08-step-2.svg)

## Flat orientation

With `--orientation flat`, the lattice has vertical lines instead of horizontal ones.

![Flat orientation](09-flat-orientation.svg)

## Blueprint

This image shows the background grid, uses a growth step of 2, and limits the thickest branches to two traces with `--max-lines 2`.

![Blueprint](10-blueprint.svg)

## Stickiness

These three images use the same seed with `--stickiness` set to 1, 0.3, and 0.05. A walker that always sticks attaches to the first branch that it touches, so the tips grow fastest and the tree spreads out in thin branches. A walker that rarely sticks wanders along the branches first, so the tree fills in near its root.

![Stickiness 1](11-stickiness-1.svg)

![Stickiness 0.3](11-stickiness-0.3.svg)

![Stickiness 0.05](11-stickiness-0.05.svg)

## Branch threshold

These three images use the same seed with `--branch-threshold` set to 1, 4, and 16. The tree is the same in all three images, and a larger threshold trims more of the short twigs.

![Branch threshold 1](12-branch-threshold-1.svg)

![Branch threshold 4](12-branch-threshold-4.svg)

![Branch threshold 16](12-branch-threshold-16.svg)

## Reach

These three images use space colonization with the same seed and attractors, with `--reach` set to 3, 6, and 12. With a short reach, each branch follows the few attractors near its tip, so the branches wind. With a long reach, many distant attractors pull on each branch, so the branches run straight out from the root.

![Reach 3](13-reach-3.svg)

![Reach 6](13-reach-6.svg)

![Reach 12](13-reach-12.svg)

## Narrower bottom

`--bottom-width 6` narrows the bottom edge of the image to 6 inches, so the trees fill a trapezoid, such as the shape of the back panel of a jacket. This image uses the settings of the four-root image. The generator places the roots on the edge of the trapezoid, including its slanted sides, and the background fills only the trapezoid.

![Narrower bottom](14-narrow-bottom.svg)

## Holo tiles

`--background-tiles holo` gives the surroundings of each limb a glowing border and scan lines. The main branch has the accent color. `--tile-damage 0.2` breaks some of the tiles. `--base-glow-style laser` and `--accent-glow-style laser` turn the lines white with a glowing edge, and the small blur radius keeps the glow tight. The base glow is fainter than the accent glow, so the accent color stands out.

![Holo tiles](15-holo.svg)
