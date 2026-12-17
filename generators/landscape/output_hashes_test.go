// The files in testdata/output_hashes/ record a SHA-256 hash of the SVG for
// several seeds and option sets, so that they catch any change to the output. To
// regenerate them after an intentional output change, run:
//
//	go test ./generators/landscape -run Golden -update
//
// Each file is named after an option set, and each line in it names the seed of
// one run. Every option set uses a canvas of 4 by 2.5 inches at a pitch of 0.1
// inches and a world of 16 by 16 kilometers, because the terrain and the rays
// take longer on a larger canvas or in a larger world.
//
// The test passes each SVG through goldentest.CanonicalSVG before it hashes
// the SVG. CanonicalSVG sorts the keys of the JSON in the SVG's metadata, so
// that reordering the fields of Options does not change the hashes.

package landscape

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
		{"narrow-bottom", func(o *Options) { o.BottomWidth = 0.6 * o.Width }},
		{"island-sunset", func(o *Options) {
			o.Orientation = "flat"
			o.Background = "#0b0b16"
			o.WaterGlow = true
			o.SkyGlow = true
			o.Island = 1
			o.WaterFraction = 0.4
			o.CameraY = -7
			o.CameraHeight = 300
			o.CameraHeading = 180
			o.CameraTilt = -2
			o.SunAzimuth = 185
			o.SunElevation = 6
			o.Waves = 0.3
			o.HazeLevels = 4
		}},
		{"clear-aerial", func(o *Options) {
			o.LandGlow = true
			o.Mountains = 2
			o.Warp = 1
			o.Erosion = 0
			o.Relief = 4000
			o.MinLakeArea = 0
			o.Detail = 0
			o.Waves = 0
			o.CameraX = -7
			o.CameraY = 7
			o.CameraHeight = 8000
			o.CameraHeading = 135
			o.CameraTilt = -40
			o.FieldOfView = 90
			o.SunElevation = -5
			o.HazeDistance = 0
			o.HalftoneMinScale = 0.3
			o.Samples = 1
		}},
		{"lowlands", func(o *Options) {
			o.FeatureSize = 3
			o.Mountains = 0
			o.Relief = 400
			o.WaterFraction = 0.5
			o.Detail = 50
			o.DetailSize = 0.2
			o.CameraHeight = 30
			o.CameraTilt = 0
			o.FieldOfView = 40
			o.SunAzimuth = 90
			o.SunElevation = 45
			o.SunSize = 0
			o.HazeDistance = 5
			o.HazeLevels = 32
		}},
	}

	for _, set := range optionSets {
		t.Run(set.name, func(t *testing.T) {
			t.Parallel()

			var lines strings.Builder
			for seed := range int64(hashSeeds) {
				opts := DefaultOptions()
				opts.Width, opts.Height = 4, 2.5
				opts.Pitch, opts.Grout, opts.ComponentStrokeWidth = 0.1, 0.01, 0.005
				opts.WorldWidth, opts.WorldHeight = 16, 16
				opts.FeatureSize = 6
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
