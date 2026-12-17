package contour

import (
	"testing"

	"github.com/sector-f/hexgrid/internal/outlinetest"
)

// TestDesignStaysInsideTheOutline checks that the contour lines end within one
// and a half pitches outside the outline, where the renderer crops them.
// ringtrace.Extension ends a line at the first cell that lies more than half a
// pitch outside the outline, and that cell lies one pitch past the cell before
// it.
func TestDesignStaysInsideTheOutline(t *testing.T) {
	for _, orientation := range []string{"pointy", "flat"} {
		for _, edge := range []string{"top", "bottom"} {
			t.Run(orientation+" "+edge, func(t *testing.T) {
				opts := DefaultOptions()
				opts.Orientation = orientation
				opts.LandStyle = LandContours
				opts.WaterStyle = WaterContours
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
				outlinetest.CheckWithin(t, scene, 1.5*opts.Pitch)
			})
		}
	}
}
