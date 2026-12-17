package virus

import (
	"context"
	"errors"
	"fmt"
	"math"
	"math/rand"
	"net/netip"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/internal/svgtest"
)

func TestGenerateIsDeterministic(t *testing.T) {
	opts := DefaultOptions()
	opts.Seed = new(int64(7))
	first, err := Generate(opts)
	if err != nil {
		t.Fatal(err)
	}
	svgtest.CheckWellFormed(t, first)
	second, err := Generate(opts)
	if err != nil {
		t.Fatal(err)
	}
	if first != second {
		t.Error("two generations with the same seed produced different SVGs")
	}
}

func TestMetadataReproducesSVG(t *testing.T) {
	opts := DefaultOptions()
	opts.BaseGlow = true
	opts.Orientation = "flat"
	opts.HostLabels = true

	svg, err := Generate(opts)
	if err != nil {
		t.Fatal(err)
	}
	if opts.Seed != nil {
		t.Fatal("Generate() set the seed of the caller's options")
	}
	metadata, err := hexgrid.ReadGenerationMetadata([]byte(svg))
	if err != nil {
		t.Fatal(err)
	}
	recorded, err := OptionsFromMetadata(metadata)
	if err != nil {
		t.Fatal(err)
	}
	if recorded.Seed == nil || *recorded.Seed != metadata.Seed {
		t.Fatalf("recorded seed = %v, want %d", recorded.Seed, metadata.Seed)
	}
	again, err := Generate(recorded)
	if err != nil {
		t.Fatal(err)
	}
	if again != svg {
		t.Error("the recorded options do not reproduce the SVG")
	}
}

func TestOptionsFromMetadataRejectsMismatches(t *testing.T) {
	metadata := hexgrid.GenerationMetadata{
		Generator:        "virus",
		AlgorithmVersion: AlgorithmVersion + 1,
		Options:          []byte(`{"Width":12}`),
	}
	options, err := OptionsFromMetadata(metadata)
	if !errors.Is(err, ErrAlgorithmVersionMismatch) {
		t.Errorf("error for a newer version = %v, want ErrAlgorithmVersionMismatch", err)
	}
	if options.Width != 12 {
		t.Errorf("width for a newer version = %g, want the decoded value 12", options.Width)
	}

	metadata.Generator = "pulse"
	if _, err := OptionsFromMetadata(metadata); err == nil || errors.Is(err, ErrAlgorithmVersionMismatch) {
		t.Errorf("error for a different generator = %v, want a different error", err)
	}
}

func TestGenerateContextStopsWhenCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := GenerateContext(ctx, DefaultOptions()); !errors.Is(err, context.Canceled) {
		t.Errorf("error = %v, want one that wraps context.Canceled", err)
	}
}

func TestValidateRejectsInvalidOptions(t *testing.T) {
	tests := []struct {
		name      string
		configure func(*Options)
	}{
		{"empty base color", func(o *Options) { o.BaseColor = " " }},
		{"empty accent color", func(o *Options) { o.AccentColor = "" }},
		{"unknown orientation", func(o *Options) { o.Orientation = "round" }},
		{"zero width", func(o *Options) { o.Width = 0 }},
		{"negative pitch", func(o *Options) { o.Pitch = -1 }},
		{"negative grid stroke", func(o *Options) { o.GridStrokeWidth = -0.1 }},
		{"glow without opacity", func(o *Options) { o.AccentGlow, o.AccentGlowOpacity = true, 0 }},
		{"inverted hexagon scales", func(o *Options) { o.ComponentInnerHexagonScale = 0.7 }},
		{"zero subnets", func(o *Options) { o.Subnets = 0 }},
		{"negative IoT reduction", func(o *Options) { o.IoTReduction = -0.1 }},
		{"IoT reduction above 1", func(o *Options) { o.IoTReduction = 1.1 }},
		{"negative device spacing", func(o *Options) { o.DeviceSpacing = -0.01 }},
		{"one device per subnet", func(o *Options) { o.MinDevices = 1 }},
		{"inverted device counts", func(o *Options) { o.MinDevices, o.MaxDevices = 20, 19 }},
		{"infinite device spacing", func(o *Options) { o.DeviceSpacing = math.Inf(1) }},
		{"negative steps", func(o *Options) { o.Steps = -1 }},
		{"zero virulence", func(o *Options) { o.Virulence = 0 }},
		{"zero label font size", func(o *Options) { o.LabelFontSize = 0 }},
		{"trace wider than the smallest device", func(o *Options) { o.TraceStrokeWidth = 0.05 }},
	}
	if err := DefaultOptions().Validate(); err != nil {
		t.Fatalf("default options are invalid: %v", err)
	}
	for _, tt := range tests {
		opts := DefaultOptions()
		tt.configure(&opts)
		if err := opts.Validate(); err == nil {
			t.Errorf("%s: Validate() returned nil", tt.name)
		}
	}
}

