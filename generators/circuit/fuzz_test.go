package circuit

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
// randomized placement did not find a layout. Any other error means that
// validation accepted options that cannot render.
//
// By default, go test runs only the seed corpus. Run the fuzzer with:
//
//	go test ./generators/circuit -run '^$' -fuzz FuzzGenerate -fuzztime 2m
func FuzzGenerate(f *testing.F) {
	// The arguments are seed, component count minus one, component radius,
	// parallel spacing, and whether the orientation is flat.
	f.Add(int64(42), uint8(17), 0.40, 0.035, false)
	f.Add(int64(42), uint8(17), 0.40, 0.035, true)
	f.Add(int64(1), uint8(39), 0.43, 0.2, false)
	f.Add(int64(2), uint8(0), 0.03, 0.001, true)
	f.Add(int64(3), uint8(11), 0.05, 0.05, false)

	f.Fuzz(func(t *testing.T, seed int64, componentCount uint8, componentRadius, parallelSpacing float64, flat bool) {
		o := DefaultOptions()
		o.Seed = seed
		o.SeedSet = true
		o.ComponentCount = int(componentCount%40) + 1

		var ok bool
		if o.ComponentRadius, ok = fuzzRange(componentRadius, 0.5); !ok {
			t.Skip()
		}
		if o.ParallelSpacing, ok = fuzzRange(parallelSpacing, 0.3); !ok {
			t.Skip()
		}
		if flat {
			o.Orientation = "flat"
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
