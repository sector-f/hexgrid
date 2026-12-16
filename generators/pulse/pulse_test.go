package pulse

import (
	"context"
	"errors"
	"math"
	"math/rand"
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
		Generator:        "pulse",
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

	metadata.Generator = "fault"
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
		{"negative emitter count", func(o *Options) { o.Emitters = -1 }},
		{"too many emitters", func(o *Options) { o.Emitters = 13 }},
		{"ring spacing too small", func(o *Options) { o.RingSpacing = 1 }},
		{"ring spacing too large", func(o *Options) { o.RingSpacing = 7 }},
		{"zero minimum rings", func(o *Options) { o.MinRings = 0 }},
		{"too many maximum rings", func(o *Options) { o.MaxRings = 41 }},
		{"inverted ring counts", func(o *Options) { o.MinRings, o.MaxRings = 8, 7 }},
		{"zero accent rings", func(o *Options) { o.AccentRings = 0 }},
		{"too many accent rings", func(o *Options) { o.AccentRings = 41 }},
		{"zero base lines", func(o *Options) { o.BaseLines = 0 }},
		{"four accent lines", func(o *Options) { o.AccentLines = 4 }},
		{"negative gap margin", func(o *Options) { o.GapMargin = -1 }},
		{"large gap margin", func(o *Options) { o.GapMargin = 4 }},
		{"bundle too wide", func(o *Options) { o.AccentLines, o.TraceSpacing = 3, 0.03 }},
		{"zero junction scale", func(o *Options) { o.JunctionScale = 0 }},
		{"infinite junction scale", func(o *Options) { o.JunctionScale = math.Inf(1) }},
		{"junctions too small for the rings", func(o *Options) { o.JunctionScale = 0.2 }},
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

func TestRingCellsFormAClosedRing(t *testing.T) {
	center := hexgrid.GridPosition{Q: 3, R: -2}
	for radius := 1; radius <= 5; radius++ {
		cells := ringCells(center, radius)
		if len(cells) != 6*radius {
			t.Errorf("radius %d: %d cells, want %d", radius, len(cells), 6*radius)
		}
		seen := make(map[hexgrid.GridPosition]bool)
		for i, p := range cells {
			if d := p.DistanceTo(center); d != radius {
				t.Errorf("radius %d: cell %v is %d steps from the center", radius, p, d)
			}
			if seen[p] {
				t.Errorf("radius %d: cell %v appears twice", radius, p)
			}
			seen[p] = true
			if next := cells[(i+1)%len(cells)]; p.DistanceTo(next) != 1 {
				t.Errorf("radius %d: cells %v and %v are not neighbors", radius, p, next)
			}
		}
	}
}

// buildWavefronts places the emitters and lets their rings interfere, as
// GenerateScene does for the same seed.
func buildWavefronts(t *testing.T, o Options, seed int64) *wavefronts {
	t.Helper()
	emitters := placeEmitters(o, rand.New(rand.NewSource(seed)))
	w, err := interfere(t.Context(), o, emitters)
	if err != nil {
		t.Fatal(err)
	}
	return w
}

// interferenceOptions returns option sets that make the rings meet often.
func interferenceOptions() map[string]Options {
	dense := DefaultOptions()
	dense.RingSpacing = 2
	dense.MinRings, dense.MaxRings, dense.AccentRings = 8, 14, 18
	aligned := DefaultOptions()
	aligned.Align = true
	aligned.Emitters = 6
	// Wide rings that overlap along long stretches fill the junctions, so
	// some rings break because they do not fit.
	crowded := aligned
	crowded.BaseLines, crowded.AccentLines = 2, 3
	crowded.JunctionScale = 0.42
	return map[string]Options{"default": DefaultOptions(), "dense": dense, "aligned": aligned, "crowded": crowded}
}

func TestRingsThatShareACellAreInPhaseAndFit(t *testing.T) {
	for name, opts := range interferenceOptions() {
		capacity := junctionLines(opts)
		for seed := range int64(3) {
			w := buildWavefronts(t, opts, seed)
			shared := 0
			for p, c := range w.claims() {
				if len(c) < 2 {
					continue
				}
				shared++
				lines := 0
				for _, ri := range c {
					lines += w.rings[ri].lines
					if !inPhase(w.rings[c[0]], w.rings[ri]) {
						t.Errorf("%s, seed %d: rings out of phase both draw %v", name, seed, p)
					}
				}
				if lines > capacity {
					t.Errorf("%s, seed %d: rings with %d lines draw %v, but a junction holds %d", name, seed, lines, p, capacity)
				}
			}
			if shared == 0 {
				t.Errorf("%s, seed %d: no rings meet, so the test checks nothing", name, seed)
			}
		}
	}
}

func TestAccentRingsNeverBreak(t *testing.T) {
	opts := DefaultOptions()
	opts.Emitters = 8
	w := buildWavefronts(t, opts, 2)
	inDomain := domain(opts)
	for _, r := range w.rings {
		if !r.accent {
			continue
		}
		for i, p := range r.cells {
			if r.removed[i] && inDomain[p] && !w.nearOtherEmitter(p, r.emitter) {
				t.Errorf("accent ring %d gave up %v, which lies in the domain away from the other emitters", r.index, p)
			}
		}
	}
}

func TestFreeEndsBelongToOneRing(t *testing.T) {
	for name, opts := range interferenceOptions() {
		w := buildWavefronts(t, opts, 1)
		claims := w.claims()
		for _, r := range w.rings {
			for _, trace := range r.traces(w.junctions, w.onCanvas) {
				for _, end := range []hexgrid.GridPosition{trace.Start, trace.Path[len(trace.Path)-1]} {
					if !w.junctions[end] && len(claims[end]) != 1 {
						t.Errorf("%s: a trace ends at %v without a junction, and %d rings draw that cell", name, end, len(claims[end]))
					}
				}
			}
		}
	}
}

func TestJunctionLinesMatchesTheRenderersFit(t *testing.T) {
	for _, scale := range []float64{0.26, 0.3, 0.42, 0.6, 1, 2.5} {
		opts := DefaultOptions()
		opts.JunctionScale = scale
		lines := junctionLines(opts)
		apothem := scale * opts.Pitch * sqrt3 / 2
		halfWidth := func(n int) float64 { return float64(n-1)*opts.TraceSpacing/2 + opts.TraceStrokeWidth/2 }
		if halfWidth(lines) >= apothem {
			t.Errorf("scale %g: %d lines do not fit, but junctionLines returned them", scale, lines)
		}
		if halfWidth(lines+1) < apothem {
			t.Errorf("scale %g: %d lines fit, but junctionLines returned %d", scale, lines+1, lines)
		}
	}
	opts := DefaultOptions()
	opts.JunctionScale = 1e300
	if got := junctionLines(opts); got != maxJunctionLines {
		t.Errorf("lines for a huge junction = %d, want %d", got, maxJunctionLines)
	}
}

func TestOverlappingJunctionsNameTheJunctionScale(t *testing.T) {
	opts := DefaultOptions()
	opts.JunctionScale = 0.8
	opts.Seed = new(int64(1))
	_, err := Generate(opts)
	if err == nil {
		t.Fatal("seed 1 places neighboring junctions, so junctions of scale 0.8 should overlap and fail to render")
	}
	if !strings.Contains(err.Error(), "junction scale") {
		t.Errorf("error = %v, want a hint about the junction scale", err)
	}
}

func TestJunctionsUseJunctionScale(t *testing.T) {
	opts := DefaultOptions()
	opts.JunctionScale = 0.42
	opts.Seed = new(int64(1))
	scene, err := GenerateScene(t.Context(), opts)
	if err != nil {
		t.Fatal(err)
	}
	junctions := 0
	for _, layer := range scene.Layers {
		for _, component := range layer.Components {
			if component.Style != hexgrid.ComponentStyleFilled {
				continue
			}
			junctions++
			if component.RadiusScale != opts.JunctionScale {
				t.Errorf("junction at %v has radius scale %g, want %g", component.Position, component.RadiusScale, opts.JunctionScale)
			}
		}
	}
	if junctions == 0 {
		t.Fatal("the scene has no junctions, so the test checks nothing")
	}
}

func TestAlignPlacesEmittersOnTheSublattice(t *testing.T) {
	opts := DefaultOptions()
	opts.Align = true
	opts.Emitters = 8
	emitters := placeEmitters(opts, rand.New(rand.NewSource(5)))
	if len(emitters) < 2 {
		t.Fatalf("placed %d emitters, want several", len(emitters))
	}
	for _, e := range emitters {
		if mod(e.position.Q, opts.RingSpacing) != 0 || mod(e.position.R, opts.RingSpacing) != 0 {
			t.Errorf("emitter at %v is not on the sublattice of spacing %d", e.position, opts.RingSpacing)
		}
	}
}

func TestEmittersKeepApart(t *testing.T) {
	opts := DefaultOptions()
	opts.Emitters = 12
	emitters := placeEmitters(opts, rand.New(rand.NewSource(3)))
	if !emitters[0].accent {
		t.Error("the first emitter is not the accent emitter")
	}
	for i, a := range emitters {
		if i > 0 && a.accent {
			t.Errorf("emitter %d is a second accent emitter", i)
		}
		for _, b := range emitters[i+1:] {
			if d := a.position.DistanceTo(b.position); d < 2*opts.RingSpacing+2 {
				t.Errorf("emitters at %v and %v are %d steps apart", a.position, b.position, d)
			}
		}
	}
}
