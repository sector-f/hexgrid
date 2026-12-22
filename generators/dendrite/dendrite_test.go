package dendrite

import (
	"context"
	"errors"
	"fmt"
	"math"
	"math/rand"
	"slices"
	"strings"
	"testing"

	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/internal/latticepath"
	"github.com/sector-f/hexgrid/internal/svgtest"
)

func TestGenerateIsDeterministic(t *testing.T) {
	for _, growth := range []string{GrowthAggregation, GrowthColonization} {
		opts := DefaultOptions()
		opts.Growth = growth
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
			t.Errorf("%s: two generations with the same seed produced different SVGs", growth)
		}
	}
}

func TestMetadataReproducesSVG(t *testing.T) {
	opts := DefaultOptions()
	opts.AccentGlow = true
	opts.Orientation = "flat"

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
		Generator:        "dendrite",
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

	metadata.Generator = "drainage"
	if _, err := OptionsFromMetadata(metadata); err == nil || errors.Is(err, ErrAlgorithmVersionMismatch) {
		t.Errorf("error for a different generator = %v, want a different error", err)
	}
}

func TestGenerateContextStopsWhenCancelled(t *testing.T) {
	for _, growth := range []string{GrowthAggregation, GrowthColonization} {
		ctx, cancel := context.WithCancel(t.Context())
		cancel()
		opts := DefaultOptions()
		opts.Growth = growth
		if _, err := GenerateContext(ctx, opts); !errors.Is(err, context.Canceled) {
			t.Errorf("%s: error = %v, want one that wraps context.Canceled", growth, err)
		}
	}
}

func TestGenerateRejectsTooSmallCanvas(t *testing.T) {
	opts := DefaultOptions()
	opts.Width, opts.Height = 0.3, 0.3
	if _, err := Generate(opts); err == nil {
		t.Error("expected an error for a canvas without two growth cells")
	}
}

