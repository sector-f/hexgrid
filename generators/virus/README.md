# Virus generator

![A virus outbreak](../../cmd/hexgrid/internal/servecmd/web/images/virus.svg)

The virus generator draws a computer virus as it spreads through a network. The network of routers, switches, servers, and workstations appears in the base color, and the virus appears in the accent color. The picture shows which devices the virus has reached, how long ago it reached them, and which links carried it.

This README assumes that you know the terms that the [repository README](../../README.md#what-every-generator-has-in-common) introduces, such as *component*, *trace*, *pitch*, and *accent color*.

## Make an image

Run `hexgrid serve` and open the Virus page to change the options and see the result immediately. To write an SVG file from the command line, run the following command:

```sh
hexgrid virus --seed 1 -o virus.svg
```

The virus generator labels the network by default, so it needs Fontconfig, as the [repository README](../../README.md#requirements) explains. To generate an image without Fontconfig, turn the labels off with `--subnet-labels=false --origin-label ''`.

## How the generator builds the picture

The generator first builds a network. A core router sits at the center of the canvas, and the rest of the canvas is divided into subnets. Each subnet has a firewall, a switch that the rest of the subnet hangs from, and a few dozen devices, such as servers, workstations, printers, and cameras. Each device is a component, and larger, more important devices have more outlines. Backbone links connect each subnet's firewall to the core, either directly or through other subnets. Every link is a trace, and no two links cross.

Next, the generator infects one workstation, which it labels `ORIGIN`, and it lets the virus spread from device to device along the links for `--steps` steps. Some kinds of devices catch the virus more easily than others.

Finally, it draws the outbreak on top of the network:

- Each infected device gets an accent-colored mark inside its outline. The mark grows with the time since the infection.
- Each link that carried the virus turns accent-colored, and a link that carried the virus to more devices has more parallel traces. The busiest links form a trunk that leads back to the origin.
- A short stub beside a link shows a copy of the virus that is still on its way to a clean device.
- Recent infections glow brightly, and old infections fade to a dark color, so the front of the outbreak stands out.

The network and the outbreak use separate random numbers, so changing `--steps` shows the same outbreak at an earlier or later moment without changing the network:

| `--steps 30` | `--steps 70` |
| --- | --- |
| ![Early in the outbreak](examples/03-early.svg) | ![Late in the outbreak](examples/04-late.svg) |

## Options to try first

| Flag | Default | Effect |
| --- | --- | --- |
| `--steps` | `40` | Sets how long the virus has been spreading. |
| `--virulence` | `1` | Multiplies every device's chance of catching the virus at each step. |
| `--subnets` | `12` | Sets how many subnets the generator tries to place. |
| `--min-devices`, `--max-devices` | `30`, `55` | Set the range of the number of devices in each subnet. A subnet holds fewer if they do not fit. |
| `--device-spacing` | `0.08` | Sets the extra space between devices, in inches. A larger value spreads the devices out. |
| `--grow-from-center` | off | Grows the subnets outward from the core, so the network forms a blob in the middle of the canvas instead of filling it. |
| `--iot-reduction` | `0.7` | Replaces this share of the small printers, cameras, and sensors with larger devices. A value of 0 keeps all of them. |
| `--subnet-labels`, `--origin-label`, `--host-labels` | on, `ORIGIN`, off | Label the network with address ranges, the origin, and device names. |

`--background-tiles` also accepts `regions`, `shield`, and `holo` here. They show each subnet behind the lines, and `--tile-damage` breaks some of the `holo` tiles.

`--frame schematic` or `--frame hud` puts the design into a frame that shows the number of hosts, the number of infected hosts, the number of subnets, the step, and the subnet where the virus started. `--wear` makes the image look like an old print. The [repository README](../../README.md#frame-and-wear) explains both.

`--age-rings`, `--flow-lines`, `--packets`, and `--heat` turn the four parts of the outbreak drawing on and off, and all four are on by default. The [`hexgrid virus` reference](../../cmd/hexgrid/README.md#hexgrid-virus) lists every flag, and the [examples](examples/README.md) show the commands for several images.

## Use the package from Go

```go
options := virus.DefaultOptions()
options.Background = "#0b0b16"
options.Steps = 60
options.Seed = new(int64(42))

svg, err := virus.Generate(options)
```

`Generate` returns the SVG document as a string. Start from `DefaultOptions` and change only the fields that you need. [`options.go`](options.go) documents every field.
