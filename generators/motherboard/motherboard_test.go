package motherboard

import (
	"context"
	"errors"
	"math"
	"math/rand"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/internal/genutil"
	"github.com/sector-f/hexgrid/internal/outlinetest"
)

func TestDefaultOptionsAreValid(t *testing.T) {
	if err := DefaultOptions().Validate(); err != nil {
		t.Fatal(err)
	}
}

func TestValidateRejectsBadOptions(t *testing.T) {
	for _, test := range []struct {
		name   string
		change func(*Options)
		want   string
	}{
		{"flat orientation", func(o *Options) { o.Orientation = "flat" }, "pointy"},
		{"no clusters", func(o *Options) { o.ClusterCount = 0 }, "cluster count"},
		{"too many clusters", func(o *Options) { o.ClusterCount = 100000 }, "room for at most"},
		{"empty clusters", func(o *Options) { o.MinComponentsPerCluster = 0 }, "minimum components"},
		{"huge minimum of components", func(o *Options) {
			o.MinComponentsPerCluster = math.MaxInt
			o.MaxComponentsPerCluster = math.MaxInt
		}, "clusters of at least"},
		{"component range", func(o *Options) { o.MaxComponentsPerCluster = 2 }, "maximum components"},
		{"feed range", func(o *Options) { o.MinPowerSourcesPerCluster = 2 }, "maximum power sources"},
		{"negative contacts", func(o *Options) { o.TopPowerSourceCount = -1 }, "power-source counts"},
		{"too many contacts", func(o *Options) { o.TopPowerSourceCount = 40 }, "top row has room"},
		{"huge contact count", func(o *Options) { o.BottomPowerSourceCount = math.MaxInt }, "bottom row has room"},
		{"contacts too large", func(o *Options) { o.PowerSourceSize, o.ExactTopPowerSources = 1.2, true }, "top row has room"},
		{"too few contacts", func(o *Options) {
			o.TopPowerSourceCount = 2
			o.BottomPowerSourceCount = 2
		}, "clusters need at least"},
		{"too few contacts per cluster", func(o *Options) {
			o.MinPowerSourcesPerCluster = 2
			o.MaxPowerSourcesPerCluster = 2
			o.TopPowerSourceCount = 5
			o.BottomPowerSourceCount = 5
		}, "contacts beside it"},
		{"negative connections", func(o *Options) { o.Connections = -1 }, "connection count"},
		{"negative inter-cluster traces", func(o *Options) { o.InterClusterTraces = -1 }, "inter-cluster"},
		{"no lines", func(o *Options) { o.MaxParallel = 0 }, "parallel"},
		{"zero size", func(o *Options) { o.ComponentMinSize = 0 }, "minimum component size"},
		{"size range", func(o *Options) { o.ComponentMaxSize = 0.3 }, "maximum component size"},
		{"NaN power-source size", func(o *Options) { o.PowerSourceSize = math.NaN() }, "power-source size"},
		{"zero grid scale", func(o *Options) { o.GridScale = 0 }, "grid scale"},
		{"negative hue variation", func(o *Options) { o.ClusterHueVariation = -1 }, "hue variation"},
		{"wide trace", func(o *Options) { o.TraceStrokeWidth = 0.4 }, "trace does not fit"},
		{"large terminal", func(o *Options) { o.NodeRadius = 0.1 }, "accent core"},
		{"negative filler density", func(o *Options) { o.FillerDensity = -0.1 }, "filler density"},
		{"filler density above 1", func(o *Options) { o.FillerDensity = 1.5 }, "filler density"},
		{"no filler lines", func(o *Options) { o.FillerMaxLines = 0 }, "filler lines"},
		{"zero via size", func(o *Options) { o.FillerViaSize = 0 }, "via size"},
		{"via too small", func(o *Options) {
			o.FillerDensity = 0.5
			o.FillerViaSize = 0.0078
		}, "filler via"},
		{"negative filler hue variation", func(o *Options) { o.FillerHueVariation = -1 }, "filler hue"},
	} {
		t.Run(test.name, func(t *testing.T) {
			o := DefaultOptions()
			test.change(&o)
			err := o.Validate()
			if err == nil || !strings.Contains(err.Error(), test.want) {
				t.Fatalf("Validate() = %v, want an error that contains %q", err, test.want)
			}
		})
	}
}

