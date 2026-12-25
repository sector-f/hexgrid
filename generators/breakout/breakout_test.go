package breakout

import (
	"context"
	"errors"
	"fmt"
	"math"
	"math/rand"
	"testing"

	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/generators/genopts"
	"github.com/sector-f/hexgrid/internal/gridgeom"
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
	opts.MaxTraceLines = 3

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
		Generator:        "breakout",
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
		{"no chips", func(o *Options) { o.MinChips = 0 }},
		{"inverted chips", func(o *Options) { o.MinChips, o.MaxChips = 5, 4 }},
		{"too many chips", func(o *Options) { o.MaxChips = maxChipCount + 1 }},
		{"tiny chips", func(o *Options) { o.MinChipSize = 1 }},
		{"huge chips", func(o *Options) { o.MaxChipSize = maxChipSizeLimit + 1 }},
		{"negative connectors", func(o *Options) { o.ConnectorCount = -1 }},
		{"too many connectors", func(o *Options) { o.ConnectorCount = maxConnectorCount + 1 }},
		{"pads too close", func(o *Options) { o.MinPadSpacing = 2 }},
		{"inverted spacings", func(o *Options) { o.MinPadSpacing, o.MaxPadSpacing = 5, 4 }},
		{"part share above one", func(o *Options) { o.PartShare = 1.1 }},
		{"wander is not a number", func(o *Options) { o.Wander = math.NaN() }},
		{"negative accent share", func(o *Options) { o.AccentShare = -0.1 }},
		{"tiny reach", func(o *Options) { o.Reach = 0.01 }},
		{"reach above three", func(o *Options) { o.Reach = 3.1 }},
		{"reach is not a number", func(o *Options) { o.Reach = math.NaN() }},
		{"negative rings", func(o *Options) { o.RingCount = -1 }},
		{"too many rings", func(o *Options) { o.RingCount = maxRingCount + 1 }},
		{"scatter above one", func(o *Options) { o.Scatter = 1.1 }},
		{"light above one", func(o *Options) { o.Light.Rings = 1.5 }},
		{"no lines", func(o *Options) { o.MaxTraceLines = 0 }},
		{"too many lines", func(o *Options) { o.MaxTraceLines = maxLineLimit + 1 }},
		{"bundles too wide", func(o *Options) { o.TraceSpacing = 0.05 }},
		{"traces too wide", func(o *Options) { o.MaxTraceLines, o.TraceStrokeWidth = 1, 0.04 }},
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
	opts.MaxTraceLines = maxLineLimit
	if err := opts.Validate(); err != nil {
		t.Errorf("Validate() with the most lines = %v, want nil", err)
	}
}

func TestGenerateRejectsTooSmallCanvas(t *testing.T) {
	for _, size := range []float64{0.1, 0.8} {
		opts := DefaultOptions()
		opts.Width, opts.Height = size, size
		if _, err := Generate(opts); err == nil {
			t.Errorf("expected an error for a canvas of %g inches", size)
		}
	}
}

func TestReportsMissingChips(t *testing.T) {
	opts := DefaultOptions()
	opts.MinChips, opts.MaxChips = 60, 60
	opts.Seed = new(int64(1))
	var notices []string
	ctx := genopts.WithNotices(t.Context(), func(s string) { notices = append(notices, s) })
	d, err := buildBoard(ctx, opts)
	if err != nil {
		t.Fatal(err)
	}
	if len(d.chips) >= 60 || len(notices) != 1 {
		t.Errorf("the board has %d chips and the notices are %q, want fewer chips and one notice", len(d.chips), notices)
	}
}