func TestTinyCanvasReportsAnError(t *testing.T) {
	opts := DefaultOptions()
	opts.Width, opts.Height = 0.5, 0.5
	if _, err := Generate(opts); !errors.Is(err, errCanvasTooSmall) {
		t.Errorf("error = %v, want errCanvasTooSmall", err)
	}
}

// buildOutbreak builds the network and simulates the outbreak, as
// GenerateScene does for the same seed.
func buildOutbreak(t *testing.T, o Options, seed int64) (*network, outbreak) {
	t.Helper()
	o, err := normalizeOptions(o)
	if err != nil {
		t.Fatal(err)
	}
	n, err := buildNetwork(t.Context(), o, rand.New(rand.NewSource(seed)))
	if err != nil {
		t.Fatal(err)
	}
	return n, simulate(n, o, rand.New(rand.NewSource(seed+1)))
}

func TestEveryDeviceIsReachableFromTheCore(t *testing.T) {
	for _, layout := range []struct {
		orientation    string
		growFromCenter bool
	}{{"pointy", false}, {"flat", false}, {"pointy", true}, {"flat", true}} {
		opts := DefaultOptions()
		opts.Orientation = layout.orientation
		opts.GrowFromCenter = layout.growFromCenter
		opts.Subnets = 6
		orientation := fmt.Sprintf("%s, grow %v", layout.orientation, layout.growFromCenter)
		for seed := range int64(3) {
			n, _ := buildOutbreak(t, opts, seed)
			reached := map[int]bool{coreDevice: true}
			stack := []int{coreDevice}
			for len(stack) > 0 {
				d := stack[len(stack)-1]
				stack = stack[:len(stack)-1]
				for _, l := range n.links {
					for _, pair := range [][2]int{{l.a, l.b}, {l.b, l.a}} {
						if pair[0] == d && !reached[pair[1]] {
							reached[pair[1]] = true
							stack = append(stack, pair[1])
						}
					}
				}
			}
			if len(reached) != len(n.devices) {
				t.Errorf("%s, seed %d: the core reaches %d of %d devices", orientation, seed, len(reached), len(n.devices))
			}
		}
	}
}

func TestGrowFromCenterLeavesTheEdgesEmpty(t *testing.T) {
	opts := DefaultOptions()
	opts.GrowFromCenter = true
	opts.Subnets = 4
	opts.MinDevices, opts.MaxDevices = 15, 25
	for seed := range int64(3) {
		n, _ := buildOutbreak(t, opts, seed)
		farthest := n.cells[0]
		for _, p := range n.cells {
			if p.DistanceTo(cell{}) > farthest.DistanceTo(cell{}) {
				farthest = p
			}
		}
		if !n.void[farthest] {
			t.Errorf("seed %d: four subnets that grow from the center reach the farthest cell %v", seed, farthest)
		}
		for _, d := range n.devices {
			if n.void[d.position] {
				t.Errorf("seed %d: a device lies in the empty cell %v", seed, d.position)
			}
		}
		for _, l := range n.links {
			for _, p := range l.cells {
				if n.void[p] {
					t.Errorf("seed %d: a link passes through the empty cell %v", seed, p)
				}
			}
		}
	}
}

func TestFillCanvasLeavesNoCellEmpty(t *testing.T) {
	n, _ := buildOutbreak(t, DefaultOptions(), 1)
	if len(n.void) != 0 {
		t.Errorf("the default layout leaves %d cells empty, want 0", len(n.void))
	}
}

