package pcb

import (
	"math"
	"math/rand"
	"slices"
	"strings"
	"testing"

	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/geometry"
	"github.com/sector-f/hexgrid/internal/genutil"
)

// branchTestOptions returns normalized options that request both kinds of
// branches from boards with power feeds, extra connections, and inter-cluster
// traces.
func branchTestOptions(t *testing.T) Options {
	t.Helper()
	o := DefaultOptions()
	o.InterClusterTraces = true
	o.MaxPowerSourcesPerCluster = 2
	o.ComponentBranchCount = 6
	o.PadBranchCount = 6
	o, err := normalizeOptions(o)
	if err != nil {
		t.Fatalf("normalizeOptions: %v", err)
	}
	return o
}

func TestBranchesSplitFromTheirTrunksAtBends(t *testing.T) {
	o := branchTestOptions(t)
	topSources, bottomSources, err := powerSourcePositions(o)
	if err != nil {
		t.Fatalf("powerSourcePositions: %v", err)
	}

	kinds := make(map[string]int)
	for seed := int64(0); seed < 10; seed++ {
		plan, err := genutil.WithSeedAttempts(t.Context(), o.GenerationAttempts, seed, func(attemptSeed int64) (boardPlan, error) {
			return buildBoard(t.Context(), o, rand.New(rand.NewSource(attemptSeed)), topSources, bottomSources)
		})
		if err != nil {
			t.Fatalf("seed %d: build board: %v", seed, err)
		}
		occupied := make(map[hexgrid.GridPosition]bool, len(plan.Components))
		for _, component := range plan.Components {
			occupied[component.Position] = true
		}
		inCluster := make(map[hexgrid.GridPosition]bool)
		for _, cluster := range plan.Clusters {
			for _, component := range cluster.Components {
				inCluster[component.Position] = true
			}
		}

		// owners counts the traces that visit each empty cell, apart from the
		// cells that a branch shares with its trunk.
		owners := make(map[hexgrid.GridPosition]int)
		isBranch := func(cells []hexgrid.GridPosition) bool {
			return slices.ContainsFunc(plan.Branches, func(b branchRecord) bool { return slices.Equal(b.Cells, cells) })
		}
		for _, traces := range [][]hexgrid.GridTrace{plan.SignalTraces, plan.PowerTraces, plan.InterClusterTraces, plan.DecorativeTraces} {
			for _, trace := range traces {
				cells := expandCompressedTrace(trace)
				if isBranch(cells) {
					continue
				}
				for _, cell := range cells {
					if !occupied[cell] {
						owners[cell]++
					}
				}
			}
		}
		for _, b := range plan.Branches {
			for _, cell := range b.Cells[b.Bend+1:] {
				if !occupied[cell] {
					owners[cell]++
				}
			}
		}
		for cell, count := range owners {
			if count > 1 {
				t.Errorf("seed %d: %d traces visit the empty cell %v", seed, count, cell)
			}
		}

		// Every bundle that more than one trace shares must fit within the
		// side of the component or core that it leaves.
		radiusScales := clusterRadiusScales(plan.Clusters)
		for layer, traces := range map[string][]hexgrid.GridTrace{"signal": plan.SignalTraces, "inter-cluster": plan.InterClusterTraces} {
			type side struct{ start, step hexgrid.GridPosition }
			lines := make(map[side]int)
			traceCount := make(map[side]int)
			for _, trace := range traces {
				cells := expandCompressedTrace(trace)
				key := side{cells[0], cells[1].Sub(cells[0])}
				lines[key] += trace.Lines
				traceCount[key]++
			}
			for key, total := range lines {
				if traceCount[key] < 2 {
					continue
				}
				radius := componentPhysicalRadius(o, radiusScales[key.start])
				if layer == "inter-cluster" {
					radius = clusterPowerCorePhysicalRadius(o, radiusScales[key.start])
				}
				// The bundle leaves an empty line slot at each edge.
				if width := float64(total+1)*o.TraceSpacing + o.TraceStrokeWidth; width >= radius {
					t.Errorf("seed %d: %d %s lines leave %v through a side that is %.3g inches long, and the bundle is %.3g inches wide",
						seed, total, layer, key.start, radius, width)
				}
			}
		}

		for i, b := range plan.Branches {
			if len(b.Cells) < b.Bend+2 || !slices.Equal(b.Cells[:b.Bend+1], b.TrunkCells[:b.Bend+1]) {
				t.Errorf("seed %d: branch %d does not follow its trunk to the bend at %d", seed, i, b.Bend)
				continue
			}
			in := b.TrunkCells[b.Bend].Sub(b.TrunkCells[b.Bend-1])
			out := b.TrunkCells[b.Bend+1].Sub(b.TrunkCells[b.Bend])
			direction := b.Cells[b.Bend+1].Sub(b.Cells[b.Bend])
			gentle := direction == rotateDirection(in, -1) || direction == rotateDirection(in, 1)
			if in == out || direction == out || !gentle {
				t.Errorf("seed %d: branch %d leaves the trunk in direction %v where the trunk runs %v and then %v", seed, i, direction, in, out)
			}
			end := b.Cells[len(b.Cells)-1]
			if occupied[end] == b.ToPad {
				t.Errorf("seed %d: branch %d ends at %v, which holds a component: %t, but ToPad is %t", seed, i, end, occupied[end], b.ToPad)
			}
			kind := "component"
			if b.ToPad {
				kind = "pad"
			}
			kinds[kind]++
			if !inCluster[b.Cells[0]] {
				t.Errorf("seed %d: branch %d starts at %v, which holds no cluster component", seed, i, b.Cells[0])
			}
			kinds[[...]string{"signal", "inter-cluster"}[b.Layer]]++
		}
	}
	// An inter-cluster trace starts at a small accent core, which has no room
	// for a branch at the default sizes, so the test does not require one.
	for _, kind := range []string{"component", "pad", "signal"} {
		if kinds[kind] == 0 {
			t.Errorf("no seed produced a %s branch; got %v", kind, kinds)
		}
	}
}

