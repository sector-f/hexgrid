package pcb

import (
	"errors"
	"math"
	"testing"

	"github.com/sector-f/hexgrid/internal/genutil"
)

// fuzzRange maps an arbitrary fuzzed value into [0, limit). It reports false for
// values that cannot be mapped.
func fuzzRange(value, limit float64) (float64, bool) {
	if math.IsNaN(value) || math.IsInf(value, 0) {
		return 0, false
	}
	return math.Mod(math.Abs(value), limit), true
}

// FuzzGenerate checks that every option set that passes validation can be
// rendered. Generate may still fail with a retryable error, which means that the
// randomized placement or routing did not find a layout. Any other error means
// that validation accepted options that cannot render.
//
// By default, go test runs only the seed corpus. Run the fuzzer with:
//
//	go test ./generators/pcb -run '^$' -fuzz FuzzGenerate -fuzztime 2m
func FuzzGenerate(f *testing.F) {
	// The arguments are seed, minimum radius, maximum radius, trace spacing,
	// maximum parallel tracks minus one, inter-cluster traces, decorative
	// traces, and extra connections. A radius of zero leaves that bound unset.
	f.Add(int64(1), 0.0, 0.0, 0.032, uint8(2), false, false, true)
	f.Add(int64(1), 0.03, 0.0, 0.032, uint8(2), false, false, true)
	f.Add(int64(2), 0.03, 0.26, 0.032, uint8(2), true, true, true)
	f.Add(int64(3), 0.05, 0.1, 0.06, uint8(2), true, true, false)
	f.Add(int64(4), 0.01, 0.28, 0.01, uint8(0), true, false, true)

	f.Fuzz(func(t *testing.T, seed int64, minRadius, maxRadius, traceSpacing float64, maxParallel uint8, interCluster, decorative, connections bool) {
		o := DefaultOptions()
		o.Seed = seed
		o.SeedSet = true

		var ok bool
		if o.ComponentMinRadius, ok = fuzzRange(minRadius, 0.3); !ok {
			t.Skip()
		}
		if o.ComponentMaxRadius, ok = fuzzRange(maxRadius, 0.3); !ok {
			t.Skip()
		}
		if o.TraceSpacing, ok = fuzzRange(traceSpacing, 0.1); !ok {
			t.Skip()
		}
		o.MaxParallel = int(maxParallel%3) + 1
		o.InterClusterTraces = interCluster
		if decorative {
			o.DecorativeTraceCount = 10
		}
		if !connections {
			o.Connections = 0
		}
		if _, err := normalizeOptions(o); err != nil {
			t.Skip()
		}

		_, _, _, err := Generate(o)
		if err != nil && !errors.As(err, new(*genutil.RetryableError)) {
			t.Fatalf("Generate() returned a permanent error for options that passed validation: %v\noptions: %+v", err, o)
		}
	})
}
