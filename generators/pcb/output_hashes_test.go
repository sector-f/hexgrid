// The files in testdata/output_hashes/ record a SHA-256 hash of the SVG for many
// seeds and option sets. The golden SVGs cover only one seed each, so these
// files catch changes that affect the output for other seeds or options. To
// regenerate them after an intentional output change, run:
//
//	go test ./generators/pcb -run Golden -update
//
// Each file is named after an option set, and each line in it names the seed of
// one run.
//
// The test passes each SVG through goldentest.CanonicalSVG before it hashes
// the SVG. CanonicalSVG sorts the keys of the JSON in the SVG's metadata, so
// that reordering the fields of Options does not change the hashes.

package pcb

import (
	"crypto/sha256"
	"fmt"
	"strings"
	"testing"

	"github.com/sector-f/hexgrid/internal/goldentest"
)

// hashSeeds is the number of seeds that each option set generates.
const hashSeeds = 25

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
		{"narrow-bottom", func(o *Options) { o.BottomWidth, o.BottomPowerSourceCount = 6, 5 }},
		{"options", configureOptionsGolden},
		{"all-features", configureAllFeatures},
		{"radius-bounds", func(o *Options) {
			o.ComponentMinRadius = 0.7 * o.ComponentRadius
			o.ComponentMaxRadius = 1.3 * o.ComponentRadius
			// The default pitch is too small for the larger maximum radius. The
			// wider canvas keeps the top power-source row fitting at this pitch.
			o.Pitch = 0.6
			o.Width = 12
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
				svg, accepted, attempts, err := Generate(opts)
				if err != nil {
					fmt.Fprintf(&lines, "seed=%d error=%v\n", seed, err)
					continue
				}
				fmt.Fprintf(&lines, "seed=%d accepted=%d attempts=%d sha256=%x\n",
					seed, accepted, attempts, sha256.Sum256(goldentest.CanonicalSVG(t, svg)))
			}

			goldentest.Assert(t, "testdata/output_hashes/"+set.name+".txt", []byte(lines.String()))
		})
	}
}
