# Sigil examples

These images show the `sigil` generator. `generate.sh` builds `hexgrid` and regenerates every image in this directory, and you can run it from any directory. Read the script for the exact flags of each image. The [generator's README](../README.md) explains how the symmetry, the components, the connections, the branches, the corruption, the breaches, and the overgrowth work.

## Default options

`hexgrid sigil --seed 42` uses the default colors and a transparent background. The design has the `d6` symmetry of a snowflake: six rotations and six mirror images.

![Default options](01-defaults.svg)

## Neon

This image uses the same seed as the first image, with a dark background and a glowing accent layer.

![Neon](02-neon.svg)

## Triangle

With `--symmetry d3`, the design repeats three times around the center and mirrors, which gives a triangular emblem.

![Triangle](03-triangle.svg)

## Insignia

With `--symmetry d2`, the design mirrors across the vertical and the horizontal axes, which gives a wide emblem like an insignia.

![Insignia](04-insignia.svg)

## Mirror

With `--symmetry mirror`, the design is symmetric only from left to right, like a mask or an insect. Each group holds at most two components, so this image uses 16 groups and 4 extra connections. This image enables both glows.

![Mirror](05-mirror.svg)

## Dense

With `--component-groups 24 --extra-connections 8`, the snowflake fills the circle with components and loops.

![Dense](06-dense.svg)

## No center

With `--center-radius 0`, the design has no central component, so the groups connect to each other instead of to a center.

![No center](07-no-center.svg)

## Flat orientation

With `--orientation flat`, the lattice has vertical lines instead of horizontal ones. The mirrors still include the vertical axis, so the design stays symmetric from left to right.

![Flat orientation](08-flat-orientation.svg)

## Blueprint

This image shows the background grid and limits each connection to two traces.

![Blueprint](09-blueprint.svg)

## Breaches

With `--breaches 3`, three breach routes start at ports on the rim, find their own ways in, and follow the traces to the center. No two breaches share a trace. The breaches use their own color and glow, which `--breach-color` and `--breach-glow` set, so they stand out from the violet accent traces.

![Breaches](10-breaches.svg)

## Corruption

With `--corruption 0.15`, the generator removes some components and cuts some traces, and each damaged trace ends at terminal pads. The damage has no symmetry, so it breaks the symmetry of the design.

![Corruption](11-corruption.svg)

## Breached and corrupted

This image combines `--corruption 0.12` with `--breaches 2`, which use a yellow breach color. The breaches come after the corruption, so they follow only the traces that the corruption left intact.

![Breached and corrupted](12-breached-and-corrupted.svg)

## Patch

This design is meant for a DTF patch about 11 inches across. Every line and gap is at least 0.02 inch (0.5 mm), which comes from a pitch of 0.3 inch and stroke widths of 0.02 inch. The background is transparent, so the fabric shows through, and the design has no glow, because a DTF printer may halftone or clip a soft glow. Two pink breaches, which `--breach-color` sets, are the design's only accent, because `--accent-probability 0` leaves every other trace gold. Check the limits of your printer before you order.

![Patch](13-patch.svg)

## Component groups

These three images use the same seed with `--component-groups` set to 4, 12, and 24.

![4 groups](14-groups-4.svg)

![12 groups](14-groups-12.svg)

![24 groups](14-groups-24.svg)

## Corruption levels

These three images use the same seed and 12 component groups with `--corruption` set to 0, 0.1, and 0.25.

![Corruption 0](15-corruption-0.svg)

![Corruption 0.1](15-corruption-0.1.svg)

![Corruption 0.25](15-corruption-0.25.svg)

## Branches

This image uses the same seed and colors as the [neon](#neon) image, with `--component-branch-groups 4 --pad-branch-groups 4`. Each branch leaves a component beside an existing trace and turns away from it, and the symmetry repeats each branch like any other trace. Most branches leave the large central component, which has the most room for extra lines. The branches that split from the spokes in pairs give the snowflake side shoots that end at components or terminal pads. Some branches to components use the accent color, so pink traces peel out of the cyan bundles.

![Branches](16-branches.svg)

## Many branches

This image uses the same seed and options as the [triangle](#triangle) image, with 10 groups of each kind of branch.

![Many branches](17-triangle-branches.svg)

## Overgrowth

This image uses the same seed and options as the [mirror](#mirror) image, with `--overgrowth 0.5`. Each trace grows one branch without symmetry with probability 0.5, so the branches break the symmetry of the mask. Overgrowth shows the most in a design with empty space for the branches to grow into. A crowded snowflake has little room left, so most of its traces cannot grow a branch.

![Overgrowth](18-overgrowth.svg)

## Overgrown breaches

This image uses the same seed and options as the [breaches](#breaches) image, with symmetric branches and `--overgrowth 0.5`. Overgrowth comes after the breaches, and a branch that grows from a breach route has the breach color, so the breaches spread into the sigil.

![Overgrown breaches](19-overgrown-breaches.svg)

## Narrower bottom

`--bottom-width 6` narrows the bottom edge of the image to 6 inches, so the image fills a trapezoid, such as the shape of the back panel of a jacket. This image uses the settings of the neon image. The sigil stays at the canvas center, and the slanted sides of the trapezoid shrink the circle that holds the sigil, so this sigil is smaller than the neon sigil.

![Narrower bottom](20-narrow-bottom.svg)

## Holo tiles

`--background-tiles holo` gives each area that the traces enclose a glowing border and scan lines. An area has the color that most of the traces around it have. `--base-glow-style laser` and `--accent-glow-style laser` turn the lines white with a glowing edge, and the small blur radius keeps the glow tight. The base glow is fainter than the accent glow, so the accent color stands out.

![Holo tiles](21-holo.svg)