// addressingNetworks returns networks of both layouts, which have several
// branches and subnets behind other subnets.
func addressingNetworks(t *testing.T) map[string]*network {
	t.Helper()
	networks := map[string]*network{}
	for _, grow := range []bool{false, true} {
		for seed := range int64(3) {
			opts := DefaultOptions()
			opts.GrowFromCenter = grow
			opts.Subnets = 16
			n, _ := buildOutbreak(t, opts, seed)
			networks[fmt.Sprintf("grow %v, seed %d", grow, seed)] = n
		}
	}
	return networks
}

// rangeOf returns the address range of device d: the whole range for the
// core, the range that a router routes, or the /24 that a firewall guards. It
// reports false for every other device.
func rangeOf(n *network, d int) (netip.Prefix, bool) {
	if d == coreDevice {
		return netip.MustParsePrefix("10.0.0.0/8"), true
	}
	for _, sub := range n.subnets {
		switch d {
		case sub.router:
			return sub.block, true
		case sub.firewall:
			return sub.lan, true
		}
	}
	return netip.Prefix{}, false
}

// holds reports whether range outer contains range inner and is larger.
func holds(outer, inner netip.Prefix) bool {
	return outer.Bits() < inner.Bits() && outer.Contains(inner.Addr())
}

func linked(n *network, a, b int) bool {
	return slices.ContainsFunc(n.links, func(l link) bool { return l.a == a && l.b == b || l.a == b && l.b == a })
}

func TestAddressesFollowTheBackbone(t *testing.T) {
	routers := 0
	for name, n := range addressingNetworks(t) {
		for s, sub := range n.subnets {
			if !sub.lan.IsValid() || sub.lan.Bits() != 24 {
				t.Fatalf("%s: subnet %d has the LAN %v, want a /24", name, s, sub.lan)
			}
			hasSubnetsBehind := slices.ContainsFunc(n.subnets, func(c subnet) bool { return c.parent == s })
			if hasSubnetsBehind != (sub.router >= 0) || hasSubnetsBehind != sub.block.IsValid() {
				t.Errorf("%s: subnet %d has router %d with range %v, but subnets behind it: %v", name, s, sub.router, sub.block, hasSubnetsBehind)
				continue
			}
			top := sub.lan
			if sub.router >= 0 {
				routers++
				top = sub.block
				if !holds(sub.block, sub.lan) || !linked(n, sub.router, sub.firewall) {
					t.Errorf("%s: subnet %d has the router %v and the LAN %v", name, s, sub.block, sub.lan)
				}
			}
			if sub.parent == outside {
				want := 24
				if sub.router >= 0 {
					want = 16
				}
				if top.Bits() != want || top.Addr().As4()[2] != 0 || !linked(n, coreDevice, n.gate(s)) {
					t.Errorf("%s: subnet %d starts a branch with %v, want a /%d linked to the core", name, s, top, want)
				}
				continue
			}
			parent := n.subnets[sub.parent]
			if !holds(parent.block, top) || !linked(n, parent.router, n.gate(s)) {
				t.Errorf("%s: subnet %d with %v lies behind the router %v", name, s, top, parent.block)
			}
		}
		// No two LANs overlap, and the range of a router holds only the LANs
		// of its own subnet and of the subnets behind it.
		for a, subA := range n.subnets {
			for b, subB := range n.subnets {
				if a == b {
					continue
				}
				if subA.lan.Overlaps(subB.lan) {
					t.Errorf("%s: subnets %d and %d share addresses: %v and %v", name, a, b, subA.lan, subB.lan)
				}
				if subA.block.IsValid() && !n.behind(b, a) && subA.block.Overlaps(subB.lan) {
					t.Errorf("%s: the router %v of subnet %d holds the LAN %v of subnet %d", name, subA.block, a, subB.lan, b)
				}
			}
		}
	}
	if routers == 0 {
		t.Error("no subnet lies behind another subnet, so the test checks nothing")
	}
}

func TestLinksBetweenSubnetsFollowTheHierarchy(t *testing.T) {
	for name, n := range addressingNetworks(t) {
		for _, l := range n.links {
			a, okA := rangeOf(n, l.a)
			b, okB := rangeOf(n, l.b)
			if okA && okB && !holds(a, b) && !holds(b, a) {
				t.Errorf("%s: a link joins %v and %v, and neither range contains the other", name, a, b)
			}
		}
	}
}

