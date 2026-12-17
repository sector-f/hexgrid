// Golden files in testdata/ hold the expected SVG output. To regenerate them
// after an intentional output change, run:
//
//	go test ./generators/pcb -run Golden -update
//
// Review the resulting diff before committing it.
//
// The tests pass each SVG through goldentest.CanonicalSVG before they compare
// it with a golden file. CanonicalSVG sorts the keys of the JSON in the SVG's
// metadata, so that reordering the fields of Options does not change the
// golden files.

package pcb

import (
	"testing"

	"github.com/sector-f/hexgrid/internal/goldentest"
	"github.com/sector-f/hexgrid/internal/svgtest"
)

// configureOptionsGolden applies the settings that TestOptionsGolden and the
// "options" hash golden share.
func configureOptionsGolden(o *Options) {
	o.Background = "#111111"
	o.ClusterCount = 10
	o.ComponentCount = 50
	o.ConstrainLayoutToPowerSourceTrapezoid = true
	o.BaseGlow = true
	o.AccentGlow = true
	o.InterClusterTraces = true
	o.PowerSourceSpacing = PowerSourceSpacingAdjacent
	o.TopPowerSourceCount = 15
	o.MinPowerSourcesPerCluster = 0
	o.DecorativeTraceCount = 10
	o.PowerSourceStyle = PowerSourceStyleDouble
}

// configureAllFeatures applies the settings that TestAllFeaturesAreWellFormed and
// the "all-features" hash golden share.
func configureAllFeatures(o *Options) {
	o.BaseGlow = true
	o.AccentGlow = true
	o.InterClusterTraces = true
	o.DecorativeTraceCount = 10
	o.Connections = 30
	o.ShowBackgroundGrid = true
	o.GridStrokeWidth = 0.004
}

func TestDefaultGolden(t *testing.T) {
	opts := DefaultOptions()
	opts.Seed = new(int64(42))

	filename := "testdata/golden_default.svg"

	got, _, _, err := Generate(opts)
	if err != nil {
		t.Fatal(err)
	}

	svgtest.CheckWellFormed(t, got)
	goldentest.Assert(t, filename, goldentest.CanonicalSVG(t, got))
}

func TestOptionsGolden(t *testing.T) {
	opts := DefaultOptions()
	configureOptionsGolden(&opts)
	opts.Seed = new(int64(42))

	filename := "testdata/golden_options.svg"

	got, _, _, err := Generate(opts)
	if err != nil {
		t.Fatal(err)
	}

	svgtest.CheckWellFormed(t, got)
	goldentest.Assert(t, filename, goldentest.CanonicalSVG(t, got))
}

func TestAllFeaturesAreWellFormed(t *testing.T) {
	opts := DefaultOptions()
	configureAllFeatures(&opts)
	opts.Seed = new(int64(7))

	got, _, _, err := Generate(opts)
	if err != nil {
		t.Fatal(err)
	}

	svgtest.CheckWellFormed(t, got)
}
