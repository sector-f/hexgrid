package virus

import (
	"fmt"
	"math"
	"slices"

	"github.com/sector-f/hexgrid/internal/gridgeom"
)

// maxOctet is the largest value of one part of an IPv4 address.
const maxOctet = 255

// assignAddresses gives every subnet an address range that follows the
// backbone. The backbone is a tree with the core at its root. Each subnet
// whose firewall links directly to the core starts a branch, and the branches
// get the ranges 10.1.0.0/16, 10.2.0.0/16, and so on, clockwise around the
// core, starting at the top. Every subnet of a branch is one LAN with a /24
// range inside the branch's /16: the subnet that starts the branch gets
// 10.B.1.0/24, and the subnets behind it get 10.B.2.0/24, 10.B.3.0/24, and so
// on, in breadth-first order from the start of the branch. Subnets at the same
// depth are numbered clockwise around the core.
//
// assignAddresses needs the parent of every subnet, which connectFirewalls
// records while it builds the tree. A subnet that no backbone link reaches
// starts a branch of its own.
func (n *network) assignAddresses() {
	children := make([][]int, len(n.subnets))
	var roots []int
	for s, sub := range n.subnets {
		if sub.parent == outside {
			roots = append(roots, s)
		} else {
			children[sub.parent] = append(children[sub.parent], s)
		}
	}
	clockwise := func(a, b int) int {
		return compareFloats(n.bearing(n.subnets[a].firewall), n.bearing(n.subnets[b].firewall))
	}
	slices.SortStableFunc(roots, clockwise)
	for _, c := range children {
		slices.SortStableFunc(c, clockwise)
	}

	for i, root := range roots {
		queue := []int{root}
		for lan := 1; len(queue) > 0; lan++ {
			s := queue[0]
			queue = queue[1:]
			n.subnets[s].branch, n.subnets[s].lan = i+1, lan
			queue = append(queue, children[s]...)
		}
	}
}

// bearing returns the direction from the center of the canvas to device d,
// in radians clockwise from straight up, from 0 up to 2*pi.
func (n *network) bearing(d int) float64 {
	p := n.devices[d].position
	center := gridgeom.PositionToPoint(p.Q, p.R, n.o.Width, n.o.Height, n.o.Pitch, n.o.Orientation)
	// The y axis of the canvas points down, so straight up is -y.
	angle := math.Atan2(center.X-n.o.Width/2, n.o.Height/2-center.Y)
	if angle < 0 {
		angle += 2 * math.Pi
	}
	return angle
}

func compareFloats(a, b float64) int {
	switch {
	case a < b:
		return -1
	case a > b:
		return 1
	default:
		return 0
	}
}

// addressRange returns the address range of subnet s in its long form, such
// as 10.5.0.0/16 or 10.5.2.0/24, and in its short form, such as 10.5/16 or
// 10.5.2/24. A subnet that starts a branch shows the /16 of the whole branch,
// because its firewall routes every subnet behind it. The other subnets show
// their own /24. addressRange reports false if a part of the address would
// exceed 255.
func (n *network) addressRange(s int) (long, short string, ok bool) {
	sub := n.subnets[s]
	if sub.branch > maxOctet || sub.lan > maxOctet {
		return "", "", false
	}
	if sub.parent == outside {
		return fmt.Sprintf("10.%d.0.0/16", sub.branch), fmt.Sprintf("10.%d/16", sub.branch), true
	}
	return fmt.Sprintf("10.%d.%d.0/24", sub.branch, sub.lan), fmt.Sprintf("10.%d.%d/24", sub.branch, sub.lan), true
}

// hostPrefix returns the part of the host names of subnet s that names the
// subnet: the second and third parts of its /24, such as 5.2 for
// 10.5.2.0/24.
func (n *network) hostPrefix(s int) string {
	return fmt.Sprintf("%d.%d", n.subnets[s].branch, n.subnets[s].lan)
}
