package deco

import (
	"context"
	"errors"
	"math"
	"testing"

	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/internal/svgtest"
)

// smallOptions returns options for a canvas that keeps the tests short.
func smallOptions() Options {
	o := DefaultOptions()
	o.Width, o.Height = 9, 6
	return o
}

// draw returns the picture of a seed.
func draw(t *testing.T, seed int64, configure func(*Options)) *picture {
	t.Helper()
	o := smallOptions()
	o.Seed = &seed
	configure(&o)
	o, err := normalizeOptions(o)
	if err != nil {
		t.Fatal(err)
	}
	p, err := newPicture(t.Context(), o)
	if err != nil {
		t.Fatalf("seed %d: %v", seed, err)
	}
	return p
}

func TestGenerateIsDeterministic(t *testing.T) {
	opts := smallOptions()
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
	opts := smallOptions()
	opts.AccentGlow = true
	opts.Image = ImageProcessor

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
		Generator:        "deco",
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
	if _, err := GenerateContext(ctx, smallOptions()); !errors.Is(err, context.Canceled) {
		t.Errorf("error = %v, want one that wraps context.Canceled", err)
	}
}

func TestValidateRejectsInvalidOptions(t *testing.T) {
	tests := []struct {
		name      string
		configure func(*Options)
	}{
		{"empty base color", func(o *Options) { o.BaseColor = " " }},
		{"unknown fourth color", func(o *Options) { o.FourthColor = "cat" }},
		{"unknown background", func(o *Options) { o.Background = "cat" }},
		{"zero width", func(o *Options) { o.Width = 0 }},
		{"unknown image", func(o *Options) { o.Image = "cat" }},
		{"unknown position", func(o *Options) { o.Position = "north" }},
		{"unknown metal pattern", func(o *Options) { o.MetalPattern = "cat" }},
		{"too many lit panels", func(o *Options) { o.Lit = 1.1 }},
		{"negative image share", func(o *Options) { o.ImageShare = -0.1 }},
		{"unknown strength of the metal", func(o *Options) { o.Metal = math.NaN() }},
		{"light above one", func(o *Options) { o.Light.Displays = 1.5 }},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			opts := smallOptions()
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

// TestLinesStayInTheirPanels checks that no line crosses the border between two panels.
func TestLinesStayInTheirPanels(t *testing.T) {
	for _, orientation := range []string{"pointy", "flat"} {
		for _, image := range []string{ImageNone, ImageSignal, ImageProcessor} {
			p := draw(t, 3, func(o *Options) { o.Orientation, o.Image, o.Lit = orientation, image, 0.6 })
			inches := func(at point) point { return mul(at, p.o.Pitch) }
			for _, layer := range []hexgrid.Layer{p.metal, p.displays} {
				for _, trace := range layer.FreeTraces {
					first := p.wall.at(inches(trace.Points[0]))
					for i, at := range trace.Points[1:] {
						at, before := inches(at), inches(trace.Points[i])
						if got := p.wall.at(between(before, at, 0.5)); got != first || p.wall.at(at) != first {
							t.Fatalf("%s, %s: a line from %v to %v leaves the panel %v", orientation, image, before, at, first)
						}
					}
				}
				for _, c := range layer.FreeComponents {
					if _, ok := p.find(p.wall.at(inches(c.Center))); !ok {
						t.Fatalf("%s, %s: the dot at %v is in no panel", orientation, image, c.Center)
					}
				}
			}
		}
	}
}

// find returns the panel of a slot.
func (p *picture) find(s slot) (*panel, bool) {
	for _, panel := range p.panels {
		if panel.slot == s {
			return panel, true
		}
	}
	return nil, false
}

// TestPanelsShowTheImage checks which panels are lit and which of them show the image.
func TestPanelsShowTheImage(t *testing.T) {
	count := func(p *picture) (lit, parts int) {
		for _, panel := range p.panels {
			if panel.lit {
				lit++
			}
			if panel.part {
				parts++
			}
		}
		return lit, parts
	}
	for seed := range int64(5) {
		p := draw(t, seed, func(o *Options) { o.Lit, o.ImageShare = 0, 0 })
		if focus, ok := p.find(slot{}); !ok || !focus.part {
			t.Errorf("seed %d: the panel in the middle does not show the image", seed)
		}
		if lit, parts := count(p); lit != parts || lit == len(p.panels) {
			t.Errorf("seed %d: %d of %d panels are lit, and %d show the image", seed, lit, len(p.panels), parts)
		}

		p = draw(t, seed, func(o *Options) { o.Image, o.Lit = ImageNone, 0 })
		if lit, _ := count(p); lit != 0 || len(p.displays.FreeTraces) != 0 {
			t.Errorf("seed %d: %d panels are lit, want none", seed, lit)
		}
		p = draw(t, seed, func(o *Options) { o.Lit, o.ImageShare = 1, 1 })
		if _, parts := count(p); parts != len(p.panels) {
			t.Errorf("seed %d: %d of %d panels show the image, want all", seed, parts, len(p.panels))
		}
	}
}

// TestPosition checks that the middle of the image is on the chosen side, and that its panel fits on
// the canvas.
func TestPosition(t *testing.T) {
	for _, orientation := range []string{"pointy", "flat"} {
		for _, size := range []point{{X: 16, Y: 9}, {X: 12, Y: 18}, {X: 4, Y: 4}} {
			for position, want := range positions {
				p := draw(t, 1, func(o *Options) {
					o.Orientation, o.Position, o.Width, o.Height = orientation, position, size.X, size.Y
				})
				at := p.wall.focus
				if at.X*want.X < 0 || at.Y*want.Y < 0 || want.X == 0 && at.X != 0 || want.Y == 0 && at.Y != 0 {
					t.Errorf("%s, %v, %s: the focus is at %v", orientation, size, position, at)
				}
				if size.X > 4 && (want.X != 0 && at.X == 0 || want.Y != 0 && at.Y == 0) {
					t.Errorf("%s, %v, %s: the focus stays in the center at %v", orientation, size, position, at)
				}
				if p.wall.apothem < size.X/2 && math.Abs(at.X) > size.X/2-p.wall.apothem+1e-9 {
					t.Errorf("%s, %v, %s: the panel at %v does not fit", orientation, size, position, at)
				}
			}
		}
	}
	// A narrow edge leaves less room at the sides.
	p := draw(t, 1, func(o *Options) { o.Width, o.Height, o.TopWidth, o.Position = 16, 9, 6, PositionTopLeft })
	if corner := p.edge.distance(p.wall.focus); corner > -p.wall.apothem {
		t.Errorf("the focus is %g inches from the edge of the outline", -corner)
	}
}

// TestPanelsAtTheEdges checks that a panel of which only a sliver is on the canvas stays dark, unless
// most panels are lit.
func TestPanelsAtTheEdges(t *testing.T) {
	for _, orientation := range []string{"pointy", "flat"} {
		for _, test := range []struct{ lit, needed float64 }{{0.5, 0.4}, {0.9, 0.1}, {1, 0}} {
			dark := 0
			for seed := range int64(5) {
				p := draw(t, seed, func(o *Options) {
					o.Orientation, o.Width, o.Height, o.Lit = orientation, 12, 18, test.lit
				})
				w, h := p.o.Width/2, p.o.Height/2
				canvas := polygonArea([]point{{X: -w, Y: -h}, {X: w, Y: -h}, {X: w, Y: h}, {X: -w, Y: h}}, 0)
				for _, panel := range p.panels {
					visible := p.wall.visible(panel.slot, canvas)
					if panel.lit && panel.far >= 2.05 && visible < test.needed {
						t.Errorf("%s, lit %g, seed %d: a panel is lit, but only %.0f%% of it is visible", orientation, test.lit, seed, 100*visible)
					}
					if !panel.lit {
						dark++
					}
				}
			}
			if (dark == 0) != (test.lit == 1) {
				t.Errorf("%s, lit %g: %d panels are dark", orientation, test.lit, dark)
			}
		}
	}
}

// TestMetalPatterns checks which panels have the same metal design.
func TestMetalPatterns(t *testing.T) {
	for _, orientation := range []string{"pointy", "flat"} {
		for _, pattern := range metalPatterns {
			if pattern == MetalPatternRandom {
				continue
			}
			for seed := range int64(5) {
				p := draw(t, seed, func(o *Options) {
					o.Orientation, o.Width, o.Height, o.MetalPattern = orientation, 12, 18, pattern
				})
				designs := map[int]int{} // of the groups
				for _, panel := range p.panels {
					group, design := p.wall.group(pattern, panel.slot), p.design(panel.slot, nil)
					if other, ok := designs[group]; ok && other != design {
						t.Errorf("%s, %s, seed %d: group %d has two designs", orientation, pattern, seed, group)
					}
					designs[group] = design
				}
				if (len(designs) == 1) != (pattern == MetalPatternUniform) {
					t.Errorf("%s, %s, seed %d: the wall has %d groups", orientation, pattern, seed, len(designs))
				}
				for group, design := range designs {
					next, ok := designs[group+1]
					if ok && (next == design || next+design == framesDesign+shellDesign && (next == shellDesign || next == framesDesign)) {
						t.Errorf("%s, %s, seed %d: the designs %d and %d of consecutive groups look alike", orientation, pattern, seed, design, next)
					}
				}
			}
		}
	}
}

// TestRings checks that each ring is one closed loop of panels that touch each other.
func TestRings(t *testing.T) {
	for _, orientation := range []string{"pointy", "flat"} {
		w := draw(t, 1, func(o *Options) { o.Orientation = orientation }).wall
		// neighbors returns the panels that share a long side with a panel.
		neighbors := func(s slot) []slot {
			odd := s.row & 1
			result := []slot{
				{s.row - 1, s.column + odd - 1}, {s.row - 1, s.column + odd},
				{s.row + 1, s.column + odd - 1}, {s.row + 1, s.column + odd},
			}
			if orientation == "flat" {
				result = append(result, slot{s.row - 2, s.column}, slot{s.row + 2, s.column})
			}
			return result
		}
		rings := map[int][]slot{}
		for row := -30; row <= 30; row++ {
			for column := -30; column <= 30; column++ {
				s := slot{row, column}
				rings[w.ring(s)] = append(rings[w.ring(s)], s)
			}
		}
		if len(rings[0]) != 1 || rings[0][0] != (slot{}) {
			t.Errorf("%s: ring 0 has the panels %v, want only the one at the focus", orientation, rings[0])
		}
		for ring := 1; ring <= 10; ring++ {
			// The loop closes if every panel has two neighbors in it and all of them are connected.
			reached, queue := map[slot]bool{rings[ring][0]: true}, []slot{rings[ring][0]}
			for len(queue) > 0 {
				s := queue[0]
				queue = queue[1:]
				same := 0
				for _, n := range neighbors(s) {
					if w.ring(n) != ring {
						continue
					}
					same++
					if !reached[n] {
						reached[n] = true
						queue = append(queue, n)
					}
				}
				if same != 2 {
					t.Errorf("%s: the panel %v touches %d panels of its ring %d, want 2", orientation, s, same, ring)
				}
			}
			if len(reached) != len(rings[ring]) {
				t.Errorf("%s: ring %d has %d panels, but only %d of them are connected", orientation, ring, len(rings[ring]), len(reached))
			}
		}
	}
}

func TestVisible(t *testing.T) {
	p := draw(t, 1, func(*Options) {})
	s := slot{}
	c := p.wall.center(s)
	// The right side of the canvas goes through the middle of the panel, which is symmetrical.
	half := convex{{normal: point{X: 1}, offset: c.X}}
	for want, canvas := range map[float64]convex{1: p.edge, 0.5: half, 0: {{normal: point{X: 1}, offset: c.X - 2*p.wall.radius}}} {
		if got := p.wall.visible(s, canvas); math.Abs(got-want) > 0.02 {
			t.Errorf("%.2f of the panel is visible, want %g", got, want)
		}
	}
}