// boardOptionSets are the option sets whose boards the rule tests check.
var boardOptionSets = []struct {
	name   string
	change func(*Options)
}{
	{"default", func(*Options) {}},
	{"inter-cluster traces", func(o *Options) { o.InterClusterTraces = 12 }},
	{"large contacts", func(o *Options) {
		o.PowerSourceSize = 0.832
		o.TopPowerSourceCount = 6
		o.BottomPowerSourceCount = 6
		o.ComponentMinSize = 0.286
		o.ComponentMaxSize = 0.39
		o.InterClusterTraces = 6
	}},
	{"narrow bottom", func(o *Options) {
		o.BottomWidth = 6
		o.BottomPowerSourceCount = 5
		o.MaxPowerSourcesPerCluster = 2
	}},
	{"sparse with filler", func(o *Options) {
		o.ClusterCount = 4
		o.MinComponentsPerCluster = 4
		o.MaxComponentsPerCluster = 8
		o.InterClusterTraces = 4
		o.FillerDensity = 1
	}},
	{"dense with filler", func(o *Options) {
		o.Pitch = 0.32
		o.ComponentMinSize = 0.31875
		o.ComponentMaxSize = 0.425
		o.PowerSourceSize = 1.275
		o.TopPowerSourceCount = 5
		o.BottomPowerSourceCount = 5
		o.FillerDensity = 1
	}},
	{"unpowered clusters", func(o *Options) {
		o.TopPowerSourceCount = 0
		o.BottomPowerSourceCount = 3
		o.MinPowerSourcesPerCluster = 0
	}},
}

// buildWithRetries builds a board as GenerateScene does, with new seeds if a
// seed fails.
func buildWithRetries(t *testing.T, o Options, seed int64) *board {
	t.Helper()
	b, err := genutil.WithSeedAttempts(t.Context(), generationAttempts, seed, func(attemptSeed int64) (*board, error) {
		return build(t.Context(), o, rand.New(rand.NewSource(attemptSeed)))
	})
	if err != nil {
		t.Fatalf("seed %d: %v", seed, err)
	}
	return b
}

// buildBoards builds the boards of every option set for a few seeds.
func buildBoards(t *testing.T, check func(t *testing.T, b *board)) {
	for _, set := range boardOptionSets {
		t.Run(set.name, func(t *testing.T) {
			o := DefaultOptions()
			set.change(&o)
			o, err := normalizeOptions(o)
			if err != nil {
				t.Fatal(err)
			}
			for seed := range int64(3) {
				check(t, buildWithRetries(t, o, seed))
			}
		})
	}
}

func TestTracesDoNotShareCells(t *testing.T) {
	buildBoards(t, func(t *testing.T, b *board) {
		used := map[position]bool{}
		for _, trace := range slices.Concat(b.signal, b.power, b.interCluster, b.filler) {
			cells := traceCells(trace)
			for _, p := range cells[1 : len(cells)-1] {
				if used[p] {
					t.Errorf("two traces pass through %v", p)
				}
				if _, taken := b.radius[p]; taken {
					t.Errorf("a trace passes through the component or contact at %v", p)
				}
				used[p] = true
			}
		}
	})
}

func TestTracesStayInTheirRegions(t *testing.T) {
	buildBoards(t, func(t *testing.T, b *board) {
		check := func(kind string, trace hexgrid.GridTrace, clusters ...int) {
			cells := traceCells(trace)
			for _, p := range cells[1 : len(cells)-1] {
				if owner := b.owner[p]; owner != clusters[0] && owner != clusters[len(clusters)-1] {
					t.Errorf("a %s trace of clusters %v passes through %v in the region of cluster %d", kind, clusters, p, owner)
				}
			}
		}
		for k, trace := range b.signal {
			if !b.signalDetour[k] {
				check("signal", trace, b.signalOwner[k])
			}
		}
		for _, trace := range b.power {
			end := traceCells(trace)
			check("power", trace, b.components[end[len(end)-1]].cluster)
		}
		for _, trace := range b.interCluster {
			end := traceCells(trace)
			first, last := b.components[trace.Start].cluster, b.components[end[len(end)-1]].cluster
			if first == last {
				t.Errorf("an inter-cluster trace joins two components of cluster %d", first)
			}
			check("inter-cluster", trace, first, last)
		}
	})
}

