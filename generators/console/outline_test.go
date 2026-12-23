package console

import (
	"testing"

	"github.com/sector-f/hexgrid/internal/outlinetest"
)

func TestDesignStaysInsideTheOutline(t *testing.T) {
	for _, arrangement := range arrangements {
		for _, edge := range []string{"top", "bottom"} {
			t.Run(arrangement+" "+edge, func(t *testing.T) {
				opts := DefaultOptions()
				opts.Arrangement = arrangement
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
