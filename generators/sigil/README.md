# Sigil generator

![A sigil](../../cmd/hexgrid/internal/servecmd/web/images/sigil.svg)

The sigil generator draws a symmetric emblem, such as a seal, a snowflake, or a mask. It places components around a large central component, connects them with traces, and repeats every component and trace around the center. The bold, round shape suits a patch or another print that people see from a distance.

This README assumes that you know the terms that the [repository README](../../README.md#what-every-generator-has-in-common) introduces, such as *component*, *trace*, *pitch*, and *accent color*.

## Make an image

Run `hexgrid serve` and open the Sigil page to change the options and see the result immediately. To write an SVG file from the command line, run the following command:

```sh
hexgrid sigil --seed 42 -o sigil.svg
```

The sigil fills the largest circle that fits on the canvas, so the default canvas is a 10-inch square.

## How the generator builds the picture

The generator makes each decision once and then copies the result to every symmetric position. `--symmetry` chooses the copies. With `d6`, the design repeats six times around the center and mirrors itself, like a snowflake. With `d3`, it repeats three times and mirrors itself, like a triangular emblem. With `d2`, it mirrors itself from top to bottom and from left to right, like an insignia. With `mirror`, it mirrors itself only from left to right, like a mask.

| `--symmetry d6` | `--symmetry d3` |
| --- | --- |
| ![d6 symmetry](examples/02-neon.svg) | ![d3 symmetry](examples/03-triangle.svg) |
| **`--symmetry d2`** | **`--symmetry mirror`** |
| ![d2 symmetry](examples/04-insignia.svg) | ![mirror symmetry](examples/05-mirror.svg) |

The generator places `--component-groups` groups of components. A group is one component together with all of its symmetric copies. It then connects each group to the center, or to a group that is already connected, so that every component links back to the center. `--extra-connections` adds more traces, which form loops. Some traces use the accent color, and some components send short *rays* that end at terminal pads.

Three optional effects break the symmetry on purpose, as if something had damaged or invaded the sigil:

- `--corruption` removes some components and cuts some traces at random.
- `--breaches` adds routes that start at the rim and work their way along the traces to the center. The breaches use a third color, which `--breach-color` sets, and their own glow, which `--breach-glow` turns on.
- `--overgrowth` grows extra branches from the traces without copying them.

![Breaches and corruption](examples/12-breached-and-corrupted.svg)

## Options to try first

| Flag | Default | Effect |
| --- | --- | --- |
| `--symmetry` | `d6` | Chooses `d6`, `d3`, `d2`, or `mirror`, as the previous section shows. |
| `--component-groups` | `8` | Sets how many groups of components the generator tries to place. More groups give a denser sigil. |
| `--extra-connections` | `2` | Adds traces that form loops between the groups. |
| `--center-radius` | `2.2` | Sets the size of the central component, as a multiple of the pitch. A value of 0 removes it. |
| `--accent-probability` | `0.25` | Sets the share of traces that use the accent color. |
| `--component-branch-groups`, `--pad-branch-groups` | `0`, `0` | Add symmetric branches that split off existing traces and end at components or terminal pads. |
| `--corruption`, `--breaches`, `--overgrowth` | `0`, `0`, `0` | Break the symmetry, as the previous section describes. Try `--corruption 0.15` or `--breaches 3`. |

`--background-tiles` accepts `regions`, `shield`, and `holo` to show the parts of the design behind the lines. Here, they show the areas that the traces enclose. `--tile-damage` breaks some of the `holo` tiles.

The [`hexgrid sigil` reference](../../cmd/hexgrid/README.md#hexgrid-sigil) lists every flag, and the [examples](examples/README.md) show the commands for several sigils.

To print a sigil on a patch or a shirt, see [Print an image](../../README.md#print-an-image). The [patch example](examples/README.md#patch) shows a design that uses lines thick enough for a fabric print.

## Use the package from Go

```go
options := sigil.DefaultOptions()
options.Background = "#0b0b16"
options.AccentGlow = true
options.Symmetry = sigil.SymmetryD3
options.Seed = new(int64(42))

svg, err := sigil.Generate(options)
```

`Generate` returns the SVG document as a string. Start from `DefaultOptions` and change only the fields that you need. [`options.go`](options.go) documents every field.