func TestEveryClusterIsConnected(t *testing.T) {
	buildBoards(t, func(t *testing.T, b *board) {
		group := map[position]position{}
		find := func(p position) position {
			for {
				parent, ok := group[p]
				if !ok || parent == p {
					return p
				}
				p = parent
			}
		}
		for _, trace := range b.signal {
			cells := traceCells(trace)
			group[find(cells[0])] = find(cells[len(cells)-1])
		}
		for i, c := range b.clusters {
			for _, p := range c.components {
				if find(p) != find(c.components[0]) {
					t.Errorf("no signal traces join the component at %v to the rest of cluster %d", p, i)
				}
			}
		}
	})
}

// crowdedOptions returns options whose few large cells leave little room for
// the minimum number of components, with the given number of clusters. The
// board holds at most 25 components.
func crowdedOptions(clusters int) Options {
	o := DefaultOptions()
	o.Width, o.Height, o.BottomWidth = 13, 18, 8
	o.Pitch = 1.351
	o.ClusterCount = clusters
	o.MinComponentsPerCluster, o.MaxComponentsPerCluster = 3, 20
	o.TopPowerSourceCount, o.BottomPowerSourceCount = 8, 4
	o.SeparatePowerSources = false
	o.Connections = 14
	o.InterClusterTraces = 8
	o.ComponentMinSize, o.ComponentMaxSize = 0.1865, 0.627
	return o
}

func TestClustersReachTheirMinimumSize(t *testing.T) {
	check := func(t *testing.T, b *board) {
		for i, c := range b.clusters {
			if len(c.components) < b.o.MinComponentsPerCluster || len(c.components) > b.o.MaxComponentsPerCluster {
				t.Errorf("cluster %d has %d components, want %d to %d", i+1, len(c.components), b.o.MinComponentsPerCluster, b.o.MaxComponentsPerCluster)
			}
		}
	}
	buildBoards(t, check)
	finePitch := crowdedOptions(12)
	finePitch.Pitch = 1
	for _, test := range []struct {
		name string
		o    Options
	}{
		{"crowded", crowdedOptions(6)},
		{"side-by-side contacts", finePitch},
	} {
		t.Run(test.name, func(t *testing.T) {
			o, err := normalizeOptions(test.o)
			if err != nil {
				t.Fatal(err)
			}
			for seed := range int64(20) {
				check(t, buildWithRetries(t, o, seed))
			}
		})
	}
}

