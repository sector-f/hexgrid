package virus

import (
	"math"
	"math/rand"
	"slices"
)

// never is the infection time of a device that the virus never reaches.
const never = math.MaxInt

// outbreak records when the virus reaches each device of a network, and the
// link that it crosses to get there.
type outbreak struct {
	patientZero int
	time        []int
	// parent is the index of the link that infected each device, or -1 for
	// patient zero and for the devices that the virus never reaches.
	parent []int
	// delay holds the number of steps that the virus needs to cross each
	// link. delay[l][0] is the delay from a to b, and delay[l][1] is the
	// delay from b to a.
	delay [][2]int
}

// simulate runs the outbreak. In each step, every infected device infects
// each neighbor with a chance that depends on the neighbor's kind. Instead of
// flipping a coin for every link in every step, simulate draws, for each
// link and direction, the number of steps until the first success, from the
// geometric distribution. The virus then reaches each device at its
// shortest-path distance from patient zero, which Dijkstra's algorithm finds.
// This is first-passage percolation, and it gives the same infection times as
// the step-by-step simulation would. Because the delays do not depend on the
// number of steps, a larger Options.Steps shows the same outbreak later on.
func simulate(n *network, o Options, rng *rand.Rand) outbreak {
	ob := outbreak{
		patientZero: pickPatientZero(n),
		time:        make([]int, len(n.devices)),
		parent:      make([]int, len(n.devices)),
		delay:       make([][2]int, len(n.links)),
	}
	for l, link := range n.links {
		ob.delay[l][0] = geometric(rng.Float64(), o.Virulence*kinds[n.devices[link.b].kind].susceptibility)
		ob.delay[l][1] = geometric(rng.Float64(), o.Virulence*kinds[n.devices[link.a].kind].susceptibility)
	}
	links := make([][]int, len(n.devices))
	for l, link := range n.links {
		links[link.a] = append(links[link.a], l)
		links[link.b] = append(links[link.b], l)
	}
	for i := range ob.time {
		ob.time[i] = never
		ob.parent[i] = -1
	}

	type arrival struct{ device, link int }
	var q queue[arrival]
	q.push(0, arrival{ob.patientZero, -1})
	for q.Len() > 0 {
		t, a := q.pop()
		if ob.time[a.device] != never {
			continue
		}
		ob.time[a.device], ob.parent[a.device] = int(t), a.link
		for _, l := range links[a.device] {
			next, direction := n.links[l].b, 0
			if next == a.device {
				next, direction = n.links[l].a, 1
			}
			if ob.time[next] == never {
				q.push(t+float64(ob.delay[l][direction]), arrival{next, l})
			}
		}
	}
	return ob
}

// geometric returns the number of steps until the first success of a trial
// that succeeds with chance p in each step, given a uniform random number u
// in [0, 1). A chance of 1 or more always succeeds in the first step.
func geometric(u, p float64) int {
	if p >= 1 {
		return 1
	}
	return 1 + int(math.Log(1-u)/math.Log(1-p))
}

// pickPatientZero returns a workstation in the subnet whose hub lies farthest
// from the core, so that the virus has the whole network to cross. It
// considers only the subnets whose hubs a path of links joins to the core,
// because the virus could not leave any other subnet, unless no subnet is
// joined to the core. If the chosen subnet has no workstation, it returns
// another leaf device of the subnet, or failing that, any leaf device of the
// network, or the core.
func pickPatientZero(n *network) int {
	reached := n.reachedFromCore()
	candidates := make([]int, 0, len(n.subnets))
	for s, sub := range n.subnets {
		if reached[sub.hub] {
			candidates = append(candidates, s)
		}
	}
	if len(candidates) == 0 {
		for s := range n.subnets {
			candidates = append(candidates, s)
		}
	}
	far := candidates[0]
	for _, s := range candidates {
		if n.subnets[s].center.DistanceTo(cell{}) > n.subnets[far].center.DistanceTo(cell{}) {
			far = s
		}
	}
	isLeaf := func(d device) bool {
		return d.subnet != outside && d.kind != firewall && d.kind != distribution && d.kind != access
	}
	fallback := -1
	for i, d := range n.devices {
		if d.subnet != far || !isLeaf(d) {
			continue
		}
		if d.kind == workstation {
			return i
		}
		if fallback < 0 {
			fallback = i
		}
	}
	if fallback >= 0 {
		return fallback
	}
	for i, d := range n.devices {
		if isLeaf(d) {
			return i
		}
	}
	return coreDevice
}

// infected reports which devices the virus has reached after the given
// number of steps.
func (ob outbreak) infected(steps int) []bool {
	result := make([]bool, len(ob.time))
	for i, t := range ob.time {
		result[i] = t <= steps
	}
	return result
}

// child returns the device that the virus infected across link l, or -1 if
// the virus has not crossed l.
func (ob outbreak) child(n *network, l int, infected []bool) int {
	for _, d := range []int{n.links[l].a, n.links[l].b} {
		if infected[d] && ob.parent[d] == l {
			return d
		}
	}
	return -1
}

// spreadThrough returns, for each infected device, the number of devices that
// the virus has infected through it, including the device itself.
func (ob outbreak) spreadThrough(n *network, infected []bool) []int {
	count := make([]int, len(infected))
	var order []int
	for i := range infected {
		if infected[i] {
			order = append(order, i)
			count[i] = 1
		}
	}
	// The devices that the virus reached last pass their counts up first.
	slices.SortStableFunc(order, func(a, b int) int { return ob.time[b] - ob.time[a] })
	for _, d := range order {
		if l := ob.parent[d]; l >= 0 {
			from := n.links[l].a
			if from == d {
				from = n.links[l].b
			}
			count[from] += count[d]
		}
	}
	return count
}
