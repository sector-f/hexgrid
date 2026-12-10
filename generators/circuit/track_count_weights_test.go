package circuit

import (
	"fmt"
	"math/rand"
	"testing"

	"github.com/sector-f/hexgrid/geometry"
)

// routeForTest places components and routes connections for one seed, in the
// same way that generateAttempt does.
func routeForTest(t *testing.T, opts Options, seed int64) ([]placedComponent, []acceptedConnection) {
	t.Helper()

	opts, err := normalizeOptions(opts)
	if err != nil {
		t.Fatalf("normalizeOptions: %v", err)
	}
	rng := rand.New(rand.NewSource(seed))
	components, edges, err := chooseComponents(t.Context(), opts, rng)
	if err != nil {
		t.Fatalf("chooseComponents: %v", err)
	}
	baseAngle := geometry.OrientationBaseAngle(opts.Orientation)
	accepted, _, err := newRouter(opts, components, edges, baseAngle, rng).route(t.Context())
	if err != nil {
		t.Fatalf("route: %v", err)
	}
	if len(accepted) == 0 {
		t.Fatal("no connections were accepted, so the test cannot check any line counts")
	}
	return components, accepted
}

func TestTrackCountWeightsSelectBundleSize(t *testing.T) {
	// At the default sizes, three tracks fit inside every pair of components,
	// including the smallest ones.
	tests := []struct {
		name    string
		weights []float64
		want    int
	}{
		{name: "only single tracks", weights: []float64{100, 0, 0}, want: 1},
		{name: "only triple tracks", weights: []float64{0, 0, 100}, want: 3},
	}
	for _, tt := range tests {
		for seed := int64(1); seed <= 5; seed++ {
			t.Run(fmt.Sprintf("%s/seed %d", tt.name, seed), func(t *testing.T) {
				opts := DefaultOptions()
				opts.MaxParallel = 3
				opts.TrackCountWeights = tt.weights

				_, accepted := routeForTest(t, opts, seed)
				for i, connection := range accepted {
					if connection.Lines != tt.want {
						t.Errorf("connection %d has %d lines, want %d", i, connection.Lines, tt.want)
					}
				}
			})
		}
	}
}

func TestTrackCountWeightsFallBackToSmallestFeasibleCount(t *testing.T) {
	opts := DefaultOptions()
	opts.MaxParallel = 3
	opts.TrackCountWeights = []float64{0, 0, 100}
	// Three tracks at this spacing do not fit inside even the largest
	// component, so every feasible count has a weight of zero.
	opts.ParallelSpacing = 0.2

	for seed := int64(1); seed <= 5; seed++ {
		_, accepted := routeForTest(t, opts, seed)
		for i, connection := range accepted {
			if connection.Lines != 1 {
				t.Errorf("seed %d: connection %d has %d lines, want 1", seed, i, connection.Lines)
			}
		}
	}
}