// TestRebalanceKeepsRegionsWhole checks that rebalance evens out the regions
// without splitting any of them.
func TestRebalanceKeepsRegionsWhole(t *testing.T) {
	// parts returns the number of connected parts of each region.
	parts := func(b *board) []int {
		counts := make([]int, len(b.clusters))
		seen := map[position]bool{}
		for i, c := range b.clusters {
			for _, start := range c.cells {
				if seen[start] {
					continue
				}
				counts[i]++
				seen[start] = true
				for stack := []position{start}; len(stack) > 0; {
					p := stack[len(stack)-1]
					stack = stack[:len(stack)-1]
					for _, d := range directions {
						if next := p.Add(d); b.isCell[next] && b.owner[next] == i && !seen[next] {
							seen[next] = true
							stack = append(stack, next)
						}
					}
				}
			}
		}
		return counts
	}
	smallest := func(b *board) int {
		size := math.MaxInt
		for _, c := range b.clusters {
			size = min(size, len(c.cells))
		}
		return size
	}
	for _, o := range []Options{DefaultOptions(), crowdedOptions(6), crowdedOptions(12)} {
		o, err := normalizeOptions(o)
		if err != nil {
			t.Fatal(err)
		}
		for seed := range int64(10) {
			b, err := newBoard(o, rand.New(rand.NewSource(seed)))
			if err != nil {
				t.Fatal(err)
			}
			if err := b.planClusters(); err != nil {
				t.Fatal(err)
			}
			for i := range b.clusters {
				b.clusters[i].weight = 1
			}
			b.partition()
			partsBefore, smallestBefore := parts(b), smallest(b)
			b.rebalance()
			for i, count := range parts(b) {
				if count > max(1, partsBefore[i]) {
					t.Errorf("%d clusters, seed %d: rebalance split region %d from %d into %d parts", o.ClusterCount, seed, i+1, partsBefore[i], count)
				}
			}
			if after := smallest(b); after < min(smallestBefore, 1) {
				t.Errorf("%d clusters, seed %d: rebalance shrank the smallest region from %d to %d cells", o.ClusterCount, seed, smallestBefore, after)
			}
			cells := 0
			for i, c := range b.clusters {
				cells += len(c.cells)
				for _, p := range c.cells {
					if b.owner[p] != i {
						t.Errorf("the cell %v is listed in region %d but belongs to region %d", p, i+1, b.owner[p]+1)
					}
				}
			}
			if cells != len(b.cells) {
				t.Errorf("%d clusters, seed %d: the regions hold %d of %d cells", o.ClusterCount, seed, cells, len(b.cells))
			}
		}
	}
}

// TestImpossibleMinimumIsAnError checks that Generate does not return a board
// whose clusters are smaller than the minimum. The 12 clusters need 36
// components, and the board holds at most 25.
func TestImpossibleMinimumIsAnError(t *testing.T) {
	o := crowdedOptions(12)
	o.Seed = new(int64(5334468887770388735))
	_, err := Generate(o)
	if err == nil || !strings.Contains(err.Error(), "reduce the cluster count") {
		t.Fatalf("Generate() = %v, want an error that names the cluster count", err)
	}
}

func TestComponentsKeepTheirDistance(t *testing.T) {
	buildBoards(t, func(t *testing.T, b *board) {
		var placed []position
		for p := range b.radius {
			placed = append(placed, p)
		}
		for i, p := range placed {
			for _, q := range placed[i+1:] {
				_, pIsComponent := b.components[p]
				_, qIsComponent := b.components[q]
				if !pIsComponent && !qIsComponent {
					// The contacts of a row keep their own spacing, and the
					// vias keep the spacing that viaFits checks.
					continue
				}
				// Only cluster components keep an empty cell between them.
				if pIsComponent && qIsComponent && p.DistanceTo(q) < minComponentDistance {
					t.Errorf("%v and %v lie %d cells apart", p, q, p.DistanceTo(q))
				}
				if hexagonSeparation(b.point(p), b.point(q)) < (b.radius[p]+b.radius[q])*sqrt3/2 {
					t.Errorf("%v and %v overlap", p, q)
				}
			}
		}
	})
}

func TestClusterColors(t *testing.T) {
	for _, variation := range []float64{0, 30} {
		o := DefaultOptions()
		o.ClusterHueVariation = variation
		o.Seed = new(int64(1))
		scene, err := GenerateScene(t.Context(), o)
		if err != nil {
			t.Fatal(err)
		}
		baseRed, baseGreen, baseBlue, _ := parseHexColor(o.BaseColor)
		baseHue, _, _ := rgbToHSL(baseRed, baseGreen, baseBlue)
		for _, layer := range scene.Layers {
			switch {
			case layer.Name == "contacts":
				if layer.Color != o.BaseColor {
					t.Errorf("contacts color = %s, want the base color %s", layer.Color, o.BaseColor)
				}
			case strings.HasPrefix(layer.Name, "cluster-"):
				red, green, blue, ok := parseHexColor(layer.Color)
				if !ok {
					t.Fatalf("%s color %q is not a hex color", layer.Name, layer.Color)
				}
				hue, _, _ := rgbToHSL(red, green, blue)
				difference := math.Abs(math.Mod(hue-baseHue+540, 360) - 180)
				// Rounding to whole bytes moves the hue slightly.
				if difference > variation+1 {
					t.Errorf("variation %g: %s hue differs from the base hue by %g degrees", variation, layer.Name, difference)
				}
			}
		}
	}
}

