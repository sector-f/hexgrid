package rupture

import (
	"context"
	"errors"
	"math"
	"testing"

	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/generators/genopts"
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
	opts.Kind = KindTear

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
		Generator:        "rupture",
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
		{"empty second color", func(o *Options) { o.SecondColor = " " }},
		{"unknown orientation", func(o *Options) { o.Orientation = "round" }},
		{"zero width", func(o *Options) { o.Width = 0 }},
		{"unknown kind", func(o *Options) { o.Kind = "crack" }},
		{"negative count", func(o *Options) { o.Count = -1 }},
		{"too many ruptures", func(o *Options) { o.Count = MaxCount + 1 }},
		{"tiny ruptures", func(o *Options) { o.Size = 0.05 }},
		{"huge ruptures", func(o *Options) { o.Size = 1.1 }},
		{"no size", func(o *Options) { o.Size = math.NaN() }},
		{"lines too close", func(o *Options) { o.MinLineSpacing = 1 }},
		{"inverted line spacing", func(o *Options) { o.MinLineSpacing, o.MaxLineSpacing = 5, 4 }},
		{"lines too far apart", func(o *Options) { o.MaxLineSpacing = 13 }},
		{"negative second share", func(o *Options) { o.SecondShare = -0.1 }},
		{"too many splinters", func(o *Options) { o.Splinters = 1.1 }},
		{"lines wider than their gaps", func(o *Options) { o.TraceStrokeWidth = o.Pitch / 2 }},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			opts := DefaultOptions()
			test.configure(&opts)
			if err := opts.Validate(); err == nil {
				t.Error("Validate() returned no error")
			}
			if _, err := Generate(opts); err == nil {
				t.Error("Generate() returned no error")
			}
		})
	}
}

func TestTinyCanvas(t *testing.T) {
	opts := DefaultOptions()
	opts.Width, opts.Height = 1, 1
	if _, err := Generate(opts); err == nil {
		t.Error("a canvas without room for a rupture gives no error")
	}
}

// each calls check for pictures of both kinds, both orientations, and different
// numbers of ruptures and distances between the lines.
func each(t *testing.T, check func(t *testing.T, p *picture)) {
	t.Helper()
	for seed := range int64(24) {
		o := DefaultOptions()
		o.Seed = &seed
		o.Kind = []string{KindCluster, KindTear}[seed%2]
		o.Count = int(seed/2) % 5
		o.MinLineSpacing = 2 + int(seed)%4
		o.MaxLineSpacing = o.MinLineSpacing
		o.Size = []float64{0.4, 0.25, 0.7}[seed%3]
		if seed%4 > 1 {
			o.Orientation = "pointy"
		}
		o, err := normalizeOptions(o)
		if err != nil {
			t.Fatal(err)
		}
		p, err := newPicture(t.Context(), o)
		if err != nil {
			t.Fatalf("seed %d: %v", seed, err)
		}
		check(t, p)
		if t.Failed() {
			t.Fatalf("seed %d failed", seed)
		}
	}
}

// cells calls do for every position of a trace. inner reports whether the trace goes on
// to both sides of it.
func cells(trace hexgrid.GridTrace, do func(p hexgrid.GridPosition, inner bool)) {
	at := trace.Start
	do(at, false)
	for i, next := range trace.Path {
		steps := at.DistanceTo(next)
		off := next.Sub(at)
		for k := 1; k <= steps; k++ {
			do(at.Add(hexgrid.GridPosition{Q: off.Q * k / steps, R: off.R * k / steps}), i < len(trace.Path)-1 || k < steps)
		}
		at = next
	}
}

