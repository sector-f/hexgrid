package truchet

import (
	"context"
	"errors"
	"fmt"
	"math/rand"
	"strings"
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
		Generator:        "truchet",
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

	metadata.Generator = "district"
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
		{"straight probability above one", func(o *Options) { o.StraightProbability = 1.1 }},
		{"negative outer arc probability", func(o *Options) { o.OuterArcProbability = -0.1 }},
		{"empty tile probability above one", func(o *Options) { o.EmptyTileProbability = 2 }},
		{"negative accent probability", func(o *Options) { o.AccentLoopProbability = -1 }},
		{"via probability above one", func(o *Options) { o.ViaProbability = 1.5 }},
		{"negative center probability", func(o *Options) { o.CenterProbability = -0.5 }},
		{"zero minimum lines", func(o *Options) { o.MinLines = 0 }},
		{"four maximum lines", func(o *Options) { o.MaxLines = 4 }},
		{"inverted line counts", func(o *Options) { o.MinLines, o.MaxLines = 3, 2 }},
		{"bundles too wide", func(o *Options) { o.TraceSpacing = 0.05 }},
		{"large terminal pads", func(o *Options) { o.NodeRadius = 0.05 }},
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

func TestTilesCoverTheCanvas(t *testing.T) {
	tiling := newTiling(DefaultOptions(), rand.New(rand.NewSource(1)))
	centers := make(map[hexgrid.GridPosition]bool)
	for _, center := range tiling.centers {
		if center.Q%tileStep != 0 || center.R%tileStep != 0 {
			t.Errorf("tile center %v is not on the tile lattice", center)
		}
		centers[center] = true
	}
	for _, cell := range tiling.cells {
		owners := 0
		for center := range centers {
			if center.DistanceTo(cell) <= 2 {
				owners++
			}
		}
		// A port belongs to two tiles, and every other position to one.
		if owners != 1 && owners != 2 {
			t.Errorf("position %v belongs to %d tiles", cell, owners)
		}
	}
}

func TestJoinsGentlyRejectsSharpTurnsAtPorts(t *testing.T) {
	tiling := tiling{links: make(map[hexgrid.GridPosition][]hexgrid.GridPosition)}
	// The outer arc of the tile at (0, 0) from port 0 to port 1 arrives at
	// the shared port (0, 2) heading southwest.
	tiling.addRoute(outerArc(hexgrid.GridPosition{Q: 0, R: 0}, 0))
	neighbor := hexgrid.GridPosition{Q: 0, R: 4}
	// The neighbor's outer arc from port 4 to port 5 would leave that port
	// heading east, which is a sharp turn of 120 degrees.
	if tiling.joinsGently(outerArc(neighbor, 4)) {
		t.Error("an outer arc that turns 120 degrees at the shared port was accepted")
	}
	// The neighbor's outer arc from port 3 to port 4 continues southwest.
	if !tiling.joinsGently(outerArc(neighbor, 3)) {
		t.Error("an outer arc that continues straight through the shared port was rejected")
	}
	// An inner arc leaves the port toward the tile's center, 60 degrees from
	// the arriving direction.
	if !tiling.joinsGently(innerArc(neighbor, 4)) {
		t.Error("an inner arc that turns 60 degrees at the shared port was rejected")
	}
}

// TestPatternInvariants checks the properties that keep the art legible: each
// curve turns at most 60 degrees at every position, curves never share a
// position, components never sit on a curve except where they split it, and
// every curve is a connected path along the lattice.
func TestPatternInvariants(t *testing.T) {
	configurations := map[string]func(*Options){
		"default":       func(*Options) {},
		"flat":          func(o *Options) { o.Orientation = "flat" },
		"outer arcs":    func(o *Options) { o.OuterArcProbability, o.StraightProbability = 1, 0 },
		"straight":      func(o *Options) { o.StraightProbability = 1 },
		"empty tiles":   func(o *Options) { o.EmptyTileProbability = 0.3 },
		"many vias":     func(o *Options) { o.ViaProbability = 1 },
		"no vias":       func(o *Options) { o.ViaProbability = 0 },
		"accent only":   func(o *Options) { o.AccentLoopProbability = 1 },
		"single traces": func(o *Options) { o.MinLines, o.MaxLines = 1, 1 },
	}
	for name, configure := range configurations {
		for seed := range int64(3) {
			t.Run(fmt.Sprintf("%s/seed=%d", name, seed), func(t *testing.T) {
				o := DefaultOptions()
				configure(&o)
				checkPatternInvariants(t, o, seed)
			})
		}
	}
}

func checkPatternInvariants(t *testing.T, o Options, seed int64) {
	t.Helper()
	p, err := buildPattern(t.Context(), o, rand.New(rand.NewSource(seed)))
	if err != nil {
		t.Fatal(err)
	}
	// buildPattern draws its first random numbers for the tiling, so this
	// tiling matches the pattern.
	tiling := newTiling(o, rand.New(rand.NewSource(seed)))
	for position, links := range tiling.links {
		if len(links) > 2 {
			t.Errorf("position %v has %d neighbors along the routes", position, len(links))
		}
	}

	onCurve := make(map[hexgrid.GridPosition]bool)
	// openEnds holds the ends of the open curves, which are the only free
	// cells that a trace may start at.
	openEnds := make(map[hexgrid.GridPosition]bool)
	for i, c := range p.Curves {
		n := len(c.points)
		if !c.closed {
			openEnds[c.points[0]] = true
			openEnds[c.points[n-1]] = true
		}
		for j, point := range c.points {
			if !tiling.inDomain[point] {
				t.Errorf("curve %d leaves the canvas at %v", i, point)
			}
			if onCurve[point] {
				t.Errorf("two curves share the position %v", point)
			}
			onCurve[point] = true
			if j+2 < n && !isGentleTurn(c.points[j], c.points[j+1], c.points[j+2]) {
				t.Errorf("curve %d turns sharply at %v", i, c.points[j+1])
			}
		}
		if c.closed && n >= 3 {
			if !isGentleTurn(c.points[n-2], c.points[n-1], c.points[0]) || !isGentleTurn(c.points[n-1], c.points[0], c.points[1]) {
				t.Errorf("closed curve %d turns sharply where it closes", i)
			}
		}
	}

	for _, l := range []layer{p.Base, p.Accent} {
		components := make(map[hexgrid.GridPosition]bool)
		for _, component := range l.components {
			components[component.Position] = true
		}
		for i, trace := range l.traces {
			if !components[trace.Start] && !openEnds[trace.Start] {
				t.Errorf("trace %d starts at %v, which has no component and is not the end of an open curve", i, trace.Start)
			}
			path := expandPath(t, trace)
			for j, position := range path {
				if !onCurve[position] {
					t.Errorf("trace %d passes through %v, which is on no curve", i, position)
				}
				if j != 0 && j != len(path)-1 && components[position] {
					t.Errorf("trace %d passes through the component at %v", i, position)
				}
			}
		}
	}
	for _, component := range p.Base.components {
		if component.RadiusScale > viaRadiusScale && onCurve[component.Position] {
			t.Errorf("the decoration at %v sits on a curve", component.Position)
		}
	}

	if _, err := hexgrid.Render(patternScene(o, p, "")); err != nil {
		t.Errorf("render: %v", err)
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
		if _, ok := latticepath.DirectionIndex(unit); !ok || unit.Q*distance != d.Q || unit.R*distance != d.R {
			t.Fatalf("segment from %v to %v does not follow a lattice line", from, waypoint)
		}
		for range distance {
			path = append(path, path[len(path)-1].Add(unit))
		}
	}
	return path
}

func TestChooseViasKeepsGapsAndAvoidsEnds(t *testing.T) {
	o := DefaultOptions()
	o.ViaProbability = 1
	points := make([]hexgrid.GridPosition, 9)
	for i := range points {
		points[i] = hexgrid.GridPosition{Q: i}
	}
	rng := rand.New(rand.NewSource(1))

	open := chooseVias(o, rng, curve{points: points})
	if want := []int{1, 3, 5, 7}; fmt.Sprint(open) != fmt.Sprint(want) {
		t.Errorf("vias on an open curve = %v, want %v", open, want)
	}
	closed := chooseVias(o, rng, curve{points: points, closed: true})
	// The gap from the last via at 6 around to the first via at 0 is 3 steps.
	if want := []int{0, 2, 4, 6}; fmt.Sprint(closed) != fmt.Sprint(want) {
		t.Errorf("vias on a closed curve = %v, want %v", closed, want)
	}

	o.ViaProbability = 0
	if got := chooseVias(o, rng, curve{points: points}); len(got) != 0 {
		t.Errorf("vias on an open curve with ViaProbability 0 = %v, want none", got)
	}
	if got := chooseVias(o, rng, curve{points: points, closed: true}); len(got) != 1 {
		t.Errorf("vias on a closed curve with ViaProbability 0 = %v, want one fallback via", got)
	}
}

// TestNoViasOnOpenCurves checks that, when ViaProbability is 0, each open
// curve becomes one trace with no components on it and each closed curve keeps
// exactly one via.
func TestNoViasOnOpenCurves(t *testing.T) {
	o := DefaultOptions()
	o.ViaProbability = 0
	o.CenterProbability = 0
	p, err := buildPattern(t.Context(), o, rand.New(rand.NewSource(1)))
	if err != nil {
		t.Fatal(err)
	}
	open, closed := 0, 0
	for _, c := range p.Curves {
		if c.closed {
			closed++
		} else {
			open++
		}
	}
	if open == 0 || closed == 0 {
		t.Fatalf("pattern has %d open curves and %d closed curves, want some of each", open, closed)
	}
	components := len(p.Base.components) + len(p.Accent.components)
	traces := len(p.Base.traces) + len(p.Accent.traces)
	if components != closed {
		t.Errorf("pattern has %d components, want one via for each of the %d closed curves", components, closed)
	}
	if traces != open+closed {
		t.Errorf("pattern has %d traces, want one for each of the %d curves", traces, open+closed)
	}
}

// TestWideTraces checks that a single trace that is much wider than a quarter
// of the pitch renders if its terminal pads are solid, and that Validate still
// rejects hollow pads on such a trace.
func TestWideTraces(t *testing.T) {
	o := DefaultOptions()
	o.MinLines, o.MaxLines = 1, 1
	o.TraceStrokeWidth = 0.43 * o.Pitch
	o.NodeRadius = o.TraceStrokeWidth / 2
	for seed := range int64(10) {
		o.Seed = &seed
		if _, err := Generate(o); err != nil {
			t.Errorf("seed %d: %v", seed, err)
		}
	}

	hollow := o
	hollow.NodeRadius = 0.6 * o.TraceStrokeWidth
	if err := hollow.Validate(); err == nil || !strings.Contains(err.Error(), "node radius plus trace stroke width") {
		t.Errorf("Validate() = %v with hollow pads, want an error about the pads", err)
	}
}