func TestAddressLabels(t *testing.T) {
	for _, want := range []struct{ long, short string }{
		{"10.5.0.0/16", "10.5/16"},
		{"10.5.4.0/22", "10.5.4/22"},
		{"10.5.7.0/24", "10.5.7/24"},
	} {
		long, short := rangeLabels(netip.MustParsePrefix(want.long))
		if long != want.long || short != want.short {
			t.Errorf("rangeLabels(%s) = %q, %q, want %q, %q", want.long, long, short, want.long, want.short)
		}
	}
	n := &network{subnets: []subnet{{lan: netip.MustParsePrefix("10.5.4.0/24")}, {}}}
	if got, ok := n.hostPrefix(0); got != "5.4" || !ok {
		t.Errorf("hostPrefix of 10.5.4.0/24 = %q, %v, want 5.4, true", got, ok)
	}
	if got, ok := n.hostPrefix(1); ok {
		t.Errorf("hostPrefix of a subnet without a LAN = %q, %v, want false", got, ok)
	}
}

func TestBranchesThatDoNotFitHaveNoAddresses(t *testing.T) {
	// The network has two chains of subnets that start at the core. Each
	// router in a chain needs twice the range of the router behind it, so a
	// chain of 9 subnets fills a /16, and a chain of 10 subnets does not fit.
	// All the subnets share one firewall position, so the branches follow
	// the order of the subnets.
	n := &network{o: DefaultOptions(), devices: []device{{position: cell{Q: 1}, kind: firewall}}}
	addChain := func(length int) (first int) {
		first = len(n.subnets)
		for i := range length {
			parent := outside
			if i > 0 {
				parent = len(n.subnets) - 1
			}
			n.subnets = append(n.subnets, subnet{parent: parent, router: -1})
		}
		return first
	}
	tooLong := addChain(10)
	full := addChain(9)
	n.assignAddresses()

	for s := tooLong; s < full; s++ {
		if n.subnets[s].lan.IsValid() || n.subnets[s].block.IsValid() {
			t.Errorf("subnet %d of the chain that does not fit has the ranges %v and %v", s, n.subnets[s].lan, n.subnets[s].block)
		}
	}
	if got, want := n.subnets[full].block, netip.MustParsePrefix("10.2.0.0/16"); got != want {
		t.Errorf("the chain that fills a /16 starts with %v, want %v", got, want)
	}
	if got, want := n.subnets[len(n.subnets)-1].lan, netip.MustParsePrefix("10.2.1.0/24"); got != want {
		t.Errorf("the chain that fills a /16 ends with %v, want %v", got, want)
	}

	// Only 255 branches fit into 10.0.0.0/8 with a /16 each.
	n = &network{o: DefaultOptions(), devices: []device{{position: cell{Q: 1}, kind: firewall}}}
	for range 256 {
		n.subnets = append(n.subnets, subnet{parent: outside, router: -1})
	}
	n.assignAddresses()
	if got, want := n.subnets[254].lan, netip.MustParsePrefix("10.255.0.0/24"); got != want {
		t.Errorf("branch 255 has the LAN %v, want %v", got, want)
	}
	if n.subnets[255].lan.IsValid() {
		t.Errorf("branch 256 has the LAN %v", n.subnets[255].lan)
	}
}

func TestMoreStepsExtendTheSameOutbreak(t *testing.T) {
	_, ob := buildOutbreak(t, DefaultOptions(), 3)
	earlier, later := ob.infected(20), ob.infected(60)
	growth := 0
	for i := range earlier {
		if earlier[i] && !later[i] {
			t.Fatalf("device %d is infected after 20 steps but not after 60", i)
		}
		if later[i] && !earlier[i] {
			growth++
		}
	}
	if growth == 0 {
		t.Error("the outbreak does not grow between 20 and 60 steps, so the test checks nothing")
	}
}