func TestGenerateRejectsTreesWithoutBranches(t *testing.T) {
	opts := DefaultOptions()
	opts.BranchThreshold = 1000
	opts.Seed = new(int64(1))
	if _, err := Generate(opts); err == nil {
		t.Error("expected an error for trees whose branches are all shorter than the threshold")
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
		{"unknown growth", func(o *Options) { o.Growth = "crystal" }},
		{"unknown root placement", func(o *Options) { o.RootPlacement = "middle" }},
		{"zero width", func(o *Options) { o.Width = 0 }},
		{"negative pitch", func(o *Options) { o.Pitch = -1 }},
		{"negative grid stroke", func(o *Options) { o.GridStrokeWidth = -0.1 }},
		{"glow without opacity", func(o *Options) { o.AccentGlow, o.AccentGlowOpacity = true, 0 }},
		{"inverted hexagon scales", func(o *Options) { o.ComponentInnerHexagonScale = 0.7 }},
		{"zero roots", func(o *Options) { o.RootCount = 0 }},
		{"too many roots", func(o *Options) { o.RootCount = 13 }},
		{"zero growth step", func(o *Options) { o.GrowthStep = 0 }},
		{"growth step above four", func(o *Options) { o.GrowthStep = 5 }},
		{"zero density", func(o *Options) { o.Density = 0 }},
		{"density above one", func(o *Options) { o.Density = 1.1 }},
		{"tiny stickiness", func(o *Options) { o.Stickiness = 0.001 }},
		{"stickiness above one", func(o *Options) { o.Stickiness = 1.1 }},
		{"reach of one", func(o *Options) { o.Reach = 1 }},
		{"reach above 16", func(o *Options) { o.Reach = 17 }},
		{"zero branch threshold", func(o *Options) { o.BranchThreshold = 0 }},
		{"branch threshold above 1000", func(o *Options) { o.BranchThreshold = 1001 }},
		{"zero maximum lines", func(o *Options) { o.MaxLines = 0 }},
		{"four maximum lines", func(o *Options) { o.MaxLines = 4 }},
		{"negative accent trees", func(o *Options) { o.AccentTrees = -1 }},
		{"too many accent trees", func(o *Options) { o.AccentTrees = 13 }},
		{"bundles too wide", func(o *Options) { o.TraceSpacing = 0.05 }},
		{"large terminal pads", func(o *Options) { o.NodeRadius = 0.05 }},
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

func TestRootsUseTheSelectedPlacement(t *testing.T) {
	for _, placement := range []string{RootPlacementTop, RootPlacementBottom, RootPlacementLeft, RootPlacementRight} {
		o := DefaultOptions()
		o.RootPlacement = placement
		o.RootCount = 4
		l := newLattice(o)
		roots := l.placeRoots(rand.New(rand.NewSource(2)))
		if len(roots) != 4 {
			t.Errorf("%s: placeRoots returned %d roots, want 4", placement, len(roots))
		}
		for _, root := range roots {
			if got := l.nearestEdge(root); got != placement {
				t.Errorf("%s: the root %v is nearest to the %s edge", placement, l.cells[root], got)
			}
		}
	}

	o := DefaultOptions()
	l := newLattice(o)
	roots := l.placeRoots(rand.New(rand.NewSource(3)))
	center := l.points[roots[0]]
	if len(roots) != 1 || math.Abs(center.X-o.Width/2) > o.Pitch || math.Abs(center.Y-o.Height/2) > o.Pitch {
		t.Errorf("a single center root is at %+v, want the canvas center", center)
	}
}

// TestGrowthBuildsTrees checks that both algorithms grow valid trees: every
// cell except a root has a parent that is a neighboring growth cell and that
// joined the tree earlier, and no cell joins twice.
func TestGrowthBuildsTrees(t *testing.T) {
	for _, growth := range []string{GrowthAggregation, GrowthColonization} {
		o := DefaultOptions()
		o.Growth = growth
		o.GrowthStep = 2
		o.RootCount = 3
		o.RootPlacement = RootPlacementScattered
		l := newLattice(o)
		rng := rand.New(rand.NewSource(4))
		tr := newTree(len(l.cells), l.placeRoots(rng))
		grow := map[string]func(context.Context, *lattice, *tree, *rand.Rand) error{
			GrowthAggregation:  aggregate,
			GrowthColonization: colonize,
		}[growth]
		if err := grow(t.Context(), &l, &tr, rng); err != nil {
			t.Fatal(err)
		}

		if len(tr.order) <= len(tr.roots) {
			t.Fatalf("%s: the trees did not grow", growth)
		}
		joined := make(map[int]bool)
		for _, cell := range tr.order {
			if joined[cell] {
				t.Fatalf("%s: the cell %v joined twice", growth, l.cells[cell])
			}
			joined[cell] = true
			parent := tr.parent[cell]
			if parent < 0 {
				if !slices.Contains(tr.roots, cell) {
					t.Errorf("%s: the cell %v has no parent but is not a root", growth, l.cells[cell])
				}
				continue
			}
			if !joined[parent] {
				t.Errorf("%s: the cell %v joined before its parent", growth, l.cells[cell])
			}
			if !slices.Contains(l.neighbors[cell], parent) {
				t.Errorf("%s: the parent of %v is not a neighbor", growth, l.cells[cell])
			}
		}
		if growth == GrowthAggregation {
			if want := int(math.Round(o.Density * float64(len(l.cells)))); len(tr.order) != want {
				t.Errorf("aggregation grew %d cells, want %d", len(tr.order), want)
			}
		}
	}
}

func TestRingCellsAreOnTheRing(t *testing.T) {
	o := DefaultOptions()
	o.GrowthStep = 2
	l := newLattice(o)
	a := aggregation{l: &l}
	center := l.index[hexgrid.GridPosition{Q: 0, R: 0}]
	for radius := 1; radius <= 4; radius++ {
		seen := make(map[int]bool)
		for i := range 6 * radius {
			cell, ok := a.ringCell(center, radius, i)
			if !ok {
				t.Fatalf("ring cell %d of radius %d is off the canvas", i, radius)
			}
			if got := l.distance(center, cell); got != radius {
				t.Errorf("ring cell %d of radius %d is %d cells from the center", i, radius, got)
			}
			seen[cell] = true
		}
		if len(seen) != 6*radius {
			t.Errorf("the ring of radius %d has %d distinct cells, want %d", radius, len(seen), 6*radius)
		}
	}
}

// TestNetwork checks the network of a small hand-built tree on a row of cells,
// where each cell is a neighbor of the cells beside it:
//
//	R - A - B - D
//	        B - E
//	    A - C - F - G
//
// With a branch threshold of 2, the tips D, E, and G are not drawn, so B and F
// become the tips of order 1. A joins B and C, which both have order 1, so it
// has order 2. The main branch runs to F, which is deeper than B.
func TestNetwork(t *testing.T) {
	o := DefaultOptions()
	o.BranchThreshold = 2
	l := lattice{o: o}
	const r, a, b, c, d, e, f, g = 0, 1, 2, 3, 4, 5, 6, 7
	for q := range 8 {
		l.cells = append(l.cells, hexgrid.GridPosition{Q: q})
	}
	tr := newTree(len(l.cells), []int{r})
	for _, link := range [][2]int{{a, r}, {b, a}, {c, a}, {d, b}, {e, b}, {f, c}, {g, f}} {
		tr.add(link[0], link[1])
	}
	n := newNetwork(&l, &tr)

	for cell, want := range map[int]bool{r: true, a: true, b: true, c: true, f: true, d: false, e: false, g: false} {
		if n.kept[cell] != want {
			t.Errorf("kept[%d] = %v, want %v", cell, n.kept[cell], want)
		}
	}
	for cell, want := range map[int]int{r: 2, a: 2, b: 1, c: 1, f: 1} {
		if n.order[cell] != want {
			t.Errorf("order[%d] = %d, want %d", cell, n.order[cell], want)
		}
	}
	if !n.ordersIncreaseAt(a) {
		t.Error("the order should increase at A")
	}

	var reaches []string
	for _, rc := range n.reaches {
		reaches = append(reaches, fmt.Sprintf("%v order %d", rc.cells, rc.order))
	}
	wantReaches := []string{
		fmt.Sprintf("%v order 2", []int{r, a}),
		fmt.Sprintf("%v order 1", []int{a, b}),
		fmt.Sprintf("%v order 1", []int{a, c, f}),
	}
	if !slices.Equal(reaches, wantReaches) {
		t.Errorf("reaches = %q, want %q", reaches, wantReaches)
	}

	for cell, want := range map[int]bool{r: true, a: true, c: true, f: true, b: false, g: false} {
		if n.main[cell] != want {
			t.Errorf("main[%d] = %v, want %v", cell, n.main[cell], want)
		}
	}
}

func TestLineCount(t *testing.T) {
	n := network{maxOrder: 5}
	for order, want := range map[int]int{5: 3, 4: 2, 3: 1, 1: 1} {
		if got := n.lineCount(order, 3); got != want {
			t.Errorf("lineCount(%d, 3) = %d, want %d", order, got, want)
		}
	}
}

// TestDrawingInvariants checks the properties that keep the art legible: every
// trace follows lattice lines, starts at a component of its own layer, and
// ends at a component if it hides its terminal pad. Two traces share a position
// only at a component, and no trace passes through a component.
func TestDrawingInvariants(t *testing.T) {
	configurations := map[string]func(*Options){
		"default":           func(*Options) {},
		"colonization":      func(o *Options) { o.Growth = GrowthColonization },
		"flat":              func(o *Options) { o.Orientation = "flat" },
		"step 2":            func(o *Options) { o.GrowthStep = 2 },
		"step 4":            func(o *Options) { o.GrowthStep, o.Growth = 4, GrowthColonization },
		"threshold 1":       func(o *Options) { o.BranchThreshold = 1 },
		"dense":             func(o *Options) { o.Density, o.Stickiness = 1, 0.05 },
		"long reach":        func(o *Options) { o.Growth, o.Reach, o.Density = GrowthColonization, 16, 0.05 },
		"bottom roots":      func(o *Options) { o.RootPlacement, o.RootCount = RootPlacementBottom, 5 },
		"many roots":        func(o *Options) { o.RootPlacement, o.RootCount, o.AccentTrees = RootPlacementEdge, 12, 12 },
		"scattered roots":   func(o *Options) { o.RootPlacement, o.RootCount = RootPlacementScattered, 6 },
		"center roots":      func(o *Options) { o.RootCount, o.Growth = 4, GrowthColonization },
		"no accent":         func(o *Options) { o.AccentTrees = 0 },
		"single traces":     func(o *Options) { o.MaxLines = 1 },
		"narrow canvas":     func(o *Options) { o.Width, o.Height = 2, 8 },
		"sparse attractors": func(o *Options) { o.Growth, o.Density = GrowthColonization, 0.05 },
	}
	for name, configure := range configurations {
		for seed := range int64(3) {
			t.Run(fmt.Sprintf("%s/seed=%d", name, seed), func(t *testing.T) {
				o := DefaultOptions()
				configure(&o)
				checkDrawingInvariants(t, o, seed)
			})
		}
	}
}

func checkDrawingInvariants(t *testing.T, o Options, seed int64) {
	t.Helper()
	d, err := buildDrawing(t.Context(), o, rand.New(rand.NewSource(seed)))
	if err != nil {
		t.Fatal(err)
	}
	if len(d.Base.traces)+len(d.Accent.traces) == 0 {
		t.Fatal("the drawing has no traces")
	}

	nodes := make(map[hexgrid.GridPosition]bool)
	for _, l := range []layer{d.Base, d.Accent} {
		for _, component := range l.components {
			nodes[component.Position] = true
		}
	}
	used := make(map[hexgrid.GridPosition]bool)
	for _, l := range []layer{d.Base, d.Accent} {
		for i, trace := range l.traces {
			if !l.placed[trace.Start] {
				t.Errorf("trace %d starts at %v, which has no component in its layer", i, trace.Start)
			}
			if trace.Lines < 1 || trace.Lines > o.MaxLines {
				t.Errorf("trace %d has %d lines, want 1 to %d", i, trace.Lines, o.MaxLines)
			}
			path := expandPath(t, trace)
			end := path[len(path)-1]
			if trace.HideTerminal && !l.placed[end] {
				t.Errorf("trace %d hides its terminal at %v, which has no component in its layer", i, end)
			}
			for j, position := range path {
				if j == 0 || (j == len(path)-1 && nodes[position]) {
					continue
				}
				if nodes[position] {
					t.Errorf("trace %d passes through the component at %v", i, position)
				}
				if used[position] {
					t.Errorf("two traces share the position %v", position)
				}
				used[position] = true
			}
		}
	}

	// Every component is drawn by exactly one layer, so that the glows of the
	// two layers never mix on it.
	drawn := make(map[hexgrid.GridPosition]int)
	for _, l := range []layer{d.Base, d.Accent} {
		for _, c := range l.components {
			if !c.Hidden {
				drawn[c.Position]++
			}
		}
	}
	for _, l := range []layer{d.Base, d.Accent} {
		for _, c := range l.components {
			if drawn[c.Position] != 1 {
				t.Errorf("the component at %v is drawn by %d layers, want 1", c.Position, drawn[c.Position])
			}
		}
	}

	if _, err := hexgrid.Render(drawingScene(o, d, "")); err != nil {
		t.Errorf("render: %v", err)
	}
}

// expandPath returns every position that a trace visits.
func expandPath(t *testing.T, trace hexgrid.GridTrace) []hexgrid.GridPosition {
	t.Helper()
	path := []hexgrid.GridPosition{trace.Start}
	for _, waypoint := range trace.Path {
		from := path[len(path)-1]
		distance := from.DistanceTo(waypoint)
		d := waypoint.Sub(from)
		unit := hexgrid.GridPosition{Q: d.Q / max(distance, 1), R: d.R / max(distance, 1)}
		if _, ok := latticepath.DirectionIndex(unit); !ok || unit.Q*distance != d.Q || unit.R*distance != d.R {
			t.Fatalf("segment from %v to %v does not follow a lattice line", from, waypoint)
		}
		for range distance {
			path = append(path, path[len(path)-1].Add(unit))
		}
	}
	return path
}

// TestWideTraces checks that a single trace that is much wider than a quarter
// of the pitch renders if its terminal pads are solid, and that Validate still
// rejects hollow pads on such a trace.
func TestWideTraces(t *testing.T) {
	o := DefaultOptions()
	o.MaxLines = 1
	o.TraceStrokeWidth = 0.54 * o.Pitch
	o.NodeRadius = o.TraceStrokeWidth / 2
	for seed := range int64(10) {
		o.Seed = &seed
		if _, err := Generate(o); err != nil {
			t.Errorf("seed %d: %v", seed, err)
		}
	}

	hollow := o
	hollow.NodeRadius = 0.6 * o.TraceStrokeWidth
	if err := hollow.Validate(); err == nil || !strings.Contains(err.Error(), "node radius plus trace stroke width") {
		t.Errorf("Validate() = %v with hollow pads, want an error about the pads", err)
	}
}
