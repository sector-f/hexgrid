// The files in testdata/output_hashes/ record a SHA-256 hash of the SVG for
// several seeds and option sets, so that they catch any change to the output. To
// regenerate them after an intentional output change, run:
//
//	go test ./generators/void -run Golden -update
//
// Each file is named after an option set, and each line in it names the seed of
// one run.
//
// The test passes each SVG through goldentest.CanonicalSVG before it hashes
// the SVG. CanonicalSVG sorts the keys of the JSON in the SVG's metadata, so
// that reordering the fields of Options does not change the hashes.

package void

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
		{"breached", func(o *Options) { o.Breaches = 3 }},
		{"drain", func(o *Options) { o.Kind, o.Breaches, o.Drain = KindAuto, 1, 12 }},
		{"rift", func(o *Options) { o.Kind = KindRift }},
		{"stop", func(o *Options) { o.Kind, o.Shape = KindNothing, ShapeAuto }},
		{"cut", func(o *Options) { o.Kind, o.Shape, o.Ending = KindNothing, ShapeAuto, EndingCut }},
		{"full", func(o *Options) {
			o.Kind, o.From, o.Orientation = KindFull, FromTop, "flat"
			o.Drain, o.DrainFrom, o.DeadColor = 40, DrainFromEdge, "#8a93a6"
		}},
		{"directed", func(o *Options) { o.Kind, o.Shape, o.From, o.Breaches = KindAuto, ShapeAuto, FromLeft, 2 }},
		{"directed-cut", func(o *Options) {
			o.Kind, o.Shape, o.Ending, o.From, o.Sides = KindNothing, ShapeAuto, EndingCut, FromBottomRight, false
		}},
		{"from-void", func(o *Options) { o.Kind, o.Shape, o.From = KindAuto, ShapeAuto, FromVoid }},
		{"from-void-sparse", func(o *Options) {
			o.Kind, o.Shape, o.From, o.Fill, o.Drain, o.Orientation = KindAuto, ShapeAuto, FromVoid, 0.3, 25, "flat"
		}},
		{"flat", func(o *Options) { o.Kind, o.Orientation = KindAuto, "flat" }},
		{"narrow-bottom", func(o *Options) { o.BottomWidth = 0.6 * o.Width }},
		{"all-features", func(o *Options) {
			o.Background = "#f2ead8"
			o.BaseGlow = true
			o.AccentGlow = true
			o.ShowBackgroundGrid = true
			o.Kind = KindAuto
			o.Position = PositionLeft
			o.Size = 0.3
			o.Moat, o.Spill = 5, 12
			o.PadSpacing, o.MaxBundle, o.Wander = 4, 3, 1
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
