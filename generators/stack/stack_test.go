package stack

import (
	"context"
	"errors"
	"fmt"
	"math"
	"math/rand"
	"testing"

	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/generators/genopts"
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
	opts.Structure = StructurePair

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
		Generator:        "stack",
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
		{"pointy orientation", func(o *Options) { o.Orientation = "pointy" }},
		{"zero width", func(o *Options) { o.Width = 0 }},
		{"unknown structure", func(o *Options) { o.Structure = "heap" }},
		{"one layer", func(o *Options) { o.LayerCount = 1 }},
		{"too many layers", func(o *Options) { o.LayerCount = maxLayerCount + 1 }},
		{"negative links", func(o *Options) { o.LinkCount = -1 }},
		{"too many links", func(o *Options) { o.LinkCount = maxLinkCount + 1 }},
		{"negative weight", func(o *Options) { o.MeshWeight = -1 }},
		{"huge weight", func(o *Options) { o.HeatWeight = math.MaxInt }},
		{"all weights zero", func(o *Options) {
			o.ProcessorWeight, o.MemoryWeight, o.BlockWeight = 0, 0, 0
			o.HeatWeight, o.RibbonWeight, o.MeshWeight, o.RoutingWeight = 0, 0, 0, 0
		}},
		{"traces too wide", func(o *Options) { o.TraceStrokeWidth = 0.03 }},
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

	opts := DefaultOptions()
	opts.Orientation = ""
	if err := opts.Validate(); err != nil {
		t.Errorf("Validate() without an orientation = %v, want nil", err)
	}
}

func TestGenerateRejectsTooSmallCanvas(t *testing.T) {
	for _, structure := range structures {
		opts := DefaultOptions()
		opts.Structure = structure
		opts.Width, opts.Height = 1, 1
		if _, err := Generate(opts); err == nil {
			t.Errorf("%s: expected an error for a tiny canvas", structure)
		}
	}
}

// TestFewerLayersOnALowCanvas checks that the generator leaves out the layers for
// which there is no room, and that it says so.
func TestFewerLayersOnALowCanvas(t *testing.T) {
	opts := DefaultOptions()
	opts.Structure = StructureTower
	opts.LayerCount = maxLayerCount
	opts.Width, opts.Height = 10, 6
	opts.Seed = new(int64(1))
	var notices []string
	ctx := genopts.WithNotices(t.Context(), func(s string) { notices = append(notices, s) })
	s, err := buildStack(ctx, opts)
	if err != nil {
		t.Fatal(err)
	}
	if s.count >= maxLayerCount || s.count < 2 {
		t.Errorf("the stack has %d layers, want fewer than %d", s.count, maxLayerCount)
	}
	if levels := s.plates[len(s.plates)-1].level + 1; levels != s.count {
		t.Errorf("the stack has %d levels, but it reports %d layers", levels, s.count)
	}
	if len(notices) != 1 {
		t.Errorf("notices = %q, want one about the layers", notices)
	}
}

// TestRandomOptions renders stacks with random options, and it checks that the
// parts of each stack do not overlap.
func TestRandomOptions(t *testing.T) {
	runs := 150
	if testing.Short() {
		runs = 20
	}
	for seed := range int64(runs) {
		t.Run(fmt.Sprint(seed), func(t *testing.T) {
			t.Parallel()
			rng := rand.New(rand.NewSource(seed))
			o := DefaultOptions()
			o.Seed = &seed
			o.Width, o.Height = 5+10*rng.Float64(), 5+10*rng.Float64()
			o.Pitch = 0.08 + 0.06*rng.Float64()
			if rng.Intn(3) == 0 {
				o.BottomWidth = o.Width * (0.7 + 0.3*rng.Float64())
			}
			o.Structure = structures[rng.Intn(len(structures))]
			o.LayerCount = 2 + rng.Intn(maxLayerCount-1)
			o.LinkCount = rng.Intn(20)
			for _, w := range []*int{&o.ProcessorWeight, &o.MemoryWeight, &o.BlockWeight, &o.HeatWeight, &o.RibbonWeight, &o.MeshWeight, &o.RoutingWeight} {
				*w = rng.Intn(3)
			}
			if o.weights() == ([kindCount]int{}) {
				o.BlockWeight = 1
			}

			s, err := buildStack(t.Context(), o)
			if err != nil {
				t.Fatal(err)
			}
			checkBoxes(t, s.plates)
			checkOverlaps(t, s.drawing)
			if _, err := hexgrid.Render(s.scene("")); err != nil {
				t.Error(err)
			}
		})
	}
}

