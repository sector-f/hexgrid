package virus

import (
	"math"

	"github.com/sector-f/hexgrid"
)

const sqrt3 = 1.7320508075688772935

// kind identifies the role of a device in the network.
type kind int

const (
	core kind = iota
	firewall
	// router joins a subnet to the subnets behind it. It routes an address
	// range that holds the subnet's own /24 and the ranges of the subnets
	// behind it.
	router
	distribution
	access
	server
	database
	workstation
	printer
	camera
	sensor
)

type kindInfo struct {
	style hexgrid.ComponentStyle
	// scale is the outer radius of the device as a fraction of the pitch.
	scale float64
	// susceptibility is the chance that an infected neighbor infects a device
	// of this kind in one step, before Options.Virulence scales it.
	susceptibility float64
}

// kinds describes every kind of device. Printers, cameras, and sensors are
// too small to show an outline with room inside it, so they are filled.
var kinds = map[kind]kindInfo{
	core:         {hexgrid.ComponentStyleTriple, 1.4, 0.3},
	firewall:     {hexgrid.ComponentStyleDouble, 0.65, 0.15},
	router:       {hexgrid.ComponentStyleTriple, 0.65, 0.15},
	distribution: {hexgrid.ComponentStyleDouble, 0.9, 0.35},
	access:       {hexgrid.ComponentStyleDouble, 0.55, 0.4},
	server:       {hexgrid.ComponentStyleSingle, 0.55, 0.4},
	database:     {hexgrid.ComponentStyleTriple, 0.7, 0.25},
	workstation:  {hexgrid.ComponentStyleSingle, 0.4, 0.5},
	printer:      {hexgrid.ComponentStyleFilled, 0.25, 0.6},
	camera:       {hexgrid.ComponentStyleFilled, 0.2, 0.7},
	sensor:       {hexgrid.ComponentStyleFilled, 0.15, 0.7},
}

// isIoT reports whether devices of kind k are printers, cameras, or sensors,
// which Options.IoTReduction thins out.
func isIoT(k kind) bool {
	return k == printer || k == camera || k == sensor
}

// clusters lists the leaf devices that the generator tries to place around
// one access switch: an office, a server room, a camera network, and a lab.
// The fill pass that follows the clusters draws its devices from the cluster
// that a subnet uses most, so that each subnet has a character of its own.
var clusters = [][]kind{
	{workstation, workstation, workstation, workstation, workstation, printer},
	{database, server, server, server, workstation},
	{camera, camera, camera, camera, camera, camera, sensor, sensor, sensor},
	{sensor, sensor, sensor, sensor, sensor, sensor, workstation, workstation},
}

// lineCapacity returns the largest number of parallel traces, up to three,
// that fit side by side into one side of a device of kind k. It uses the same
// rule as the renderer, which requires the outer edges of the outer traces to
// stay inside the inscribed circle of the device's hexagon.
func lineCapacity(o Options, k kind) int {
	apothem := kinds[k].scale * o.Pitch * sqrt3 / 2
	fits := func(lines int) bool {
		return float64(lines-1)*o.TraceSpacing/2+o.TraceStrokeWidth/2 < apothem
	}
	capacity := 1
	for capacity < 4 && fits(capacity+1) {
		capacity++
	}
	return capacity
}

// minDistance returns the smallest lattice distance at which devices of kinds
// a and b keep the clearance and the extra spacing between their outlines. A
// trace through a cell at lattice distance d from a device passes at least
// d*pitch*sqrt3/2 from the device's center, which is also the smallest
// distance between the centers of two devices that lie d steps apart.
func (n *network) minDistance(a, b kind, spacing float64) int {
	reach := n.outline(a) + n.outline(b) + n.clearance + spacing
	return max(1, int(math.Ceil(reach/(n.o.Pitch*sqrt3/2))))
}

// footprint returns the average number of cells that a device of mix keeps
// free of other devices with the given extra spacing. A device of kind k keeps
// every other device of its kind minDistance(k, k, spacing) = d steps away, so
// it claims the hexagon of cells within d-1 steps of itself, which holds
// 3d^2-3d+1 cells. Options.IoTReduction replaces some printers, cameras, and
// sensors, mostly with workstations, so footprint counts that share of them
// as workstations.
func (n *network) footprint(mix []kind, spacing float64) float64 {
	area := func(k kind) float64 {
		d := float64(n.minDistance(k, k, spacing))
		return 3*d*d - 3*d + 1
	}
	total := 0.0
	for _, k := range mix {
		if isIoT(k) {
			total += (1-n.o.IoTReduction)*area(k) + n.o.IoTReduction*area(workstation)
		} else {
			total += area(k)
		}
	}
	return total / float64(len(mix))
}

// typicalSteps returns the typical lattice distance between two devices of
// mix with the given extra spacing: the distance d whose hexagon of
// 3d^2-3d+1 cells matches the footprint.
func (n *network) typicalSteps(mix []kind, spacing float64) int {
	f := n.footprint(mix, spacing)
	return max(1, int(math.Round((3+math.Sqrt(12*f-3))/6)))
}

// outline returns the outer radius of a device of kind k, in inches.
func (n *network) outline(k kind) float64 {
	return kinds[k].scale * n.o.Pitch
}

// pickKind returns a random kind from mix. If Options.IoTReduction is
// greater than zero, reduceIoT may replace a printer, camera, or sensor.
func (n *network) pickKind(mix []kind) kind {
	k := mix[n.rng.Intn(len(mix))]
	if n.o.IoTReduction == 0 || !isIoT(k) {
		return k
	}
	return n.reduceIoT([]kind{k})[0]
}

// reduceIoT replaces the fraction Options.IoTReduction of the printers,
// cameras, and sensors in recipe with the other kinds of the recipe. If the
// recipe has no other kinds, it uses workstations and some servers instead.
func (n *network) reduceIoT(recipe []kind) []kind {
	if n.o.IoTReduction == 0 {
		return recipe
	}
	var others []kind
	for _, k := range recipe {
		if !isIoT(k) {
			others = append(others, k)
		}
	}
	if len(others) == 0 {
		others = []kind{workstation, workstation, server}
	}
	reduced := make([]kind, len(recipe))
	for i, k := range recipe {
		reduced[i] = k
		if isIoT(k) && n.rng.Float64() < n.o.IoTReduction {
			reduced[i] = others[n.rng.Intn(len(others))]
		}
	}
	return reduced
}
