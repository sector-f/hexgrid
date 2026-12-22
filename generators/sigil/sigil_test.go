package sigil

import (
	"context"
	"errors"
	"fmt"
	"math"
	"math/rand"
	"slices"
	"strings"
	"testing"

	"github.com/sector-f/hexgrid"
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
		Generator:        "sigil",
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

	metadata.Generator = "vault"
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
	opts.Width, opts.Height = 0.5, 0.5
	if _, err := Generate(opts); err == nil {
		t.Error("expected an error for a canvas without room for a component")
	}
}

// TestEachGlowHasItsOwnStyle checks that each layer gets the style of its own
// glow.
func TestEachGlowHasItsOwnStyle(t *testing.T) {
	o := DefaultOptions()
	seed := int64(1)
	o.Seed = &seed
	o.Breaches = 2
	o.BaseGlow, o.AccentGlow, o.BreachGlow = true, true, true
	o.BaseGlowStyle, o.AccentGlowStyle, o.BreachGlowStyle = "laser", "crisp", "soft"
	scene, err := GenerateScene(t.Context(), o)
	if err != nil {
		t.Fatal(err)
	}
	// The soft style is the default, which the options leave empty.
	want := map[string]string{o.BaseColor: "laser", o.AccentColor: "crisp", o.BreachColor: ""}
	if len(scene.Layers) != len(want) {
		t.Fatalf("the sigil has %d layers, want %d", len(scene.Layers), len(want))
	}
	for _, layer := range scene.Layers {
		if layer.GlowStyle != want[layer.Color] {
			t.Errorf("layer %q has the glow style %q, want %q", layer.Name, layer.GlowStyle, want[layer.Color])
		}
	}
}

