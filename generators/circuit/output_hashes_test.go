// The files in testdata/output_hashes/ record a SHA-256 hash of the SVG for many
// seeds and option sets. The golden SVGs cover only one seed each, so these
// files catch changes that affect the output for other seeds or options. To
// regenerate them after an intentional output change, run:
//
//	go test ./generators/circuit -run Golden -update
//
// Each file is named after an option set, and each line in it names the
// orientation and seed of one run.
//
// The test passes each SVG through goldentest.CanonicalSVG before it hashes
// the SVG. CanonicalSVG sorts the keys of the JSON in the SVG's metadata, so
// that reordering the fields of Options does not change the hashes.

package circuit

import (
	"crypto/sha256"
	"fmt"
	"strings"
	"testing"

	"github.com/sector-f/hexgrid/internal/goldentest"
)

// hashSeeds is the number of seeds that each option set generates in each
// orientation.
const hashSeeds = 25

func TestOutputHashesGolden(t *testing.T) {
	if goldentest.RaceEnabled {
		t.Skip("the hash goldens run only without -race")
	}

	showLabels := func(o *Options) {
		o.ShowLabels = true
		o.LabelProbability = 1.0
		o.LabelFont = "DejaVu Sans Mono"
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
		{"labels", showLabels},
		{"labels-inside", func(o *Options) {
			showLabels(o)
			o.LabelInsideComponents = true
		}},
		{"dense", func(o *Options) {
			o.Width = 14
			o.Height = 11
			o.ComponentCount = 30
			o.Connections = 40
			o.TrackCountWeights = []float64{20, 30, 50}
			o.DetailProb = 1.0
		}},
	}

	for _, set := range optionSets {
		t.Run(set.name, func(t *testing.T) {
			t.Parallel()

			var lines strings.Builder
			for _, orientation := range []string{"pointy", "flat"} {
				for seed := range int64(hashSeeds) {
					opts := DefaultOptions()
					set.configure(&opts)
					opts.Orientation = orientation
					opts.Seed = new(seed)

					// An error is recorded instead of failing the test, so that a
					// change that adds or removes an error appears in the diff.
					svg, accepted, attempts, err := Generate(opts)
					if err != nil {
						fmt.Fprintf(&lines, "%s seed=%d error=%v\n", orientation, seed, err)
						continue
					}
					fmt.Fprintf(&lines, "%s seed=%d accepted=%d attempts=%d sha256=%x\n",
						orientation, seed, accepted, attempts, sha256.Sum256(goldentest.CanonicalSVG(t, svg)))
				}
			}

			goldentest.Assert(t, "testdata/output_hashes/"+set.name+".txt", []byte(lines.String()))
		})
	}
}
