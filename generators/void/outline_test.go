package void

import (
	"testing"

	"github.com/sector-f/hexgrid/internal/outlinetest"
)

func TestDesignStaysInsideTheOutline(t *testing.T) {
	for _, kind := range []string{KindEclipse, KindRift, KindNothing, KindFull} {
		for _, edge := range []string{"top", "bottom"} {
			t.Run(kind+" "+edge, func(t *testing.T) {
				opts := smallOptions()
				opts.Kind = kind
				if kind == KindFull {
					opts.From = FromTop
				}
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
				// The traces run past the edges, and so does the piece that crosses the limit.
				outlinetest.CheckWithin(t, scene, (drawnBeyond+1.2)*opts.Pitch)
			})
		}
	}
}
