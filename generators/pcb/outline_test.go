package pcb

import (
	"testing"

	"github.com/sector-f/hexgrid/internal/outlinetest"
)

func TestDesignStaysInsideTheOutline(t *testing.T) {
	for _, edge := range []string{"top", "bottom"} {
		t.Run(edge, func(t *testing.T) {
			opts := DefaultOptions()
			// The default rows of ten separated contacts are wider than a
			// 6-inch edge, so the narrower row holds five.
			if edge == "top" {
				opts.TopWidth, opts.TopPowerSourceCount = 6, 5
			} else {
				opts.BottomWidth, opts.BottomPowerSourceCount = 6, 5
			}
			opts.Seed = new(int64(1))
			scene, _, _, err := GenerateScene(t.Context(), opts)
			if err != nil {
				t.Fatal(err)
			}
			outlinetest.CheckInside(t, scene)
		})
	}
}
