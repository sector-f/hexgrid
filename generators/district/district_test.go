package district

import (
	"context"
	"errors"
	"fmt"
	"math"
	"math/rand"
	"reflect"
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
		Generator:        "district",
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
		{"empty accent color", func(o *Options) { o.AccentColor = "" }},
		{"unknown orientation", func(o *Options) { o.Orientation = "round" }},
		{"zero width", func(o *Options) { o.Width = 0 }},
		{"negative pitch", func(o *Options) { o.Pitch = -1 }},
		{"negative grid stroke", func(o *Options) { o.GridStrokeWidth = -0.1 }},
		{"glow without opacity", func(o *Options) { o.BaseGlow, o.BaseGlowOpacity = true, 0 }},
		{"inverted hexagon scales", func(o *Options) { o.ComponentInnerHexagonScale = 0.7 }},
		{"no districts", func(o *Options) { o.DistrictCount = 0 }},
		{"four border lines", func(o *Options) { o.BorderLines = 4 }},
		{"zero border step", func(o *Options) { o.BorderStep = 0 }},
		{"negative weight", func(o *Options) { o.ParkWeight = -1 }},
		{"huge weight", func(o *Options) { o.GridWeight = math.MaxInt }},
		{"all weights zero", func(o *Options) { o.GridWeight, o.HubWeight, o.IndustrialWeight, o.ParkWeight = 0, 0, 0, 0 }},
		{"density above one", func(o *Options) { o.BuildingDensity = 1.5 }},
		{"street spacing of one", func(o *Options) { o.MinStreetSpacing = 1 }},
		{"inverted street spacing", func(o *Options) { o.MinStreetSpacing, o.MaxStreetSpacing = 5, 4 }},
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
}

func TestGenerateRejectsTooSmallCanvas(t *testing.T) {
	opts := DefaultOptions()
	opts.Width, opts.Height = 0.1, 0.1
	if _, err := Generate(opts); err == nil {
		t.Error("expected an error for a canvas without lattice positions")
	}
}

// TestMapInvariants checks the properties that keep the art legible: traces do
// not cross or overlap, buildings and streets stay inside their districts, and
// every trace is a connected path along the lattice.
func TestMapInvariants(t *testing.T) {
	for _, orientation := range []string{"pointy", "flat"} {
		for _, step := range []int{1, 3} {
			for seed := range int64(6) {
				name := fmt.Sprintf("%s/step=%d/seed=%d", orientation, step, seed)
				t.Run(name, func(t *testing.T) {
					o := DefaultOptions()
					o.Orientation = orientation
					o.BorderStep = step
					// Equal weights exercise every style.
					o.GridWeight, o.HubWeight, o.IndustrialWeight, o.ParkWeight = 1, 1, 1, 1
					checkMapInvariants(t, o, seed)
				})
			}
		}
	}
}

func checkMapInvariants(t *testing.T, o Options, seed int64) {
	t.Helper()
	rng := rand.New(rand.NewSource(seed))
	m, err := buildMap(t.Context(), o, rng, rand.New(rand.NewSource(seed)))
	if err != nil {
		t.Fatal(err)
	}
	// buildMap consumed the same random numbers as this partition, so the
	// partition matches the map.
	l := newLattice(o)
	p := newPartition(l, rand.New(rand.NewSource(seed)))
	interior := make(map[hexgrid.GridPosition]bool)
	for _, cells := range p.interior {
		for _, cell := range cells {
			interior[cell] = true
		}
	}

	baseComponents := make(map[hexgrid.GridPosition]bool)
	for _, c := range m.Components {
		if !interior[c.Position] {
			t.Errorf("building at %v is not strictly inside a district", c.Position)
		}
		baseComponents[c.Position] = true
	}
	junctions := make(map[hexgrid.GridPosition]bool)
	for _, j := range m.Junctions {
		if !l.inDomain[j.Position] || interior[j.Position] {
			t.Errorf("junction at %v is not on a border", j.Position)
		}
		junctions[j.Position] = true
	}

	checkLayer(t, "street", m.Traces, baseComponents, interior, true)
	checkLayer(t, "border", m.Borders, junctions, func() map[hexgrid.GridPosition]bool {
		// A border runs through the domain, but never through a district's
		// interior.
		allowed := make(map[hexgrid.GridPosition]bool)
		for _, cell := range l.cells {
			allowed[cell] = !interior[cell]
		}
		return allowed
	}(), false)

	if _, err := hexgrid.Render(mapScene(o, m, "")); err != nil {
		t.Errorf("render: %v", err)
	}
}

