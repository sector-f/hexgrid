package virus

import (
	"context"
	"math/rand"
	"net/netip"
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
// distribution switch, the hub, sits at the cell farthest from the edge. If
// other subnets lie behind the subnet, a router takes the firewall's place at
// the edge, and the firewall moves inward, between the router and the hub.
// If the link from the edge to the hub has no room for the firewall, the
// router stays the subnet's firewall as well, so router and firewall are the
// same device.
type subnet struct {
	center   cell
	radius   int // the edge distance of the center
	firewall int
	hub      int
	// router is the device that joins the subnet to the subnets behind it,
	// or -1 if no subnet lies behind it.
	router int
	// sparseness is the fraction of the cells that the last fill pass skips,
	// so that some subnets are denser than others.
	sparseness float64
	// target is the number of devices that the subnet tries to hold, and
	// linked is the number of its devices that have a link so far.
	target, linked int
	// mix is the subnet's primary cluster. Most of its access switches serve
	// a cluster of that kind, and the last fill pass draws its devices from
	// it, so that each subnet has a character of its own.
	mix []kind
	// parent is the subnet whose router the backbone links this subnet to,
	// or outside if the subnet links to the core or to nothing.
	parent int
	// lan is the subnet's own /24, which its firewall guards. block is the
	// range of the subnet's router, which holds lan and the ranges of the
	// subnets behind it. assignAddresses assigns both. Each is the zero
	// Prefix if the subnet has no such range.
	lan, block netip.Prefix
	// spacing is the extra clearance between the devices of the subnet. It
	// is at least Options.DeviceSpacing, and it is larger if the subnet has
	// more room than its devices need.
	spacing float64
}

type network struct {
	o         Options
	rng       *rand.Rand
	clearance float64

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
// the subnets with devices. It returns a *genutil.RetryableError that wraps
// errIsolatedSubnet if no path of links joins some subnet to the core, because
// another seed may avoid that.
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
	for _, c := range gridgeom.Cells(o.Width, o.Height, o.Pitch, o.Orientation, marginScale*o.Pitch, o.Outline()) {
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
	reached := n.reachedFromCore()
	for _, sub := range n.subnets {
		if !reached[sub.hub] {
			return nil, &genutil.RetryableError{Err: errIsolatedSubnet}
		}
	}
	return n, nil
}

// addDevice adds a device. It reserves the cells around the device that lie
// so close that an unrelated trace through them would touch its outline.
func (n *network) addDevice(p cell, k kind, subnet int) int {
	i := len(n.devices)
	n.devices = append(n.devices, device{position: p, kind: k, subnet: subnet})
	n.degree = append(n.degree, 0)
	n.deviceAt[p] = i
	for d := 1; d <= n.guardRadius(k); d++ {
		for _, q := range ringCells(p, d) {
			n.reserved[q] = append(n.reserved[q], i)
		}
	}
	return i
}

// guardRadius returns the largest lattice distance from a device of kind k at
// which an unrelated trace would touch the device's outline.
func (n *network) guardRadius(k kind) int {
	d := 0
	for float64(d+1)*n.o.Pitch*sqrt3/2 < n.outline(k)+n.clearance {
		d++
	}
	return d
}

// fits reports whether a device of kind k at p keeps the extra spacing from
// every other device, and whether p is free of links.
func (n *network) fits(p cell, k kind, spacing float64) bool {
	if _, taken := n.deviceAt[p]; taken || n.wire[p] {
		return false
	}
	return n.spacedFromDevices(p, k, spacing)
}

// spacedFromDevices reports whether a device of kind k at p keeps the extra
// spacing from every other device.
func (n *network) spacedFromDevices(p cell, k kind, spacing float64) bool {
	// No two devices need to lie farther apart than two cores.
	reach := n.minDistance(core, core, spacing)
	for q := -reach; q <= reach; q++ {
		for r := -reach; r <= reach; r++ {
			other, found := n.deviceAt[p.Add(cell{Q: q, R: r})]
			if found && n.devices[other].position.DistanceTo(p) < n.minDistance(n.devices[other].kind, k, spacing) {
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
// sit around the hub, about one for every nine devices, and each access
// switch serves a cluster of leaf devices. Repeated fill passes then add
// devices until the subnet holds its target number of devices or until no
// more fit. The distances between the access switches, the reach of the
// clusters, and the reach of the fill passes grow with the subnet's spacing,
// so that the hierarchy keeps its shape when the devices lie far apart.
func (n *network) fillSubnet(s int) {
	sub := n.subnets[s]
	hub := sub.hub
	steps := n.typicalSteps(sub.mix, sub.spacing)
	full := func() bool { return n.subnets[s].linked >= sub.target }

	var switches []int
	wanted := max(1, (sub.target+2)/9)
	for _, p := range n.cellsOf(s) {
		if full() || len(switches) >= wanted {
			break
		}
		d := p.DistanceTo(sub.center)
		if d < max(3, steps+1) || n.edge[p] < 2 || !n.fits(p, access, sub.spacing) {
			continue
		}
		if slices.ContainsFunc(switches, func(a int) bool { return n.devices[a].position.DistanceTo(p) < max(5, 2*steps+1) }) {
			continue
		}
		a := n.addDevice(p, access, s)
		cells := n.route(hub, a, s)
		if cells != nil && float64(len(cells)-1) <= 1.5*float64(d)+2 {
			n.commit(hub, a, cells, 2)
			switches = append(switches, a)
		}
	}

	primary := sub.mix
	for _, a := range switches {
		recipe := primary
		if n.rng.Float64() < 0.3 {
			recipe = clusters[n.rng.Intn(len(clusters))]
		}
		n.fillCluster(s, a, recipe, max(3, 2*steps-1))
	}
	// The hub serves a few devices of its own.
	n.fillCluster(s, hub, clusters[n.rng.Intn(len(clusters))][:3], max(3, 2*steps-1))

	reach := max(fillReach, 2*steps+1)
	for range fillPasses {
		placed := 0
		for _, p := range n.cellsOf(s) {
			if full() {
				return
			}
			k := n.pickKind(primary)
			// Skip some cells, so that the small devices do not fill the
			// lattice in regular rows.
			if n.rng.Float64() < sub.sparseness || !n.fits(p, k, sub.spacing) {
				continue
			}
			hubs := n.linkedDevicesNear(p, s, reach)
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
// that already have a link and lie within reach of p.
func (n *network) linkedDevicesNear(p cell, s, reach int) []int {
	var found []int
	for q := -reach; q <= reach; q++ {
		for r := -reach; r <= reach; r++ {
			i, ok := n.deviceAt[p.Add(cell{Q: q, R: r})]
			if !ok || n.devices[i].position.DistanceTo(p) > reach {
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
// one to the nearest device of the cluster that already has a link to hub. It
// stops when the subnet holds its target number of devices.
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
		if n.subnets[s].linked >= n.subnets[s].target {
			return
		}
		for i, p := range cells {
			if !n.fits(p, k, n.subnets[s].spacing) {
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

// connectFirewalls links every subnet to the core with the backbone. It
// links the gate of each subnet, from the nearest to the farthest, to the
// core or to the nearest gate that already has a path to the core. The gate
// of a subnet is the device at its edge nearest to the core. It starts as the
// subnet's firewall, and it becomes the subnet's router when the first other
// subnet links to it, which addRouter arranges. The backbone follows the gaps
// between the subnets, because a link that crosses a subnet cuts off the
// devices on its far side. The first passes accept only direct routes, and
// they repeat while they link another subnet, because a new gate can serve as
// a hub for the others. The next pass accepts any route, and it lets a route
// cross the subnets if no route through the gaps exists.
//
// A gate can still be left without a link: the core has only six sides, and
// a gate can become a router only if the link from the gate to its hub has
// room for a new firewall. The last pass therefore lets a gate become a
// router that also guards its subnet, as combineRouter describes, so that the
// backbone reaches every subnet that any route reaches. The tree of these
// links decides the address ranges, which assignAddresses assigns next. Last,
// connectFirewalls adds redundant links between some nearby gates, so that
// the virus can take more than one path through a branch. It links a gate
// only to the router of a subnet in front of the gate's subnet, so the range
// of the router always contains the range of the other end of the link.
func (n *network) connectFirewalls() {
	gates := make([]int, len(n.subnets))
	subnetAt := map[int]int{coreDevice: outside}
	for s := range n.subnets {
		gates[s] = n.subnets[s].firewall
		subnetAt[gates[s]] = s
	}
	slices.SortStableFunc(gates, func(a, b int) int {
		return n.devices[a].position.DistanceTo(cell{}) - n.devices[b].position.DistanceTo(cell{})
	})
	connected := []int{coreDevice}
	// linkGates makes one pass over the gates that are not connected yet,
	// and it reports whether it connected any. If direct is true, it accepts
	// only direct routes through the gaps. If combine is true, it lets a gate
	// become a router that also guards its subnet.
	linkGates := func(direct, combine bool) bool {
		linked := false
		for _, g := range gates {
			if slices.Contains(connected, g) {
				continue
			}
			for _, hub := range n.nearest(connected, n.devices[g].position) {
				cells := n.routeWith(hub, g, outside, backboneTurnCost)
				if cells == nil && !direct {
					cells = n.routeWith(hub, g, anyRegion, backboneTurnCost)
				}
				distance := n.devices[hub].position.DistanceTo(n.devices[g].position)
				if cells == nil || direct && float64(len(cells)-1) > 1.6*float64(distance)+4 {
					continue
				}
				if s := subnetAt[hub]; s != outside && n.subnets[s].router < 0 && !n.addRouter(s, cells) {
					if !combine {
						continue
					}
					n.combineRouter(s)
				}
				n.commit(hub, g, cells, 2)
				n.subnets[subnetAt[g]].parent = subnetAt[hub]
				connected = append(connected, g)
				linked = true
				break
			}
		}
		return linked
	}
	for range 3 {
		linkGates(true, false)
	}
	linkGates(false, false)
	// A gate that this pass connects can serve as a hub for a gate that the
	// pass has already passed over, so the pass repeats until it connects no
	// more gates.
	for linkGates(false, true) {
	}
	n.assignAddresses()

	for i, a := range gates {
		for _, b := range gates[i+1:] {
			sa, sb := subnetAt[a], subnetAt[b]
			if !n.behind(sa, sb) && !n.behind(sb, sa) {
				continue
			}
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

// addRouter turns the firewall at the gate of subnet s into the subnet's
// router, so that other subnets can link to the subnet. It adds a new
// firewall on the link from the router to the hub, at the first cell that
// keeps Options.DeviceSpacing from every device and that no other link
// passes too close to. The new firewall splits that link in two. addRouter
// also rejects a cell that lies too close to the cells of route, the backbone
// link that the caller is about to add. addRouter reports false, and it
// changes nothing, if no cell of the link qualifies.
func (n *network) addRouter(s int, route []cell) bool {
	gate, hub := n.subnets[s].firewall, n.subnets[s].hub
	l := slices.IndexFunc(n.links, func(l link) bool { return l.a == gate && l.b == hub })
	if l < 0 {
		return false
	}
	cells := n.links[l].cells
	guard := n.guardRadius(firewall)
	// tooClose reports whether a link other than the one from the router to
	// the hub passes within the guard radius of p.
	tooClose := func(p cell) bool {
		if slices.ContainsFunc(route, func(q cell) bool { return q.DistanceTo(p) <= guard }) {
			return true
		}
		for d := 1; d <= guard; d++ {
			for _, q := range ringCells(p, d) {
				if n.wire[q] && !slices.Contains(cells, q) {
					return true
				}
			}
		}
		return false
	}
	// The gate becomes a router before the search, so that the search
	// measures the distance to the gate with the router's outline.
	n.devices[gate].kind = router
	for i := 1; i < len(cells)-1; i++ {
		p := cells[i]
		if !n.spacedFromDevices(p, firewall, n.o.DeviceSpacing) || tooClose(p) {
			continue
		}
		// The router no longer counts as a device of the subnet, and the
		// new firewall takes its place.
		n.devices[gate].subnet = outside
		n.subnets[s].linked--
		delete(n.wire, p)
		f := n.addDevice(p, firewall, s)
		n.commit(gate, f, cells[:i+1], 2)
		n.links[l].a, n.links[l].cells = f, cells[i:]
		n.degree[gate]--
		n.degree[f]++
		n.subnets[s].firewall, n.subnets[s].router = f, gate
		return true
	}
	n.devices[gate].kind = firewall
	return false
}

// combineRouter turns the firewall at the gate of subnet s into the subnet's
// router, so that other subnets can link to the subnet, without the new
// firewall that addRouter adds. The router keeps guarding the subnet, so it
// is the subnet's firewall as well. Like every router, it no longer counts as
// a device of the subnet. connectFirewalls calls combineRouter only if
// addRouter finds no room for a new firewall on the link from the gate to the
// hub.
func (n *network) combineRouter(s int) {
	gate := n.subnets[s].firewall
	n.devices[gate].kind = router
	n.devices[gate].subnet = outside
	n.subnets[s].linked--
	n.subnets[s].router = gate
}

// reachedFromCore reports, for each device, whether a path of links joins it
// to the core.
func (n *network) reachedFromCore() []bool {
	neighbors := make([][]int, len(n.devices))
	for _, l := range n.links {
		neighbors[l.a] = append(neighbors[l.a], l.b)
		neighbors[l.b] = append(neighbors[l.b], l.a)
	}
	reached := make([]bool, len(n.devices))
	reached[coreDevice] = true
	queue := []int{coreDevice}
	for len(queue) > 0 {
		d := queue[0]
		queue = queue[1:]
		for _, next := range neighbors[d] {
			if !reached[next] {
				reached[next] = true
				queue = append(queue, next)
			}
		}
	}
	return reached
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
		if n.subnets[i].router >= 0 {
			n.subnets[i].router = index[n.subnets[i].router]
		}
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
	for _, d := range []int{from, to} {
		if s := n.devices[d].subnet; n.degree[d] == 0 && s != outside {
			n.subnets[s].linked++
		}
		n.degree[d]++
	}
}
