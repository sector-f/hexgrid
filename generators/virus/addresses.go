package virus

import (
	"fmt"
	"math"
	"math/bits"
	"net/netip"
	"slices"
	"strings"

	"github.com/sector-f/hexgrid/internal/gridgeom"
)

const (
	// maxBranches is the number of branches that fit into 10.0.0.0/8 with a
	// /16 each, from 10.1.0.0/16 to 10.255.0.0/16.
	maxBranches = 255
	// lansPerBranch is the number of /24s in the /16 of one branch.
	lansPerBranch = 256
)

// assignAddresses gives every subnet a /24 of its own, its LAN, and it gives
// every router an address range that follows the backbone. The backbone is a
// tree with the core at its root. Each subnet whose gate links directly to
// the core starts a branch, and the branches get the ranges 10.1.0.0/16,
// 10.2.0.0/16, and so on, clockwise around the core, starting at the top.
//
// A subnet with no subnets behind it has no router, so its range is only its
// LAN. The router of a subnet with subnets behind it routes a range that
// holds the subnet's LAN and the ranges of the subnets behind it, so the
// range of every router contains the ranges of everything behind it. The
// size of each range is a power of two. Within a router's range,
// assignAddresses places the larger ranges first, so that every range starts
// at a multiple of its size. The subnet's own LAN comes first among the /24s,
// and the ranges of the same size follow each other clockwise around the
// core. The router that starts a branch routes the branch's whole /16. If a
// branch has only one subnet, that subnet's LAN is the first /24 of the
// branch's /16.
//
// assignAddresses needs the parent of every subnet, which connectFirewalls
// records while it builds the tree. A subnet that no backbone link reaches
// starts a branch of its own. If a branch does not fit into its /16, or if
// there are more than 255 branches, assignAddresses leaves the subnets of
// that branch without addresses.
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
		return compareFloats(n.bearing(n.gate(a)), n.bearing(n.gate(b)))
	}
	slices.SortStableFunc(roots, clockwise)
	for _, c := range children {
		slices.SortStableFunc(c, clockwise)
	}

	// size holds the number of /24s in the range of each subnet, which is
	// the range of its router if it has one. contents lists, for each
	// subnet with a router, what the router's range holds, in the order of
	// the addresses: the subnet itself stands for its own LAN, and each
	// subnet behind it stands for that subnet's range.
	size := make([]int, len(n.subnets))
	contents := make([][]int, len(n.subnets))
	var measure func(s int)
	measure = func(s int) {
		size[s] = 1
		if len(children[s]) == 0 {
			return
		}
		for _, c := range children[s] {
			measure(c)
		}
		contents[s] = append([]int{s}, children[s]...)
		// size[s] still holds 1, the size of the subnet's own LAN.
		slices.SortStableFunc(contents[s], func(a, b int) int { return size[b] - size[a] })
		total := 0
		for _, c := range contents[s] {
			total += size[c]
		}
		// The limit keeps the sizes of very deep trees from overflowing. Any
		// size above lansPerBranch already means that the branch does not fit.
		size[s] = min(nextPowerOfTwo(total), 2*lansPerBranch)
	}

	var place func(s int, block netip.Prefix)
	place = func(s int, block netip.Prefix) {
		start := block.Addr().As4()
		if len(contents[s]) == 0 {
			n.subnets[s].lan = netip.PrefixFrom(block.Addr(), 24)
			return
		}
		n.subnets[s].block = block
		offset := 0
		for _, c := range contents[s] {
			address := netip.AddrFrom4([4]byte{start[0], start[1], start[2] + byte(offset), 0})
			if c == s {
				n.subnets[s].lan = netip.PrefixFrom(address, 24)
				offset++
				continue
			}
			place(c, netip.PrefixFrom(address, 24-bits.TrailingZeros(uint(size[c]))))
			offset += size[c]
		}
	}

	for i, root := range roots {
		measure(root)
		if i+1 > maxBranches || size[root] > lansPerBranch {
			continue
		}
		place(root, netip.PrefixFrom(netip.AddrFrom4([4]byte{10, byte(i + 1), 0, 0}), 16))
	}
}

// nextPowerOfTwo returns the smallest power of two that is at least x, for x
// of at least 1.
func nextPowerOfTwo(x int) int {
	return 1 << bits.Len(uint(x-1))
}

// gate returns the device at the gate of subnet s, which links the subnet to
// the backbone: its router if it has one, and otherwise its firewall.
func (n *network) gate(s int) int {
	if r := n.subnets[s].router; r >= 0 {
		return r
	}
	return n.subnets[s].firewall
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

// behind reports whether subnet s lies behind subnet front on the backbone,
// which means that the range of front's router contains the range of s.
func (n *network) behind(s, front int) bool {
	for s != outside {
		s = n.subnets[s].parent
		if s == front {
			return true
		}
	}
	return false
}

// rangeLabels returns an address range in its long form, such as 10.5.0.0/16
// or 10.5.4.0/22, and in its short form, such as 10.5/16 or 10.5.4/22. The
// short form leaves out the parts of the address that lie entirely outside
// the prefix.
func rangeLabels(p netip.Prefix) (long, short string) {
	octets := p.Addr().As4()
	parts := make([]string, (p.Bits()+7)/8)
	for i := range parts {
		parts[i] = fmt.Sprint(octets[i])
	}
	return p.String(), fmt.Sprintf("%s/%d", strings.Join(parts, "."), p.Bits())
}

// hostPrefix returns the part of the host names of subnet s that names the
// subnet's own /24: the second and third parts of the address, such as 5.4
// for 10.5.4.0/24. hostPrefix reports false if the subnet has no /24.
func (n *network) hostPrefix(s int) (string, bool) {
	lan := n.subnets[s].lan
	if !lan.IsValid() {
		return "", false
	}
	octets := lan.Addr().As4()
	return fmt.Sprintf("%d.%d", octets[1], octets[2]), true
}
