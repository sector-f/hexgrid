package serpent

import (
	"testing"

	"github.com/sector-f/hexgrid/internal/outlinetest"
)

func TestDesignStaysInsideTheOutline(t *testing.T) {
	for _, orientation := range []string{"pointy", "flat"} {
		for _, edge := range []string{"top", "bottom"} {
			for _, clouds := range []float64{0, 1} {
				t.Run(orientation+" "+edge, func(t *testing.T) {
					opts := DefaultOptions()
					opts.Orientation = orientation
					opts.Width, opts.Height = 12, 14
					if edge == "top" {
						opts.TopWidth = 0.75 * opts.Width
					} else {
						opts.BottomWidth = 0.75 * opts.Width
					}
					opts.CloudCover = clouds
					opts.Seed = new(int64(1))
					scene, err := GenerateScene(t.Context(), opts)
					if err != nil {
						t.Fatal(err)
					}
					if clouds == 0 {
						outlinetest.CheckInside(t, scene)
					} else {
						// The clouds run past the edges.
						outlinetest.CheckWithin(t, scene, opts.Pitch)
					}
				})
			}
		}
	}
}