// TestRandomOptions renders boards with random options and checks them.
func TestRandomOptions(t *testing.T) {
	runs := 250
	if testing.Short() {
		runs = 20
	}
	for seed := range int64(runs) {
		t.Run(fmt.Sprint(seed), func(t *testing.T) {
			t.Parallel()
			rng := rand.New(rand.NewSource(seed))
			o := DefaultOptions()
			o.Seed = &seed
			o.Width, o.Height = 4+8*rng.Float64(), 4+8*rng.Float64()
			o.Pitch = 0.09 + 0.08*rng.Float64()
			if rng.Intn(2) == 0 {
				o.Orientation = "flat"
			}
			if rng.Intn(3) == 0 {
				o.BottomWidth = o.Width * (0.6 + 0.4*rng.Float64())
			}
			o.MinChips = 1 + rng.Intn(5)
			o.MaxChips = o.MinChips + rng.Intn(8)
			o.MinChipSize = 2 + rng.Intn(3)
			o.MaxChipSize = o.MinChipSize + rng.Intn(6)
			o.ConnectorCount = rng.Intn(20)
			o.MinPadSpacing = 3 + rng.Intn(3)
			o.MaxPadSpacing = o.MinPadSpacing + rng.Intn(5)
			o.PartShare, o.Wander, o.AccentShare = rng.Float64(), rng.Float64(), rng.Float64()
			o.MaxTraceLines = 1 + rng.Intn(4)

			d, err := buildBoard(t.Context(), o)
			if err != nil {
				t.Fatal(err)
			}
			checkTree(t, d)
			checkOverlaps(t, d.drawing)
			if _, err := hexgrid.Render(d.scene("")); err != nil {
				t.Error(err)
			}
		})
	}
}

// TestCrowdedJunctions checks a board on which the router often has to join a trace
// next to a junction. The components of the two must not cover the trace between
// them, and Render returns an error if they do.
func TestCrowdedJunctions(t *testing.T) {
	for seed := range int64(12) {
		t.Run(fmt.Sprint(seed), func(t *testing.T) {
			t.Parallel()
			o := DefaultOptions()
			o.Width, o.Height = 14, 6
			o.MinChips, o.MaxChips = 1, 1
			o.ConnectorCount = 12
			o.MinPadSpacing, o.MaxPadSpacing = 3, 3
			o.PartShare = 0.5
			o.Seed = &seed
			if _, err := Generate(o); err != nil {
				t.Error(err)
			}
		})
	}
}

// checkTree checks that every pad connects to a chip, and that the counts along
// the way agree.
func checkTree(t *testing.T, d *design) {
	t.Helper()
	centers := map[cell]int{}
	for i, c := range d.chips {
		centers[d.index(c.center)] = i
	}
	flow, kids := make([]int32, len(d.pads)), make([]int32, len(d.pads))
	for i, kind := range d.pads {
		c := cell(i)
		if d.branch[c] != 0 && d.branch[d.parent[c]] != 0 {
			kids[d.parent[c]]++
			if d.branch[c] != d.branch[d.parent[c]] {
				t.Errorf("the branch changes between %v and its parent", d.position(c))
			}
		}
		if kind == noPad {
			continue
		}
		steps := 0
		for ; d.branch[c] != 0; c = d.parent[c] {
			flow[c]++
			if steps++; steps > len(d.pads) {
				t.Fatalf("the way from the pad at %v never ends", d.position(cell(i)))
			}
		}
		if chip, ok := centers[c]; !ok || steps == 0 {
			t.Errorf("the pad at %v does not connect to a chip", d.position(cell(i)))
		} else if want := (d.branch[i] - 1) / sidesPerChip; int(want) != chip {
			t.Errorf("the pad at %v leads to chip %d, want %d", d.position(cell(i)), chip, want)
		}
	}
	for i := range flow {
		if flow[i] != d.flow[i] || kids[i] != d.kids[i] {
			t.Fatalf("the cell %v has flow %d and %d kids, want %d and %d", d.position(cell(i)), d.flow[i], d.kids[i], flow[i], kids[i])
		}
	}
}