// TestLinesNeverMeet checks that no line crosses or touches another one, and that all
// lines go around the ruptures.
func TestLinesNeverMeet(t *testing.T) {
	each(t, func(t *testing.T, p *picture) {
		used := map[hexgrid.GridPosition]bool{}
		for _, traces := range p.traces {
			for _, trace := range traces {
				cells(trace, func(at hexgrid.GridPosition, inner bool) {
					for _, g := range p.groups {
						for _, b := range g.bodies {
							if apart(p.point(at), b.p) < b.r {
								t.Errorf("a line runs through the rupture at %v", b.p)
							}
						}
					}
					if inner && used[at] {
						t.Errorf("two lines meet at %v", at)
					}
					if inner {
						used[at] = true
					}
				})
			}
		}
		// The ends of a line can only touch the next part of the same line.
		for _, traces := range p.traces {
			for _, trace := range traces {
				if used[trace.Start] || used[trace.Path[len(trace.Path)-1]] {
					t.Error("a line ends on another line")
				}
			}
		}
	})
}

// TestSplintersKeepTheirDistance checks that no splinter or dot covers another one.
func TestSplintersKeepTheirDistance(t *testing.T) {
	each(t, func(t *testing.T, p *picture) {
		if p.kind != KindCluster {
			return
		}
		for at, c := range p.components[emberLayer] {
			if c.Style != hexgrid.ComponentStyleFilled || c.Dimming < 0.4 {
				continue
			}
			for _, g := range p.groups {
				for _, b := range g.bodies {
					if at != b.p && apart(at, b.p) < b.r {
						t.Errorf("a splinter at %v lies on the hexagon at %v", at, b.p)
					}
				}
			}
		}
	})
}

// TestEveryPictureHasBrokenAndBentLines checks that the ruptures affect the lines.
func TestEveryPictureHasBrokenAndBentLines(t *testing.T) {
	each(t, func(t *testing.T, p *picture) {
		if p.broken == 0 || p.bent == 0 {
			t.Errorf("%d lines are broken and %d are bent, want some of both", p.broken, p.bent)
		}
	})
}

func TestCount(t *testing.T) {
	for count := 1; count <= 4; count++ {
		o := DefaultOptions()
		o.Seed, o.Count = new(int64(3)), count
		var notices []string
		p, err := newPicture(genopts.WithNotices(t.Context(), func(n string) { notices = append(notices, n) }), o)
		if err != nil {
			t.Fatal(err)
		}
		if p.count != count || len(notices) != 0 {
			t.Errorf("there are %d ruptures and the notices %q, want %d and none", p.count, notices, count)
		}
	}

	o := DefaultOptions()
	o.Seed, o.Count, o.Size = new(int64(3)), MaxCount, 1
	var notices []string
	p, err := newPicture(genopts.WithNotices(t.Context(), func(n string) { notices = append(notices, n) }), o)
	if err != nil {
		t.Fatal(err)
	}
	if p.count == MaxCount || len(notices) != 1 {
		t.Errorf("there are %d huge ruptures and the notices %q, want fewer than %d and one notice", p.count, notices, MaxCount)
	}
}

// TestSeedsVary checks that the seed chooses among all kinds, numbers, and directions.
func TestSeedsVary(t *testing.T) {
	kinds, counts, turns := map[string]bool{}, map[int]bool{}, map[int]bool{}
	for seed := range int64(40) {
		o := DefaultOptions()
		o.Seed = &seed
		p, err := newPicture(t.Context(), o)
		if err != nil {
			t.Fatal(err)
		}
		kinds[p.kind], counts[p.count], turns[p.turns] = true, true, true
	}
	if len(kinds) != 2 || len(counts) != 4 || len(turns) != 3 {
		t.Errorf("40 seeds give the kinds %v, the counts %v, and the directions %v", kinds, counts, turns)
	}
}

func TestViewInverse(t *testing.T) {
	for turns := range 3 {
		v := view{turns}
		for _, p := range []pt{{0, 0}, {3, 1}, {-4, 6}, {5, -7}} {
			if got := v.point(v.cell(p)); got != p {
				t.Errorf("with %d turns, %v becomes %v", turns, p, got)
			}
		}
	}
}