func TestValidateRejectsInvalidOptions(t *testing.T) {
	tests := []struct {
		name      string
		configure func(*Options)
	}{
		{"empty base color", func(o *Options) { o.BaseColor = " " }},
		{"empty accent color", func(o *Options) { o.AccentColor = "" }},
		{"empty breach color", func(o *Options) { o.BreachColor = " " }},
		{"breach glow without opacity", func(o *Options) { o.BreachGlow, o.BreachGlowOpacity = true, 0 }},
		{"unknown breach glow style", func(o *Options) { o.BreachGlowStyle = "fog" }},
		{"unknown orientation", func(o *Options) { o.Orientation = "round" }},
		{"unknown symmetry", func(o *Options) { o.Symmetry = "d4" }},
		{"rotation without mirrors", func(o *Options) { o.Symmetry = "c6" }},
		{"zero width", func(o *Options) { o.Width = 0 }},
		{"negative pitch", func(o *Options) { o.Pitch = -1 }},
		{"negative grid stroke", func(o *Options) { o.GridStrokeWidth = -0.1 }},
		{"glow without opacity", func(o *Options) { o.AccentGlow, o.AccentGlowOpacity = true, 0 }},
		{"inverted hexagon scales", func(o *Options) { o.ComponentInnerHexagonScale = 0.7 }},
		{"zero groups", func(o *Options) { o.ComponentGroups = 0 }},
		{"too many groups", func(o *Options) { o.ComponentGroups = 41 }},
		{"negative center radius", func(o *Options) { o.CenterRadius = -1 }},
		{"center radius above six", func(o *Options) { o.CenterRadius = 6.5 }},
		{"tiny components", func(o *Options) { o.MinComponentRadius = 0.2 }},
		{"huge components", func(o *Options) { o.MaxComponentRadius = 5 }},
		{"inverted component radii", func(o *Options) { o.MinComponentRadius, o.MaxComponentRadius = 2, 1 }},
		{"negative extra connections", func(o *Options) { o.ExtraConnections = -1 }},
		{"too many extra connections", func(o *Options) { o.ExtraConnections = 21 }},
		{"zero minimum lines", func(o *Options) { o.MinLines = 0 }},
		{"four maximum lines", func(o *Options) { o.MaxLines = 4 }},
		{"inverted line counts", func(o *Options) { o.MinLines, o.MaxLines = 3, 2 }},
		{"ray probability above one", func(o *Options) { o.RayProbability = 1.1 }},
		{"negative accent probability", func(o *Options) { o.AccentProbability = -0.1 }},
		{"corruption above one", func(o *Options) { o.Corruption = 1.1 }},
		{"negative breaches", func(o *Options) { o.Breaches = -1 }},
		{"too many breaches", func(o *Options) { o.Breaches = 9 }},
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

func TestRotateAndReflectFollowTheDirections(t *testing.T) {
	for k := range 6 {
		if got, want := rotate(latticepath.Direction(k)), latticepath.Direction(k+1); got != want {
			t.Errorf("rotate(direction %d) = %v, want direction %d (%v)", k, got, k+1, want)
		}
		if got, want := reflect(latticepath.Direction(k)), latticepath.Direction(-k); got != want {
			t.Errorf("reflect(direction %d) = %v, want direction %d (%v)", k, got, -k, want)
		}
	}
}

// TestSymmetryGroups checks the size of each group, that each group is closed
// under composition, and that the mirrors include the vertical axis of the
// canvas, so that the design is symmetric from left to right.
func TestSymmetryGroups(t *testing.T) {
	sizes := map[string]int{SymmetryD6: 12, SymmetryD3: 6, SymmetryD2: 4, SymmetryMirror: 2}
	probe := hexgrid.GridPosition{Q: 3, R: -1}
	for _, orientation := range []string{"pointy", "flat"} {
		for symmetry, size := range sizes {
			group := symmetryGroup(symmetry, orientation)
			if len(group) != size {
				t.Errorf("%s/%s: the group has %d transforms, want %d", orientation, symmetry, len(group), size)
			}
			images := orbit(group, probe)
			if len(images) != size {
				t.Errorf("%s/%s: a general position has %d images, want %d", orientation, symmetry, len(images), size)
			}
			for _, a := range group {
				for _, c := range group {
					composed := c.apply(a.apply(probe))
					if !slices.Contains(images, composed) {
						t.Errorf("%s/%s: the group is not closed under composition", orientation, symmetry)
					}
				}
			}
			p := gridgeom.PositionToPoint(probe.Q, probe.R, 0, 0, 1, orientation)
			mirrored := false
			for _, image := range images {
				m := gridgeom.PositionToPoint(image.Q, image.R, 0, 0, 1, orientation)
				if math.Abs(m.X+p.X) < 1e-9 && math.Abs(m.Y-p.Y) < 1e-9 {
					mirrored = true
				}
			}
			if !mirrored {
				t.Errorf("%s/%s: no image mirrors the position across the vertical axis", orientation, symmetry)
			}
		}
	}
}

// TestDrawingIsSymmetric checks that every transform of the symmetry group maps
// the drawing's components and traces onto components and traces of the same
// layer.
func TestDrawingIsSymmetric(t *testing.T) {
	for _, symmetry := range []string{SymmetryD6, SymmetryD3, SymmetryD2, SymmetryMirror} {
		o := DefaultOptions()
		o.Symmetry = symmetry
		o.ComponentBranchGroups, o.PadBranchGroups = 4, 4
		d, err := buildDrawing(t.Context(), o, rand.New(rand.NewSource(3)))
		if err != nil {
			t.Fatal(err)
		}
		for _, l := range []layer{d.Base, d.Accent, d.Breach} {
			components := make(map[hexgrid.GridComponent]bool)
			for _, c := range l.components {
				components[c] = true
			}
			traces := make(map[string]bool)
			for _, trace := range l.traces {
				traces[traceKey(t, trace)] = true
			}
			for _, transform := range symmetryGroup(symmetry, o.Orientation) {
				for _, c := range l.components {
					image := c
					image.Position = transform.apply(c.Position)
					if !components[image] {
						t.Errorf("%s: the image of the component at %v is missing", symmetry, c.Position)
					}
				}
				for _, trace := range l.traces {
					path := expandPath(t, trace)
					for i, p := range path {
						path[i] = transform.apply(p)
					}
					image := hexgrid.GridTrace{Start: path[0], Path: latticepath.CompressPath(path), Lines: trace.Lines, HideTerminal: trace.HideTerminal}
					if !traces[traceKey(t, image)] {
						t.Errorf("%s: the image of the trace from %v is missing", symmetry, trace.Start)
					}
				}
			}
		}
	}
}

// traceKey returns a string that identifies a trace regardless of the
// direction in which it runs, if it ends at a component.
func traceKey(t *testing.T, trace hexgrid.GridTrace) string {
	t.Helper()
	path := expandPath(t, trace)
	if trace.HideTerminal {
		reversed := slices.Clone(path)
		slices.Reverse(reversed)
		if comparePositions(reversed[0], path[0]) < 0 {
			path = reversed
		}
	}
	return fmt.Sprintf("%v/%d/%v", path, trace.Lines, trace.HideTerminal)
}

// TestDrawingInvariants checks the properties that keep the art legible: every
// trace follows lattice lines, starts at a component of its own layer, and
// ends at a component if it hides its terminal pad. Two traces share a position
// only at a component, no trace passes through a component's footprint, and
// every component has a trace.
func TestDrawingInvariants(t *testing.T) {
	configurations := map[string]func(*Options){
		"default":       func(*Options) {},
		"flat":          func(o *Options) { o.Orientation = "flat" },
		"d3":            func(o *Options) { o.Symmetry = SymmetryD3 },
		"d2":            func(o *Options) { o.Symmetry, o.ComponentGroups = SymmetryD2, 12 },
		"mirror":        func(o *Options) { o.Symmetry, o.ComponentGroups = SymmetryMirror, 16 },
		"dense":         func(o *Options) { o.ComponentGroups, o.ExtraConnections = 30, 10 },
		"no center":     func(o *Options) { o.CenterRadius = 0 },
		"large":         func(o *Options) { o.MinComponentRadius, o.MaxComponentRadius, o.CenterRadius = 2, 4, 6 },
		"small":         func(o *Options) { o.MinComponentRadius, o.MaxComponentRadius = 0.4, 0.5 },
		"all rays":      func(o *Options) { o.RayProbability = 1 },
		"all accent":    func(o *Options) { o.AccentProbability = 1 },
		"single lines":  func(o *Options) { o.MaxLines = 1 },
		"wide canvas":   func(o *Options) { o.Width, o.Height = 16, 6 },
		"single groups": func(o *Options) { o.ComponentGroups = 1 },
		"corruption":    func(o *Options) { o.Corruption = 0.2 },
		"breaches":      func(o *Options) { o.Breaches, o.AccentProbability = 4, 0 },
		"both":          func(o *Options) { o.Corruption, o.Breaches, o.ComponentGroups = 0.15, 3, 16 },
		"mirror chaos":  func(o *Options) { o.Symmetry, o.Corruption, o.Breaches = SymmetryMirror, 0.1, 2 },
		"total ruin":    func(o *Options) { o.Corruption, o.Breaches = 1, 3 },
		"branches":      func(o *Options) { o.ComponentBranchGroups, o.PadBranchGroups = 4, 4 },
		"many branches": func(o *Options) { o.ComponentBranchGroups, o.PadBranchGroups, o.ComponentGroups = 20, 20, 16 },
		"mirror branches": func(o *Options) {
			o.Symmetry, o.ComponentGroups, o.ComponentBranchGroups, o.PadBranchGroups = SymmetryMirror, 16, 6, 6
		},
		"overgrowth": func(o *Options) { o.Overgrowth = 1 },
		"grown chaos": func(o *Options) {
			o.ComponentBranchGroups, o.PadBranchGroups = 6, 6
			o.Corruption, o.Breaches, o.Overgrowth = 0.15, 3, 0.6
		},
		"branch ruin": func(o *Options) {
			o.ComponentBranchGroups, o.PadBranchGroups, o.Corruption, o.Overgrowth = 6, 6, 1, 1
		},
	}
	for name, configure := range configurations {
		for seed := range int64(3) {
			t.Run(fmt.Sprintf("%s/seed=%d", name, seed), func(t *testing.T) {
				o := DefaultOptions()
				configure(&o)
				checkDrawingInvariants(t, o, seed)
			})
		}
	}
}

func checkDrawingInvariants(t *testing.T, o Options, seed int64) {
	t.Helper()
	b, err := buildSigil(t.Context(), o, rand.New(rand.NewSource(seed)))
	if err != nil {
		t.Fatal(err)
	}
	d := b.draw()

	// footprint maps each position in a drawn component's footprint to that
	// component's center.
	footprint := make(map[hexgrid.GridPosition]hexgrid.GridPosition)
	for i, c := range b.components {
		if !b.dropped[c.group] && !b.removed[i] {
			for _, p := range disk(c.position, c.footprint) {
				footprint[p] = c.position
			}
		}
	}
	// A branch shares the positions of its trunk up to its split, so each of
	// those positions may hold one more trace.
	allowed := make(map[hexgrid.GridPosition]int)
	for _, c := range b.connections {
		for _, p := range c.path[1 : c.split+1] {
			allowed[p]++
		}
	}
	used := make(map[hexgrid.GridPosition]int)
	touched := make(map[hexgrid.GridPosition]bool)
	for _, l := range []layer{d.Base, d.Accent, d.Breach} {
		for i, trace := range l.traces {
			if !l.placed[trace.Start] {
				t.Errorf("trace %d starts at %v, which has no component in its layer", i, trace.Start)
			}
			path := expandPath(t, trace)
			end := path[len(path)-1]
			if trace.HideTerminal && !l.placed[end] {
				t.Errorf("trace %d hides its terminal at %v, which has no component in its layer", i, end)
			}
			touched[trace.Start], touched[end] = true, true
			for j, p := range path {
				if j == 0 || (trace.HideTerminal && j == len(path)-1) {
					continue
				}
				if center, inside := footprint[p]; inside && center != trace.Start && center != end {
					t.Errorf("trace %d passes through the footprint of the component at %v", i, center)
				}
				used[p]++
				if used[p] > allowed[p]+1 {
					t.Errorf("%d traces share the position %v", used[p], p)
				}
			}
		}
	}
	// A component with no trace is acceptable only if it is the center of a
	// sigil that has no other components, or if corruption removed its
	// traces.
	for _, c := range d.Base.components {
		if !touched[c.Position] && len(d.Base.components) > 1 && o.Corruption == 0 {
			t.Errorf("the component at %v has no trace", c.Position)
		}
	}

	// Every component is drawn by exactly one layer, so that the glows of two
	// layers never overlap on it.
	drawn := make(map[hexgrid.GridPosition]int)
	for _, l := range []layer{d.Base, d.Accent, d.Breach} {
		for _, c := range l.components {
			if !c.Hidden {
				drawn[c.Position]++
			}
		}
	}
	for _, l := range []layer{d.Base, d.Accent, d.Breach} {
		for _, c := range l.components {
			if drawn[c.Position] != 1 {
				t.Errorf("the component at %v is drawn by %d layers, want 1", c.Position, drawn[c.Position])
			}
		}
	}

	if _, err := hexgrid.Render(drawingScene(o, d, "")); err != nil {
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

func TestRingAndDisk(t *testing.T) {
	center := hexgrid.GridPosition{Q: 2, R: -3}
	for distance, want := range []int{1, 6, 12, 18} {
		positions := ring(center, distance)
		if len(positions) != want {
			t.Errorf("ring %d has %d positions, want %d", distance, len(positions), want)
		}
		for _, p := range positions {
			if p.DistanceTo(center) != distance {
				t.Errorf("ring %d holds %v, which is %d steps away", distance, p, p.DistanceTo(center))
			}
		}
	}
	if got := len(disk(center, 3)); got != 37 {
		t.Errorf("disk 3 has %d positions, want 37", got)
	}
}

func TestFootprintRadius(t *testing.T) {
	for radius, want := range map[float64]int{0.4: 0, 1: 1, 2.2: 2, 4: 4} {
		if got := footprintRadius(radius); got != want {
			t.Errorf("footprintRadius(%g) = %d, want %d", radius, got, want)
		}
	}
}

// TestBreachesAreUniquePathsToTheCenter checks that every breach starts at a
// port on the rim, follows intact traces to the central component, and shares
// no trace with another breach.
func TestBreachesAreUniquePathsToTheCenter(t *testing.T) {
	for seed := range int64(5) {
		o := DefaultOptions()
		o.Breaches, o.Corruption = 4, 0.1
		b, err := buildSigil(t.Context(), o, rand.New(rand.NewSource(seed)))
		if err != nil {
			t.Fatal(err)
		}
		if len(b.breaches) == 0 {
			t.Errorf("seed %d: the sigil has no breaches", seed)
		}
		owner := make(map[int]int)
		for k, breach := range b.breaches {
			// ends counts how often each position ends a trace of the breach.
			// A path from the port to the center has two positions that end
			// one trace each, the port and the center, and every other end
			// joins two traces.
			ends := make(map[hexgrid.GridPosition]int)
			for _, i := range breach {
				if other, taken := owner[i]; taken {
					t.Errorf("seed %d: breaches %d and %d share trace %d", seed, other, k, i)
				}
				owner[i] = k
				c := b.connections[i]
				if c.open || !c.breach {
					t.Errorf("seed %d: breach %d follows trace %d, which is open or not a breach trace", seed, k, i)
				}
				ends[c.path[0]]++
				ends[c.path[len(c.path)-1]]++
			}
			port := b.connections[breach[0]].path
			portEnd := port[len(port)-1]
			if !b.inDomain[portEnd] || ends[portEnd] != 1 || ends[hexgrid.GridPosition{}] != 1 {
				t.Errorf("seed %d: breach %d does not run from a port to the center", seed, k)
			}
			for p, count := range ends {
				if p != portEnd && p != (hexgrid.GridPosition{}) && count != 2 {
					t.Errorf("seed %d: breach %d branches or breaks at %v", seed, k, p)
				}
			}
		}
	}
}

// TestTotalCorruptionLeavesOnlyTheCenter checks that a corruption of 1 removes
// every component except the central one, cuts every trace, and leaves no
// intact path for a breach.
func TestTotalCorruptionLeavesOnlyTheCenter(t *testing.T) {
	o := DefaultOptions()
	o.Corruption, o.Breaches = 1, 2
	b, err := buildSigil(t.Context(), o, rand.New(rand.NewSource(1)))
	if err != nil {
		t.Fatal(err)
	}
	d := b.draw()
	for _, c := range d.Base.components {
		if c.Position != (hexgrid.GridPosition{}) {
			t.Errorf("the component at %v survived total corruption", c.Position)
		}
	}
	for _, trace := range d.Base.traces {
		if trace.HideTerminal {
			t.Errorf("the trace from %v survived total corruption intact", trace.Start)
		}
	}
	if len(b.breaches) != 0 {
		t.Errorf("the sigil has %d breaches after total corruption", len(b.breaches))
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
