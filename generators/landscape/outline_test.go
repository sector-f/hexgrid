package landscape

import (
	"testing"

	"github.com/sector-f/hexgrid/internal/outlinetest"
)

func TestDesignStaysInsideTheOutline(t *testing.T) {
	for _, orientation := range []string{"pointy", "flat"} {
		for _, edge := range []string{"top", "bottom"} {
			t.Run(orientation+" "+edge, func(t *testing.T) {
				opts := DefaultOptions()
				// A small canvas and world keep the test fast, as in the
				// output-hash test.
				opts.Width, opts.Height = 4, 2.5
				opts.Pitch, opts.Grout, opts.ComponentStrokeWidth = 0.1, 0.01, 0.005
				opts.WorldWidth, opts.WorldHeight = 16, 16
				opts.FeatureSize = 6
				opts.Orientation = orientation
				if edge == "top" {
					opts.TopWidth = 0.6 * opts.Width
				} else {
					opts.BottomWidth = 0.6 * opts.Width
				}
				opts.Seed = new(int64(1))
				scene, err := GenerateScene(t.Context(), opts)
				if err != nil {
					t.Fatal(err)
				}
				outlinetest.CheckInside(t, scene)
			})
		}
	}
}