// checkLayer checks that each trace follows neighboring positions that are
// allowed and does not share a position with another trace except at a
// component. If freeStarts is false, checkLayer also checks that each trace
// starts at a component.
func checkLayer(t *testing.T, kind string, traces []hexgrid.GridTrace, components, allowed map[hexgrid.GridPosition]bool, freeStarts bool) {
	t.Helper()
	owner := make(map[hexgrid.GridPosition]int)
	for i, trace := range traces {
		if !freeStarts && !components[trace.Start] {
			t.Errorf("%s %d starts at %v, which has no component", kind, i, trace.Start)
		}
		path := expandPath(t, trace)
		for j, p := range path {
			if !allowed[p] {
				t.Errorf("%s %d passes through %v, which it may not use", kind, i, p)
			}
			if components[p] {
				if j != 0 && j != len(path)-1 {
					t.Errorf("%s %d passes through the component at %v", kind, i, p)
				}
				continue
			}
			if other, used := owner[p]; used && other != i {
				t.Errorf("%s %d and %s %d share the position %v", kind, other, kind, i, p)
			}
			owner[p] = i
		}
	}
}

// expandPath returns every position that a trace visits.
func expandPath(t *testing.T, trace hexgrid.GridTrace) []hexgrid.GridPosition {
	t.Helper()
	path := []hexgrid.GridPosition{trace.Start}
	for _, waypoint := range trace.Path {
		from := path[len(path)-1]
		distance := from.DistanceTo(waypoint)
		d := waypoint.Sub(from)
		unit := hexgrid.GridPosition{Q: d.Q / max(distance, 1), R: d.R / max(distance, 1)}
		if !slices.Contains(latticepath.Directions[:], unit) || unit.Q*distance != d.Q || unit.R*distance != d.R {
			t.Fatalf("segment from %v to %v does not follow a lattice line", from, waypoint)
		}
		for range distance {
			path = append(path, path[len(path)-1].Add(unit))
		}
	}
	return path
}

func TestAddStreetRunWithoutNodes(t *testing.T) {
	noNodes := func(hexgrid.GridPosition) bool { return false }
	run := []hexgrid.GridPosition{{Q: 0, R: 0}, {Q: 1, R: 0}, {Q: 2, R: 0}, {Q: 3, R: 0}}

	// The avenues are fully lit, so the traces have no dimming.
	lights := newLights(Light{Avenues: 1}, nil)
	b := newBuilder(DefaultOptions(), rand.New(rand.NewSource(1)), lights)
	b.addStreetRun(run, noNodes, 2)
	if len(b.components) != 0 {
		t.Errorf("addStreetRun placed %d components, want 0", len(b.components))
	}
	want := []hexgrid.GridTrace{{Start: run[0], Path: []hexgrid.GridPosition{run[3]}, Lines: 2}}
	if !reflect.DeepEqual(b.traces, want) {
		t.Errorf("traces = %+v, want %+v", b.traces, want)
	}
	for _, p := range run {
		if !b.occupied[p] {
			t.Errorf("position %v of the run is not occupied", p)
		}
	}

	// A run of one position has no length, so it gets no trace.
	b = newBuilder(DefaultOptions(), rand.New(rand.NewSource(1)), lights)
	b.addStreetRun(run[:1], noNodes, 1)
	if len(b.traces) != 0 {
		t.Errorf("a run of one position produced traces %+v, want none", b.traces)
	}
}

func TestCoarseFaceCornersWithStepOneReturnsTheFace(t *testing.T) {
	for _, cell := range []hexgrid.GridPosition{{Q: 0, R: 0}, {Q: -3, R: 2}, {Q: 5, R: -7}} {
		for _, face := range facesAround(cell) {
			corners := coarseFaceCorners(face, 1)
			if got := newFaceKey(corners[0], corners[1], corners[2]); got != face {
				t.Errorf("coarse face of %v at step 1 = %v, want the same face", face, got)
			}
		}
	}
}

func TestCoarseFaceCornersContainCentroid(t *testing.T) {
	// The fine face with corners (4,1), (5,1), and (4,2) has its centroid at
	// (13/3, 4/3). With a step of 3, that is (13/9, 4/9) in coarse coordinates,
	// which lies in the coarse face with corners (1,0), (2,0), and (1,1).
	fine := newFaceKey(hexgrid.GridPosition{Q: 4, R: 1}, hexgrid.GridPosition{Q: 5, R: 1}, hexgrid.GridPosition{Q: 4, R: 2})
	want := [3]hexgrid.GridPosition{{Q: 1, R: 0}, {Q: 2, R: 0}, {Q: 1, R: 1}}
	if got := coarseFaceCorners(fine, 3); got != want {
		t.Errorf("coarseFaceCorners = %v, want %v", got, want)
	}
}

func TestHexRing(t *testing.T) {
	center := hexgrid.GridPosition{Q: 2, R: -1}
	for radius := 1; radius <= 3; radius++ {
		ring := hexRing(center, radius)
		if len(ring) != 6*radius {
			t.Errorf("ring of radius %d has %d positions, want %d", radius, len(ring), 6*radius)
		}
		for i, p := range ring {
			if p.DistanceTo(center) != radius {
				t.Errorf("ring of radius %d contains %v at distance %d", radius, p, p.DistanceTo(center))
			}
			if next := ring[(i+1)%len(ring)]; p.DistanceTo(next) != 1 {
				t.Errorf("ring of radius %d steps from %v to %v", radius, p, next)
			}
		}
	}
}