func TestRotateHue(t *testing.T) {
	for _, test := range []struct {
		color   string
		degrees float64
		want    string
	}{
		{"#FF0000", 120, "#00FF00"},
		{"#F00", -120, "#0000FF"},
		{"#396CF8", 0, "#396CF8"},
		{"#808080", 90, "#808080"},
		{"steelblue", 30, "steelblue"},
	} {
		if got := rotateHue(test.color, test.degrees); got != test.want {
			t.Errorf("rotateHue(%q, %g) = %q, want %q", test.color, test.degrees, got, test.want)
		}
	}
}

func TestMetadataReproducesSVG(t *testing.T) {
	opts := DefaultOptions()
	opts.BaseGlow = true
	opts.InterClusterTraces = 6
	opts.BottomWidth = 7
	opts.BottomPowerSourceCount = 6

	svg, err := Generate(opts)
	if err != nil {
		t.Fatal(err)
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
		Generator:        "motherboard",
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
	metadata.Generator = "pcb"
	if _, err := OptionsFromMetadata(metadata); err == nil {
		t.Error("OptionsFromMetadata accepted metadata from another generator")
	}
}

func TestGenerateStopsWhenTheContextIsCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	_, err := GenerateContext(ctx, DefaultOptions())
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("GenerateContext() = %v, want an error that wraps context.Canceled", err)
	}
}

func TestDesignStaysInsideTheOutline(t *testing.T) {
	for _, edge := range []string{"top", "bottom"} {
		t.Run(edge, func(t *testing.T) {
			opts := DefaultOptions()
			if edge == "top" {
				opts.TopWidth = 0.6 * opts.Width
				opts.TopPowerSourceCount = 5
			} else {
				opts.BottomWidth = 0.6 * opts.Width
				opts.BottomPowerSourceCount = 5
			}
			opts.Seed = new(int64(1))
			scene, err := GenerateScene(t.Context(), opts)
			if err != nil {
				t.Fatal(err)
			}
			outlinetest.CheckInside(t, scene)
		})
	}
}

func TestHugeCountsStayCheap(t *testing.T) {
	o := DefaultOptions()
	o.MaxParallel = math.MaxInt
	o.MaxComponentsPerCluster = math.MaxInt
	o.Connections = math.MaxInt
	o.InterClusterTraces = math.MaxInt
	o.Seed = new(int64(1))
	if _, err := Generate(o); err != nil {
		t.Fatal(err)
	}
}

func TestFillerConnectsNoComponents(t *testing.T) {
	buildBoards(t, func(t *testing.T, b *board) {
		via := map[position]bool{}
		for _, p := range b.vias {
			via[p] = true
		}
		for _, trace := range b.filler {
			cells := traceCells(trace)
			if !via[cells[0]] || !via[cells[len(cells)-1]] {
				t.Errorf("a filler trace from %v to %v does not end at vias", cells[0], cells[len(cells)-1])
			}
			for _, p := range cells {
				if _, ok := b.components[p]; ok {
					t.Errorf("a filler trace reaches the component at %v", p)
				}
			}
		}
	})
}

