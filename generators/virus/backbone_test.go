package virus

import (
	"slices"
	"testing"
)

// crowdedOptions returns settings that put many subnets with many devices on a
// coarse lattice. Under such settings, the core's six sides fill up, and the
// links from the gates to their hubs are often too short for a new firewall.
func crowdedOptions(narrowBottom bool) Options {
	o := DefaultOptions()
	o.Width, o.Height = 13, 13
	if narrowBottom {
		o.BottomWidth = 8
	}
	o.Pitch = 0.5
	o.Subnets = 15
	o.MinDevices, o.MaxDevices = 30, 55
	return o
}

// TestBackboneReachesEverySubnet checks settings under which the backbone used
// to leave subnets without a path to the core.
func TestBackboneReachesEverySubnet(t *testing.T) {
	dense := DefaultOptions()
	dense.IoTReduction, dense.DeviceSpacing, dense.Subnets = 0, 0, 20
	for _, config := range []struct {
		name string
		o    Options
	}{
		{"dense", dense},
		{"crowded", crowdedOptions(false)},
		{"crowded with a narrower bottom", crowdedOptions(true)},
	} {
		t.Run(config.name, func(t *testing.T) {
			for seed := range int64(20) {
				n, err := buildConnectedNetwork(t.Context(), config.o, seed)
				if err != nil {
					t.Fatalf("seed %d: %v", seed, err)
				}
				reached := n.reachedFromCore()
				for s, sub := range n.subnets {
					if !reached[sub.hub] {
						t.Errorf("seed %d: no path of links joins subnet %d to the core", seed, s)
					}
				}
			}
		})
	}
}

func TestPatientZeroLiesInASubnetJoinedToTheCore(t *testing.T) {
	n, err := buildConnectedNetwork(t.Context(), crowdedOptions(true), 1)
	if err != nil {
		t.Fatal(err)
	}
	// Cut the backbone links of the subnet that lies farthest from the core,
	// which pickPatientZero would choose otherwise.
	far := 0
	for s := range n.subnets {
		if n.subnets[s].center.DistanceTo(cell{}) > n.subnets[far].center.DistanceTo(cell{}) {
			far = s
		}
	}
	gate := n.gate(far)
	n.links = slices.DeleteFunc(n.links, func(l link) bool {
		if l.a != gate && l.b != gate {
			return false
		}
		other := l.a
		if other == gate {
			other = l.b
		}
		return other != n.subnets[far].hub && n.devices[other].subnet != far
	})
	reached := n.reachedFromCore()
	if reached[n.subnets[far].hub] {
		t.Fatal("cutting the backbone links of the farthest subnet left it joined to the core")
	}

	p := pickPatientZero(n)
	if n.devices[p].subnet == far {
		t.Errorf("patient zero lies in subnet %d, which no path of links joins to the core", far)
	}
	if !reached[p] {
		t.Error("no path of links joins patient zero to the core")
	}
}
