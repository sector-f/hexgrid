package city

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"math"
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
	opts.AccentGlow = true
	opts.Layout = LayoutBlock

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
		Generator:        "city",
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
		{"unknown layout", func(o *Options) { o.Layout = "tower" }},
		{"no districts", func(o *Options) { o.DistrictCount = 0 }},
		{"negative weight", func(o *Options) { o.ParkWeight = -1 }},
		{"huge weight", func(o *Options) { o.DataWeight = math.MaxInt }},
		{"all weights zero", func(o *Options) {
			o.DowntownWeight, o.HousingWeight, o.IndustrialWeight, o.DataWeight, o.ParkWeight = 0, 0, 0, 0, 0
		}},
		{"no buildings", func(o *Options) { o.MinBuildings = 0 }},
		{"inverted buildings", func(o *Options) { o.MinBuildings, o.MaxBuildings = 5, 4 }},
		{"height of one", func(o *Options) { o.MinHeight = 1 }},
		{"inverted heights", func(o *Options) { o.MinHeight, o.MaxHeight = 9, 8 }},
		{"height above the limit", func(o *Options) { o.MaxHeight = maxHeightLimit + 1 }},
		{"narrow streets", func(o *Options) { o.StreetWidth = 1 }},
		{"window density above one", func(o *Options) { o.WindowDensity = 1.5 }},
		{"no outline", func(o *Options) { o.OutlineLines = 0 }},
		{"four highway lines", func(o *Options) { o.HighwayLines = 4 }},
		{"bundles too wide", func(o *Options) { o.TraceSpacing = 0.1 }},
		{"large terminal pads", func(o *Options) { o.NodeRadius = 0.1 }},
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
	for _, layout := range []string{LayoutPage, LayoutBlock} {
		opts := DefaultOptions()
		opts.Layout = layout
		opts.Width, opts.Height = 0.1, 0.1
		if _, err := Generate(opts); err == nil {
			t.Errorf("%s: expected an error for a tiny canvas", layout)
		}
	}
}

// TestRandomOptions renders cities with random options, and it checks that the
// parts of each city do not overlap.
func TestRandomOptions(t *testing.T) {
	runs := 60
	if testing.Short() {
		runs = 10
	}
	for seed := range int64(runs) {
		t.Run(fmt.Sprint(seed), func(t *testing.T) {
			t.Parallel()
			rng := rand.New(rand.NewSource(seed))
			o := DefaultOptions()
			o.Seed = &seed
			o.Width, o.Height = 7+6*rng.Float64(), 7+6*rng.Float64()
			o.Pitch = 0.12 + 0.15*rng.Float64()
			if rng.Intn(2) == 0 {
				o.Layout = LayoutBlock
			}
			if rng.Intn(3) == 0 {
				o.BottomWidth = o.Width * (0.8 + 0.2*rng.Float64())
			}
			o.DistrictCount = 1 + rng.Intn(14)
			for _, w := range []*int{&o.DowntownWeight, &o.HousingWeight, &o.IndustrialWeight, &o.DataWeight, &o.ParkWeight} {
				*w = rng.Intn(3)
			}
			o.DowntownWeight++
			o.MinBuildings = 1 + rng.Intn(3)
			o.MaxBuildings = o.MinBuildings + rng.Intn(10)
			o.MinHeight = 2 + rng.Intn(8)
			o.MaxHeight = o.MinHeight + rng.Intn(maxHeightLimit-o.MinHeight)
			o.StreetWidth = 2 + rng.Intn(7)
			o.WindowDensity = rng.Float64()
			o.OutlineLines = 1 + rng.Intn(3)
			o.HighwayLines = rng.Intn(4)

			d, err := buildCity(t.Context(), o)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := hexgrid.Render(d.scene("")); err != nil {
				t.Error(err)
			}
			checkOverlaps(t, d)
		})
	}
}

