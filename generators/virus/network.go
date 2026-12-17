package virus

import (
	"context"
	"math/rand"
	"slices"

	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/internal/genutil"
	"github.com/sector-f/hexgrid/internal/gridgeom"
)

// cell is a position on the lattice.
type cell = hexgrid.GridPosition

// directions lists the six neighbors of a cell in counterclockwise order, so
// that neighboring entries differ by 60 degrees.
var directions = [6]cell{{Q: 1, R: 0}, {Q: 1, R: -1}, {Q: 0, R: -1}, {Q: -1, R: 0}, {Q: -1, R: 1}, {Q: 0, R: 1}}

// coreDevice is the index of the core router, which sits at the center of the
// canvas.
const coreDevice = 0

const (
	// outside is the region of the cells that belong to no subnet: the gaps
	// between the subnets and the plaza around the core.
	outside = -1
	// anyRegion lets a route pass through any cell that no device or other
	// link uses, inside or outside the subnets.
	anyRegion = -2
)

const (
	// clearanceScale is the smallest clearance between the outlines of two
	// devices, and between a device and an unrelated trace, as a fraction of
	// the pitch.
	clearanceScale = 0.22
	// marginScale is the distance between the edges of the canvas and the
	// outermost cells that the network uses, as a fraction of the pitch.
	marginScale = 1.4
	// fillReach is the largest lattice distance between a device that the
	// last fill pass adds and the device that it links to.
	fillReach = 5
	// fillPasses is the largest number of times that the generator repeats
	// the last fill pass. A later pass can reach cells that lay too far from
	// every linked device during the passes before it.
	fillPasses = 6
)

type device struct {
	position cell
	kind     kind
	// subnet is the index of the device's subnet, or outside for the core.
	subnet int
}

// link connects devices a and b. Its cells run from a to b and include the
// cells of a and b.
type link struct {
	a, b  int
	cells []cell
	lines int
}

// subnet is a region of the canvas that holds one hierarchy of devices. Its
// firewall sits at the edge of the region, nearest to the core, and its
// distribution switch, the hub, sits at the cell farthest from the edge.
type subnet struct {
	center   cell
	radius   int // the edge distance of the center
	firewall int
	hub      int
	// sparseness is the fraction of the cells that the last fill pass skips,
	// so that some subnets are denser than others.
	sparseness float64
}

type network struct {
	o         Options
	rng       *rand.Rand
	clearance float64
	// maxReach is the largest distance that minDistance can return, so that
	// fits needs to look no farther for neighboring devices.
	maxReach int

	cells    []cell // the canvas cells, in a fixed order
	onCanvas map[cell]bool

	devices []device
	links   []link
	subnets []subnet
	degree  []int // the number of links at each device

	deviceAt map[cell]int
	// reserved maps a cell near a large device to the devices that it lies
	// near, because only their own links may pass through it.
	reserved map[cell][]int
	wire     map[cell]bool // cells that a link passes through
	// void holds the cells that no subnet claims, apart from the plaza. Only
	// Options.GrowFromCenter leaves such cells, and no link passes through
	// them, so that they stay empty.
	void     map[cell]bool
	interior map[cell]int // cells inside a subnet, mapped to the subnet
	// subnetCells lists the interior cells of each subnet, in the order of
	// cells.
	subnetCells [][]cell
	// edge maps each interior cell to its distance from the nearest cell
	// outside its subnet.
	edge map[cell]int
}

