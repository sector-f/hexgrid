// Golden files in testdata/ hold the expected SVG output. To regenerate them
// after an intentional output change, run:
//
//	go test ./generators/circuit -run Golden -update
//
// Review the resulting diff before committing it.

package circuit

import (
	"testing"

	"github.com/sector-f/hexgrid/internal/goldentest"
)

func TestDefaultGolden(t *testing.T) {
	opts := DefaultOptions()
	opts.Seed = 42
	opts.SeedSet = true

	filename := "testdata/golden.svg"

	got, _, _, err := Generate(opts)
	if err != nil {
		t.Fatal(err)
	}

	goldentest.Assert(t, filename, []byte(got))
}

func TestDefaultGoldenDeterministicRouteCost(t *testing.T) {
	opts := DefaultOptions()
	opts.UseDeterministicRouteCost = true
	opts.Seed = 42
	opts.SeedSet = true

	filename := "testdata/golden_deterministic.svg"

	got, _, _, err := Generate(opts)
	if err != nil {
		t.Fatal(err)
	}

	goldentest.Assert(t, filename, []byte(got))
}

func TestDefaultGoldenWithLabels(t *testing.T) {
	opts := DefaultOptions()
	opts.ShowLabels = true
	opts.LabelProbability = 1.0
	opts.LabelFont = "DejaVu Sans Mono"
	opts.Seed = 42
	opts.SeedSet = true

	filename := "testdata/golden_labels.svg"

	got, _, _, err := Generate(opts)
	if err != nil {
		t.Fatal(err)
	}

	goldentest.Assert(t, filename, []byte(got))
}
