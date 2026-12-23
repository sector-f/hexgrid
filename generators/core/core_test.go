package core

import (
	"context"
	"errors"
	"fmt"
	"math"
	"math/rand"
	"slices"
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
	opts.AccentGlow = true
	opts.Tangle = 0.8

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
		Generator:        "core",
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
		{"unknown orientation", func(o *Options) { o.Orientation = "round" }},
		{"zero width", func(o *Options) { o.Width = 0 }},
		{"unknown layout", func(o *Options) { o.Layout = "spiral" }},
		{"empty shape", func(o *Options) { o.Shape = "" }},
		{"unknown fill", func(o *Options) { o.Fill = "water" }},
		{"unknown rim", func(o *Options) { o.Rim = "gold" }},
		{"symmetry of four", func(o *Options) { o.Symmetry = 4 }},
		{"negative symmetry", func(o *Options) { o.Symmetry = -1 }},
		{"tiny core", func(o *Options) { o.MinCoreSize = 0.05 }},
		{"huge core", func(o *Options) { o.MaxCoreSize = 0.9 }},
		{"inverted core sizes", func(o *Options) { o.MinCoreSize, o.MaxCoreSize = 0.5, 0.4 }},
		{"core size is not a number", func(o *Options) { o.MinCoreSize = math.NaN() }},
		{"wires too close", func(o *Options) { o.MinWireSpacing = 1 }},
		{"inverted spacings", func(o *Options) { o.MinWireSpacing, o.MaxWireSpacing = 5, 4 }},
		{"tangle above one", func(o *Options) { o.Tangle = 1.1 }},
		{"negative accent share", func(o *Options) { o.AccentShare = -0.1 }},
		{"traces too wide", func(o *Options) { o.TraceStrokeWidth = 0.04 }},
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

func TestGenerateRejectsTooSmallCanvas(t *testing.T) {
	for _, layout := range layouts {
		opts := DefaultOptions()
		opts.Layout = layout
		opts.Width, opts.Height = 0.8, 0.8
		if _, err := Generate(opts); err == nil {
			t.Errorf("%s: expected an error for a canvas of 0.8 inches", layout)
		}
	}
}

// TestEveryChoiceFits renders each shape with each fill in both layouts, on canvases
// of different proportions.
func TestEveryChoiceFits(t *testing.T) {
	for _, layout := range layouts {
		for i, shape := range shapes {
			for j, fill := range fills {
				t.Run(layout+" "+shape+" "+fill, func(t *testing.T) {
					t.Parallel()
					o := DefaultOptions()
					o.Layout, o.Shape, o.Fill = layout, shape, fill
					o.Seed = new(int64(i*len(fills) + j))
					if size := [][2]float64{{10, 10}, {8, 12}, {16, 9}}[(i+j)%3]; true {
						o.Width, o.Height = size[0], size[1]
					}
					check(t, o)
				})
			}
		}
	}
}

func TestRandomOptions(t *testing.T) {
	runs := 200
	if testing.Short() {
		runs = 20
	}
	for seed := range int64(runs) {
		t.Run(fmt.Sprint(seed), func(t *testing.T) {
			t.Parallel()
			rng := rand.New(rand.NewSource(seed))
			o := DefaultOptions()
			o.Seed = &seed
			o.Width, o.Height = 6+6*rng.Float64(), 6+6*rng.Float64()
			o.Pitch = 0.07 + 0.05*rng.Float64()
			o.TraceStrokeWidth = 0.1 * o.Pitch
			if rng.Intn(2) == 0 {
				o.Orientation = "flat"
			}
			if rng.Intn(3) == 0 {
				o.BottomWidth = o.Width * (0.6 + 0.4*rng.Float64())
			}
			o.Symmetry = []int{0, 1, 2, 3, 6}[rng.Intn(5)]
			o.MinCoreSize = 0.2 + 0.3*rng.Float64()
			o.MaxCoreSize = o.MinCoreSize + 0.2*rng.Float64()
			o.MinWireSpacing = 2 + rng.Intn(6)
			o.MaxWireSpacing = o.MinWireSpacing + rng.Intn(5)
			o.Tangle, o.AccentShare = rng.Float64(), rng.Float64()
			check(t, o)
		})
	}
}

// check builds a core and checks its wires and that the renderer accepts it.
func check(t *testing.T, o Options) {
	t.Helper()
	o, err := normalizeOptions(o)
	if err != nil {
		t.Fatal(err)
	}
	d, err := buildCore(t.Context(), o)
	if err != nil {
		t.Fatal(err)
	}
	checkWires(t, d)
	checkComponents(t, d)
	if _, err := hexgrid.Render(d.scene("")); err != nil {
		t.Error(err)
	}
}

// checkWires checks that every wire runs without a gap from one stage to another,
// that it only touches other wires where they cross, and that the wires of an emblem
// all reach the outermost stage.
func checkWires(t *testing.T, d *design) {
	t.Helper()
	if len(d.wires) < 3 {
		t.Errorf("the core has only %d wires", len(d.wires))
	}
	// Two wires that share a step would look like one wire.
	type step struct{ a, b pos }
	steps := map[step]bool{}
	ends := map[pos]bool{}
	last := d.stages[len(d.stages)-1].offset
	for i, w := range d.wires {
		for _, stop := range w.stops {
			if p := w.path[stop]; ends[p] {
				t.Fatalf("two wires cross a stage at %v", p)
			} else {
				ends[p] = true
			}
		}
		for j := range w.path[1:] {
			a, b := w.path[j], w.path[j+1]
			if a.DistanceTo(b) != 1 {
				t.Fatalf("wire %d jumps from %v to %v", i, a, b)
			}
			if steps[step{a, b}] || steps[step{b, a}] {
				t.Fatalf("two wires share the step from %v to %v", a, b)
			}
			steps[step{a, b}] = true
		}
		for _, p := range w.path {
			if depth, _ := d.layout.hull.depth(p); depth > -pinOffset {
				t.Fatalf("wire %d enters the core at %v", i, p)
			}
		}
		if depth, _ := d.layout.hull.depth(w.path[len(w.path)-1]); d.emblem && -depth != last {
			t.Errorf("wire %d ends at the distance %d, want %d", i, -depth, last)
		}
	}
	for i, w := range d.wires {
		for j, p := range w.path {
			if ends[p] && !slices.Contains(w.stops, j) {
				t.Fatalf("wire %d runs through the end of another wire at %v", i, p)
			}
		}
	}
}

// checkComponents checks that no two components share a position.
func checkComponents(t *testing.T, d *design) {
	t.Helper()
	radius := map[pos]float64{}
	for _, l := range d.layers {
		for _, c := range l.Components {
			if c.Hidden {
				continue
			}
			if _, ok := radius[c.Position]; ok {
				t.Fatalf("two components at %v", c.Position)
			}
			radius[c.Position] = c.RadiusScale
		}
	}
}

// TestSymmetry checks that the wiring repeats as often as the options ask for.
func TestSymmetry(t *testing.T) {
	for _, times := range []int{1, 2, 3, 6} {
		for seed := range int64(5) {
			o := DefaultOptions()
			o.Layout, o.Shape, o.Symmetry, o.Seed = LayoutEmblem, ShapeHexagon, times, &seed
			d, err := buildCore(t.Context(), o)
			if err != nil {
				t.Fatal(err)
			}
			if d.times != times {
				t.Fatalf("the wiring repeats %d times, want %d", d.times, times)
			}
			visited := map[pos]bool{}
			for _, w := range d.wires {
				for _, p := range w.path {
					visited[p] = true
				}
			}
			for p := range visited {
				turned := p
				for range 6 / times {
					turned = turnPosition(turned)
				}
				if !visited[turned] {
					t.Fatalf("symmetry %d, seed %d: a wire visits %v but none visits %v", times, seed, p, turned)
				}
			}
		}
	}
}

func TestShapeSymmetry(t *testing.T) {
	want := map[string]int{
		ShapeHexagon: 6, ShapeTriangle: 3, ShapeBar: 2, ShapeDiamond: 2, ShapeRow: 2, ShapeTriad: 3, ShapeFlower: 6,
	}
	for kind, times := range want {
		for seed := range int64(8) {
			s := newShape(kind, rand.New(rand.NewSource(seed)))
			for size := 10; size < 30; size += 3 {
				parts := s.parts(size)
				if parts == nil {
					t.Fatalf("%s of size %d has no parts", kind, size)
				}
				if got := symmetry(parts); got != times {
					t.Errorf("%s of size %d repeats %d times, want %d", kind, size, got, times)
				}
			}
		}
	}
}

// TestPartsAreApart checks that the parts of each shape do not share positions.
func TestPartsAreApart(t *testing.T) {
	for _, kind := range shapes {
		for seed := range int64(12) {
			s := newShape(kind, rand.New(rand.NewSource(seed)))
			for size := smallestCore; size < 40; size += 5 {
				parts := s.parts(size)
				seen := map[pos]bool{}
				for _, part := range parts {
					for _, p := range part.cells() {
						if seen[p] {
							t.Fatalf("two parts of the %s of size %d contain %v", kind, size, p)
						}
						seen[p] = true
						if depth, _ := hull(parts).depth(p); depth < 0 {
							t.Fatalf("the hull of the %s of size %d does not contain %v", kind, size, p)
						}
					}
				}
			}
		}
	}
}

func TestAccentShare(t *testing.T) {
	t.Parallel()
	for _, share := range []float64{0, 0.25, 0.5, 1} {
		lit, total := 0, 0
		for seed := range int64(60) {
			o := DefaultOptions()
			o.AccentShare, o.Seed = share, &seed
			d, err := buildCore(t.Context(), o)
			if err != nil {
				t.Fatal(err)
			}
			for _, w := range d.wires {
				total++
				if w.lit {
					lit++
				}
			}
		}
		if got := float64(lit) / float64(total); math.Abs(got-share) > 0.08 {
			t.Errorf("%.2f of the wires have the accent color, want about %.2f", got, share)
		}
	}
}