// checkOverlaps checks that no trace passes through a visible component other than
// the chip that it ends at, and that no two traces share a position other than an
// end.
func checkOverlaps(t *testing.T, d *drawing) {
	t.Helper()
	components := make(map[pos]float64)
	for _, l := range d.layers {
		for _, c := range l.Components {
			if c.Hidden {
				continue
			}
			if _, ok := components[c.Position]; ok {
				t.Errorf("two components at %v", c.Position)
			}
			components[c.Position] = c.RadiusScale
		}
	}
	passed := make(map[pos]bool)
	for i, l := range d.layers {
		for _, trace := range l.Traces {
			path := expand(t, trace)
			for _, p := range path[1 : len(path)-1] {
				if _, ok := components[p]; ok {
					t.Errorf("a trace of layer %d passes through the component at %v", i, p)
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

// TestAlmostEveryPadIsConnected checks with the default options that the router
// gives up on very few pads.
func TestAlmostEveryPadIsConnected(t *testing.T) {
	t.Parallel()
	placed, removed := 0, 0
	for seed := range int64(40) {
		o := DefaultOptions()
		o.Seed = &seed
		b := newBoard(o, stageRand(seed, stageGround))
		b.placeConnectors(stageRand(seed, stageConnectors))
		b.placeChips(6, stageRand(seed, stageChips))
		b.placePads(stageRand(seed, stagePads))
		placed += len(b.order)
		n, err := b.route(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		removed += n
	}
	t.Logf("the router gave up on %d of %d pads", removed, placed)
	if removed*200 > placed {
		t.Errorf("the router gave up on %d of %d pads, want at most 0.5%%", removed, placed)
	}
}

// TestTracesRarelyHook checks that few traces turn around on their way to a
// trunk, which means two turns to the same side in a row.
func TestTracesRarelyHook(t *testing.T) {
	t.Parallel()
	hooks, traces := 0, 0
	for seed := range int64(20) {
		o := DefaultOptions()
		o.Seed = &seed
		d, err := buildBoard(t.Context(), o)
		if err != nil {
			t.Fatal(err)
		}
		for i, l := range d.layers {
			for j, trace := range l.Traces {
				if i == baseLayer && j < len(d.connectors) {
					continue
				}
				traces++
				path := expand(t, trace)
				last := 0
				for k := 2; k < len(path); k++ {
					a, _ := latticepath.DirectionIndex(path[k-1].Sub(path[k-2]))
					b, _ := latticepath.DirectionIndex(path[k].Sub(path[k-1]))
					if turn := (b - a + 6) % 6; turn != 0 {
						if turn == last {
							hooks++
							break
						}
						last = turn
					}
				}
			}
		}
	}
	t.Logf("%d of %d traces have a hook", hooks, traces)
	if hooks*50 > traces {
		t.Errorf("%d of %d traces have a hook, want at most 2%%", hooks, traces)
	}
}

func TestAccentShare(t *testing.T) {
	t.Parallel()
	shares := []float64{0, 0.2, 0.5, 1}
	lit, total := make([]int, len(shares)), 0
	for seed := range int64(20) {
		o := DefaultOptions()
		o.Seed = &seed
		d, err := buildBoard(t.Context(), o)
		if err != nil {
			t.Fatal(err)
		}
		for i, share := range shares {
			d.o.AccentShare = share
			d.light(stageRand(seed, stageLight))
			for c, kind := range d.pads {
				if kind != noPad && d.lit[d.branch[c]-1] {
					lit[i]++
				}
			}
		}
		for _, kind := range d.pads {
			if kind != noPad {
				total++
			}
		}
	}
	for i, share := range shares {
		if got := float64(lit[i]) / float64(total); math.Abs(got-share) > 0.08 {
			t.Errorf("%.2f of the pads have the accent color, want about %.2f", got, share)
		}
	}
}

// TestConnectorsLieAtTheEdges checks that both orientations get connectors.
func TestConnectorsLieAtTheEdges(t *testing.T) {
	t.Parallel()
	for _, orientation := range []string{"pointy", "flat"} {
		for seed := range int64(10) {
			o := DefaultOptions()
			o.Orientation = orientation
			o.Seed = &seed
			d, err := buildBoard(t.Context(), o)
			if err != nil {
				t.Fatal(err)
			}
			if len(d.connectors) != o.ConnectorCount {
				t.Errorf("%s, seed %d: %d connectors, want %d", orientation, seed, len(d.connectors), o.ConnectorCount)
			}
			for _, c := range d.connectors {
				corner := gridgeom.PositionToPoint(c.bracket[len(c.bracket)/2].Q, c.bracket[len(c.bracket)/2].R, o.Width, o.Height, o.Pitch, o.Orientation)
				edge := min(corner.Y, o.Height-corner.Y)
				if orientation == "flat" {
					edge = min(corner.X, o.Width-corner.X)
				}
				if edge > 7*o.Pitch {
					t.Errorf("%s, seed %d: a connector is %g inches from the edge", orientation, seed, edge)
				}
			}
		}
	}
}
