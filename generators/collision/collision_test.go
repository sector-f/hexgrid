package collision

import (
	"context"
	"errors"
	"math"
	"testing"

	"github.com/sector-f/hexgrid"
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
	opts.Jets = 2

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
		Generator:        "collision",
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
		{"unknown orientation", func(o *Options) { o.Orientation = "round" }},
		{"small detector", func(o *Options) { o.Size = 0.2 }},
		{"large detector", func(o *Options) { o.Size = 1.1 }},
		{"negative jets", func(o *Options) { o.Jets = -1 }},
		{"too many jets", func(o *Options) { o.Jets = MaxJets + 1 }},
		{"negative tracks", func(o *Options) { o.Tracks = -0.1 }},
		{"too many tracks", func(o *Options) { o.Tracks = 1.1 }},
		{"negative bars", func(o *Options) { o.BarHeight = -0.1 }},
		{"high bars", func(o *Options) { o.BarHeight = 0.7 }},
		{"negative chambers", func(o *Options) { o.Chambers = -1 }},
		{"too many chambers", func(o *Options) { o.Chambers = MaxChambers + 1 }},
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

// each calls check for pictures with different sizes, orientations, and numbers of jets.
func each(t *testing.T, check func(t *testing.T, p *picture)) {
	t.Helper()
	for seed := range int64(40) {
		o := DefaultOptions()
		o.Seed = &seed
		o.Jets = int(seed) % (MaxJets + 1)
		o.Size = []float64{0.7, 0.4, 0.95, 0.6, 0.8}[seed%5]
		o.Tracks = []float64{0.5, 1, 0.1}[seed%3]
		o.BarHeight = []float64{0.3, 0.6, 0, 0.15, 0.3, 0.45, 0.3}[seed%7]
		if seed%2 == 1 {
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

// TestHotTracksLeadToHotBars checks that hot bars are only in front of jets, that each of
// them has a track, and that all tracks end at the wall.
func TestHotTracksLeadToHotBars(t *testing.T) {
	hot := 0
	each(t, func(t *testing.T, p *picture) {
		sectionsWithHotBars := map[int]bool{}
		for _, s := range p.spots {
			if !p.isHot(s) {
				continue
			}
			hot++
			sectionsWithHotBars[s.section] = true
			if !p.canBeHot(s) {
				t.Errorf("the hot bar at %v is not in front of a jet", s)
			}
			if p.tracks[s] == nil {
				t.Errorf("the hot bar at %v has no track", s)
			}
		}
		if len(sectionsWithHotBars) > MaxJets {
			t.Errorf("%d sections have hot bars, want at most %d", len(sectionsWithHotBars), MaxJets)
		}
		for s, path := range p.tracks {
			end := path[len(path)-1]
			if r := end.Radius(); r >= float64(p.wall) || r < float64(p.wall)-1.1 {
				t.Errorf("the track to %v ends at the radius %g, and the wall is at %d", s, r, p.wall)
			}
			if want := sixfold.Channel(s.section, s.channel, p.wall-1); sixfold.Apart(end, want) > 1 {
				t.Errorf("the track to %v ends at %v, want about %v", s, end, want)
			}
			for i, at := range path {
				if at.Radius() < vertexSize/2.0 || i > 0 && sixfold.Apart(at, path[i-1]) > 1+1e-9 {
					t.Errorf("the track to %v runs through %v", s, at)
				}
			}
		}
	})
	if hot == 0 {
		t.Error("no picture has hot bars")
	}
}

// TestOtherTracksHaveTwins checks that the tracks that are not hot come in pairs.
func TestOtherTracksHaveTwins(t *testing.T) {
	each(t, func(t *testing.T, p *picture) {
		for s := range p.tracks {
			if twin := (spot{s.section, -s.channel}); !p.isHot(s) && p.tracks[twin] == nil {
				t.Errorf("the track to %v has no twin", s)
			}
		}
	})
}

func TestDotsKeepTheirDistance(t *testing.T) {
	each(t, func(t *testing.T, p *picture) {
		for i, a := range p.dots {
			for _, b := range p.dots[:i] {
				if sixfold.Apart(a, b) < 1.1 {
					t.Errorf("the dots at %v and %v touch", a, b)
				}
			}
		}
	})
}

// TestBrightLinesLeaveInThreeDirections checks that the hot tracks and the curl leave the
// middle in three directions at most.
func TestBrightLinesLeaveInThreeDirections(t *testing.T) {
	curls := 0
	each(t, func(t *testing.T, p *picture) {
		directions := map[int]bool{}
		for s := range p.tracks {
			if p.isHot(s) {
				directions[s.section] = true
			}
		}
		n := len(directions)
		if p.curled {
			curls++
			n++
		}
		if n > 3 {
			t.Errorf("bright lines leave in %d directions", n)
		}
	})
	if curls == 0 {
		t.Error("no picture has a curl")
	}
}

// TestBrightTracksDoNotSpin checks that the bright tracks of a picture do not all bend the
// same way. A track bends to the side of its section on which it ends.
func TestBrightTracksDoNotSpin(t *testing.T) {
	threeSections := 0
	for seed := range int64(300) {
		o := DefaultOptions()
		o.Seed, o.Jets = &seed, 2+int(seed%2)
		p, err := newPicture(t.Context(), o)
		if err != nil {
			t.Fatal(err)
		}
		sides := map[int]map[int]bool{}
		for s := range p.tracks {
			if p.isHot(s) {
				if sides[s.section] == nil {
					sides[s.section] = map[int]bool{}
				}
				sides[s.section][min(1, max(-1, s.channel))] = true
			}
		}
		left, right := 0, 0
		for _, side := range sides {
			if !side[1] {
				left++
			}
			if !side[-1] {
				right++
			}
		}
		if len(sides) == 3 {
			threeSections++
		}
		if left > 2 || right > 2 {
			t.Errorf("seed %d: all bright tracks bend the same way", seed)
		}
	}
	if threeSections == 0 {
		t.Error("no picture has bright tracks in three sections")
	}
}

// TestCurlIsWhole checks that the curl fits inside the wall in every direction.
func TestCurlIsWhole(t *testing.T) {
	each(t, func(t *testing.T, p *picture) {
		for direction := range sections {
			for _, turn := range []int{1, 5} {
				path := p.curl(direction, turn, p.wall/2)
				if len(path) < 7 {
					t.Errorf("the curl in direction %d has %d points", direction, len(path))
				}
				for _, at := range path {
					if at.Radius() > float64(p.wall)-1 {
						t.Errorf("the curl in direction %d leaves the detector", direction)
					}
				}
			}
		}
	})
}

// TestFirstJetHasRoom checks that every default picture has a hot bar.
func TestFirstJetHasRoom(t *testing.T) {
	for seed := range int64(100) {
		o := DefaultOptions()
		o.Seed = &seed
		p, err := newPicture(t.Context(), o)
		if err != nil {
			t.Fatal(err)
		}
		hot := 0
		for _, s := range p.spots {
			if p.isHot(s) {
				hot++
			}
		}
		if hot == 0 {
			t.Errorf("seed %d has no hot bar", seed)
		}
	}
}

func TestJets(t *testing.T) {
	counts := map[int]bool{}
	for seed := range int64(40) {
		o := DefaultOptions()
		o.Seed, o.Jets = &seed, int(seed%2)*2
		p, err := newPicture(t.Context(), o)
		if err != nil {
			t.Fatal(err)
		}
		if o.Jets != 0 && len(p.jets) != o.Jets {
			t.Errorf("there are %d jets, want %d", len(p.jets), o.Jets)
		}
		if o.Jets == 0 {
			counts[len(p.jets)] = true
		}
		if n := len(p.scene("").Layers); n > maxLayers {
			t.Errorf("seed %d gives %d layers, want at most %d", seed, n, maxLayers)
		}
	}
	if len(counts) != MaxJets {
		t.Errorf("the seeds give the numbers of jets %v, want 1 to %d", counts, MaxJets)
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
