package console

import (
	"context"
	"errors"
	"fmt"
	"math"
	"math/rand"
	"slices"
	"testing"

	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/generators/genopts"
	"github.com/sector-f/hexgrid/internal/svgtest"
)

var arrangements = []string{ArrangementMosaic, ArrangementHero, ArrangementCore, ArrangementCockpit, ArrangementRack}

// build lays out a console with normalized options.
func build(t *testing.T, o Options, seed int64) *console {
	t.Helper()
	o.Seed = &seed
	o, err := normalizeOptions(o)
	if err != nil {
		t.Fatal(err)
	}
	c, err := buildConsole(t.Context(), o)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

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
	opts.Arrangement = ArrangementCockpit
	opts.Wiring = WiringAll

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
		Generator:        "console",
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
		{"flat orientation", func(o *Options) { o.Orientation = "flat" }},
		{"zero width", func(o *Options) { o.Width = 0 }},
		{"unknown arrangement", func(o *Options) { o.Arrangement = "desk" }},
		{"unknown wiring", func(o *Options) { o.Wiring = "some" }},
		{"unknown main display", func(o *Options) { o.MainDisplay = "clock" }},
		{"no panels", func(o *Options) { o.PanelCount = 0 }},
		{"huge panel count", func(o *Options) { o.PanelCount = math.MaxInt }},
		{"narrow gap", func(o *Options) { o.Gap = 1 }},
		{"wide gap", func(o *Options) { o.Gap = 11 }},
		{"empty ribbons", func(o *Options) { o.RibbonLines = 0 }},
		{"inverted accent shares", func(o *Options) { o.MinAccentShare, o.MaxAccentShare = 0.6, 0.5 }},
		{"negative accent share", func(o *Options) { o.MinAccentShare = -0.1 }},
		{"accent share NaN", func(o *Options) { o.MaxAccentShare = math.NaN() }},
		{"unpowered share above one", func(o *Options) { o.MaxUnpoweredShare = 1.1 }},
		{"negative weight", func(o *Options) { o.VentWeight = -1 }},
		{"huge weight", func(o *Options) { o.ScopeWeight = math.MaxInt }},
		{"all weights zero", func(o *Options) { setWeights(o, 0) }},
		{"zero label size", func(o *Options) { o.LabelFontSize = 0 }},
		{"bundles too wide", func(o *Options) { o.TraceSpacing = 0.1 }},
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

// weightFields returns pointers to the weights of o.
func weightFields(o *Options) []*int {
	return []*int{
		&o.ButtonWeight, &o.KeypadWeight, &o.LampWeight, &o.MeterWeight, &o.BarWeight, &o.SliderWeight,
		&o.ScopeWeight, &o.RadarWeight, &o.DiagramWeight, &o.LogWeight, &o.VentWeight, &o.PatchWeight,
	}
}

func setWeights(o *Options, weight int) {
	for _, w := range weightFields(o) {
		*w = weight
	}
}

func TestGenerateRejectsTooSmallCanvas(t *testing.T) {
	for _, arrangement := range arrangements {
		for _, size := range []float64{0.05, 0.3, 1} {
			opts := DefaultOptions()
			opts.Arrangement = arrangement
			opts.Width, opts.Height = size, size
			if _, err := Generate(opts); err == nil {
				t.Errorf("%s: expected an error for a canvas of %g inches", arrangement, size)
			}
		}
	}
}

func randomOptions(rng *rand.Rand) Options {
	o := DefaultOptions()
	o.Width, o.Height = 5+10*rng.Float64(), 5+10*rng.Float64()
	o.Pitch = 0.1 + 0.06*rng.Float64()
	switch rng.Intn(4) {
	case 0:
		o.BottomWidth = o.Width * (0.4 + 0.6*rng.Float64())
	case 1:
		o.TopWidth = o.Width * (0.4 + 0.6*rng.Float64())
	}
	o.Arrangement = arrangements[rng.Intn(len(arrangements))]
	o.Wiring = []string{WiringPatchBays, WiringPatchBays, WiringAll, WiringNone}[rng.Intn(4)]
	o.MainDisplay = []string{MainDisplayAuto, MainDisplayRadar, MainDisplayDiagram, MainDisplayScopes}[rng.Intn(4)]
	o.PanelCount = 1 + rng.Intn(60)
	o.Gap = 2 + rng.Intn(9)
	o.RibbonLines = 1 + rng.Intn(6)
	o.MinAccentShare = rng.Float64()
	o.MaxAccentShare = o.MinAccentShare + (1-o.MinAccentShare)*rng.Float64()
	o.MaxUnpoweredShare = rng.Float64()
	for _, w := range weightFields(&o) {
		*w = rng.Intn(3)
	}
	o.PatchWeight++
	o.LabelFontSize = 4 + 8*rng.Float64()
	return o
}

// TestRandomOptions renders consoles with random options, and it checks that the
// parts of each console do not overlap.
func TestRandomOptions(t *testing.T) {
	runs := 100
	if testing.Short() {
		runs = 20
	}
	for seed := range int64(runs) {
		t.Run(fmt.Sprint(seed), func(t *testing.T) {
			t.Parallel()
			o := randomOptions(rand.New(rand.NewSource(seed)))
			c := build(t, o, seed)
			scene := c.scene("")
			if _, err := hexgrid.BuildGeometry(scene); err != nil {
				t.Errorf("%+v: %v", o, err)
			}
			checkOverlaps(t, scene)
		})
	}
}

// checkOverlaps checks that no two components share a position, that no trace
// passes through a visible component, and that no two traces share a position
// other than an end.
func checkOverlaps(t *testing.T, scene hexgrid.Scene) {
	t.Helper()
	components := make(map[pos]bool)
	for _, l := range scene.Layers {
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
	passed := make(map[pos]bool)
	for _, l := range scene.Layers {
		for _, trace := range l.Traces {
			path := expand(trace)
			for _, p := range path[1 : len(path)-1] {
				if components[p] {
					t.Errorf("a trace of the %s layer passes through the component at %v", l.Name, p)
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
func expand(trace hexgrid.GridTrace) []pos {
	path := []pos{trace.Start}
	for _, waypoint := range trace.Path {
		path = append(path, straight(path[len(path)-1], waypoint)[1:]...)
	}
	return path
}

// TestArrangementsFitCommonCanvases checks that no arrangement falls back to a
// mosaic on the usual shapes of wallpapers and posters.
func TestArrangementsFitCommonCanvases(t *testing.T) {
	for _, size := range [][2]float64{{10, 8}, {16, 9}, {12, 16}, {18, 24}} {
		for _, arrangement := range arrangements {
			t.Run(fmt.Sprintf("%s on %g × %g", arrangement, size[0], size[1]), func(t *testing.T) {
				t.Parallel()
				o := DefaultOptions()
				o.Width, o.Height = size[0], size[1]
				o.Arrangement, o.Wiring = arrangement, WiringNone
				for seed := range int64(10) {
					if c := build(t, o, seed); c.arrangement != arrangement {
						t.Errorf("seed %d: the arrangement is %s", seed, c.arrangement)
					}
				}
			})
		}
	}
}

func TestArrangementFallsBackWithANote(t *testing.T) {
	o := DefaultOptions()
	o.Width, o.Height = 5, 14
	o.Arrangement = ArrangementCore
	o.Seed = new(int64(1))
	var notes []string
	ctx := genopts.WithNotices(t.Context(), func(note string) { notes = append(notes, note) })
	if _, err := GenerateScene(ctx, o); err != nil {
		t.Fatal(err)
	}
	if len(notes) != 1 {
		t.Errorf("notes = %q, want one about the arrangement", notes)
	}
}

// TestWiringKeepsThePanels checks that the wiring changes neither the panels nor
// their colors, and that it changes only the contents of the patch panels.
func TestWiringKeepsThePanels(t *testing.T) {
	for seed := range int64(20) {
		t.Run(fmt.Sprint(seed), func(t *testing.T) {
			t.Parallel()
			o := DefaultOptions()
			o.Wiring = WiringNone
			none := build(t, o, seed)
			for _, wiring := range []string{WiringPatchBays, WiringAll} {
				o.Wiring = wiring
				c := build(t, o, seed)
				if len(c.panels) != len(none.panels) {
					t.Fatalf("%s has %d panels, want %d", wiring, len(c.panels), len(none.panels))
				}
				for i, p := range c.panels {
					q := none.panels[i]
					if p.top != q.top || p.bottom != q.bottom || p.left != q.left || p.right != q.right || p.accent != q.accent || p.unpowered != q.unpowered {
						t.Errorf("%s changes panel %d", wiring, i)
					}
					if p.kind != q.kind && p.kind != patch && q.kind != patch {
						t.Errorf("%s changes the instrument of panel %d from %d to %d", wiring, i, q.kind, p.kind)
					}
				}
			}
		})
	}
}

// TestPatchBaysJoinPanelsOfOneColor checks that every ribbon ends at one patch bay
// and that the bay and its panels have the same color, except in a rack, whose rows
// have their own colors.
func TestPatchBaysJoinPanelsOfOneColor(t *testing.T) {
	ribbons := 0
	for _, arrangement := range arrangements {
		for seed := range int64(6) {
			o := DefaultOptions()
			o.Arrangement = arrangement
			c := build(t, o, seed)
			ribbons += len(c.ribbons)
			for _, r := range c.ribbons {
				a, b := c.panels[r.a.panel], c.panels[r.b.panel]
				if a.bay == b.bay {
					t.Errorf("%s, seed %d: a ribbon joins panels with bay = %v and %v", arrangement, seed, a.bay, b.bay)
				}
				if arrangement != ArrangementRack && a.accent != b.accent {
					t.Errorf("%s, seed %d: a ribbon joins panels of different colors", arrangement, seed)
				}
				if a.unpowered || b.unpowered {
					t.Errorf("%s, seed %d: a ribbon ends at a panel without power", arrangement, seed)
				}
				if len(r.paths) < 2 {
					t.Errorf("%s, seed %d: a ribbon has %d traces, want at least 2", arrangement, seed, len(r.paths))
				}
			}
		}
	}
	if ribbons < 60 {
		t.Errorf("30 consoles have only %d ribbons", ribbons)
	}
}

func TestCockpitIsSymmetric(t *testing.T) {
	o := DefaultOptions()
	o.Arrangement = ArrangementCockpit
	for seed := range int64(10) {
		c := build(t, o, seed)
		twins := 0
		for _, p := range c.panels {
			if p.twin == nil {
				continue
			}
			twins++
			q := p.twin
			if p.leftAt(p.top) != -q.rightAt(q.top) || p.rightAt(p.bottom) != -q.leftAt(q.bottom) || p.accent != q.accent || p.unpowered != q.unpowered || p.kind != q.kind {
				t.Errorf("seed %d: a panel is not the mirror image of its twin", seed)
			}
		}
		if twins == 0 {
			t.Errorf("seed %d: the cockpit has no mirrored panels", seed)
		}
	}
}

func TestRackRowsHoldOneInstrument(t *testing.T) {
	o := DefaultOptions()
	o.Arrangement = ArrangementRack
	for seed := range int64(20) {
		kinds := make(map[int]kind)
		for _, p := range build(t, o, seed).panels {
			if k, ok := kinds[p.row]; ok && k != p.kind {
				t.Errorf("seed %d: row %d holds the instruments %d and %d", seed, p.row, k, p.kind)
			}
			kinds[p.row] = p.kind
		}
	}
}

// TestSharesFollowTheOptions checks that the accent color and the power cover about
// as much as the options ask for.
func TestSharesFollowTheOptions(t *testing.T) {
	for _, share := range []float64{0, 0.3, 0.7, 1} {
		o := DefaultOptions()
		o.Width, o.Height, o.PanelCount = 16, 12, 40
		o.Arrangement = ArrangementMosaic
		o.Wiring = WiringNone
		o.MinAccentShare, o.MaxAccentShare = share, share
		o.MinUnpoweredShare, o.MaxUnpoweredShare = share, share
		for seed := range int64(5) {
			c := build(t, o, seed)
			dark, accent, total := 0, 0.0, 0.0
			for _, p := range c.panels {
				if p.unpowered {
					dark++
					continue
				}
				total += p.weight()
				if p.accent {
					accent += p.weight()
				}
			}
			if got := float64(dark) / float64(len(c.panels)); math.Abs(got-share) > 0.05 {
				t.Errorf("seed %d: %.2f of the panels have no power, want about %g", seed, got, share)
			}
			if share < 1 && math.Abs(accent/total-share) > 0.16 {
				t.Errorf("seed %d: the accent color covers %.2f, want about %g", seed, accent/total, share)
			}
		}
	}
	o := DefaultOptions()
	o.MinAccentShare, o.MaxAccentShare = 1, 1
	for i, p := range build(t, o, 1).panels {
		if !p.unpowered && !p.accent {
			t.Errorf("panel %d has the base color, want only the accent color", i)
		}
	}
}

// TestWeightsSelectTheInstruments checks that a kind with a weight of zero appears
// only where nothing else fits, and that a kind with a positive weight appears.
func TestWeightsSelectTheInstruments(t *testing.T) {
	o := DefaultOptions()
	setWeights(&o, 0)
	o.ScopeWeight, o.KeypadWeight = 1, 1
	o.Arrangement, o.Wiring, o.MainDisplay = ArrangementMosaic, WiringNone, MainDisplayScopes
	for seed := range int64(5) {
		var kinds []kind
		for _, p := range build(t, o, seed).panels {
			kinds = append(kinds, p.kind)
		}
		other := slices.IndexFunc(kinds, func(k kind) bool { return k != scope && k != keypad })
		if other >= 0 {
			t.Errorf("seed %d: panel %d shows instrument %d, which has a weight of zero", seed, other, kinds[other])
		}
		if !slices.Contains(kinds, scope) || !slices.Contains(kinds, keypad) {
			t.Errorf("seed %d: the instruments are %v, want scopes and keypads", seed, kinds)
		}
	}
}

func TestLabelsAreOptional(t *testing.T) {
	count := func(o Options) int {
		o.Seed = new(int64(3))
		scene, err := GenerateScene(t.Context(), o)
		if err != nil {
			t.Fatal(err)
		}
		n := 0
		for _, l := range scene.Layers {
			n += len(l.Labels)
		}
		return n
	}
	o := DefaultOptions()
	if count(o) < 3 {
		t.Errorf("the default console asks for %d labels, want at least 3", count(o))
	}
	o.Labels = false
	if n := count(o); n != 0 {
		t.Errorf("a console without labels asks for %d labels", n)
	}
}

func TestRouteReportsBlockedGoals(t *testing.T) {
	o, err := normalizeOptions(DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}
	b := newBoard(o)
	goal := pos{Q: 6, R: -2}
	cost := pathCost{step: 1, turn: 3, limit: 100, extra: func(int) int { return 0 }}
	path, _ := b.route(pos{}, func(at int) bool { return at == b.index(goal) }, cost)
	if len(path) != goal.DistanceTo(pos{})+1 || path[0] != (pos{}) || path[len(path)-1] != goal {
		t.Errorf("path = %v, want a shortest path to %v", path, goal)
	}
	cost.extra = func(int) int { return -1 }
	if path, _ := b.route(pos{}, func(at int) bool { return at == b.index(goal) }, cost); path != nil {
		t.Errorf("path = %v through blocked cells, want none", path)
	}
}

// TestBoardIndexIsReversible checks that index gives each position of the board
// its own number and that position reverses it.
func TestBoardIndexIsReversible(t *testing.T) {
	o, err := normalizeOptions(DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}
	o.BottomWidth = 6.3
	b := newBoard(o)
	for r := -b.bottom; r <= b.bottom; r++ {
		for x := -b.limit(r); x <= b.limit(r); x += 2 {
			p := cell(x, r)
			if xOf(p) != x {
				t.Fatalf("cell(%d, %d) has x = %d", x, r, xOf(p))
			}
			at := b.index(p)
			if at < 0 || at >= len(b.owner) || b.position(at) != p {
				t.Fatalf("index(%v) = %d, whose position is %v", p, at, b.position(at))
			}
		}
	}
}
