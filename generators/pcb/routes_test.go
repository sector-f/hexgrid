package pcb

import (
	"fmt"
	"math/rand"
	"testing"

	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/internal/genutil"
)

// TestRoutesDoNotShareEmptyCells checks that no cell without a component belongs
// to two routes, across power, signal, inter-cluster, and decorative routes.
// Two routes that share no empty cell cannot cross each other between
// components.
func TestRoutesDoNotShareEmptyCells(t *testing.T) {
	o := DefaultOptions()
	o.Connections = 30
	o.InterClusterTraces = true
	o.DecorativeTraceCount = 20
	o.MaxPowerSourcesPerCluster = 3
	o, err := normalizeOptions(o)
	if err != nil {
		t.Fatalf("normalizeOptions: %v", err)
	}
	topSources, bottomSources, err := powerSourcePositions(o)
	if err != nil {
		t.Fatalf("powerSourcePositions: %v", err)
	}

	routeCounts := make(map[string]int)
	for seed := int64(0); seed < 40; seed++ {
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

		// owners maps each empty cell to the name of the route that visits it.
		owners := make(map[hexgrid.GridPosition]string)
		addRoute := func(kind string, index int, cells []hexgrid.GridPosition) {
			name := fmt.Sprintf("%s route %d", kind, index)
			if len(cells) < 2 {
				t.Fatalf("seed %d: %s has %d cells, want at least 2", seed, name, len(cells))
			}
			routeCounts[kind]++
			for _, cell := range cells {
				if occupied[cell] {
					continue
				}
				if owner, taken := owners[cell]; taken && owner != name {
					t.Errorf("seed %d: empty cell %v belongs to both %s and %s", seed, cell, owner, name)
				}
				owners[cell] = name
			}
		}
		for i, cells := range plan.PowerRoutes {
			addRoute("power", i, cells)
		}
		for i, trace := range plan.SignalTraces {
			addRoute("signal", i, expandCompressedTrace(trace))
		}
		for i, trace := range plan.InterClusterTraces {
			addRoute("inter-cluster", i, expandCompressedTrace(trace))
		}
		for i, trace := range plan.DecorativeTraces {
			addRoute("decorative", i, expandCompressedTrace(trace))
		}
	}

	// Guard against a configuration change that would leave a route type out.
	for _, kind := range []string{"power", "signal", "inter-cluster", "decorative"} {
		if routeCounts[kind] == 0 {
			t.Errorf("no %s routes were generated, so the test did not check them", kind)
		}
	}
	t.Logf("route counts: %v", routeCounts)
}

// TestTracesNeverTurnSharply checks that no trace of any kind turns by more than
// 60 degrees, including branches and decorative traces.
func TestTracesNeverTurnSharply(t *testing.T) {
	o := DefaultOptions()
	o.Connections = 30
	o.InterClusterTraces = true
	o.DecorativeTraceCount = 20
	o.MaxPowerSourcesPerCluster = 3
	o.ComponentBranchCount = 8
	o.PadBranchCount = 8
	o, err := normalizeOptions(o)
	if err != nil {
		t.Fatalf("normalizeOptions: %v", err)
	}
	topSources, bottomSources, err := powerSourcePositions(o)
	if err != nil {
		t.Fatalf("powerSourcePositions: %v", err)
	}

	for seed := int64(0); seed < 5; seed++ {
		plan, err := genutil.WithSeedAttempts(t.Context(), o.GenerationAttempts, seed, func(attemptSeed int64) (boardPlan, error) {
			return buildBoard(t.Context(), o, rand.New(rand.NewSource(attemptSeed)), topSources, bottomSources)
		})
		if err != nil {
			t.Fatalf("seed %d: build board: %v", seed, err)
		}
		for kind, traces := range map[string][]hexgrid.GridTrace{
			"signal":        plan.SignalTraces,
			"power":         plan.PowerTraces,
			"inter-cluster": plan.InterClusterTraces,
			"decorative":    plan.DecorativeTraces,
		} {
			for i, trace := range traces {
				if cells := expandCompressedTrace(trace); hasSharpTurn(cells) {
					t.Errorf("seed %d: %s trace %d turns sharply: %v", seed, kind, i, cells)
				}
			}
		}
	}
}
