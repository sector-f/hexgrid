package motherboard

import (
	"context"
	"errors"
	"math"
	"math/rand"
	"slices"
	"strings"
	"testing"

	"github.com/sector-f/hexgrid"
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
		{"component range", func(o *Options) { o.MaxComponentsPerCluster = 2 }, "maximum components"},
		{"feed range", func(o *Options) { o.MinPowerSourcesPerCluster = 2 }, "maximum power sources"},
		{"negative contacts", func(o *Options) { o.TopPowerSourceCount = -1 }, "power-source counts"},
		{"too many contacts", func(o *Options) { o.TopPowerSourceCount = 40 }, "top row has room"},
		{"huge contact count", func(o *Options) { o.BottomPowerSourceCount = math.MaxInt }, "bottom row has room"},
		{"contacts too large", func(o *Options) { o.PowerSourceRadius = 0.6 }, "top row has room"},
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
		{"zero radius", func(o *Options) { o.ComponentMinRadius = 0 }, "minimum component radius"},
		{"radius range", func(o *Options) { o.ComponentMaxRadius = 0.1 }, "maximum component radius"},
		{"NaN power-source radius", func(o *Options) { o.PowerSourceRadius = math.NaN() }, "power-source radius"},
		{"negative hue variation", func(o *Options) { o.ClusterHueVariation = -1 }, "hue variation"},
		{"wide trace", func(o *Options) { o.TraceStrokeWidth = 0.4 }, "trace does not fit"},
		{"large terminal", func(o *Options) { o.NodeRadius = 0.1 }, "accent core"},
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
		o.PowerSourceRadius = 0.42
		o.TopPowerSourceCount = 6
		o.BottomPowerSourceCount = 6
		o.ComponentMinRadius = 0.14
		o.ComponentMaxRadius = 0.2
		o.InterClusterTraces = 6
	}},
	{"narrow bottom", func(o *Options) {
		o.BottomWidth = 6
		o.BottomPowerSourceCount = 5
		o.MaxPowerSourcesPerCluster = 2
	}},
	{"unpowered clusters", func(o *Options) {
		o.TopPowerSourceCount = 0
		o.BottomPowerSourceCount = 3
		o.MinPowerSourcesPerCluster = 0
	}},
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
				b, err := build(t.Context(), o, rand.New(rand.NewSource(seed)))
				if err != nil {
					t.Fatalf("seed %d: %v", seed, err)
				}
				check(t, b)
			}
		})
	}
}

// traceCells returns every cell that trace passes through, including its
// start and its end.
func traceCells(trace hexgrid.GridTrace) []position {
	cells := []position{trace.Start}
	at := trace.Start
	for _, waypoint := range trace.Path {
		steps := at.DistanceTo(waypoint)
		delta := waypoint.Sub(at)
		step := position{Q: delta.Q / steps, R: delta.R / steps}
		for range steps {
			at = at.Add(step)
			cells = append(cells, at)
		}
	}
	return cells
}

func TestTracesDoNotShareCells(t *testing.T) {
	buildBoards(t, func(t *testing.T, b *board) {
		used := map[position]bool{}
		for _, trace := range slices.Concat(b.signal, b.power, b.interCluster) {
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
			check("signal", trace, b.signalOwner[k])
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

func TestEveryComponentHasATrace(t *testing.T) {
	buildBoards(t, func(t *testing.T, b *board) {
		reached := map[position]bool{}
		for _, trace := range slices.Concat(b.signal, b.power) {
			cells := traceCells(trace)
			reached[cells[0]] = true
			reached[cells[len(cells)-1]] = true
		}
		for _, c := range b.clusters {
			if len(c.components) < 2 {
				continue
			}
			for _, p := range c.components {
				if !reached[p] {
					t.Errorf("no trace reaches the component at %v", p)
				}
			}
		}
	})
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
					// The contacts of a row keep their own spacing.
					continue
				}
				if p.DistanceTo(q) < minComponentDistance {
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