func TestStepsAndVirulenceKeepTheNetwork(t *testing.T) {
	base := DefaultOptions()
	n, _ := buildOutbreak(t, base, 5)
	changed := base
	changed.Steps = 90
	changed.Virulence = 2.5
	m, _ := buildOutbreak(t, changed, 5)
	if len(n.devices) != len(m.devices) || len(n.links) != len(m.links) {
		t.Fatalf("network has %d devices and %d links, and with other steps and virulence %d and %d",
			len(n.devices), len(n.links), len(m.devices), len(m.links))
	}
	for i := range n.devices {
		if n.devices[i] != m.devices[i] {
			t.Fatalf("device %d differs: %+v and %+v", i, n.devices[i], m.devices[i])
		}
	}
}

func TestHigherVirulenceSpreadsFaster(t *testing.T) {
	slow, fast := DefaultOptions(), DefaultOptions()
	fast.Virulence = 2
	_, slowOutbreak := buildOutbreak(t, slow, 4)
	_, fastOutbreak := buildOutbreak(t, fast, 4)
	for i := range slowOutbreak.time {
		if fastOutbreak.time[i] > slowOutbreak.time[i] {
			t.Fatalf("device %d is infected at step %d with virulence 2 but at step %d with virulence 1",
				i, fastOutbreak.time[i], slowOutbreak.time[i])
		}
	}
}

func TestGeometricDelays(t *testing.T) {
	if got := geometric(0.999, 1); got != 1 {
		t.Errorf("delay for a sure infection = %d, want 1", got)
	}
	if got := geometric(0, 0.3); got != 1 {
		t.Errorf("delay for u = 0 = %d, want 1", got)
	}
	if geometric(0.9, 0.1) <= geometric(0.9, 0.5) {
		t.Error("a less likely infection should take longer")
	}
}

func TestIoTReductionRemovesSmallDevices(t *testing.T) {
	count := func(reduction float64) int {
		opts := DefaultOptions()
		opts.IoTReduction = reduction
		n, _ := buildOutbreak(t, opts, 2)
		iot := 0
		for _, d := range n.devices {
			if isIoT(d.kind) {
				iot++
			}
		}
		return iot
	}
	if all := count(0); all == 0 {
		t.Fatal("the network has no printers, cameras, or sensors without a reduction, so the test checks nothing")
	}
	if none := count(1); none != 0 {
		t.Errorf("a reduction of 1 leaves %d printers, cameras, and sensors", none)
	}
}

func TestDeviceSpacingThinsOutSubnetsThatFillTheCanvas(t *testing.T) {
	count := func(spacing float64) int {
		opts := DefaultOptions()
		opts.DeviceSpacing = spacing
		n, _ := buildOutbreak(t, opts, 2)
		return len(n.devices)
	}
	if tight, loose := count(0), count(0.2); loose >= tight {
		t.Errorf("spacing 0.2 places %d devices and spacing 0 places %d, want fewer with more spacing", loose, tight)
	}
}

func TestGrownSubnetsKeepTheirDeviceCount(t *testing.T) {
	grow := func(spacing float64) (devices, cells int) {
		opts := DefaultOptions()
		opts.GrowFromCenter = true
		opts.Subnets = 1
		opts.MinDevices, opts.MaxDevices = 40, 40
		opts.DeviceSpacing = spacing
		n, _ := buildOutbreak(t, opts, 4)
		return n.subnets[0].linked, len(n.subnetCells[0])
	}
	tightDevices, tightCells := grow(0.05)
	looseDevices, looseCells := grow(0.25)
	if tightDevices != 40 || looseDevices != 40 {
		t.Errorf("one subnet holds %d devices at spacing 0.05 and %d at spacing 0.25, want 40 for both", tightDevices, looseDevices)
	}
	if looseCells <= tightCells {
		t.Errorf("one subnet covers %d cells at spacing 0.25 and %d at spacing 0.05, want more with more spacing", looseCells, tightCells)
	}
}

func TestSubnetsHoldAtMostMaxDevices(t *testing.T) {
	for _, grow := range []bool{false, true} {
		opts := DefaultOptions()
		opts.GrowFromCenter = grow
		opts.MinDevices, opts.MaxDevices = 8, 12
		n, _ := buildOutbreak(t, opts, 5)
		count := make([]int, len(n.subnets))
		for _, d := range n.devices {
			if d.subnet != outside {
				count[d.subnet]++
			}
		}
		for s, c := range count {
			if c > opts.MaxDevices {
				t.Errorf("grow %v: subnet %d holds %d devices, want at most %d", grow, s, c, opts.MaxDevices)
			}
		}
	}
}

