// The files in testdata/output_hashes/ record a SHA-256 hash of the SVG for
// several seeds and option sets, so that they catch any change to the output. To
// regenerate them after an intentional output change, run:
//
//	go test ./generators/virus -run Golden -update
//
// Each file is named after an option set, and each line in it names the seed of
// one run.
//
// The test passes each SVG through goldentest.CanonicalSVG before it hashes
// the SVG. CanonicalSVG sorts the keys of the JSON in the SVG's metadata, so
// that reordering the fields of Options does not change the hashes.
//
// The hashes depend on the label font, because the font's metrics decide where
// the labels go. Every option set therefore draws the labels in DejaVu Sans
// Mono, which the CI workflow installs, instead of the default family,
// "monospace". Fontconfig resolves "monospace" to a different font on each
// machine.

package virus

import (
	"crypto/sha256"
	"fmt"
	"strings"
	"testing"

	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/internal/goldentest"
)

// hashSeeds is the number of seeds that each option set generates.
const hashSeeds = 10

// hashLabelFont is the font family of the labels in the hashed SVGs.
const hashLabelFont = "DejaVu Sans Mono"

func TestOutputHashesGolden(t *testing.T) {
	if goldentest.RaceEnabled {
		t.Skip("the hash goldens run only without -race")
	}

	optionSets := []struct {
		name      string
		configure func(*Options)
	}{
		{"default", func(*Options) {}},
		{"narrow-bottom", func(o *Options) { o.BottomWidth = 0.6 * o.Width }},
		{"holo", func(o *Options) {
			o.BackgroundTiles = "holo"
			o.TileDamage = 0.4
		}},
		{"regions", func(o *Options) { o.BackgroundTiles = "regions" }},
		{"schematic", func(o *Options) {
			o.Frame = "schematic"
			o.Wear = 0.4
		}},
		{"hud", func(o *Options) {
			o.Width, o.Height = 8, 10
			o.Frame = "hud"
			o.FrameLabels = []hexgrid.FrameLabel{{Name: "TITLE", Text: "Test"}, {Name: "STEP"}, {Name: "CLIENT", Text: "Acme"}}
		}},
		{"all-features", func(o *Options) {
			o.Orientation = "flat"
			o.Background = "#0b0b16"
			o.BaseGlow = true
			o.ShowBackgroundGrid = true
			o.GridColor = "#141b30"
			o.HostLabels = true
			o.Steps = 70
		}},
		{"dense", func(o *Options) {
			o.IoTReduction = 0
			o.DeviceSpacing = 0
			o.Subnets = 20
		}},
		{"grown", func(o *Options) {
			o.GrowFromCenter = true
			o.Subnets = 6
			o.Orientation = "flat"
			o.DeviceSpacing = 0.12
		}},
		{"sparse", func(o *Options) {
			o.Subnets = 4
			o.IoTReduction = 1
			o.DeviceSpacing = 0.2
			o.Steps = 15
			o.Virulence = 3
			o.AgeRings = false
			o.FlowLines = false
			o.Heat = false
			o.SubnetLabels = false
		}},
	}

	for _, set := range optionSets {
		t.Run(set.name, func(t *testing.T) {
			t.Parallel()

			var lines strings.Builder
			for seed := range int64(hashSeeds) {
				opts := DefaultOptions()
				set.configure(&opts)
				opts.LabelFont = hashLabelFont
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