// checkBoxes checks that no two boxes overlap in space, and that the stack could
// close: each plate that falls straight down must come to rest on something below
// each of its quarters.
func checkBoxes(t *testing.T, plates []plate) {
	t.Helper()
	boxes, _ := boxesOf(plates)
	for i, a := range boxes {
		for _, b := range boxes[:i] {
			if a.covers(b) && a.z < b.top() && b.z < a.top() {
				t.Errorf("the boxes %+v and %+v overlap", a, b)
			}
		}
	}

	type cell struct{ x, y int }
	heights := map[cell]int{}
	for i, p := range plates {
		rest := 0
		for x := p.x; x < p.x+p.dx; x++ {
			for y := p.y; y < p.y+p.dy; y++ {
				rest = max(rest, heights[cell{x, y}])
			}
		}
		var contact [2][2]bool
		for x := p.x; x < p.x+p.dx; x++ {
			for y := p.y; y < p.y+p.dy; y++ {
				if heights[cell{x, y}] == rest {
					contact[2*(x-p.x)/p.dx][2*(y-p.y)/p.dy] = true
				}
				heights[cell{x, y}] = rest + p.dz
			}
		}
		if contact != [2][2]bool{{true, true}, {true, true}} {
			t.Errorf("plate %d of %d would tilt: it touches what is below it in the quarters %v", i, len(plates), contact)
		}
		for _, b := range p.blocks {
			if b.x <= p.x || b.y <= p.y || b.x+b.dx >= p.x+p.dx || b.y+b.dy >= p.y+p.dy {
				t.Errorf("the block %+v reaches the edge of its plate %+v", b, p.box)
			}
			for x := b.x; x < b.x+b.dx; x++ {
				for y := b.y; y < b.y+b.dy; y++ {
					heights[cell{x, y}] = rest + p.dz + b.dz
				}
			}
		}
	}
}

// TestStacksCanClose checks many stacks of each structure with the default
// weights, and it checks that some of the layers below another one have blocks.
func TestStacksCanClose(t *testing.T) {
	for _, structure := range structures {
		t.Run(structure, func(t *testing.T) {
			t.Parallel()
			raised := 0
			for seed := range int64(100) {
				o := DefaultOptions()
				o.Structure = structure
				v := newVariation(stageRand(seed, stageStructure))
				plates := v.fit(structure, o.LayerCount, 89, 117)
				size := 0
				for _, p := range plates {
					size = max(size, p.dx, p.dy)
				}
				f := &outfitter{plates: plates, weights: o.weights(), tallest: headroom(size), rng: stageRand(seed, stagePlates)}
				f.outfit()
				checkBoxes(t, plates)
				for i, p := range plates {
					if len(p.blocks) > 0 && len(above(plates, i, i+1)) > 0 {
						raised++
					}
				}
			}
			if raised < 50 {
				t.Errorf("only %d plates below another plate have blocks", raised)
			}
		})
	}
}

