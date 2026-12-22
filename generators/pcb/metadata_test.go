package pcb

import (
	"errors"
	"math"
	"testing"

	"github.com/sector-f/hexgrid"
)

func TestMetadataReproducesSVG(t *testing.T) {
	opts := DefaultOptions()
	opts.BaseGlow = true
	opts.InterClusterTraces = true
	opts.DecorativeTraceCount = 5
	opts.PowerSourceStyle = PowerSourceStyleDouble

	svg, _, _, err := Generate(opts)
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

	again, _, _, err := Generate(recorded)
	if err != nil {
		t.Fatal(err)
	}
	if again != svg {
		t.Error("the recorded options do not reproduce the SVG")
	}
}

func TestOptionsFromMetadataRejectsMismatches(t *testing.T) {
	metadata := hexgrid.GenerationMetadata{
		Generator:        "pcb",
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

	metadata.Generator = "circuit"
	if _, err := OptionsFromMetadata(metadata); err == nil || errors.Is(err, ErrAlgorithmVersionMismatch) {
		t.Errorf("error for a different generator = %v, want a different error", err)
	}
}

// TestOptionsFromMetadataConvertsGridRadius checks metadata from before
// GridScale replaced GridRadius.
func TestOptionsFromMetadataConvertsGridRadius(t *testing.T) {
	options, err := OptionsFromMetadata(hexgrid.GenerationMetadata{
		Generator:        generatorName,
		AlgorithmVersion: AlgorithmVersion,
		Options:          []byte(`{"Pitch":0.6,"GridRadius":0.3}`),
	})
	if err != nil {
		t.Fatal(err)
	}
	if got := options.GridRadius(options.Pitch); math.Abs(got-0.3) > 1e-12 {
		t.Errorf("grid radius = %g, want the recorded 0.3", got)
	}
}
