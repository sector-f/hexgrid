package hive

import (
	"context"
	"errors"
	"math"
	"math/rand"
	"testing"

	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/internal/svgtest"
)

// buildTestHive lays out a hive with the given options and seed.
func buildTestHive(t *testing.T, o Options, seed int64) *hive {
	t.Helper()
	o, err := normalizeOptions(o)
	if err != nil {
		t.Fatal(err)
	}
	h, err := buildHive(t.Context(), o, rand.New(rand.NewSource(seed)))
	if err != nil {
		t.Fatal(err)
	}
	return h
}

// tracePath returns every cell that a trace passes through, including its
// two ends.
func tracePath(trace hexgrid.GridTrace) []hexgrid.GridPosition {
	path := []hexgrid.GridPosition{trace.Start}
	for _, waypoint := range trace.Path {
		from := path[len(path)-1]
		steps := from.DistanceTo(waypoint)
		d := waypoint.Sub(from)
		step := hexgrid.GridPosition{Q: d.Q / steps, R: d.R / steps}
		for range steps {
			path = append(path, path[len(path)-1].Add(step))
		}
	}
	return path
}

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
	opts.Orientation = "flat"
	opts.BaseGlow = true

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
		Generator:        "hive",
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

	metadata.Generator = "vault"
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

func TestGenerateRejectsTooSmallCanvas(t *testing.T) {
	opts := DefaultOptions()
	opts.Width, opts.Height = 0.2, 0.2
	if _, err := Generate(opts); err == nil {
		t.Error("expected an error for a canvas without room for a cluster")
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
		{"zero grout", func(o *Options) { o.Grout = 0 }},
		{"grout as wide as the pitch", func(o *Options) { o.Grout = o.Pitch }},
		{"glow without opacity", func(o *Options) { o.AccentGlow, o.AccentGlowOpacity = true, 0 }},
		{"zero clusters", func(o *Options) { o.ClusterCount = 0 }},
		{"too many clusters", func(o *Options) { o.ClusterCount = 17 }},
		{"more large clusters than clusters", func(o *Options) { o.ClusterCount, o.LargeClusters = 2, 3 }},
		{"inverted cluster sizes", func(o *Options) { o.MinClusterCells, o.MaxClusterCells = 50, 40 }},
		{"inverted large cluster sizes", func(o *Options) { o.MinLargeClusterCells, o.MaxLargeClusterCells = 500, 400 }},
		{"no style weight", func(o *Options) { o.HoneyWeight, o.HalftoneWeight = 0, 0 }},
		{"halftone scale below 0.1", func(o *Options) { o.HalftoneMinScale = 0.05 }},
		{"honey fill above one", func(o *Options) { o.HoneyFill = 1.1 }},
		{"too many fringe rings", func(o *Options) { o.FringeRings = 9 }},
		{"negative infection fraction", func(o *Options) { o.InfectionFraction = -0.1 }},
		{"one ribbon trace", func(o *Options) { o.RibbonTraces = 1 }},
		{"too many ribbon lines", func(o *Options) { o.RibbonLines = 5 }},
		{"ribbon traces too wide", func(o *Options) { o.TraceSpacing = 0.1 }},
		{"loop fill above one", func(o *Options) { o.LoopFill = 1.5 }},
		{"too many loop lines", func(o *Options) { o.LoopLines = 5 }},
		{"loops too wide", func(o *Options) { o.LoopFill, o.LoopLines, o.TraceSpacing = 1, 4, 0.03 }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			opts := DefaultOptions()
			tt.configure(&opts)
			if err := opts.Validate(); err == nil {
				t.Error("Validate() returned nil, want an error")
			}
		})
	}
}

// TestCellRadiusLeavesGrout checks that the outer edges of the outlines of two
// neighboring cells are Grout apart.
func TestCellRadiusLeavesGrout(t *testing.T) {
	o := DefaultOptions()
	outerEdge := cellApothem(o) + o.ComponentStrokeWidth/2
	if gap := o.Pitch - 2*outerEdge; math.Abs(gap-o.Grout) > 1e-12 {
		t.Errorf("gap between neighboring cells = %g, want the grout %g", gap, o.Grout)
	}
}

// TestClustersKeepApart checks that the generator places the requested number
// of clusters, and that no two cells of different clusters are closer than
// clusterGap steps.
func TestClustersKeepApart(t *testing.T) {
	opts := DefaultOptions()
	opts.ClusterCount = 5
	opts.LargeClusters = 1
	h := buildTestHive(t, opts, 3)
	if len(h.clusters) != 5 {
		t.Fatalf("got %d clusters, want 5", len(h.clusters))
	}
	large := len(h.clusters[0].cells)
	if large < opts.MinLargeClusterCells/2 {
		t.Errorf("the large cluster has %d cells, want about %d to %d", large, opts.MinLargeClusterCells, opts.MaxLargeClusterCells)
	}
	for a, ca := range h.clusters {
		for b := a + 1; b < len(h.clusters); b++ {
			for _, p := range ca.cells {
				for _, q := range h.clusters[b].cells {
					if p.DistanceTo(q) < clusterGap {
						t.Fatalf("cells %v and %v of clusters %d and %d are %d steps apart, want at least %d", p, q, a, b, p.DistanceTo(q), clusterGap)
					}
				}
			}
		}
	}
}