// buildNetwork divides the canvas into subnets, routes the backbone, and fills
// the subnets with devices.
func buildNetwork(ctx context.Context, o Options, rng *rand.Rand) (*network, error) {
	n := &network{
		o:         o,
		rng:       rng,
		clearance: clearanceScale * o.Pitch,
		onCanvas:  map[cell]bool{},
		deviceAt:  map[cell]int{},
		reserved:  map[cell][]int{},
		wire:      map[cell]bool{},
		void:      map[cell]bool{},
		interior:  map[cell]int{},
	}
	n.maxReach = n.minDistance(core, core)
	for _, c := range gridgeom.Cells(o.Width, o.Height, o.Pitch, o.Orientation, marginScale*o.Pitch) {
		p := cell{Q: c.Q, R: c.R}
		n.cells = append(n.cells, p)
		n.onCanvas[p] = true
	}
	if !n.onCanvas[cell{}] {
		return nil, errCanvasTooSmall
	}
	n.addDevice(cell{}, core, outside)

	n.partition()
	if len(n.subnets) == 0 {
		return nil, errCanvasTooSmall
	}

	// Each firewall links to its hub, and the backbone links the firewalls,
	// before the subnets fill up. The backbone then has room to follow the
	// gaps between the subnets, and no backbone link blocks a firewall's way
	// into its subnet.
	for s := range n.subnets {
		hub := n.addDevice(n.subnets[s].center, distribution, s)
		n.subnets[s].hub = hub
		n.connect(n.subnets[s].firewall, hub, s, 2)
	}
	n.connectFirewalls()
	for s := range n.subnets {
		if err := genutil.CheckContext(ctx); err != nil {
			return nil, err
		}
		n.fillSubnet(s)
	}
	n.dropUnlinked()
	return n, nil
}

// addDevice adds a device. It reserves the cells around the device that lie
// so close that an unrelated trace through them would touch its outline.
func (n *network) addDevice(p cell, k kind, subnet int) int {
	i := len(n.devices)
	n.devices = append(n.devices, device{position: p, kind: k, subnet: subnet})
	n.degree = append(n.degree, 0)
	n.deviceAt[p] = i
	for d := 1; float64(d)*n.o.Pitch*sqrt3/2 < n.outline(k)+n.clearance; d++ {
		for _, q := range ringCells(p, d) {
			n.reserved[q] = append(n.reserved[q], i)
		}
	}
	return i
}

// fits reports whether a device of kind k at p keeps its distance from every
// other device and from every link.
func (n *network) fits(p cell, k kind) bool {
	if _, taken := n.deviceAt[p]; taken || n.wire[p] {
		return false
	}
	for q := -n.maxReach; q <= n.maxReach; q++ {
		for r := -n.maxReach; r <= n.maxReach; r++ {
			other, found := n.deviceAt[p.Add(cell{Q: q, R: r})]
			if found && n.devices[other].position.DistanceTo(p) < n.minDistance(n.devices[other].kind, k) {
				return false
			}
		}
	}
	return true
}

// ringCells returns the cells at distance radius from center, in order
// around the ring.
func ringCells(center cell, radius int) []cell {
	var cells []cell
	for i := range 6 {
		corner := center.Add(scaled(directions[i], radius))
		for k := range radius {
			cells = append(cells, corner.Add(scaled(directions[(i+2)%6], k)))
		}
	}
	return cells
}

func scaled(d cell, k int) cell { return cell{Q: d.Q * k, R: d.R * k} }

// cellsOf returns the interior cells of subnet s in a random order.
func (n *network) cellsOf(s int) []cell {
	cells := slices.Clone(n.subnetCells[s])
	n.rng.Shuffle(len(cells), func(i, j int) { cells[i], cells[j] = cells[j], cells[i] })
	return cells
}

