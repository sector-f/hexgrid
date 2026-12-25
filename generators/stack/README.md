# Stack generator

![An exploded view of a machine](../../cmd/hexgrid/internal/servecmd/web/images/stack.svg)

The stack generator draws a machine that is pulled apart. Its circuit layers float above each other in isometric perspective, with processors, memory, and other parts on them, and glowing vertical links join each layer to the next.

This README assumes that you know the terms that the [repository README](../../README.md#what-every-generator-has-in-common) introduces, such as *component*, *trace*, *pitch*, and *accent color*.

## Make an image

Run `hexgrid serve` and open the Stack page to change the options and see the result immediately. To write an SVG file from the command line, run the following command:

```sh
hexgrid stack --seed 42 -o stack.svg
```

## How the generator builds the picture

The three directions of the grid match the three edges of a cube in isometric perspective, so single traces can draw the edges of solid layers and blocks. Nothing is filled in. A layer hides what is behind it because the generator leaves out the parts that you could not see.

The generator first chooses a structure and makes it as large as the canvas allows:

| Structure | Shape |
| --- | --- |
| `tower` | Layers that lie straight above each other. In about half of the towers, the layers have different sizes. |
| `tiles` | A tower in which every other layer is split into four tiles that move apart. |
| `stairs` | Layers that each move to the side of the one below. |
| `pyramid` | Layers that become smaller toward the top. |
| `pair` | Two smaller stacks side by side on one large layer. |
| `slabs` | Long, narrow layers that cross each other. |

It then gives each layer, or each tile, one of seven kinds. A kind repeats only after the others have appeared:

| Kind | Contents |
| --- | --- |
| Processor | A block in the accent color with a glowing top, and traces that fan out from it. |
| Memory | Rows of long, narrow blocks. The dots on top show how full each one is. |
| Blocks | Blocks of many sizes, with traces between them. |
| Heat | A halftone with hot spots in the accent color. |
| Ribbons | Groups of parallel traces that turn a corner together. |
| Mesh | A grid of connected components. |
| Routing | Winding traces with a dot at each end. |

The machine looks as if you could push it back together. The blocks below another layer all have the same height, and every quarter of that layer has something to rest on. If the blocks of a layer could not support the layer above in this way, the generator makes the layer flat. Only blocks with nothing above them can have any height.

## Options to try first

| Flag | Default | Effect |
| --- | --- | --- |
| `--structure` | `auto` | Sets the structure. With `auto`, the seed chooses one. |
| `--layer-count` | `5` | Sets the number of layers, from 2 to 12. More layers make every layer smaller. |
| `--link-count` | `7` | Sets how many links the generator tries to draw above each layer or tile. With 0, there are none. |
| `--processor-weight`, `--memory-weight`, `--block-weight` | `2`, `2`, `3` | Set how often the raised kinds appear, relative to the others. A weight of 0 turns a kind off. |
| `--heat-weight`, `--ribbon-weight`, `--mesh-weight`, `--routing-weight` | `2`, `2`, `2`, `2` | Do the same for the flat kinds. |

A few combinations are worth knowing:

- For a computer wallpaper, use `-W 16 -H 9 --layer-count 3`. A wide canvas has less room for height, so fewer layers are larger. `pair` and `stairs` fill the width best.
- For a poster, use `--scale 2`, so that the layers have fewer and larger parts.
- For layers that look solid, use `--background-tiles regions`. The tiles are brighter on the tops than on the sides. The `shield` and `holo` tiles give each layer and each block one region.
- For a technical drawing, use `--frame schematic`. The frame lists the structure and the number of layers, blocks, and links.

If the layers do not fit on the canvas, the generator draws fewer of them, and the program tells you so.

The generator supports only the flat orientation, because the links need vertical grid lines, so it has no `--orientation` flag. It draws the details on the layers in a darker shade of the base color.

The [`hexgrid stack` reference](../../cmd/hexgrid/README.md#hexgrid-stack) lists every flag, and the [examples](examples/README.md) show the commands for several stacks.

## Light

The stack also records how bright each of its parts is. The normal image does not show this, but `--light-output` writes it to a second SVG, in the same place on a black canvas:

```sh
hexgrid stack --seed 5 --background '#0b0b16' --background-tiles holo -o stack.svg --light-output light.svg
```

The [`hexgrid screen`](../../cmd/hexgrid/README.md#hexgrid-screen) subcommand combines the two images into a picture of a lit screen. The Stack page of `hexgrid serve` shows this picture if you choose Screen above the preview, and it shows the light alone if you also turn on *Preview only the light*. Every layer, block, and link has its own brightness, and a few layers and blocks have little power. The seed chooses these differences.

These flags set how bright the parts are, from 0 for no light to 1 for fully lit:

| Flag | Default | Parts |
| --- | --- | --- |
| `--link-light` | `1` | The vertical links. |
| `--hot-light` | `0.6` | The tops of the processors and the hot spots of the halftones. |
| `--signal-light` | `0.9` | The other parts in the accent color that lie on the layers. |
| `--lamp-light` | `0.6` | The solid hexagons in the base color, such as full memory cells and the ends of the traces. |
| `--edge-light` | `0.5` | The edges of the layers and blocks. |
| `--detail-light` | `0.5` | The fine traces, the outlined hexagons, and the small dots. |
| `--tile-light` | `0.4` | The background tiles. Only the `shield` and `holo` tiles give off light. |

The light does not affect the normal image, but the metadata records these settings if you change them. If all seven are 0, the defaults apply.

From Go, pass the scene that `stack.GenerateScene` returns to `hexgrid.RenderLight`.

## Use the package from Go

```go
options := stack.DefaultOptions()
options.Background = "#0b0b16"
options.AccentGlow = true
options.Structure = stack.StructurePyramid
options.Seed = new(int64(42))

svg, err := stack.Generate(options)
```

`Generate` returns the SVG document as a string. Start from `DefaultOptions` and change only the fields that you need. [`options.go`](options.go) documents every field.
