package containment

import (
	"testing"

	"github.com/sector-f/hexgrid/internal/outlinetest"
)

func TestDesignStaysInsideTheOutline(t *testing.T) {
	for _, specimen := range []string{SpecimenMirrored, SpecimenCrystal} {
		for _, edge := range []string{"top", "bottom"} {
			t.Run(specimen+" "+edge, func(t *testing.T) {
				opts := DefaultOptions()
				opts.Specimen = specimen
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
				// The machine runs past the edges.
				outlinetest.CheckWithin(t, scene, beyondEdge*opts.Pitch)
			})
		}
	}
}
