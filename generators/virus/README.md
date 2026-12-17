# `generators/virus`

The `virus` package generates artwork that shows a computer virus spreading through a network. The generator builds a network in memory: it divides the canvas into subnets, fills each subnet with a hierarchy of switches, servers, workstations, and smaller devices, and links the subnets to a core router at the center of the canvas. It then infects one workstation and simulates the spread of the virus for a number of steps. The image shows how long ago the virus infected each device, which links carried the virus, and the payloads that are still on their way to clean devices. The [examples](examples/README.md) show the range of images that the options produce.

The package uses `github.com/sector-f/hexgrid` to render the image, so the output uses the same components, trace bundles, terminal pads, glow, labels, and background grid as the other generators.

## Usage

```go
package main

import (
	"log"
	"os"

	"github.com/sector-f/hexgrid/generators/virus"
)

func main() {
	options := virus.DefaultOptions()
	options.Background = "#0b0b16"
	options.Steps = 60
	options.Seed = new(int64(42))

	svg, err := virus.Generate(options)
	if err != nil {
		log.Fatal(err)
	}
	if err := os.WriteFile("virus.svg", []byte(svg), 0o644); err != nil {
		log.Fatal(err)
	}
}
```

`GenerateContext` works like `Generate`, but it stops and returns an error that wraps `ctx.Err()` if the context ends during generation. `GenerateScene` builds the `hexgrid.Scene` that `GenerateContext` would render and returns it without rendering it, so that a program can change the scene or combine it with its own components before it calls `hexgrid.Render`. `Options.Validate` reports the error that `Generate` would return for invalid options. The SVG records its options and seed in a metadata element, and `OptionsFromMetadata` recovers them. The [top-level README](../../README.md#generation-metadata) describes the metadata.

## Generation model

### Subnets

The core router sits at the center of the canvas, and no subnet claims the plaza of cells within three lattice steps of it. The generator places a seed for each of `Subnets` subnets with Mitchell's best-candidate algorithm: for each seed, it draws 20 random cells and keeps the cell that lies farthest from the core and from the seeds that it has already placed. The seeds therefore spread evenly over the canvas. The generator stops early if the best candidate lies closer than six lattice steps to the core or to another seed, so a small canvas holds fewer subnets than `Subnets`.

Each seed then claims cells outward from itself, and the cheapest claim wins each cell, as in a Voronoi diagram. Each step of a claim costs one unit plus a small random amount, so the borders between the subnets wander instead of running straight. Wherever two subnets meet, the generator leaves a gap of one cell between them. The subnets reach the edges of the canvas, so the network fills the whole image.

If `GrowFromCenter` is true, the generator grows the subnets outward from the core instead, one after another. Each subnet starts at the unclaimed cell next to the plaza or next to the subnets before it that lies nearest to the core, after a random jitter of up to four lattice steps. It then claims the cheapest cells around its start, with the same noisy costs, until it holds as many cells as its devices need at `DeviceSpacing`, as the next section describes. The network then forms one organic blob around the core, and the cells beyond it stay empty: no device sits in them, and no link passes through them. Fewer subnets, fewer devices, or a smaller spacing leave a wider empty margin. The generator stops early if the subnets have claimed every cell that they can reach.

The gaps can split a subnet into parts. The generator keeps only the part that holds the subnet's firewall, and the other parts become gaps. A subnet that has no room for both a firewall and a distribution switch becomes no subnet.

The distribution switch of each subnet sits at the cell that lies farthest from the subnet's edge. The firewall sits at the cell of the subnet's edge that lies nearest to the core and next to a gap or to the plaza, and a link with two traces connects the firewall to the distribution switch.

### Backbone

The backbone links every subnet to the core. The generator links the subnets from the nearest to the farthest, and it links the firewall of each subnet to the core or to the nearest subnet that already has a path to the core. When the first subnet links to another subnet, the firewall of that other subnet becomes a router, and the generator adds a new firewall on the link from the router to the distribution switch, at the first cell where the firewall keeps its distance from the other devices. The router then joins the subnet's own firewall to the subnets behind it, so every subnet stays one LAN behind its own firewall, and the routers hold the ranges that aggregate the LANs. If the link from the router to the distribution switch is too short for a firewall, the generator first tries the other subnets that already have a path to the core. If none of them has room either, the router stays the subnet's firewall as well, and it is labeled only with its range, which contains the subnet's LAN. The backbone links run through the gaps between the subnets, so they trace the borders of the subnets instead of cutting through them. A backbone link that cut through a subnet would separate the devices on its far side from the rest of the subnet. If no route through the gaps reaches a firewall, the generator lets the link cross the subnets. The router charges a high cost for each turn of a backbone link, so the long links bend a few times instead of zigzagging across the lattice. The backbone forms a tree with the core at its root, and that tree decides the address ranges, as the section on labels describes. The generator also adds a single-trace link between the router of some subnets and the router or firewall at the edge of a nearby subnet behind it, so that the virus can take more than one path through a branch. The router's range always contains the range at the other end of such a link, and the generator never links two branches directly.

Earlier backbone links can still wall a subnet in, so that no route reaches its firewall without crossing a link. The virus could neither reach nor leave such a subnet, so the generator then builds the whole network again with a seed that it derives from the given seed. It tries up to 10 seeds, and it returns an error if every one of them leaves a subnet without a path to the core. The derived seeds are reproducible, so the same seed always produces the same image.

### Devices

Each subnet draws a target number of devices from `MinDevices` to `MaxDevices`. The target counts every device of the subnet, including its firewall and its distribution switch. Each subnet also draws a primary cluster type. A cluster is an office (workstations and a printer), a server room (servers and a database), a camera network (cameras and sensors), or a lab (sensors and workstations).

Each subnet holds a two-level hierarchy. About one access switch for every nine devices sits a few steps away from the distribution switch, and each access switch serves a cluster of leaf devices, most of them of the primary type. After the clusters, the generator fills the rest of the subnet with devices of the primary type. Each device links to a nearby device that already has a path to the distribution switch. The fill stops when the subnet holds its target number of devices, or when no more devices fit, so the target is best effort. Each subnet skips a random fraction of its cells during this fill, so some subnets are denser than others.

Every link runs along the lattice axes, and no two links share a cell, so the links never cross. The generator keeps every device at a distance from every other device and from every unrelated link, so the outlines never touch, and `DeviceSpacing` adds to that distance. A device keeps every other device of its kind a whole number of lattice steps, *d*, away, so it claims the hexagon of 3*d*² − 3*d* + 1 cells around itself. A random fill leaves gaps between those hexagons, and the links take up cells, so the generator expects each device to need 1.3 times its hexagon. The way the subnets get their sizes decides what the spacing does:

- If `GrowFromCenter` is true, each subnet claims the cells that its target number of devices of its primary type needs at `DeviceSpacing`. A larger spacing therefore makes the subnet larger, and its devices move farther apart, while their number stays the same. If the canvas has no room for that many cells, the subnet holds fewer devices.
- Otherwise, the canvas fixes the size of each subnet. If a subnet has more room than its devices need, the generator widens the subnet's spacing, one lattice step at a time, for as long as its devices still fit, so that the devices spread out over the whole subnet. If the subnet has less room than its devices need at `DeviceSpacing`, it holds fewer devices.

The distance between the access switches, the reach of the clusters, and the reach of the fill grow with the spacing, so that the hierarchy keeps its shape when the devices lie far apart.

The kind of a device sets its outline and its size:

| Device | Outline | Radius | Chance of infection |
| --- | --- | ---: | ---: |
| Core router | triple | 1.4 | 0.3 |
| Distribution switch | double | 0.9 | 0.35 |
| Firewall | double | 0.65 | 0.15 |
| Router | triple | 0.65 | 0.15 |
| Database | triple | 0.7 | 0.25 |
| Access switch | double | 0.55 | 0.4 |
| Server | single | 0.55 | 0.4 |
| Workstation | single | 0.4 | 0.5 |
| Printer | filled | 0.25 | 0.6 |
| Camera | filled | 0.2 | 0.7 |
| Sensor | filled | 0.15 | 0.7 |

The radius is a fraction of the pitch, and the chance of infection is the chance per step that an infected neighbor infects the device. Printers, cameras, and sensors are too small to show an outline with room inside it, so the generator draws them as filled hexagons. `IoTReduction` replaces that fraction of them with workstations, servers, and the other devices of their cluster.

### Outbreak

The generator infects one workstation in the subnet whose distribution switch lies farthest from the core, so that the virus has the whole network to cross. In each step of the simulation, every infected device infects each of its neighbors with the neighbor's chance of infection, multiplied by `Virulence` and capped at 1.

Instead of flipping a coin for every link in every step, the generator draws, for each link and each direction, the number of steps until the first success, from the geometric distribution. The virus then reaches each device at the device's shortest-path distance from patient zero, measured in those numbers of steps. This method is called first-passage percolation, and it gives the same infection times as the step-by-step simulation would. The generator draws the network and the outbreak from separate random sources, so `Steps` and `Virulence` never change the network. Because the delays do not depend on `Steps`, a larger `Steps` shows the same outbreak later on, and the generator can show any moment of the outbreak without simulating the steps before it.

### Drawing the outbreak

The network appears in `BaseColor`, and the virus appears in `AccentColor`. Each infected device gets an overlay inside its outline, and patient zero is filled.

- **`AgeRings`** sizes each overlay by the age of the infection. A device that the virus infected in the last fifth of the steps gets a small filled dot, and older infections get a single, double, or triple outline that grows with the age. If `AgeRings` is false, every infected device gets the same double outline. Printers, cameras, and sensors are always filled.
- **`FlowLines`** draws each link that carried the virus with one trace if the virus infected fewer than 5 devices through it, two traces for 5 to 19 devices, and three traces for 20 or more. The busiest links then form a trunk that leads back to patient zero. The generator never draws more traces than the devices at both ends of a link can hold. If `FlowLines` is false, each such link keeps its own number of traces.
- **`Packets`** draws a stub of one trace beside each link that is carrying the virus toward a clean device. The stub starts at the infected device and covers the part of the link that the payload has crossed, which is the number of steps since the infection divided by the link's delay. The terminal pad at the tip of the stub marks the payload, and `NodeRadius` sets its size. The generator leaves out a stub that would end too close to a turn or to the device at the far end of the link, because the link would have no room to return to the center of its lane.
- **`Heat`** grades the infections by their age. An infection in the last 15% of the steps is hot: it uses a color between `AccentColor` and white, and its glow is 1.6 times as wide and 1.9 times as strong as the accent glow, up to full opacity. An infection older than half of the steps is cold: it uses a color between `AccentColor` and black, and it does not glow. The other infections use `AccentColor` itself. The packets are always hot, and patient zero is always hot, because it keeps sending out the virus. The front of the outbreak therefore glows, and the part of the network where the outbreak started burns out. If `AccentColor` is a color name instead of a hex color, all three heats use that color, and only the glow differs.

### Labels

The labels are best effort. The renderer places each label beside its device only where the label touches no other device, trace, or label, and it leaves out a label that does not fit.

The address ranges follow the backbone, so every link between the core, a router, and a firewall joins two ranges of which one contains the other. The core holds the whole range, `10.0.0.0/8`. Each subnet that links directly to the core starts a branch of the backbone, and the branches get the ranges `10.1.0.0/16`, `10.2.0.0/16`, and so on, clockwise around the core, starting at the top. Every subnet is one LAN with a `/24` of its own behind its firewall. A router holds a range that contains its subnet's LAN and the ranges of all the subnets behind it. The size of each range is a power of two, and the generator places the larger ranges first, so that every range starts at a multiple of its size. Among the `/24`s, the subnet's own LAN comes first. For example, a router with the range `10.5.2.0/23` joins the firewall of its own LAN, `10.5.2.0/24`, to the firewall of the subnet behind it, `10.5.3.0/24`. The router that starts branch 5 holds all of `10.5.0.0/16`. If branch 5 has only one subnet, it has no router, and its firewall guards `10.5.0.0/24`. Each router in a chain of subnets needs twice the range of the router behind it, so a chain of more than nine subnets does not fit into a `/16`. The generator leaves out the labels of a branch that does not fit into its `/16`, and of every branch after the 255th.

- **`OriginLabel`** is the text of the label beside patient zero, the device where the outbreak started. It is `ORIGIN` by default. If `OriginLabel` is empty or holds only spaces, the generator does not label patient zero. The renderer places the origin label before the other labels, so the origin label wins when it competes with them for the same space.
- **`SubnetLabels`** labels the core with `10.0.0.0/8`, every router with the range that it holds, such as `10.5.0.0/16` or `10.5.4.0/22`, and every firewall with its subnet's own `/24`, such as `10.5.3.0/24`. If a label does not fit, the renderer tries a shorter form, such as `10.5/16`, `10.5.4/22`, or `10.5.3/24`. The renderer places the router labels before the firewall labels, so a router label wins when the two compete for the same space.
- **`HostLabels`** names the switches and the databases after their subnet's own `/24`. In `10.5.4.0/24`, the distribution switch is `SW-5.4`, the access switches are `SW-5.4.1`, `SW-5.4.2`, and so on, and the databases are `DB-5.4.1`, `DB-5.4.2`, and so on. The renderer places the host labels after the subnet labels, so a subnet label wins when the two compete for the same space.

## Options

All dimensions are in inches. The sizes of the devices are fractions of `Pitch`, so changing the pitch scales the whole image.

`Options` embeds the shared option types of [`generators/genopts`](../genopts/genopts.go): `genopts.Canvas`, `genopts.Palette`, `genopts.Lattice`, and `genopts.BackgroundGrid`. You read and assign their fields directly, as in `options.Pitch = 0.2`, but a composite literal must name the embedded type, as in `virus.Options{Lattice: genopts.Lattice{Pitch: 0.2}}`. Start from `DefaultOptions` and change the fields that you need, because a literal leaves every field that it omits at zero.

| Option | Default | Meaning |
| --- | --- | --- |
| `Width`, `Height` | `10`, `8` | Canvas size. |
| `TopWidth`, `BottomWidth` | `0`, `0` | Widths of the top and bottom edges of the design, in inches. A width of 0 uses the full canvas width. The [top-level README](../../README.md#outline) describes the outline. |
| `Orientation` | `"pointy"` | Hexagon orientation, either `"pointy"` or `"flat"`. |
| `BaseColor` | `"#1C71D8"` | Color of the network: the devices and the links that the virus has not used. |
| `AccentColor` | `"#E01B24"` | Color of the virus. If `Heat` is true and the color is a hex color, the generator derives the hot and cold colors from it. |
| `GridColor` | `""` | Color of the background grid. If it is empty, the grid uses `BaseColor`. |
| `Background` | `"none"` | Canvas fill. |
| `BaseGlow` | `false` | Neon glow on the network. |
| `BaseGlowBlurRadius`, `BaseGlowOpacity` | `0.03`, `0.5` | Settings of the base glow. |
| `AccentGlow` | `true` | Neon glow on the virus. |
| `AccentGlowBlurRadius`, `AccentGlowOpacity` | `0.025`, `0.5` | Settings of the accent glow. |
| `Subnets` | `12` | Number of subnets that the generator tries to place. It places fewer if the canvas has no room for more. |
| `GrowFromCenter` | `false` | Grows the subnets outward from the core instead of spreading them over the whole canvas. Each subnet then claims the room that its devices need, so the network leaves empty space around itself. |
| `MinDevices`, `MaxDevices` | `30`, `55` | Range of the number of devices in each subnet, including its firewall and its distribution switch. `MinDevices` must be at least 2. A subnet holds fewer devices if they do not fit into its room. |
| `IoTReduction` | `0.7` | Fraction, from 0 to 1, of the printers, cameras, and sensors that the generator replaces with other devices. Zero keeps all of them, and 1 removes all of them. |
| `DeviceSpacing` | `0.08` | Smallest extra clearance between the outlines of any two devices. With `GrowFromCenter`, a larger value makes the subnets larger and keeps their device counts. Without it, the devices of a subnet spread out to fill the subnet, and a value that is too large for the subnet leaves fewer devices. The generator rounds the clearance up to whole lattice steps. |
| `Steps` | `40` | Number of simulation steps since the virus infected patient zero. |
| `Virulence` | `1` | Factor for every device's chance of infection. |
| `AgeRings` | `true` | Sizes the overlay of each infected device by the age of the infection. |
| `FlowLines` | `true` | Draws the links that carried the virus with more traces where the virus infected more devices through them. |
| `Packets` | `true` | Draws a stub beside each link that is carrying the virus toward a clean device. |
| `Heat` | `true` | Draws recent infections brighter, with a stronger glow, and old infections darker, without glow. |
| `SubnetLabels` | `true` | Labels the core, the routers, and the firewalls with address ranges. |
| `OriginLabel` | `"ORIGIN"` | Text of the label beside patient zero. If it is empty, the generator does not label patient zero. |
| `HostLabels` | `false` | Labels the switches and the databases with host names. |
| `LabelFont` | `"monospace"` | Font family of the labels. |
| `LabelFontSize` | `5` | Size of the label text, in points. |
| `Pitch` | `0.18` | Distance between neighboring lattice positions. |
| `ComponentStrokeWidth` | `0.005` | Outline width of the devices. |
| `ComponentMiddleHexagonScale`, `ComponentInnerHexagonScale` | `0.60`, `0.34` | Sizes of the inner outlines of the devices, relative to the outer radius. |
| `TraceStrokeWidth` | `0.004` | Width of each trace. It must be small enough to fit inside the sensors, the smallest devices. |
| `TraceSpacing` | `0.014` | Distance between the centerlines of parallel traces. |
| `NodeRadius` | `0.018` | Radius of the terminal pads at the tips of the packet stubs, which mark the payloads. |
| `ShowBackgroundGrid` | `false` | Draws the background hexagon grid. |
| `GridStrokeWidth` | `0.003` | Outline width of the background hexagons. |
| `Seed` | `nil` | Seed for reproducible output. If it is nil, `Generate` chooses a new seed. |
