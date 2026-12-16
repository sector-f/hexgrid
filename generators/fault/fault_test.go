package fault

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
	opts.BaseGlow = true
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
		Generator:        "fault",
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
	opts.Width, opts.Height = 0.05, 0.05
	if _, err := Generate(opts); err == nil {
		t.Error("expected an error for a canvas without lattice positions")
	}
}

func TestGenerateWithoutImpactsDrawsIntactSubstrate(t *testing.T) {
	opts := DefaultOptions()
	opts.Impacts = 0
	opts.Seed = new(int64(1))
	scene, err := GenerateScene(t.Context(), opts)
	if err != nil {
		t.Fatal(err)
	}
	base, accent := scene.Layers[0], scene.Layers[1]
	if len(accent.Components) != 0 || len(accent.Traces) != 0 {
		t.Errorf("accent layer has %d components and %d traces, want none", len(accent.Components), len(accent.Traces))
	}
	for _, trace := range base.Traces {
		if !trace.HideTerminal {
			t.Fatalf("substrate trace from %v ends in a terminal pad, but no fracture cuts it", trace.Start)
		}
	}
	for _, component := range base.Components {
		if component.Style != hexgrid.ComponentStyleSingle {
			t.Fatalf("substrate component at %v has style %d, but no fracture buckles it", component.Position, component.Style)
		}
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
		{"negative buckle probability", func(o *Options) { o.BuckleProbability = -0.1 }},
		{"buckle probability above one", func(o *Options) { o.BuckleProbability = 1.1 }},
		{"zero width", func(o *Options) { o.Width = 0 }},
		{"negative pitch", func(o *Options) { o.Pitch = -1 }},
		{"negative grid stroke", func(o *Options) { o.GridStrokeWidth = -0.1 }},
		{"glow without opacity", func(o *Options) { o.AccentGlow, o.AccentGlowOpacity = true, 0 }},
		{"inverted hexagon scales", func(o *Options) { o.ComponentInnerHexagonScale = 0.7 }},
		{"substrate spacing too small", func(o *Options) { o.SubstrateSpacing = 2 }},
		{"substrate spacing too large", func(o *Options) { o.SubstrateSpacing = 7 }},
		{"no substrate axes", func(o *Options) { o.SubstrateAxes = 0 }},
		{"four substrate axes", func(o *Options) { o.SubstrateAxes = 4 }},
		{"negative impact count", func(o *Options) { o.Impacts = -1 }},
		{"too many impacts", func(o *Options) { o.Impacts = 21 }},
		{"zero minimum rays", func(o *Options) { o.MinRays = 0 }},
		{"seven maximum rays", func(o *Options) { o.MaxRays = 7 }},
		{"inverted ray counts", func(o *Options) { o.MinRays, o.MaxRays = 5, 4 }},
		{"zero crack length", func(o *Options) { o.CrackLength = 0 }},
		{"long cracks", func(o *Options) { o.CrackLength = 501 }},
		{"turn probability above one", func(o *Options) { o.TurnProbability = 1.1 }},
		{"negative bend probability", func(o *Options) { o.BendProbability = -0.1 }},
		{"fork probability above one", func(o *Options) { o.ForkProbability = 2 }},
		{"zero trunk lines", func(o *Options) { o.TrunkLines = 0 }},
		{"four trunk lines", func(o *Options) { o.TrunkLines = 4 }},
		{"trunk too wide", func(o *Options) { o.TrunkLines, o.TraceSpacing = 3, 0.03 }},
		{"large terminal pads", func(o *Options) { o.NodeRadius = 0.03 }},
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

// buildFractures places the impacts and grows the fractures as GenerateScene
// does for the same seed. GenerateScene draws from its random source for the
// fractures before it draws for anything else, so the fractures match.
func buildFractures(t *testing.T, o Options, seed int64) *fractures {
	t.Helper()
	domain, cells := latticeCells(o)
	f, err := crack(t.Context(), o, rand.New(rand.NewSource(seed)), domain, cells)
	if err != nil {
		t.Fatal(err)
	}
	return f
}

func TestFracturesFormTreesThatDoNotTouch(t *testing.T) {
	opts := DefaultOptions()
	opts.Impacts = 6
	opts.ForkProbability = 0.15
	for seed := range int64(5) {
		f := buildFractures(t, opts, seed)
		if len(f.impacts) == 0 {
			t.Fatalf("seed %d placed no impacts", seed)
		}

		// Every cracked cell must be reachable from exactly one impact, and the
		// edges must form a forest, so that no fracture closes a loop.
		cells, edges := 0, 0
		for p := range f.isCracked {
			cells++
			edges += len(f.neighbors[p])
		}
		edges /= 2
		if cells-edges != len(f.impacts) {
			t.Errorf("seed %d: %d cells and %d edges do not form %d trees", seed, cells, edges, len(f.impacts))
		}

		// Two cracked cells that are neighbors must be joined by an edge,
		// except for the first cells of the two branches at a fork or at an
		// impact point, which both touch the cell that they leave.
		for p := range f.isCracked {
			for _, d := range latticepath.Directions {
				q := p.Add(d)
				if !f.isCracked[q] || slices.Contains(f.neighbors[p], q) {
					continue
				}
				if !shareNeighbor(f, p, q) {
					t.Errorf("seed %d: fractures touch at %v and %v", seed, p, q)
				}
			}
		}
	}
}

func TestImpactsKeepApart(t *testing.T) {
	opts := DefaultOptions()
	opts.Impacts = 20
	f := buildFractures(t, opts, 3)
	for i, a := range f.impacts {
		for _, b := range f.impacts[i+1:] {
			if a.DistanceTo(b) < minImpactSeparation {
				t.Errorf("impacts %v and %v are %d steps apart", a, b, a.DistanceTo(b))
			}
		}
	}
}

// buckleProbabilities lists the values of BuckleProbability that the damage
// tests try: every component removed, a mix, and every component buckled.
var buckleProbabilities = []float64{0, 0.5, 1}

func TestSubstrateStubsAvoidFractures(t *testing.T) {
	for _, probability := range buckleProbabilities {
		t.Run(fmt.Sprint(probability), func(t *testing.T) {
			opts := DefaultOptions()
			opts.SubstrateAxes = 3
			opts.SubstrateSpacing = 5
			opts.BuckleProbability = probability
			opts.Seed = new(int64(4))
			scene, err := GenerateScene(t.Context(), opts)
			if err != nil {
				t.Fatal(err)
			}
			f := buildFractures(t, opts, 4)
			components := make(map[hexgrid.GridPosition]bool)
			for _, component := range scene.Layers[0].Components {
				components[component.Position] = true
			}
			for _, trace := range scene.Layers[0].Traces {
				if len(trace.Path) != 1 {
					t.Fatalf("substrate trace from %v has %d waypoints, want 1", trace.Start, len(trace.Path))
				}
				end := trace.Path[0]
				step := unitStep(trace.Start, end)
				for cell := trace.Start.Add(step); cell != end; cell = cell.Add(step) {
					if f.isCracked[cell] || f.inCrater(cell) {
						t.Errorf("substrate trace from %v to %v crosses a fracture at %v", trace.Start, end, cell)
					}
				}
				// A trace can end at a cracked cell only where a buckled
				// component survives.
				for _, cell := range []hexgrid.GridPosition{trace.Start, end} {
					if f.isCracked[cell] && !components[cell] {
						t.Errorf("substrate trace from %v to %v ends at a fracture at %v, which holds no component", trace.Start, end, cell)
					}
				}
			}
		})
	}
}

func TestBuckleProbability(t *testing.T) {
	for _, probability := range buckleProbabilities {
		t.Run(fmt.Sprint(probability), func(t *testing.T) {
			opts := DefaultOptions()
			opts.BuckleProbability = probability
			opts.Seed = new(int64(2))
			scene, err := GenerateScene(t.Context(), opts)
			if err != nil {
				t.Fatal(err)
			}
			f := buildFractures(t, opts, 2)
			_, cells := latticeCells(opts)
			s := newSubstrate(opts, cells)

			drawn := make(map[hexgrid.GridPosition]hexgrid.GridComponent)
			for _, component := range scene.Layers[0].Components {
				drawn[component.Position] = component
			}
			buckled, removed := 0, 0
			for _, position := range s.positions {
				component, ok := drawn[position]
				switch {
				case f.inCrater(position):
					if ok {
						t.Errorf("the crater did not remove the component at %v", position)
					}
				case !f.isCracked[position]:
					if !ok || component.Style != hexgrid.ComponentStyleSingle {
						t.Errorf("the intact component at %v is missing or has style %d", position, component.Style)
					}
				case !ok:
					removed++
				case component.Style == hexgrid.ComponentStyleSingle:
					t.Errorf("the cracked component at %v neither buckled nor disappeared", position)
				default:
					buckled++
				}
			}
			if buckled+removed == 0 {
				t.Fatal("no fracture passes through a substrate component, so the test checks nothing")
			}
			if probability == 0 && buckled > 0 {
				t.Errorf("%d components buckled, want none", buckled)
			}
			if probability == 1 && removed > 0 {
				t.Errorf("%d components disappeared, want none", removed)
			}
			if probability == 0.5 && (buckled == 0 || removed == 0) {
				t.Errorf("%d components buckled and %d disappeared, want some of each", buckled, removed)
			}
		})
	}
}

// shareNeighbor reports whether the fracture links p and q to a common cell.
func shareNeighbor(f *fractures, p, q hexgrid.GridPosition) bool {
	for _, c := range f.neighbors[p] {
		if slices.Contains(f.neighbors[q], c) {
			return true
		}
	}
	return false
}

// unitStep returns the neighbor offset that leads from a toward b along a
// lattice axis.
func unitStep(a, b hexgrid.GridPosition) hexgrid.GridPosition {
	d := b.Sub(a)
	n := a.DistanceTo(b)
	return hexgrid.GridPosition{Q: d.Q / n, R: d.R / n}
}
