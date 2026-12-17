package virus

import (
	"context"
	"errors"
	"fmt"
	"math"
	"math/rand"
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

func TestAddressesFollowTheBackbone(t *testing.T) {
	behind := 0
	for name, n := range addressingNetworks(t) {
		lans := map[int][]int{}
		for s, sub := range n.subnets {
			lans[sub.branch] = append(lans[sub.branch], sub.lan)
			if sub.parent == outside {
				if sub.lan != 1 {
					t.Errorf("%s: subnet %d starts branch %d but has LAN %d, want 1", name, s, sub.branch, sub.lan)
				}
				continue
			}
			behind++
			parent := n.subnets[sub.parent]
			if sub.branch != parent.branch {
				t.Errorf("%s: subnet %d lies in branch %d behind subnet %d of branch %d", name, s, sub.branch, sub.parent, parent.branch)
			}
			if !slices.ContainsFunc(n.links, func(l link) bool {
				return l.a == parent.firewall && l.b == sub.firewall || l.b == parent.firewall && l.a == sub.firewall
			}) {
				t.Errorf("%s: no backbone link joins subnet %d to its parent %d", name, s, sub.parent)
			}
		}
		for branch := 1; branch <= len(lans); branch++ {
			got := slices.Sorted(slices.Values(lans[branch]))
			for i, lan := range got {
				if lan != i+1 {
					t.Errorf("%s: branch %d numbers its LANs %v, want 1 to %d", name, branch, got, len(got))
					break
				}
			}
		}
	}
	if behind == 0 {
		t.Error("no subnet lies behind another subnet, so the test checks nothing")
	}
}

func TestLinksBetweenSubnetsStayInOneBranch(t *testing.T) {
	for name, n := range addressingNetworks(t) {
		for _, l := range n.links {
			a, b := n.devices[l.a], n.devices[l.b]
			if a.kind != firewall || b.kind != firewall {
				continue
			}
			if branchA, branchB := n.subnets[a.subnet].branch, n.subnets[b.subnet].branch; branchA != branchB {
				t.Errorf("%s: a link joins the firewalls of branches %d and %d", name, branchA, branchB)
			}
		}
	}
}

func TestSubnetLabelsNestInsideTheirParents(t *testing.T) {
	for name, n := range addressingNetworks(t) {
		for s, sub := range n.subnets {
			long, short, ok := n.addressRange(s)
			if !ok {
				t.Fatalf("%s: subnet %d has no address range", name, s)
			}
			if sub.parent == outside {
				if want := fmt.Sprintf("10.%d.0.0/16", sub.branch); long != want {
					t.Errorf("%s: subnet %d starts a branch and is labeled %s, want %s", name, s, long, want)
				}
				continue
			}
			parentLong, _, _ := n.addressRange(sub.parent)
			parentPrefix := strings.TrimSuffix(strings.TrimSuffix(parentLong, "0.0/16"), fmt.Sprintf("%d.0/24", n.subnets[sub.parent].lan))
			if !strings.HasPrefix(long, parentPrefix) || !strings.HasSuffix(long, ".0/24") || !strings.HasSuffix(short, "/24") {
				t.Errorf("%s: subnet %d is labeled %s behind %s", name, s, long, parentLong)
			}
		}
	}
}

func TestAddressRangesStopAt255(t *testing.T) {
	n := &network{subnets: []subnet{{parent: outside, branch: 256, lan: 1}, {parent: 0, branch: 3, lan: 256}, {parent: 0, branch: 3, lan: 255}}}
	for s, want := range []bool{false, false, true} {
		if _, _, ok := n.addressRange(s); ok != want {
			t.Errorf("subnet %d: ok = %v, want %v", s, ok, want)
		}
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
			// The firewalls and the hubs are placed by the partition, before
			// the spacing applies.
			if a.kind == firewall || b.kind == firewall || a.kind == distribution || b.kind == distribution || i == coreDevice {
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
