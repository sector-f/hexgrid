package rupture

import (
	"testing"

	"github.com/sector-f/hexgrid/internal/outlinetest"
)

func TestDesignStaysInsideTheOutline(t *testing.T) {
	for _, kind := range []string{KindCluster, KindTear} {
		for _, orientation := range []string{"pointy", "flat"} {
			for _, edge := range []string{"top", "bottom"} {
				t.Run(kind+" "+orientation+" "+edge, func(t *testing.T) {
					opts := DefaultOptions()
					opts.Kind = kind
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
					// The lines run past the edges.
					outlinetest.CheckWithin(t, scene, beyondEdge*opts.Pitch)
				})
			}
		}
	}
}
