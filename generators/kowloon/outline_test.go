package kowloon

import (
	"testing"

	"github.com/sector-f/hexgrid/internal/outlinetest"
)

func TestDesignStaysInsideTheOutline(t *testing.T) {
	for _, place := range places {
		t.Run(place, func(t *testing.T) {
			t.Parallel()
			o := testOptions(place, 1)
			o.TopWidth, o.BottomWidth = 0.8*o.Width, 0.6*o.Width
			scene, err := GenerateScene(t.Context(), o)
			if err != nil {
				t.Fatal(err)
			}
			// The lines run past the edges, and the renderer crops them.
			outlinetest.CheckWithin(t, scene, beyondEdge*o.Pitch)
		})
	}
}
