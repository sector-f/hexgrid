// Golden files in testdata/ hold the expected SVG output. To regenerate them
// after an intentional output change, run:
//
//	go test ./generators/pcb -run Golden -update
//
// Review the resulting diff before committing it.

package pcb

import (
	"testing"

	"github.com/sector-f/hexgrid/internal/goldentest"
	"github.com/sector-f/hexgrid/internal/svgtest"
)

func TestDefaultGolden(t *testing.T) {
	opts := DefaultOptions()
	opts.Seed = 42
	opts.SeedSet = true

	filename := "testdata/golden_default.svg"

	got, _, _, err := Generate(opts)
	if err != nil {
		t.Fatal(err)
	}

	svgtest.CheckWellFormed(t, got)
	goldentest.Assert(t, filename, []byte(got))
}

func TestOptionsGolden(t *testing.T) {
	opts := DefaultOptions()
	opts.Background = "#111111"
	opts.ClusterCount = 10
	opts.ComponentCount = 50
	opts.ConstrainLayoutToPowerSourceTrapezoid = true
	opts.BaseGlow = true
	opts.AccentGlow = true
	opts.InterClusterTraces = true
	opts.PowerSourceSpacing = PowerSourceSpacingAdjacent
	opts.TopPowerSourceCount = 15
	opts.MinPowerSourcesPerCluster = 0
	opts.DecorativeTraceCount = 10
	opts.PowerSourceStyle = PowerSourceStyleDouble
	opts.Seed = 42
	opts.SeedSet = true

	filename := "testdata/golden_options.svg"

	got, _, _, err := Generate(opts)
	if err != nil {
		t.Fatal(err)
	}

	svgtest.CheckWellFormed(t, got)
	goldentest.Assert(t, filename, []byte(got))
}

func TestAllFeaturesAreWellFormed(t *testing.T) {
	opts := DefaultOptions()
	opts.BaseGlow = true
	opts.AccentGlow = true
	opts.InterClusterTraces = true
	opts.DecorativeTraceCount = 10
	opts.Connections = 30
	opts.ShowBackgroundGrid = true
	opts.GridStrokeWidth = 0.004
	opts.Seed = 7
	opts.SeedSet = true

	got, _, _, err := Generate(opts)
	if err != nil {
		t.Fatal(err)
	}

	svgtest.CheckWellFormed(t, got)
}