// fillSubnet builds a two-level hierarchy inside subnet s. Access switches
// sit around the hub, and each access switch serves a cluster of leaf
// devices. Repeated fill passes then add devices until no more fit.
func (n *network) fillSubnet(s int) {
	sub := n.subnets[s]
	hub := sub.hub

	var switches []int
	for _, p := range n.cellsOf(s) {
		d := p.DistanceTo(sub.center)
		if len(switches) >= sub.radius/2+1 || d < 3 || n.edge[p] < 2 || !n.fits(p, access) {
			continue
		}
		if slices.ContainsFunc(switches, func(a int) bool { return n.devices[a].position.DistanceTo(p) < 5 }) {
			continue
		}
		a := n.addDevice(p, access, s)
		cells := n.route(hub, a, s)
		if cells != nil && float64(len(cells)-1) <= 1.5*float64(d)+2 {
			n.commit(hub, a, cells, 2)
			switches = append(switches, a)
		}
	}

	primary := clusters[n.rng.Intn(len(clusters))]
	for _, a := range switches {
		recipe := primary
		if n.rng.Float64() < 0.3 {
			recipe = clusters[n.rng.Intn(len(clusters))]
		}
		n.fillCluster(s, a, recipe, 3)
	}
	// The hub serves a few devices of its own.
	n.fillCluster(s, hub, clusters[n.rng.Intn(len(clusters))][:3], 3)

	for range fillPasses {
		placed := 0
		for _, p := range n.cellsOf(s) {
			k := n.pickKind(primary)
			// Skip some cells, so that the small devices do not fill the
			// lattice in regular rows.
			if n.rng.Float64() < sub.sparseness || !n.fits(p, k) {
				continue
			}
			hubs := n.linkedDevicesNear(p, s)
			if len(hubs) == 0 {
				continue
			}
			leaf := n.addDevice(p, k, s)
			if n.linkLeaf(leaf, hubs, s) {
				placed++
			}
		}
		if placed == 0 {
			break
		}
	}
}

// linkedDevicesNear returns the devices of subnet s, other than its firewall,
// that already have a link and lie within fillReach of p.
func (n *network) linkedDevicesNear(p cell, s int) []int {
	var found []int
	for q := -fillReach; q <= fillReach; q++ {
		for r := -fillReach; r <= fillReach; r++ {
			i, ok := n.deviceAt[p.Add(cell{Q: q, R: r})]
			if !ok || n.devices[i].position.DistanceTo(p) > fillReach {
				continue
			}
			if d := n.devices[i]; d.subnet == s && d.kind != firewall && n.degree[i] > 0 {
				found = append(found, i)
			}
		}
	}
	slices.Sort(found)
	return found
}

// fillCluster places the devices of recipe within reach of hub and links each
// one to the nearest device of the cluster that already has a link to hub.
func (n *network) fillCluster(s, hub int, recipe []kind, reach int) {
	hubPosition := n.devices[hub].position
	var cells []cell
	for _, p := range n.cellsOf(s) {
		if p.DistanceTo(hubPosition) <= reach {
			cells = append(cells, p)
		}
	}
	// Place the devices nearest to the hub first, so that the cluster stays
	// compact, but keep the random order among cells at the same distance.
	slices.SortStableFunc(cells, func(a, b cell) int { return a.DistanceTo(hubPosition) - b.DistanceTo(hubPosition) })

	linked := []int{hub}
	for _, k := range n.reduceIoT(recipe) {
		for i, p := range cells {
			if !n.fits(p, k) {
				continue
			}
			leaf := n.addDevice(p, k, s)
			if n.linkLeaf(leaf, linked, s) {
				linked = append(linked, leaf)
			}
			cells = slices.Delete(cells, i, i+1)
			break
		}
	}
}

// linkLeaf links leaf to whichever of the three nearest hubs has the
// shortest route. It rejects a route that detours far around obstacles, and
// it reports whether it linked the leaf.
func (n *network) linkLeaf(leaf int, hubs []int, s int) bool {
	p := n.devices[leaf].position
	var best []cell
	bestHub := -1
	for _, h := range n.nearest(hubs, p)[:min(3, len(hubs))] {
		route := n.route(h, leaf, s)
		direct := float64(n.devices[h].position.DistanceTo(p))
		if route != nil && float64(len(route)-1) <= 1.5*direct+2 && (best == nil || len(route) < len(best)) {
			best, bestHub = route, h
		}
	}
	if best == nil {
		return false
	}
	n.commit(bestHub, leaf, best, 1)
	return true
}

