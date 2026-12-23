package core

import (
	"testing"

	"github.com/sector-f/hexgrid/internal/outlinetest"
)

func TestDesignStaysInsideTheOutline(t *testing.T) {
	for _, layout := range layouts {
		for _, orientation := range []string{"pointy", "flat"} {
			for _, edge := range []string{"top", "bottom"} {
				t.Run(layout+" "+orientation+" "+edge, func(t *testing.T) {
					opts := DefaultOptions()
					opts.Layout = layout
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
					if layout == LayoutEmblem {
						outlinetest.CheckInside(t, scene)
					} else {
						// The wires of a page run past the edges.
						outlinetest.CheckWithin(t, scene, opts.Pitch)
					}
				})
			}
		}
	}
}
