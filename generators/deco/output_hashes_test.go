// The files in testdata/output_hashes/ record a SHA-256 hash of the SVG for
// several seeds and option sets, so that they catch any change to the output. To
// regenerate them after an intentional output change, run:
//
//	go test ./generators/deco -run Golden -update
//
// Each file is named after an option set, and each line in it names the seed of
// one run.
//
// The test passes each SVG through goldentest.CanonicalSVG before it hashes
// the SVG. CanonicalSVG sorts the keys of the JSON in the SVG's metadata, so
// that reordering the fields of Options does not change the hashes.

package deco

import (
	"crypto/sha256"
	"fmt"
	"strings"
	"testing"

	"github.com/sector-f/hexgrid/internal/goldentest"
)

// hashSeeds is the number of seeds that each option set generates.
const hashSeeds = 5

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
		{"processor", func(o *Options) { o.Image = ImageProcessor }},
		{"none", func(o *Options) { o.Image = ImageNone }},
		{"auto", func(o *Options) { o.Image, o.Lit, o.ImageShare = ImageAuto, 0.6, 0.8 }},
		{"flat", func(o *Options) { o.Orientation = "flat" }},
		{"corner", func(o *Options) { o.Position = PositionBottomLeft }},
		{"rows", func(o *Options) { o.MetalPattern = MetalPatternRows }},
		{"rings", func(o *Options) { o.MetalPattern = MetalPatternRings }},
		{"narrow-bottom", func(o *Options) { o.BottomWidth = 0.6 * o.Width }},
		{"all-features", func(o *Options) {
			o.Background = "#f2ead8"
			o.BaseGlow, o.AccentGlow = true, true
			o.ShowBackgroundGrid = true
			o.BackgroundTiles = "shield"
			o.Scale, o.LineWeight = 1.4, 1.2
			o.Frame, o.Wear = "schematic", 0.2
			o.Image, o.Metal = ImageProcessor, 0.9
			o.Light = Light{Metal: 0.6, Displays: 0.8}
		}},
	}

	for _, set := range optionSets {
		t.Run(set.name, func(t *testing.T) {
			t.Parallel()

			var lines strings.Builder
			for seed := range int64(hashSeeds) {
				opts := smallOptions()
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
