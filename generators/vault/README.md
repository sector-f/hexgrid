# Vault generator

![A vault map](../../cmd/hexgrid/internal/servecmd/web/images/vault.svg)

The vault generator draws a hacker's map of one or more data vaults. Each vault is a core inside several concentric hexagonal walls, and a maze fills the space between the walls. An accent-colored intrusion route runs from the edge of the canvas, through the maze, to the core.

This README assumes that you know the terms that the [repository README](../../README.md#what-every-generator-has-in-common) introduces, such as *component*, *trace*, *pitch*, and *accent color*.

## Make an image

Run `hexgrid serve` and open the Vault page to change the options and see the result immediately. To write an SVG file from the command line, run the following command:

```sh
hexgrid vault --seed 42 -o vault.svg
```

## How the generator builds the picture

The generator first decides where the vaults go and how large they are. It makes the vaults as large as the canvas allows, so a single vault fills the canvas, and several vaults share it in different sizes.

Each vault has `--walls` concentric walls around its core. Each wall has a few *gates*, which are gaps in the wall. Between each pair of neighboring walls, the generator carves a maze. As in any maze, the passages are the open space, and the lines are the walls of the maze. The gates connect the maze of one band to the maze of the next band, so a path through the passages leads from the outside of the vault to the core.

The generator then draws an *intrusion route* in the accent color for `--intrusion-routes` of the vaults. The route starts at an access port on the edge of the canvas, enters the vault through a gate in its outer wall, and follows the passages to the core. A vault without an intrusion route looks like an ordinary maze.

If the map has more than one vault, *trunk lines* connect the vaults to each other through the space between them.

| `--vault-count 4 --walls 3 --intrusion-routes 4` | `--walls 8 --gates-per-wall 1` |
| --- | --- |
| ![Four connected vaults](examples/03-network.svg) | ![A vault with eight walls](examples/05-fortress.svg) |

## Options to try first

| Flag | Default | Effect |
| --- | --- | --- |
| `--vault-count` | `1` | Sets the number of vaults, from 1 to 8. The generator draws fewer if they do not fit. |
| `--walls` | `4` | Sets the number of walls around each core. A vault that is too small for that many walls gets fewer. |
| `--gates-per-wall` | `2` | Sets how many gates each wall has. With one gate per wall, the route has only one way through each wall, so it winds through every band. |
| `--corridor-step` | `2` | Sets the width of the maze's passages, from 2 to 4. |
| `--straightness` | `0.6` | Sets how often a passage continues straight ahead instead of turning, from 0 to 1. |
| `--intrusion-routes` | `1` | Sets how many vaults receive an intrusion route. A value of 0 draws none. |
| `--trunks-per-vault`, `--trunk-lines` | `2`, `2` | Set how many trunk lines the generator tries to attach to each vault and how many parallel traces each one has. |
| `--wall-lines` | `3` | Sets the number of parallel traces in each vault wall. |

`--background-tiles` also accepts `regions`, `shield`, and `holo` here. They show the floor of each vault and the way of the intruder behind the lines, and `--tile-damage` breaks some of the `holo` tiles.

The [`hexgrid vault` reference](../../cmd/hexgrid/README.md#hexgrid-vault) lists every flag, and the [examples](examples/README.md) show the commands for several maps.

## Use the package from Go

```go
options := vault.DefaultOptions()
options.Background = "#0b0b16"
options.AccentGlow = true
options.VaultCount = 3
options.Seed = new(int64(42))

svg, err := vault.Generate(options)
```

`Generate` returns the SVG document as a string. Start from `DefaultOptions` and change only the fields that you need. [`options.go`](options.go) documents every field.