func TestFillerDensityKeepsTheSameTraces(t *testing.T) {
	boardWith := func(density float64) *board {
		o := DefaultOptions()
		o.ClusterCount = 4
		o.MaxComponentsPerCluster = 8
		o.FillerDensity = density
		o, err := normalizeOptions(o)
		if err != nil {
			t.Fatal(err)
		}
		b, err := build(t.Context(), o, rand.New(rand.NewSource(1)))
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	none, half, full := boardWith(0), boardWith(0.5), boardWith(1)
	if len(full.filler) == 0 {
		t.Fatal("a density of 1 adds no filler")
	}
	if len(none.filler) != 0 {
		t.Errorf("a density of 0 adds %d filler traces", len(none.filler))
	}
	if want := int(math.Round(0.5 * float64(len(full.filler)))); len(half.filler) != want {
		t.Errorf("a density of 0.5 adds %d filler traces, want %d", len(half.filler), want)
	}
	for k, trace := range half.filler {
		if !reflect.DeepEqual(trace, full.filler[k]) {
			t.Errorf("filler trace %d differs between the densities 0.5 and 1", k)
		}
	}
	if !reflect.DeepEqual(none.signal, full.signal) || !reflect.DeepEqual(none.power, full.power) {
		t.Error("the filler changes the rest of the board")
	}
}

// TestContactsAreCentered checks that the contacts of each row lie at equal
// spacing and are centered on the canvas.
func TestContactsAreCentered(t *testing.T) {
	boards := 0
	for _, canvas := range []struct{ width, height, bottomWidth, pitch, contactSize float64 }{
		{10, 8, 0, 0.5, 0.52},
		{13, 18, 8, 1.25, 0.5048},
		{9.7, 8, 6.3, 0.5, 0.52},
		{12, 8, 0, 0.45, 0.5333},
	} {
		for top := 1; top <= 7; top++ {
			for _, separate := range []bool{true, false} {
				o := DefaultOptions()
				o.Width, o.Height, o.BottomWidth = canvas.width, canvas.height, canvas.bottomWidth
				o.Pitch, o.PowerSourceSize = canvas.pitch, canvas.contactSize
				o.TopPowerSourceCount, o.BottomPowerSourceCount = top, top
				o.SeparatePowerSources = separate
				o.ClusterCount = 1
				o, err := normalizeOptions(o)
				if err != nil {
					continue
				}
				b, err := newBoard(o, rand.New(rand.NewSource(1)))
				if err != nil {
					t.Fatal(err)
				}
				boards++
				step := float64(b.contactStep()) * o.Pitch
				for _, row := range [][]position{b.top, b.bottom} {
					for i := 1; i < len(row); i++ {
						if gap := b.point(row[i]).X - b.point(row[i-1]).X; math.Abs(gap-step) > 1e-9 {
							t.Errorf("%+v with %d contacts: the contacts at %v and %v lie %g inches apart, want %g", canvas, top, row[i-1], row[i], gap, step)
						}
					}
					for i, p := range row {
						mirror := row[len(row)-1-i]
						if sum := b.point(p).X + b.point(mirror).X; math.Abs(sum-o.Width) > 1e-9 {
							t.Errorf("%+v with %d contacts: the contacts at %v and %v are not mirror images", canvas, top, p, mirror)
						}
					}
				}
			}
		}
	}
	if boards < 20 {
		t.Errorf("only %d of the option sets were valid", boards)
	}
}

// TestOptionsFromMetadataConvertsGridRadius checks metadata from before
// GridScale replaced GridRadius, when the sizes were multiples of GridRadius.
func TestOptionsFromMetadataConvertsGridRadius(t *testing.T) {
	options, err := OptionsFromMetadata(hexgrid.GenerationMetadata{
		Generator:        generatorName,
		AlgorithmVersion: AlgorithmVersion,
		// The metadata omits FillerViaSize, whose default was 0.35.
		Options: []byte(`{"Pitch":0.4,"GridRadius":0.2,"ComponentMinSize":0.6,"ComponentMaxSize":0.8,"PowerSourceSize":1.5}`),
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, test := range []struct {
		name      string
		got, want float64
	}{
		{"grid radius", options.GridRadius(options.Pitch), 0.2},
		{"minimum component radius", options.componentMinRadius(), 0.12},
		{"maximum component radius", options.componentMaxRadius(), 0.16},
		{"contact radius", options.powerSourceRadius(), 0.3},
		{"via radius", options.fillerViaRadius(), 0.07},
	} {
		if math.Abs(test.got-test.want) > 1e-12 {
			t.Errorf("%s = %g, want %g", test.name, test.got, test.want)
		}
	}
}