// checkOverlaps checks that no trace passes through a visible component, and that
// no two traces of the base and accent layers share a position other than an end.
func checkOverlaps(t *testing.T, d *drawing) {
	t.Helper()
	components := make(map[hexgrid.GridPosition]bool)
	for _, l := range []hexgrid.Layer{d.base, d.accent} {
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
	passed := make(map[hexgrid.GridPosition]bool)
	for _, l := range []hexgrid.Layer{d.base, d.accent} {
		for _, trace := range l.Traces {
			path := expand(t, trace)
			for _, p := range path[1 : len(path)-1] {
				if components[p] {
					t.Errorf("a trace of the %s layer passes through the component at %v", l.Color, p)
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

// TestNearerBuildingHidesFartherOne checks the visibility of two boxes, one of
// which stands in front of the other.
func TestNearerBuildingHidesFartherOne(t *testing.T) {
	m := newModel(12)
	m.fill(rect{2, 2, 2, 2}, groundLevel, 2, 1)
	m.fill(rect{6, 6, 3, 3}, groundLevel, 9, 2)
	v := look(m, disc(hexgrid.GridPosition{}, 24))
	seen := make(map[int32]bool)
	for _, f := range v.facets {
		seen[f[0].building], seen[f[1].building] = true, true
	}
	if seen[1] || !seen[2] {
		t.Errorf("visible buildings = %v, want only building 2", seen)
	}

	// The front corner of the roof of building 2 belongs to three surfaces.
	if _, ok := v.plain(point{9, 9, groundLevel + 9}.project()); ok {
		t.Error("the front corner of a roof is plain")
	}
	s, ok := v.plain(point{7, 7, groundLevel + 9}.project())
	if want := (surface{2, roof, groundLevel + 9}); !ok || s != want {
		t.Errorf("the middle of the roof = %v, %v, want %v", s, ok, want)
	}
	if got, want := s.at(point{7, 7, groundLevel + 9}.project()), (point{7, 7, groundLevel + 9}); got != want {
		t.Errorf("the point on the roof = %v, want %v", got, want)
	}
}

// TestWeightsSetTheShares checks that the kinds of districts cover about as much
// of the visible ground as their weights ask for.
func TestWeightsSetTheShares(t *testing.T) {
	o := DefaultOptions()
	o.Width, o.Height, o.DistrictCount = 30, 30, 60
	o.DowntownWeight, o.HousingWeight, o.IndustrialWeight, o.DataWeight, o.ParkWeight = 1, 0, 0, 0, 3
	for seed := range int64(4) {
		o.Seed = &seed
		p := newPlan(o, o.Width/(o.Pitch*sqrt3/2), o.Height/o.Pitch)
		var parks, total int
		for _, d := range p.districts {
			if d.kind != park && d.kind != downtown {
				t.Fatalf("a district has kind %d, whose weight is zero", d.kind)
			}
			q, r := float64(d.x+d.dx/2-d.y-d.dy/2), float64(d.x+d.dx/2+d.y+d.dy/2-p.model.size)/2+float64(o.MaxHeight/2)
			if math.Abs(q) > 115 || math.Abs(r) > 100 {
				continue
			}
			total += d.area()
			if d.kind == park {
				parks += d.area()
			}
		}
		if share := float64(parks) / float64(total); share < 0.6 || share > 0.9 {
			t.Errorf("seed %d: parks cover %.2f of the ground, want about 0.75", seed, share)
		}
	}
}

func TestBlockHoldsOneBuilding(t *testing.T) {
	o := DefaultOptions()
	o.Layout = LayoutBlock
	o.DistrictCount, o.MinBuildings, o.MaxBuildings = 1, 1, 1
	o.HousingWeight, o.IndustrialWeight, o.DataWeight, o.ParkWeight = 0, 0, 0, 0
	for seed := range int64(5) {
		o.Seed = &seed
		d, err := buildCity(t.Context(), o)
		if err != nil {
			t.Fatal(err)
		}
		if got := d.facts()[0].Text; got != "1" {
			t.Errorf("seed %d: BUILDINGS = %s, want 1", seed, got)
		}
		// The whole block fits on the canvas, so its lowest corner is visible.
		if around := d.v.around(point{d.model.size, d.model.size, 0}.project()); around[4].depth == 0 {
			t.Errorf("seed %d: the lowest corner of the block is not on the canvas", seed)
		}
	}
}

// TestPondShoresFollowTheGround checks that the shore of every pond is closed,
// does not touch itself, and has no side that points up. A shore with such a side
// would look like a cube.
func TestPondShoresFollowTheGround(t *testing.T) {
	rng := rand.New(rand.NewSource(1))
	for i := range 2000 {
		center := point{rng.Intn(20), rng.Intn(20), groundLevel}
		p := newPond(rng, center, 3+i%5)
		seen := map[point]bool{}
		for j, from := range p.corners {
			to := p.corners[(j+1)%len(p.corners)]
			if from.z != groundLevel || from.x != to.x && from.y != to.y {
				t.Fatalf("pond %d has a side from %v to %v", i, from, to)
			}
			for c := from; c != to; {
				if seen[c] {
					t.Fatalf("the shore of pond %d passes %v twice", i, c)
				}
				seen[c] = true
				c.x += cmp.Compare(to.x, c.x)
				c.y += cmp.Compare(to.y, c.y)
			}
		}
		for c := range seen {
			inside := func(r rect) bool {
				return c.x >= r.x && c.x <= r.x+r.dx && c.y >= r.y && c.y <= r.y+r.dy
			}
			if !slices.ContainsFunc(p.parts, inside) {
				t.Fatalf("the shore of pond %d leaves its parts at %v", i, c)
			}
		}
	}
}
