package drainage

import (
	"context"
	"errors"
	"fmt"
	"math/rand"
	"slices"
	"testing"

	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/internal/latticepath"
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
		Generator:        "drainage",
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

	metadata.Generator = "truchet"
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
	opts.Width, opts.Height = 0.3, 0.3
	if _, err := Generate(opts); err == nil {
		t.Error("expected an error for a canvas without two drainage cells")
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
		{"unknown outlet edge", func(o *Options) { o.OutletEdge = "middle" }},
		{"zero width", func(o *Options) { o.Width = 0 }},
		{"negative pitch", func(o *Options) { o.Pitch = -1 }},
		{"negative grid stroke", func(o *Options) { o.GridStrokeWidth = -0.1 }},
		{"glow without opacity", func(o *Options) { o.AccentGlow, o.AccentGlowOpacity = true, 0 }},
		{"inverted hexagon scales", func(o *Options) { o.ComponentInnerHexagonScale = 0.7 }},
		{"zero outlets", func(o *Options) { o.OutletCount = 0 }},
		{"too many outlets", func(o *Options) { o.OutletCount = 13 }},
		{"zero channel step", func(o *Options) { o.ChannelStep = 0 }},
		{"channel step above four", func(o *Options) { o.ChannelStep = 5 }},
		{"zero channel threshold", func(o *Options) { o.ChannelThreshold = 0 }},
		{"channel threshold above 1000", func(o *Options) { o.ChannelThreshold = 1001 }},
		{"negative roughness", func(o *Options) { o.Roughness = -0.1 }},
		{"roughness above one", func(o *Options) { o.Roughness = 1.1 }},
		{"zero maximum lines", func(o *Options) { o.MaxLines = 0 }},
		{"four maximum lines", func(o *Options) { o.MaxLines = 4 }},
		{"negative accent rivers", func(o *Options) { o.AccentRivers = -1 }},
		{"too many accent rivers", func(o *Options) { o.AccentRivers = 13 }},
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

func TestEveryCellDrainsToAnOutlet(t *testing.T) {
	o := DefaultOptions()
	tr := newTerrain(o, rand.New(rand.NewSource(1)))
	outlets := make(map[hexgrid.GridPosition]bool)
	total := 0
	for _, outlet := range tr.outlets {
		outlets[outlet] = true
		total += tr.flow[outlet]
	}
	if len(outlets) != o.OutletCount {
		t.Fatalf("the terrain has %d distinct outlets, want %d", len(outlets), o.OutletCount)
	}
	if total != len(tr.cells) {
		t.Errorf("the outlets drain %d cells, want all %d", total, len(tr.cells))
	}
	for _, cell := range tr.cells {
		current := cell
		for steps := 0; !outlets[current]; steps++ {
			next, ok := tr.downstream[current]
			if !ok || steps > len(tr.cells) {
				t.Fatalf("the cell %v does not drain to an outlet", cell)
			}
			if current.DistanceTo(next) != o.ChannelStep {
				t.Fatalf("the cell %v drains into %v, which is not a neighboring drainage cell", current, next)
			}
			current = next
		}
	}
}

func TestOutletsUseTheSelectedEdge(t *testing.T) {
	for _, edge := range []string{OutletEdgeTop, OutletEdgeBottom, OutletEdgeLeft, OutletEdgeRight} {
		o := DefaultOptions()
		o.OutletEdge = edge
		o.OutletCount = 4
		tr := newTerrain(o, rand.New(rand.NewSource(2)))
		if len(tr.outlets) != 4 {
			t.Errorf("%s: the terrain has %d outlets, want 4", edge, len(tr.outlets))
		}
		for _, outlet := range tr.outlets {
			if got := tr.nearestEdge(outlet); got != edge {
				t.Errorf("%s: the outlet %v is nearest to the %s edge", edge, outlet, got)
			}
		}
	}
}

// TestStrahlerOrders checks the network of a small hand-built terrain:
//
//	O <- A <- B <- D
//	          B <- E
//	     A <- C <- F
//
// D, E, and F are sources of order 1. B joins two channels of order 1, so it
// has order 2. A joins B (order 2) and C (order 1), so it keeps order 2.
func TestStrahlerOrders(t *testing.T) {
	cell := func(q int) hexgrid.GridPosition { return hexgrid.GridPosition{Q: q} }
	o, a, b, c, d, e, f := cell(0), cell(1), cell(2), cell(3), cell(4), cell(5), cell(6)
	tr := terrain{
		o:          Options{ChannelThreshold: 1, AccentRivers: 1},
		outlets:    []hexgrid.GridPosition{o},
		order:      []hexgrid.GridPosition{o, a, b, c, d, e, f},
		downstream: map[hexgrid.GridPosition]hexgrid.GridPosition{a: o, b: a, c: a, d: b, e: b, f: c},
		upstream:   map[hexgrid.GridPosition][]hexgrid.GridPosition{o: {a}, a: {b, c}, b: {d, e}, c: {f}},
		flow:       make(map[hexgrid.GridPosition]int),
	}
	tr.accumulateFlow()
	n := newNetwork(tr)

	wantOrders := map[hexgrid.GridPosition]int{o: 2, a: 2, b: 2, c: 1, d: 1, e: 1, f: 1}
	for position, want := range wantOrders {
		if got := n.order[position]; got != want {
			t.Errorf("order of %v = %d, want %d", position, got, want)
		}
	}
	if n.maxOrder != 2 {
		t.Errorf("maximum order = %d, want 2", n.maxOrder)
	}

	var reaches []string
	for _, r := range n.reaches {
		reaches = append(reaches, fmt.Sprintf("%v order %d", r.cells, r.order))
	}
	wantReaches := []string{
		fmt.Sprintf("%v order 2", []hexgrid.GridPosition{o, a}),
		fmt.Sprintf("%v order 2", []hexgrid.GridPosition{a, b}),
		fmt.Sprintf("%v order 1", []hexgrid.GridPosition{b, d}),
		fmt.Sprintf("%v order 1", []hexgrid.GridPosition{b, e}),
		fmt.Sprintf("%v order 1", []hexgrid.GridPosition{a, c, f}),
	}
	if !slices.Equal(reaches, wantReaches) {
		t.Errorf("reaches = %q, want %q", reaches, wantReaches)
	}

	// The main stem follows B, which carries more flow than C, and then D,
	// which comes first among the equal tributaries of B.
	for _, position := range []hexgrid.GridPosition{o, a, b, d} {
		if !n.mainStem[position] {
			t.Errorf("the main stem does not contain %v", position)
		}
	}
	for _, position := range []hexgrid.GridPosition{c, e, f} {
		if n.mainStem[position] {
			t.Errorf("the main stem contains %v", position)
		}
	}
	if !n.ordersIncreaseAt(b) || n.ordersIncreaseAt(a) {
		t.Error("the order should increase at B and not at A")
	}
}

func TestLineCount(t *testing.T) {
	n := network{maxOrder: 5}
	for order, want := range map[int]int{5: 3, 4: 2, 3: 1, 1: 1} {
		if got := n.lineCount(order, 3); got != want {
			t.Errorf("lineCount(%d, 3) = %d, want %d", order, got, want)
		}
	}
	if got := n.lineCount(5, 1); got != 1 {
		t.Errorf("lineCount(5, 1) = %d, want 1", got)
	}
}

func TestExpandCells(t *testing.T) {
	cells := []hexgrid.GridPosition{{Q: 0, R: 0}, {Q: 2, R: 0}, {Q: 2, R: 2}}
	want := []hexgrid.GridPosition{{Q: 0, R: 0}, {Q: 1, R: 0}, {Q: 2, R: 0}, {Q: 2, R: 1}, {Q: 2, R: 2}}
	if got := expandCells(cells, 2); !slices.Equal(got, want) {
		t.Errorf("expandCells = %v, want %v", got, want)
	}
}

// TestDrawingInvariants checks the properties that keep the art legible: every
// trace follows lattice lines, starts at a component of its own layer, and
// ends at a component if it hides its terminal pad. Two traces share a position
// only at a component, and no trace passes through a component.
func TestDrawingInvariants(t *testing.T) {
	configurations := map[string]func(*Options){
		"default":        func(*Options) {},
		"flat":           func(o *Options) { o.Orientation = "flat" },
		"step 1":         func(o *Options) { o.ChannelStep, o.ChannelThreshold = 1, 10 },
		"step 4":         func(o *Options) { o.ChannelStep = 4 },
		"threshold 1":    func(o *Options) { o.ChannelThreshold = 1 },
		"smooth":         func(o *Options) { o.Roughness = 0 },
		"rough":          func(o *Options) { o.Roughness = 1 },
		"bottom edge":    func(o *Options) { o.OutletEdge, o.OutletCount = OutletEdgeBottom, 5 },
		"many outlets":   func(o *Options) { o.OutletCount, o.AccentRivers = 12, 12 },
		"no accent":      func(o *Options) { o.AccentRivers = 0 },
		"single traces":  func(o *Options) { o.MaxLines = 1 },
		"narrow canvas":  func(o *Options) { o.Width, o.Height = 2, 8 },
		"one outlet":     func(o *Options) { o.OutletCount = 1 },
		"left edge only": func(o *Options) { o.OutletEdge = OutletEdgeLeft },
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