func TestDevicesKeepTheirDistance(t *testing.T) {
	opts := DefaultOptions()
	opts.IoTReduction = 0
	opts.DeviceSpacing = 0
	n, _ := buildOutbreak(t, opts, 1)
	for i, a := range n.devices {
		for _, b := range n.devices[i+1:] {
			// The gates and the hubs are placed by the partition, before
			// the spacing applies.
			if a.kind == firewall || b.kind == firewall || a.kind == router || b.kind == router || a.kind == distribution || b.kind == distribution || i == coreDevice {
				continue
			}
			if d := a.position.DistanceTo(b.position); d < n.minDistance(a.kind, b.kind, n.o.DeviceSpacing) {
				t.Errorf("devices at %v and %v lie %d steps apart, want at least %d", a.position, b.position, d, n.minDistance(a.kind, b.kind, n.o.DeviceSpacing))
			}
		}
	}
}

func TestLinksNeverShareACell(t *testing.T) {
	n, _ := buildOutbreak(t, DefaultOptions(), 6)
	used := map[cell]bool{}
	for _, l := range n.links {
		for _, p := range l.cells[1 : len(l.cells)-1] {
			if used[p] {
				t.Fatalf("two links pass through %v", p)
			}
			if _, isDevice := n.deviceAt[p]; isDevice {
				t.Fatalf("a link passes through the device at %v", p)
			}
			used[p] = true
		}
	}
}

func TestLineCapacityMatchesTheRenderersFit(t *testing.T) {
	opts := DefaultOptions()
	for k, info := range kinds {
		lines := lineCapacity(opts, k)
		apothem := info.scale * opts.Pitch * sqrt3 / 2
		halfWidth := func(n int) float64 { return float64(n-1)*opts.TraceSpacing/2 + opts.TraceStrokeWidth/2 }
		if halfWidth(lines) >= apothem {
			t.Errorf("kind %d: %d lines do not fit, but lineCapacity returned them", k, lines)
		}
		if lines < 4 && halfWidth(lines+1) < apothem {
			t.Errorf("kind %d: %d lines fit, but lineCapacity returned %d", k, lines+1, lines)
		}
	}
}

// labelTexts returns the texts of the labels in svg.
func labelTexts(svg string) []string {
	var texts []string
	for _, match := range regexp.MustCompile(`<text[^>]*>([^<]*)</text>`).FindAllStringSubmatch(svg, -1) {
		texts = append(texts, match[1])
	}
	return texts
}

func TestLabelTogglesAreIndependent(t *testing.T) {
	generate := func(subnets, hosts bool) []string {
		opts := DefaultOptions()
		opts.Seed = new(int64(2))
		opts.OriginLabel = ""
		opts.SubnetLabels, opts.HostLabels = subnets, hosts
		svg, err := Generate(opts)
		if err != nil {
			t.Fatal(err)
		}
		return labelTexts(svg)
	}
	isAddress := func(text string) bool { return strings.HasPrefix(text, "10.") }
	isHost := func(text string) bool { return strings.HasPrefix(text, "SW-") || strings.HasPrefix(text, "DB-") }

	if texts := generate(false, false); len(texts) != 0 {
		t.Errorf("labels without either toggle: %q", texts)
	}
	subnets := generate(true, false)
	if len(subnets) == 0 || !slices.ContainsFunc(subnets, isAddress) || slices.ContainsFunc(subnets, isHost) {
		t.Errorf("labels with only subnet labels: %q", subnets)
	}
	hosts := generate(false, true)
	if len(hosts) == 0 || !slices.ContainsFunc(hosts, isHost) || slices.ContainsFunc(hosts, isAddress) {
		t.Errorf("labels with only host labels: %q", hosts)
	}
}