// checkOverlaps checks that no trace passes through a visible component, and that
// no two traces share a position other than an end. A link lies above the other
// parts, so only its ends count.
func checkOverlaps(t *testing.T, d *drawing) {
	t.Helper()
	components := make(map[pos]bool)
	for _, l := range d.layers {
		for _, c := range l.Components {
			if c.Hidden {
				continue
			}
			if components[c.Position] {
				t.Errorf("two components at %v", c.Position)
			}
			components[c.Position] = true
		}
	}
	// The components of a mesh reach almost to the neighboring positions.
	for i, l := range d.layers {
		for _, c := range l.Components {
			if c.Hidden || c.RadiusScale < nodeSize {
				continue
			}
			for n := range 6 {
				if p := c.Position.Add(latticepath.Direction(n)); components[p] {
					t.Errorf("a component at %v touches the large one of layer %d at %v", p, i, c.Position)
				}
			}
		}
	}
	passed := make(map[pos]bool)
	for i, l := range d.layers {
		for _, trace := range l.Traces {
			path := expand(t, trace)
			for _, p := range path[1 : len(path)-1] {
				if components[p] {
					t.Errorf("a trace of layer %d passes through the component at %v", i, p)
				}
				if i == linkLayer {
					continue
				}
				if passed[p] {
					t.Errorf("two traces pass through %v", p)
				}
				passed[p] = true
			}
		}
	}
}

// expand returns every position that a trace visits.
func expand(t *testing.T, trace hexgrid.GridTrace) []hexgrid.GridPosition {
	t.Helper()
	path := []hexgrid.GridPosition{trace.Start}
	for _, waypoint := range trace.Path {
		from := path[len(path)-1]
		n := max(from.DistanceTo(waypoint), 1)
		delta := waypoint.Sub(from)
		step := hexgrid.GridPosition{Q: delta.Q / n, R: delta.R / n}
		if _, ok := latticepath.DirectionIndex(step); !ok || step.Q*n != delta.Q || step.R*n != delta.R {
			t.Fatalf("the segment from %v to %v does not follow a lattice line", from, waypoint)
		}
		for range n {
			path = append(path, path[len(path)-1].Add(step))
		}
	}
	return path
}

// TestNearerBoxHidesFartherOne checks the visibility of two boxes, one of which
// stands in front of the other.
func TestNearerBoxHidesFartherOne(t *testing.T) {
	v := look([]box{
		{x: 0, y: 0, z: 0, dx: 2, dy: 2, dz: 2},
		{x: 4, y: 4, z: 0, dx: 3, dy: 3, dz: 9},
	})
	seen := make(map[int32]bool)
	for _, f := range v.facets {
		seen[f[0].box], seen[f[1].box] = true, true
	}
	if seen[1] || !seen[2] {
		t.Errorf("visible boxes = %v, want only box 2", seen)
	}
	if _, ok := v.plain(point{7, 7, 9}.project()); ok {
		t.Error("the front corner of the top is plain")
	}
	for _, tt := range []struct {
		at   point
		want surface
	}{
		{point{5, 5, 9}, surface{2, roof}},
		{point{7, 5, 4}, surface{2, rightWall}},
		{point{5, 7, 4}, surface{2, leftWall}},
	} {
		s, ok := v.plain(tt.at.project())
		if !ok || s != tt.want {
			t.Errorf("the surface at %v = %v, %v, want %v", tt.at, s, ok, tt.want)
			continue
		}
		if got := v.at(s, tt.at.project()); got != tt.at {
			t.Errorf("the point on %v = %v, want %v", s, got, tt.at)
		}
	}
}

// TestWeightsChooseTheKinds checks that a plate never shows a kind whose weight is
// zero, unless no other kind fits.
func TestWeightsChooseTheKinds(t *testing.T) {
	for seed := range int64(30) {
		o := DefaultOptions()
		o.Seed = &seed
		o.ProcessorWeight, o.MemoryWeight, o.BlockWeight = 0, 0, 0
		o.RibbonWeight, o.RoutingWeight = 0, 0
		s, err := buildStack(t.Context(), o)
		if err != nil {
			t.Fatal(err)
		}
		for _, p := range s.plates {
			if p.kind != heat && p.kind != mesh || len(p.blocks) > 0 {
				t.Errorf("seed %d: a plate has kind %d, whose weight is zero", seed, p.kind)
			}
		}
	}
}
