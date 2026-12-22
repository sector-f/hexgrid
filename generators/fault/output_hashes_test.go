// The files in testdata/output_hashes/ record a SHA-256 hash of the SVG for
// several seeds and option sets, so that they catch any change to the output. To
// regenerate them after an intentional output change, run:
//
//	go test ./generators/fault -run Golden -update
//
// Each file is named after an option set, and each line in it names the seed of
// one run.
//
// The test passes each SVG through goldentest.CanonicalSVG before it hashes
// the SVG. CanonicalSVG sorts the keys of the JSON in the SVG's metadata, so
// that reordering the fields of Options does not change the hashes.

package fault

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
		{"narrow-bottom", func(o *Options) { o.BottomWidth = 0.6 * o.Width }},
		{"all-features", func(o *Options) {
			o.Orientation = "flat"
			o.Background = "#0b0b16"
			o.BaseGlow = true
			o.ShowBackgroundGrid = true
			o.SubstrateSpacing = 4
			o.SubstrateAxes = 3
			o.Impacts = 5
			o.MinRays, o.MaxRays = 1, 6
			o.CrackLength = 70
			o.TurnProbability = 0.5
			o.BendProbability = 0.5
			o.ForkProbability = 0.15
			o.TrunkLines = 3
			o.BuckleProbability = 0.5
		}},
		{"shattered", func(o *Options) {
			o.SubstrateAxes = 1
			o.Impacts = 20
			o.MinRays, o.MaxRays = 6, 6
			o.CrackLength = 200
			o.ForkProbability = 0.3
			o.TrunkLines = 1
		}},
		{"straight", func(o *Options) {
			o.SubstrateSpacing = 6
			o.Impacts = 1
			o.TurnProbability = 0
			o.ForkProbability = 0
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