func TestOriginLabelMarksPatientZero(t *testing.T) {
	opts := DefaultOptions()
	opts.Seed = new(int64(2))
	opts.SubnetLabels = false
	n, err := buildNetwork(t.Context(), opts, rand.New(rand.NewSource(*opts.Seed)))
	if err != nil {
		t.Fatal(err)
	}
	ob := simulate(n, opts, rand.New(rand.NewSource(*opts.Seed+1)))
	d := draw(n, opts, ob)
	if len(d.network.Labels) != 1 {
		t.Fatalf("got %d labels, want only the origin label", len(d.network.Labels))
	}
	got := d.network.Labels[0]
	if got.Component != n.devices[ob.patientZero].position || len(got.Candidates) != 1 || got.Candidates[0].Text != "ORIGIN" {
		t.Errorf("origin label = %+v, want ORIGIN at patient zero, %v", got, n.devices[ob.patientZero].position)
	}

	for _, text := range []string{"", "  "} {
		opts.OriginLabel = text
		if labels := draw(n, opts, ob).network.Labels; len(labels) != 0 {
			t.Errorf("origin label %q: got labels %+v, want none", text, labels)
		}
	}
}

func TestLabelFontSelectsTheFontFamily(t *testing.T) {
	opts := DefaultOptions()
	opts.Seed = new(int64(2))
	opts.LabelFont = " DejaVu Sans Mono "
	scene, err := GenerateScene(t.Context(), opts)
	if err != nil {
		t.Fatal(err)
	}
	if got := scene.Options.LabelFontFamily; got != "DejaVu Sans Mono" {
		t.Errorf("label font family = %q, want the trimmed family DejaVu Sans Mono", got)
	}

	for _, font := range []string{"", "  "} {
		opts.LabelFont = font
		o, err := normalizeOptions(opts)
		if err != nil {
			t.Fatal(err)
		}
		if o.LabelFont != "monospace" {
			t.Errorf("label font %q normalizes to %q, want monospace", font, o.LabelFont)
		}
	}
}

func TestSubnetLabelsShowOnlyAddresses(t *testing.T) {
	opts := DefaultOptions()
	opts.Seed = new(int64(2))
	opts.OriginLabel = ""
	svg, err := Generate(opts)
	if err != nil {
		t.Fatal(err)
	}
	for _, text := range labelTexts(svg) {
		if !strings.HasPrefix(text, "10.") {
			t.Errorf("subnet label %q is not an address range", text)
		}
	}
}

func TestHeatColors(t *testing.T) {
	hot, warm, cold := heatColors("#E01B24")
	if warm != "#E01B24" {
		t.Errorf("warm color = %s, want the accent color", warm)
	}
	if hot != "#E95F66" || cold != "#650C10" {
		t.Errorf("hot and cold colors = %s and %s, want #E95F66 and #650C10", hot, cold)
	}
	if hot, _, _ := heatColors("#f00"); hot != "#FF4D4D" {
		t.Errorf("hot color of #f00 = %s, want #FF4D4D", hot)
	}
	for _, accent := range []string{"crimson", "#12345", "#gg0000"} {
		if hot, warm, cold := heatColors(accent); hot != accent || warm != accent || cold != accent {
			t.Errorf("heat colors of %q = %s, %s, %s, want the color itself", accent, hot, warm, cold)
		}
	}
}

func TestWithoutHeatEveryInfectionIsWarm(t *testing.T) {
	opts := DefaultOptions()
	opts.Heat = false
	opts.Seed = new(int64(3))
	scene, err := GenerateScene(t.Context(), opts)
	if err != nil {
		t.Fatal(err)
	}
	for _, layer := range scene.Layers {
		if strings.HasPrefix(layer.Name, "hot-") || strings.HasPrefix(layer.Name, "cold-") {
			t.Errorf("the scene has the layer %q without heat", layer.Name)
		}
	}
}

func TestFeaturesRenderInEveryCombination(t *testing.T) {
	for mask := range 16 {
		opts := DefaultOptions()
		opts.AgeRings = mask&1 != 0
		opts.FlowLines = mask&2 != 0
		opts.Packets = mask&4 != 0
		opts.Heat = mask&8 != 0
		opts.Seed = new(int64(mask))
		if _, err := Generate(opts); err != nil {
			t.Errorf("features %04b: %v", mask, err)
		}
	}
}
