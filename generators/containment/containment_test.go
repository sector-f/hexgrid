package containment

import (
	"context"
	"errors"
	"math"
	"slices"
	"testing"

	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/generators/genopts"
	"github.com/sector-f/hexgrid/internal/sixfold"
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
	opts.Specimen = SpecimenSixWay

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
		Generator:        "containment",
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
		{"zero width", func(o *Options) { o.Width = 0 }},
		{"no size", func(o *Options) { o.Size = math.NaN() }},
		{"lines wider than their gaps", func(o *Options) { o.TraceStrokeWidth = o.Pitch / 2 }},
		{"pointy orientation", func(o *Options) { o.Orientation = "pointy" }},
		{"unknown specimen", func(o *Options) { o.Specimen = "cat" }},
		{"unknown magnets", func(o *Options) { o.Magnets = "fridge" }},
		{"small opening", func(o *Options) { o.Size = 0.1 }},
		{"large opening", func(o *Options) { o.Size = 1 }},
		{"negative damage", func(o *Options) { o.Damaged = -2 }},
		{"too much damage", func(o *Options) { o.Damaged = Sections + 1 }},
		{"lines too close", func(o *Options) { o.MinLineSpacing = 1 }},
		{"inverted line spacing", func(o *Options) { o.MinLineSpacing, o.MaxLineSpacing = 5, 4 }},
		{"lines too far apart", func(o *Options) { o.MaxLineSpacing = 9 }},
		{"wide cables", func(o *Options) { o.TraceSpacing = o.Pitch }},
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
		t.Error("a canvas that is too small gives no error")
	}
}

// maxLayers is the number of layers that the editor accepts.
const maxLayers = 32

