// The files in testdata/output_hashes/ record a SHA-256 hash of the SVG for
// several seeds and option sets, so that they catch any change to the output. To
// regenerate them after an intentional output change, run:
//
//	go test ./generators/motherboard -run Golden -update
//
// Each file is named after an option set, and each line in it names the seed of
// one run.
//
// The test passes each SVG through goldentest.CanonicalSVG before it hashes
// the SVG. CanonicalSVG sorts the keys of the JSON in the SVG's metadata, so
// that reordering the fields of Options does not change the hashes.

package motherboard

import (
	"crypto/sha256"
	"fmt"
	"strings"
	"testing"

	"github.com/sector-f/hexgrid/internal/goldentest"
)

// hashSeeds is the number of seeds that each option set generates.
const hashSeeds = 10

func TestOutputHashesGolden(t *testing.T) {
	if goldentest.RaceEnabled {
		t.Skip("the hash goldens run only without -race")
	}

	optionSets := []struct {
		name      string
		configure func(*Options)
	}{
		{"default", func(*Options) {}},
		{"holo", func(o *Options) {
			o.BackgroundTiles = "holo"
			o.TileDamage = 0.4
		}},
		{"regions", func(o *Options) { o.BackgroundTiles = "regions" }},
		{"narrow-bottom", func(o *Options) {
			o.BottomWidth = 0.6 * o.Width
			o.BottomPowerSourceCount = 5
		}},
		{"all-features", func(o *Options) {
			o.Background = "#0b0b16"
			o.BaseGlow = true
			o.AccentGlow = true
			o.ShowBackgroundGrid = true
			o.GridColor = "#141b30"
			o.InterClusterTraces = 10
			o.MaxPowerSourcesPerCluster = 2
			o.ClusterHueVariation = 30
			o.PowerSourceSize = 0.78
			o.TopPowerSourceCount = 6
			o.BottomPowerSourceCount = 6
			o.FillerDensity = 0.7
			o.FillerColor = "#8a5cff"
			o.FillerHueVariation = 40
		}},
		{"sparse-filler", func(o *Options) {
			o.ClusterCount = 4
			o.MinComponentsPerCluster = 4
			o.MaxComponentsPerCluster = 8
			o.FillerDensity = 1
			o.FillerMaxLines = 2
		}},
		{"dense", func(o *Options) {
			o.Pitch = 0.32
			o.ComponentMinSize = 0.31875
			o.ComponentMaxSize = 0.425
			o.PowerSourceSize = 1.275
			o.TopPowerSourceCount = 5
			o.BottomPowerSourceCount = 5
			o.MinComponentsPerCluster = 18
			o.MaxComponentsPerCluster = 28
			o.Connections = 30
		}},
	}

	for _, set := range optionSets {
		t.Run(set.name, func(t *testing.T) {
			t.Parallel()

			var lines strings.Builder
			for seed := range int64(hashSeeds) {
				opts := DefaultOptions()
				set.configure(&opts)
				opts.Seed = new(seed)

				// An error is recorded instead of failing the test, so that a
				// change that adds or removes an error appears in the diff.
				svg, err := Generate(opts)
				if err != nil {
					fmt.Fprintf(&lines, "seed=%d error=%v\n", seed, err)
					continue
				}
				fmt.Fprintf(&lines, "seed=%d sha256=%x\n", seed, sha256.Sum256(goldentest.CanonicalSVG(t, svg)))
			}

			goldentest.Assert(t, "testdata/output_hashes/"+set.name+".txt", []byte(lines.String()))
		})
	}
}