// TestStylesShapeTheCells checks the cells of each style: a honey cluster fills
// about HoneyFill of its cells and shrinks its rim, and a halftone cluster
// fills every cell and shrinks the cells far from its center.
func TestStylesShapeTheCells(t *testing.T) {
	for _, s := range []style{styleHoney, styleHalftone} {
		t.Run(s.String(), func(t *testing.T) {
			opts := DefaultOptions()
			opts.ClusterCount, opts.LargeClusters = 1, 1
			opts.HoneyWeight, opts.HalftoneWeight = 0, 0
			if s == styleHoney {
				opts.HoneyWeight = 1
			} else {
				opts.HalftoneWeight = 1
			}
			h := buildTestHive(t, opts, 5)
			c := h.clusters[0]
			filled := 0
			smallest := 1.0
			for _, p := range c.cells {
				component := h.cell[p]
				if component.Style == hexgrid.ComponentStyleFilled {
					filled++
				}
				if h.isRim(p) {
					smallest = min(smallest, component.RadiusScale)
				}
			}
			switch s {
			case styleHoney:
				want := opts.HoneyFill * float64(len(c.cells))
				if math.Abs(float64(filled)-want) > 1 {
					t.Errorf("%d of %d cells are filled, want about %g", filled, len(c.cells), want)
				}
				wantScale := opts.HalftoneMinScale + (1-opts.HalftoneMinScale)/float64(opts.FringeRings+1)
				if math.Abs(smallest-wantScale) > 1e-12 {
					t.Errorf("the smallest rim cell has scale %g, want the fringe's %g", smallest, wantScale)
				}
			case styleHalftone:
				if filled != len(c.cells) {
					t.Errorf("%d of %d cells are filled, want all of them", filled, len(c.cells))
				}
				center := h.center(0)
				if h.cell[center].RadiusScale != 1 {
					t.Errorf("the center cell has scale %g, want 1", h.cell[center].RadiusScale)
				}
				if smallest >= 1 {
					t.Error("no rim cell is smaller than a full cell")
				}
			}
		})
	}
}

// TestRibbonsConnectNeighborsWithoutCrossing checks that every ribbon trace
// runs between rim cells of two neighboring clusters, that only its two ends
// touch a cluster, and that no two traces share a cell.
func TestRibbonsConnectNeighborsWithoutCrossing(t *testing.T) {
	h := buildTestHive(t, DefaultOptions(), 1)
	if len(h.ribbons) == 0 {
		t.Fatal("the hive has no ribbons")
	}
	neighbors := make(map[[2]int]bool)
	for _, pair := range h.neighborPairs() {
		neighbors[pair] = true
	}
	for _, pair := range h.ribbons {
		if !neighbors[pair] {
			t.Errorf("a ribbon connects clusters %v, which are not neighbors", pair)
		}
	}

	seen := make(map[hexgrid.GridPosition]int)
	for i, trace := range h.traces {
		if trace.Lines != DefaultOptions().RibbonLines || !trace.HideTerminal {
			t.Errorf("trace %d has %d lines and HideTerminal %v, want %d lines that end flush", i, trace.Lines, trace.HideTerminal, DefaultOptions().RibbonLines)
		}
		path := tracePath(trace)
		start, end := path[0], path[len(path)-1]
		if !h.isRim(start) || !h.isRim(end) || h.owner[start] == h.owner[end] {
			t.Errorf("trace %d runs from %v to %v, want rim cells of two different clusters", i, start, end)
		}
		for j, p := range path {
			if _, owned := h.owner[p]; owned && j != 0 && j != len(path)-1 {
				t.Errorf("trace %d passes through the cluster cell %v", i, p)
			}
			if other, taken := seen[p]; taken {
				t.Errorf("traces %d and %d share the cell %v", other, i, p)
			}
			seen[p] = i
		}
	}

	visual, err := hexgrid.BuildGeometry(h.scene(""))
	if err != nil {
		t.Fatal(err)
	}
	if len(visual.Layers[0].Traces) == 0 {
		t.Error("the scene draws no traces")
	}
}

func TestTracesOptionRemovesTraces(t *testing.T) {
	opts := DefaultOptions()
	opts.Traces = false
	h := buildTestHive(t, opts, 1)
	if len(h.traces) != 0 || len(h.ribbons) != 0 {
		t.Errorf("the hive has %d traces and %d ribbons, want none", len(h.traces), len(h.ribbons))
	}
	if _, err := hexgrid.Render(h.scene("")); err != nil {
		t.Fatal(err)
	}
}

// TestInfectionUsesTheAccentLayer checks that the accent layer alone draws the
// infected cells, that the base layer keeps them as hidden anchors, and that
// the infection starts where a ribbon enters its cluster.
func TestInfectionUsesTheAccentLayer(t *testing.T) {
	h := buildTestHive(t, DefaultOptions(), 1)
	if len(h.infected) == 0 {
		t.Fatal("no cell is infected")
	}
	scene := h.scene("")
	if len(scene.Layers) != 2 {
		t.Fatalf("got %d layers, want a base layer and an accent layer", len(scene.Layers))
	}
	for _, c := range scene.Layers[1].Components {
		if !h.infected[c.Position] || c.Hidden {
			t.Errorf("the accent layer draws %v, which is not an infected cell", c.Position)
		}
	}
	for _, c := range scene.Layers[0].Components {
		if h.infected[c.Position] != c.Hidden {
			t.Errorf("the base layer has Hidden %v at %v, want it hidden only at infected cells", c.Hidden, c.Position)
		}
	}
	entered := false
	for _, c := range h.clusters {
		for _, p := range c.entries {
			entered = entered || h.infected[p]
		}
	}
	if !entered {
		t.Error("the infection does not start where a ribbon enters a cluster")
	}

	opts := DefaultOptions()
	opts.InfectionFraction = 0
	if scene := buildTestHive(t, opts, 1).scene(""); len(scene.Layers) != 1 {
		t.Errorf("got %d layers with an infection fraction of 0, want only the base layer", len(scene.Layers))
	}
}
