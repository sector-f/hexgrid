package hardware

import (
	"testing"

	"github.com/sector-f/hexgrid/internal/outlinetest"
)

func TestDesignStaysInsideTheOutline(t *testing.T) {
	for _, image := range []string{ImageNone, ImageSignal, ImageProcessor} {
		for _, edge := range []string{"top", "bottom"} {
			t.Run(image+" "+edge, func(t *testing.T) {
				opts := smallOptions()
				opts.Image = image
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
				outlinetest.CheckWithin(t, scene, drawnBeyond)
			})
		}
	}
}
