// The files in testdata/output_hashes/ record a SHA-256 hash of the SVG for
// several seeds and option sets, so that they catch any change to the output. To
// regenerate them after an intentional output change, run:
//
//	go test ./generators/contour -run Golden -update
//
// Each file is named after an option set, and each line in it names the seed of
// one run. Every option set uses a canvas of 6 by 5 inches, because the
// terrain takes longer to build on a larger canvas.
//
// The test passes each SVG through goldentest.CanonicalSVG before it hashes
// the SVG. CanonicalSVG sorts the keys of the JSON in the SVG's metadata, so
// that reordering the fields of Options does not change the hashes.

package contour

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
		{"contours", func(o *Options) {
			o.LandStyle = LandContours
			o.WaterStyle = WaterContours
		}},
		{"halftone-rings", func(o *Options) {
			o.LandStyle = LandHalftone
			o.WaterStyle = WaterRings
		}},
		{"river-traces", func(o *Options) {
			o.LandStyle = LandContours
			o.WaterStyle = WaterContours
			o.RiverStyle = RiverTraces
			o.RiverArea = 0.5
		}},
		{"all-features", func(o *Options) {
			o.Orientation = "flat"
			o.Background = "#0b0b16"
			o.BaseGlow = true
			o.LandStyle = LandContours
			o.WaterStyle = WaterHalftone
			o.FeatureSize = 2
			o.Mountains = 2
			o.Warp = 1
			o.Erosion = 3
			o.WaterFraction = 0.4
			o.MinLakeArea = 0
			o.RiverArea = 0.5
			o.ContourLevels = 20
			o.IndexEvery = 0
			o.ContourLines = 2
			o.WaterInterval = 0.5
		}},
	}

	for _, set := range optionSets {
		t.Run(set.name, func(t *testing.T) {
			t.Parallel()

			var lines strings.Builder
			for seed := range int64(hashSeeds) {
				opts := DefaultOptions()
				opts.Width, opts.Height = 6, 5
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
