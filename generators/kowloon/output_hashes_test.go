// The files in testdata/output_hashes/ record a SHA-256 hash of the SVG for
// several seeds and option sets, so that they catch any change to the output. To
// regenerate them after an intentional output change, run:
//
//	go test ./generators/kowloon -run Golden -update
//
// Each file is named after an option set, and each line in it names the seed of
// one run.
//
// The test passes each SVG through goldentest.CanonicalSVG before it hashes
// the SVG. CanonicalSVG sorts the keys of the JSON in the SVG's metadata, so
// that reordering the fields of Options does not change the hashes.

package kowloon

import (
	"crypto/sha256"
	"fmt"
	"strings"
	"testing"

	"github.com/sector-f/hexgrid/internal/goldentest"
)

// hashSeeds is the number of seeds that each option set generates.
const hashSeeds = 4

func TestOutputHashesGolden(t *testing.T) {
	if goldentest.RaceEnabled {
		t.Skip("the hash goldens run only without -race")
	}

	optionSets := []struct {
		name      string
		configure func(*Options)
	}{
		{"default", func(*Options) {}},
		{"alley", func(o *Options) { o.Place = PlaceAlley }},
		{"market", func(o *Options) { o.Place = PlaceMarket }},
		{"courtyard", func(o *Options) { o.Place = PlaceCourtyard }},
		{"canal", func(o *Options) { o.Place = PlaceCanal }},
		{"railway", func(o *Options) { o.Place = PlaceRailway }},
		{"stairs", func(o *Options) { o.Place = PlaceStairs }},
		{"side-alley", func(o *Options) { o.Place = PlaceSideAlley }},
		{"inside-corner", func(o *Options) { o.Place = PlaceInsideCorner }},
		{"street-corner", func(o *Options) { o.Place = PlaceStreetCorner }},
		{"cutaway", func(o *Options) { o.Place = PlaceCutaway }},
		{"holo", func(o *Options) {
			o.BackgroundTiles = "holo"
			o.TileDamage = 0.4
		}},
		{"regions", func(o *Options) { o.BackgroundTiles = "regions" }},
		{"narrow-bottom", func(o *Options) { o.BottomWidth = 0.6 * o.Width }},
		{"all-features", func(o *Options) {
			o.Width, o.Height = 14, 8
			o.Background = "#0b0b16"
			o.BaseGlow = true
			o.AccentGlow = true
			o.ShowBackgroundGrid = true
			o.SecondColor, o.ThirdColor, o.LampColor = "#5ab8ff", "gold", "#fff"
			o.SignCount = 25
			o.Busyness = 0.9
			o.Reflections = ReflectionsNone
			o.Words = []string{"hexagon", "grid"}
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
