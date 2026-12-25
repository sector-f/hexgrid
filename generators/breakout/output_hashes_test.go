// The files in testdata/output_hashes/ record a SHA-256 hash of the SVG for
// several seeds and option sets, so that they catch any change to the output. To
// regenerate them after an intentional output change, run:
//
//	go test ./generators/breakout -run Golden -update
//
// Each file is named after an option set, and each line in it names the seed of
// one run.
//
// The test passes each SVG through goldentest.CanonicalSVG before it hashes
// the SVG. CanonicalSVG sorts the keys of the JSON in the SVG's metadata, so
// that reordering the fields of Options does not change the hashes.

package breakout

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
		{"flat", func(o *Options) { o.Orientation = "flat" }},
		{"few-chips", func(o *Options) { o.MinChips, o.MaxChips = 1, 2 }},
		{"straight", func(o *Options) { o.Wander = 0 }},
		{"narrow-bottom", func(o *Options) { o.BottomWidth = 0.6 * o.Width }},
		{"all-features", func(o *Options) {
			o.Background = "#0b0b16"
			o.BaseGlow = true
			o.AccentGlow = true
			o.ShowBackgroundGrid = true
			o.MinChips, o.MaxChips = 5, 12
			o.MinChipSize, o.MaxChipSize = 3, 4
			o.ConnectorCount = 5
			o.MinPadSpacing, o.MaxPadSpacing = 4, 8
			o.PartShare, o.Wander, o.AccentShare = 0.4, 0.8, 0.5
			o.MaxTraceLines = 5
		}},
		{"short-tree", func(o *Options) {
			o.MinChips, o.MaxChips, o.MinChipSize, o.MaxChipSize = 1, 1, 6, 10
			o.Reach, o.FilledChips, o.RingCount, o.Scatter = 0.4, true, 5, 0.5
		}},
		{"short-trees", func(o *Options) {
			o.Orientation = "flat"
			o.MinPadSpacing, o.MaxPadSpacing = 4, 6
			o.Reach, o.RingCount, o.Scatter = 0.25, 3, 1
		}},
		{"centered", func(o *Options) {
			o.Width, o.Height, o.MinPadSpacing, o.MaxPadSpacing = 6, 9, 4, 6
			o.MinChips, o.MaxChips = 1, 3
			o.Reach, o.CenterChip = 1.6, true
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
