package contour

import "testing"

// TestAutoRiversFollowTheLandStyle checks that the default river style draws
// lines between contour lines and dots between dots.
func TestAutoRiversFollowTheLandStyle(t *testing.T) {
	for land, want := range map[string]string{
		LandContours:  RiverTraces,
		LandHalftone:  RiverDots,
		LandHillshade: RiverDots,
	} {
		o := DefaultOptions()
		o.LandStyle = land
		got, err := normalizeOptions(o)
		if err != nil {
			t.Fatal(err)
		}
		if got.RiverStyle != want {
			t.Errorf("land style %q gives the river style %q, want %q", land, got.RiverStyle, want)
		}
		for _, style := range []string{RiverDots, RiverTraces} {
			o.RiverStyle = style
			if got, err := normalizeOptions(o); err != nil || got.RiverStyle != style {
				t.Errorf("land style %q changes the river style %q to %q (error %v)", land, style, got.RiverStyle, err)
			}
		}
	}
}
