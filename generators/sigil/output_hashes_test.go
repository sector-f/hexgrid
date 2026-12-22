// The files in testdata/output_hashes/ record a SHA-256 hash of the SVG for
// several seeds and option sets, so that they catch any change to the output. To
// regenerate them after an intentional output change, run:
//
//	go test ./generators/sigil -run Golden -update
//
// Each file is named after an option set, and each line in it names the seed of
// one run.
//
// The test passes each SVG through goldentest.CanonicalSVG before it hashes
// the SVG. CanonicalSVG sorts the keys of the JSON in the SVG's metadata, so
// that reordering the fields of Options does not change the hashes.

package sigil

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
			o.AccentGlow = true
			o.ShowBackgroundGrid = true
			o.Symmetry = SymmetryMirror
			o.ComponentGroups = 16
			o.CenterRadius = 3
			o.MinComponentRadius = 0.5
			o.MaxComponentRadius = 2.5
			o.ExtraConnections = 5
			o.MinLines = 2
			o.RayProbability = 0.8
			o.AccentProbability = 0.5
			o.AccentCenter = false
			o.Corruption = 0.1
			o.Breaches = 2
			o.BreachGlow = true
		}},
		{"branches", func(o *Options) {
			o.Symmetry = SymmetryD3
			o.ComponentGroups = 12
			o.ComponentBranchGroups = 6
			o.PadBranchGroups = 6
			o.Corruption = 0.1
			o.Breaches = 2
			o.Overgrowth = 0.5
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
