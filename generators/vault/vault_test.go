package vault

import (
	"context"
	"errors"
	"fmt"
	"math/rand"
	"slices"
	"testing"

	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/internal/latticepath"
	"github.com/sector-f/hexgrid/internal/svgtest"
)

func TestGenerateIsDeterministic(t *testing.T) {
	opts := DefaultOptions()
	opts.VaultCount = 3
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
		Generator:        "vault",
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

	metadata.Generator = "drainage"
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
	opts.Width, opts.Height = 1, 1
	if _, err := Generate(opts); err == nil {
		t.Error("expected an error for a canvas without room for a vault")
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
		{"zero vaults", func(o *Options) { o.VaultCount = 0 }},
		{"too many vaults", func(o *Options) { o.VaultCount = 9 }},
		{"zero walls", func(o *Options) { o.Walls = 0 }},
		{"too many walls", func(o *Options) { o.Walls = 9 }},
		{"zero gates", func(o *Options) { o.GatesPerWall = 0 }},
		{"too many gates", func(o *Options) { o.GatesPerWall = 5 }},
		{"four wall lines", func(o *Options) { o.WallLines = 4 }},
		{"corridor step of one", func(o *Options) { o.CorridorStep = 1 }},
		{"corridor step above four", func(o *Options) { o.CorridorStep = 5 }},
		{"negative straightness", func(o *Options) { o.Straightness = -0.1 }},
		{"straightness above one", func(o *Options) { o.Straightness = 1.1 }},
		{"zero trunk lines", func(o *Options) { o.TrunkLines = 0 }},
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

func TestSingleVaultSitsAtTheCenter(t *testing.T) {
	o := DefaultOptions()
	l := newLattice(o)
	vaults := placeVaults(&l, rand.New(rand.NewSource(1)))
	if len(vaults) != 1 || vaults[0].center != (hexgrid.GridPosition{}) {
		t.Fatalf("vault centers = %v, want one vault at the origin", vaults)
	}
	if got := len(vaults[0].walls); got != o.Walls {
		t.Errorf("the vault has %d walls, want %d", got, o.Walls)
	}
}

// TestVaultsAreSeparated checks that the outer walls of the vaults keep their
// clearance from each other and from the canvas edge, and that every gate is
// an edge of its wall's ring between a triangle inside the wall and a triangle
// outside it.
func TestVaultsAreSeparated(t *testing.T) {
	o := DefaultOptions()
	o.VaultCount = 6
	o.GatesPerWall = 4
	l := newLattice(o)
	vaults := placeVaults(&l, rand.New(rand.NewSource(3)))
	if len(vaults) < 2 {
		t.Fatalf("placed %d vaults, want several", len(vaults))
	}
	for i, v := range vaults {
		if l.edgeDistance[v.center]-v.radius() < edgeClearance {
			t.Errorf("vault %d is too close to the canvas edge", i)
		}
		for j, other := range vaults[i+1:] {
			if gap := l.distance(v.center, other.center) - v.radius() - other.radius(); gap < vaultClearance {
				t.Errorf("vaults %d and %d are %d steps apart, want at least %d", i, i+1+j, gap, vaultClearance)
			}
		}
		for k, radius := range v.walls {
			if k > 0 && radius-v.walls[k-1] < 2 {
				t.Errorf("vault %d: walls %d and %d are fewer than two steps apart", i, k-1, k)
			}
			for _, g := range v.gates[k] {
				if l.distance(v.center, g.a) != radius || l.distance(v.center, g.b) != radius || l.distance(g.a, g.b) != 1 {
					t.Errorf("vault %d: the gate from %v to %v is not an edge of wall %d", i, g.a, g.b, k)
				}
				if l.distance(v.center, g.inner) != radius-1 || l.distance(v.center, g.outer) != radius+1 {
					t.Errorf("vault %d: the gate from %v to %v does not lead through wall %d", i, g.a, g.b, k)
				}
				if radius > 2 {
					corners := l.ringCells(v.center, radius)
					for c := 0; c < len(corners); c += radius {
						if corners[c] == g.a || corners[c] == g.b {
							t.Errorf("vault %d: the gate from %v to %v touches a corner of wall %d", i, g.a, g.b, k)
						}
					}
				}
			}
		}
	}
}

// TestMazeReachesEveryCell checks that the open edges connect every triangle
// inside every vault to the triangles around the vault's core.
func TestMazeReachesEveryCell(t *testing.T) {
	o := DefaultOptions()
	o.VaultCount = 3
	l := newLattice(o)
	rng := rand.New(rand.NewSource(5))
	vaults := placeVaults(&l, rng)
	m := buildMaze(&l, vaults, rng)
	if len(m.tris) == 0 {
		t.Fatal("the maze has no triangles")
	}
	for _, v := range vaults {
		step := o.CorridorStep
		chamber := makeTri(v.center, v.center.Add(scaled(0, step)), v.center.Add(scaled(1, step)))
		reached := map[tri]bool{chamber: true}
		queue := []tri{chamber}
		for len(queue) > 0 {
			current := queue[0]
			queue = queue[1:]
			for i := range 3 {
				next := current.neighbor(i)
				if _, inside := m.band[next]; inside && m.open[current.edge(i)] && !reached[next] {
					reached[next] = true
					queue = append(queue, next)
				}
			}
		}
		for _, cell := range m.tris {
			if v.band(&l, cell) >= 0 && !reached[cell] {
				t.Errorf("no passage leads from the triangle %v to the core at %v", cell, v.center)
			}
		}
	}
}

// TestIntrusionRouteRunsFromACoreToTheEdge checks that the intrusion route
// starts at a core, leaves the vault through an opening in its outer wall, ends
// on the canvas edge, and never touches a wall.
func TestIntrusionRouteRunsFromACoreToTheEdge(t *testing.T) {
	o := DefaultOptions()
	o.VaultCount = 3
	l := newLattice(o)
	rng := rand.New(rand.NewSource(2))
	vaults := placeVaults(&l, rng)
	m := buildMaze(&l, vaults, rng)
	out := planOutside(&l, vaults, m, rng)

	if out.target < 0 || len(out.intrusion) < 2 {
		t.Fatalf("the map has no intrusion route: %+v", out)
	}
	target := vaults[out.target]
	if core := out.intrusion[0]; core != target.center {
		t.Errorf("the route starts at %v, want the target core at %v", core, target.center)
	}
	if port := out.intrusion[len(out.intrusion)-1]; !l.isEdge(port) {
		t.Errorf("the access port at %v is not on the canvas edge", port)
	}
	outerGates := target.gates[len(target.gates)-1]
	if !slices.ContainsFunc(outerGates, func(g gate) bool { return slices.Contains(out.intrusion, g.outer) }) {
		t.Error("the route does not leave through an opening in the target's outer wall")
	}
	walls := wallPositions(&l, vaults, m)
	for i, position := range out.intrusion {
		if walls[position] {
			t.Errorf("the route touches a wall at %v", position)
		}
		if i > 0 && position.DistanceTo(out.intrusion[i-1]) != 1 {
			t.Errorf("route positions %d and %d are not neighbors", i-1, i)
		}
	}
}

func TestTrunksConnectTheVaults(t *testing.T) {
	o := DefaultOptions()
	o.VaultCount = 4
	l := newLattice(o)
	rng := rand.New(rand.NewSource(4))
	vaults := placeVaults(&l, rng)
	m := buildMaze(&l, vaults, rng)
	out := planOutside(&l, vaults, m, rng)

	owner := make(map[hexgrid.GridPosition]int)
	for i, v := range vaults {
		for _, cell := range l.ringCells(v.center, v.radius()) {
			owner[cell] = i
		}
	}
	if len(out.trunks) != len(vaults)-1 {
		t.Errorf("the map has %d trunk lines for %d vaults, want %d", len(out.trunks), len(vaults), len(vaults)-1)
	}
	for i, trunk := range out.trunks {
		from, okFrom := owner[trunk[0]]
		to, okTo := owner[trunk[len(trunk)-1]]
		if !okFrom || !okTo || from == to {
			t.Errorf("trunk %d does not connect the outer walls of two different vaults", i)
		}
		if !out.sockets[trunk[0]] || !out.sockets[trunk[len(trunk)-1]] {
			t.Errorf("trunk %d does not end at two sockets", i)
		}
	}

	o.Trunks = false
	l = newLattice(o)
	rng = rand.New(rand.NewSource(4))
	vaults = placeVaults(&l, rng)
	m = buildMaze(&l, vaults, rng)
	if out := planOutside(&l, vaults, m, rng); len(out.trunks) != 0 {
		t.Errorf("the map has %d trunk lines with trunks disabled", len(out.trunks))
	}
}

// TestDrawingInvariants checks the properties that keep the art legible: every
// trace follows lattice lines, starts at a component of its own layer, and
// ends at a component if it hides its terminal pad. Two traces share a position
// only at a component, and no trace passes through a visible component.
func TestDrawingInvariants(t *testing.T) {
	configurations := map[string]func(*Options){
		"default":       func(*Options) {},
		"flat":          func(o *Options) { o.Orientation = "flat" },
		"several":       func(o *Options) { o.VaultCount = 4 },
		"many":          func(o *Options) { o.VaultCount, o.GatesPerWall = 8, 4 },
		"step 3":        func(o *Options) { o.CorridorStep = 3 },
		"step 4":        func(o *Options) { o.CorridorStep = 4 },
		"one wall":      func(o *Options) { o.Walls, o.GatesPerWall = 1, 1 },
		"many walls":    func(o *Options) { o.Walls = 8 },
		"no route":      func(o *Options) { o.IntrusionRoute, o.VaultCount = false, 3 },
		"no trunks":     func(o *Options) { o.Trunks, o.VaultCount = false, 3 },
		"twisting":      func(o *Options) { o.Straightness = 0 },
		"straight":      func(o *Options) { o.Straightness = 1 },
		"single lines":  func(o *Options) { o.WallLines, o.TrunkLines = 1, 1 },
		"wide canvas":   func(o *Options) { o.Width, o.Height, o.VaultCount = 16, 5, 3 },
		"narrow canvas": func(o *Options) { o.Width, o.Height = 3, 8 },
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
	d, err := buildDrawing(t.Context(), o, rand.New(rand.NewSource(seed)))
	if err != nil {
		t.Fatal(err)
	}
	if o.IntrusionRoute != (len(d.Accent.traces) > 0) {
		t.Errorf("the drawing has %d accent traces with the intrusion route set to %v", len(d.Accent.traces), o.IntrusionRoute)
	}

	// A vault wall passes through the hidden anchors where the maze walls
	// meet it, so only the visible components count for the pass-through
	// check.
	nodes := make(map[hexgrid.GridPosition]bool)
	visible := make(map[hexgrid.GridPosition]bool)
	for _, l := range []layer{d.Base, d.Accent} {
		for _, component := range l.components {
			nodes[component.Position] = true
			if !component.Hidden || component.RadiusScale != anchorRadiusScale {
				visible[component.Position] = true
			}
		}
	}
	used := make(map[hexgrid.GridPosition]bool)
	for _, l := range []layer{d.Base, d.Accent} {
		for i, trace := range l.traces {
			if !l.placed[trace.Start] {
				t.Errorf("trace %d starts at %v, which has no component in its layer", i, trace.Start)
			}
			path := expandPath(t, trace)
			end := path[len(path)-1]
			if trace.HideTerminal && !l.placed[end] {
				t.Errorf("trace %d hides its terminal at %v, which has no component in its layer", i, end)
			}
			for j, position := range path {
				if j == 0 || (j == len(path)-1 && nodes[position]) {
					continue
				}
				if visible[position] {
					t.Errorf("trace %d passes through the component at %v", i, position)
				}
				if nodes[position] {
					continue
				}
				if used[position] {
					t.Errorf("two traces share the position %v", position)
				}
				used[position] = true
			}
		}
	}

	// Every component except a hidden anchor is drawn by exactly one layer,
	// so that the glows of the two layers never mix on it.
	drawn := make(map[hexgrid.GridPosition]int)
	for _, l := range []layer{d.Base, d.Accent} {
		for _, c := range l.components {
			if !c.Hidden {
				drawn[c.Position]++
			}
		}
	}
	for _, l := range []layer{d.Base, d.Accent} {
		for _, c := range l.components {
			if visible[c.Position] && drawn[c.Position] != 1 {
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

func TestRingVisitsEveryPositionOnce(t *testing.T) {
	center := hexgrid.GridPosition{Q: 2, R: -1}
	positions := ring(center, 3, 2)
	if len(positions) != 18 {
		t.Fatalf("the ring has %d positions, want 18", len(positions))
	}
	seen := make(map[hexgrid.GridPosition]bool)
	for i, p := range positions {
		if p.DistanceTo(center) != 6 {
			t.Errorf("position %d (%v) is %d steps from the center, want 6", i, p, p.DistanceTo(center))
		}
		if next := positions[(i+1)%len(positions)]; p.DistanceTo(next) != 2 {
			t.Errorf("positions %d and %d are not neighboring corridor cells", i, (i+1)%len(positions))
		}
		if seen[p] {
			t.Errorf("the ring visits %v twice", p)
		}
		seen[p] = true
	}
}