// nearest returns the devices sorted by their distance from p.
func (n *network) nearest(devices []int, p cell) []int {
	sorted := slices.Clone(devices)
	slices.SortStableFunc(sorted, func(a, b int) int {
		return n.devices[a].position.DistanceTo(p) - n.devices[b].position.DistanceTo(p)
	})
	return sorted
}

// connectFirewalls links every firewall to the core with the backbone. It
// links each firewall, from the nearest to the farthest, to the core or to the
// nearest firewall that already has a path to the core. The backbone follows
// the gaps between the subnets, because a link that crosses a subnet cuts off
// the devices on its far side. The first passes accept only direct routes,
// and they repeat while they link another firewall, because a new firewall
// can serve as a hub for the others. The last pass accepts any route, and it
// lets a route cross the subnets if no route through the gaps exists. Last,
// connectFirewalls adds redundant links between nearby firewalls, so that the
// virus can bypass the core.
func (n *network) connectFirewalls() {
	firewalls := make([]int, len(n.subnets))
	for s := range n.subnets {
		firewalls[s] = n.subnets[s].firewall
	}
	slices.SortStableFunc(firewalls, func(a, b int) int {
		return n.devices[a].position.DistanceTo(cell{}) - n.devices[b].position.DistanceTo(cell{})
	})
	connected := []int{coreDevice}
	for _, direct := range []bool{true, true, true, false} {
		for _, f := range firewalls {
			if slices.Contains(connected, f) {
				continue
			}
			for _, hub := range n.nearest(connected, n.devices[f].position) {
				cells := n.routeWith(hub, f, outside, backboneTurnCost)
				if cells == nil && !direct {
					cells = n.routeWith(hub, f, anyRegion, backboneTurnCost)
				}
				distance := n.devices[hub].position.DistanceTo(n.devices[f].position)
				if cells == nil || direct && float64(len(cells)-1) > 1.6*float64(distance)+4 {
					continue
				}
				n.commit(hub, f, cells, 2)
				connected = append(connected, f)
				break
			}
		}
	}

	for i, a := range firewalls {
		for _, b := range firewalls[i+1:] {
			distance := n.devices[a].position.DistanceTo(n.devices[b].position)
			if distance > 24 || n.rng.Float64() > 0.6 {
				continue
			}
			cells := n.routeWith(a, b, outside, backboneTurnCost)
			if cells != nil && float64(len(cells)-1) <= 1.5*float64(distance)+2 {
				n.commit(a, b, cells, 1)
			}
		}
	}
}

// dropUnlinked removes the devices that no link reaches, such as a leaf that
// the router could not connect.
func (n *network) dropUnlinked() {
	index := make([]int, len(n.devices))
	var kept []device
	for i, d := range n.devices {
		index[i] = -1
		if n.degree[i] > 0 || i == coreDevice {
			index[i] = len(kept)
			kept = append(kept, d)
		}
	}
	degree := make([]int, len(kept))
	for i, d := range n.degree {
		if index[i] >= 0 {
			degree[index[i]] = d
		}
	}
	n.devices, n.degree = kept, degree
	for i := range n.links {
		n.links[i].a, n.links[i].b = index[n.links[i].a], index[n.links[i].b]
	}
	for i := range n.subnets {
		n.subnets[i].firewall = index[n.subnets[i].firewall]
		n.subnets[i].hub = index[n.subnets[i].hub]
	}
}

func (n *network) connect(from, to, region, lines int) bool {
	cells := n.route(from, to, region)
	if cells == nil {
		return false
	}
	n.commit(from, to, cells, lines)
	return true
}

func (n *network) commit(from, to int, cells []cell, lines int) {
	for _, p := range cells[1 : len(cells)-1] {
		n.wire[p] = true
	}
	n.links = append(n.links, link{a: from, b: to, cells: cells, lines: lines})
	n.degree[from]++
	n.degree[to]++
}