// TestBranchesRenderWithoutJogs checks that hexgrid never needs a jog to move a
// branch or its trunk within their shared bundle. A jog would add a segment
// that is much shorter than one grid step between two bends of a line.
func TestBranchesRenderWithoutJogs(t *testing.T) {
	o := branchTestOptions(t)
	for seed := int64(0); seed < 5; seed++ {
		o.Seed = new(seed)
		scene, _, _, err := GenerateScene(t.Context(), o)
		if err != nil {
			t.Fatalf("seed %d: %v", seed, err)
		}
		visual, err := hexgrid.BuildGeometry(scene)
		if err != nil {
			t.Fatalf("seed %d: %v", seed, err)
		}
		var lines []geometry.Trace
		for _, layer := range visual.Layers {
			lines = append(lines, layer.Traces...)
		}
		for _, line := range lines {
			for i := 1; i+2 < len(line.Points); i++ {
				a, b := line.Points[i], line.Points[i+1]
				if length := math.Hypot(b.X-a.X, b.Y-a.Y); length < o.Pitch/4 {
					t.Errorf("seed %d: a line has a %.3g-inch segment between two bends: %v", seed, length, line.Points)
				}
			}
		}
	}
}

func TestBranchCountsOfZeroLeaveTheMetadataUnchanged(t *testing.T) {
	o := DefaultOptions()
	o.Seed = new(int64(3))
	svg, _, _, err := Generate(o)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(svg, "BranchCount") {
		t.Error("the metadata names a branch count, although both counts are zero")
	}
}

func TestValidateRejectsInvalidBranchCounts(t *testing.T) {
	tests := []struct {
		name string
		edit func(*Options)
		want string
	}{
		{"negative component branches", func(o *Options) { o.ComponentBranchCount = -1 }, "component branch count"},
		{"too many component branches", func(o *Options) { o.ComponentBranchCount = maxBranchCount + 1 }, "component branch count"},
		{"negative pad branches", func(o *Options) { o.PadBranchCount = -1 }, "pad branch count"},
		{"too many pad branches", func(o *Options) { o.PadBranchCount = maxBranchCount + 1 }, "pad branch count"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			o := DefaultOptions()
			tt.edit(&o)
			if err := o.Validate(); err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Errorf("Validate() = %v, want an error that contains %q", err, tt.want)
			}
		})
	}
}
