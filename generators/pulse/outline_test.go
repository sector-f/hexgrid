package pulse

import (
	"math/rand"
	"testing"

	"github.com/sector-f/hexgrid/internal/gridgeom"
	"github.com/sector-f/hexgrid/internal/outlinetest"
)

// TestDesignStaysInsideTheOutline checks that the rings end within one and a
// half pitches outside the outline, where the renderer crops them, and that
// every emitter lies inside the outline.
func TestDesignStaysInsideTheOutline(t *testing.T) {
	for _, orientation := range []string{"pointy", "flat"} {
		for _, edge := range []string{"top", "bottom"} {
			t.Run(orientation+" "+edge, func(t *testing.T) {
				opts := DefaultOptions()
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
				outlinetest.CheckWithin(t, scene, 1.5*opts.Pitch)

				normalized, err := normalizeOptions(opts)
				if err != nil {
					t.Fatal(err)
				}
				for seed := range int64(20) {
					for _, e := range placeEmitters(normalized, rand.New(rand.NewSource(seed))) {
						p := e.position
						center := gridgeom.PositionToPoint(p.Q, p.R, opts.Width, opts.Height, opts.Pitch, opts.Orientation)
						if !opts.Outline().Contains(center, opts.Width, opts.Height, 0) {
							t.Errorf("seed %d: the emitter at %v lies outside the outline", seed, p)
						}
					}
				}
			})
		}
	}
}