// each calls check for pictures with every specimen, every place of the magnets, and
// different sizes.
func each(t *testing.T, check func(t *testing.T, p *picture)) {
	t.Helper()
	for seed := range int64(40) {
		o := DefaultOptions()
		o.Seed = &seed
		o.Specimen = []string{SpecimenMirrored, SpecimenThreeWay, SpecimenSixWay, SpecimenCrystal}[seed%4]
		o.Magnets = []string{MagnetsAuto, MagnetsSides, MagnetsCorners}[seed%3]
		o.Size = []float64{0.5, 0.35, 0.8, 0.6, 0.45}[seed%5]
		if seed%7 == 6 {
			o.Width, o.Height = o.Height, o.Width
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

// specimenPoints returns the positions of the traces and the sizes of the components in
// the opening.
func specimenPoints(p *picture) (lines map[sixfold.Point]bool, parts map[sixfold.Point]float64) {
	lines, parts = map[sixfold.Point]bool{}, map[sixfold.Point]float64{}
	for _, layer := range p.scene("").Layers {
		for _, c := range layer.Components {
			if at := sixfold.PointAt(c.Position); !c.Hidden && at.Radius() < float64(p.gap)-2.5 {
				parts[at] = max(parts[at], c.RadiusScale)
			}
		}
		for _, trace := range layer.Traces {
			at := trace.Start
			for _, next := range trace.Path {
				steps, off := at.DistanceTo(next), next.Sub(at)
				for k := range steps + 1 {
					q := sixfold.PointAt(at.Add(hexgrid.GridPosition{Q: off.Q * k / steps, R: off.R * k / steps}))
					if q.Radius() < float64(p.gap)-2.5 {
						lines[q] = true
					}
				}
				at = next
			}
		}
	}
	return lines, parts
}

// TestSpecimensAreSymmetric checks that every specimen looks the same in a mirror.
func TestSpecimensAreSymmetric(t *testing.T) {
	each(t, func(t *testing.T, p *picture) {
		lines, parts := specimenPoints(p)
		if len(parts) < 7 {
			t.Errorf("the specimen has %d parts, want at least 7", len(parts))
		}
		specimen := p.specimen
		if specimen == SpecimenCrystal {
			specimen = SpecimenSixWay
		}
		for at, size := range parts {
			for _, q := range images(specimen, at) {
				if math.Abs(parts[q]-size) > 1e-9 {
					t.Errorf("the part at %v has the size %g, but the one at %v has the size %g", at, size, q, parts[q])
				}
			}
		}
		for at := range lines {
			for _, q := range images(specimen, at) {
				if !lines[q] {
					t.Errorf("a limb runs through %v but not through %v", at, q)
				}
			}
		}
	})
}

// TestImagesIncludeAMirrorImage checks that every kind of symmetry includes a reflection.
func TestImagesIncludeAMirrorImage(t *testing.T) {
	at := sixfold.Point{Column: 2, Row: -5}
	for specimen, want := range map[string]int{SpecimenMirrored: 2, SpecimenThreeWay: 6, SpecimenSixWay: 12} {
		all := images(specimen, at)
		if len(all) != want || !slices.Contains(all, at.Flip()) {
			t.Errorf("%s: %v has the images %v, want %d with a mirror image", specimen, at, all, want)
		}
	}
}

// TestMachineStaysOutOfTheOpening checks that nothing touches the specimen.
func TestMachineStaysOutOfTheOpening(t *testing.T) {
	each(t, func(t *testing.T, p *picture) {
		for _, layer := range p.scene("").Layers {
			for _, c := range layer.Components {
				if c.Hidden || c.Position == (hexgrid.GridPosition{}) {
					continue
				}
				at := sixfold.PointAt(c.Position)
				near := at.Radius() - c.RadiusScale*math.Sqrt(3)/2
				far := at.Radius() + c.RadiusScale*math.Sqrt(3)/2
				if near < float64(p.gap)-1.5 && far > float64(p.gap)-2 {
					t.Errorf("the hexagon at %v reaches from the machine to the specimen", at)
				}
			}
		}
	})
}

// TestMagnetsFit checks that all magnets are on the canvas and that nothing covers them.
func TestMagnetsFit(t *testing.T) {
	seen := 0
	each(t, func(t *testing.T, p *picture) {
		seen += len(p.magnets)
		if n := len(p.magnets); n != 0 && n != Sections {
			t.Errorf("there are %d magnets, want none or %d", n, Sections)
		}
		for _, m := range p.magnets {
			if !p.o.inside(m.at, m.size/2*p.o.Pitch) {
				t.Errorf("the magnet at %v is not entirely on the canvas", m.at)
			}
			for i, cable := range p.cables {
				if len(cable) < 5 {
					t.Errorf("cable %d has %d points", i, len(cable))
				}
			}
		}
		for _, layer := range p.scene("").Layers {
			for _, c := range layer.Components {
				at := sixfold.PointAt(c.Position)
				for _, m := range p.magnets {
					if !c.Hidden && at != m.at && c.Position != (hexgrid.GridPosition{}) && c.RadiusScale < 5 && sixfold.Apart(at, m.at) < (m.size+c.RadiusScale*math.Sqrt(3))/2 {
						t.Errorf("a hexagon at %v covers the magnet at %v", at, m.at)
					}
				}
			}
		}
	})
	if seen == 0 {
		t.Error("no picture has magnets")
	}
}

// TestNoRoomForMagnets checks that a notice says so if there is no room for magnets.
func TestNoRoomForMagnets(t *testing.T) {
	missing := 0
	for seed := range int64(20) {
		o := DefaultOptions()
		o.Width = o.Height
		o.Seed, o.Size, o.Magnets = &seed, maxSize, MagnetsCorners
		var notices []string
		p, err := newPicture(genopts.WithNotices(t.Context(), func(n string) { notices = append(notices, n) }), o)
		if err != nil {
			t.Fatal(err)
		}
		if (len(p.magnets) == 0) != (len(notices) == 1) {
			t.Errorf("seed %d: there are %d magnets and the notices %q", seed, len(p.magnets), notices)
		}
		missing += len(notices)
	}
	if missing == 0 {
		t.Error("every picture has room for magnets")
	}
}

func TestDamagedSections(t *testing.T) {
	for damaged := range Sections + 1 {
		o := DefaultOptions()
		o.Seed, o.Damaged = new(int64(3)), damaged
		p, err := newPicture(t.Context(), o)
		if err != nil {
			t.Fatal(err)
		}
		if n := p.damagedCount(); n != damaged {
			t.Errorf("%d sections are damaged, want %d", n, damaged)
		}
	}
}

// TestSeedsVary checks that the seed chooses among all specimens and places, and that no
// picture has more layers than the editor accepts.
func TestSeedsVary(t *testing.T) {
	specimens, magnets, damaged := map[string]bool{}, map[bool]bool{}, map[int]bool{}
	for seed := range int64(60) {
		o := DefaultOptions()
		o.Seed, o.Specimen = &seed, SpecimenAuto
		o.Damaged = int(seed%8) - 1
		p, err := newPicture(t.Context(), o)
		if err != nil {
			t.Fatal(err)
		}
		specimens[p.specimen], magnets[len(p.magnets) > 0], damaged[p.damagedCount()] = true, true, true
		if n := len(p.scene("").Layers); n > maxLayers {
			t.Errorf("seed %d gives %d layers, want at most %d", seed, n, maxLayers)
		}
	}
	if len(specimens) != 4 || len(magnets) != 2 || len(damaged) != Sections+1 {
		t.Errorf("60 seeds give the specimens %v, magnets %v, and damaged sections %v", specimens, magnets, damaged)
	}
}

// TestLinesStopAtTheFrontHexagon checks that the largest hexagon at the end of a line is
// in front of the others, because the editor stops the line at the front one.
func TestLinesStopAtTheFrontHexagon(t *testing.T) {
	each(t, func(t *testing.T, p *picture) {
		front := map[hexgrid.GridPosition]float64{}
		layers := p.scene("").Layers
		for _, layer := range layers {
			for _, c := range layer.Components {
				if !c.Hidden {
					front[c.Position] = c.RadiusScale
				}
			}
		}
		for _, layer := range layers {
			for _, c := range layer.Components {
				if c.Hidden && front[c.Position] != c.RadiusScale {
					t.Errorf("a line stops at a hexagon of the size %g at %v, but the front one has the size %g", c.RadiusScale, c.Position, front[c.Position])
				}
			}
		}
	})
}
