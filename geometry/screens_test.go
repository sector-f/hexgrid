package geometry

import (
	"math"
	"strings"
	"testing"
)

func TestScreenMap(t *testing.T) {
	scene := Scene{Width: 10, Height: 6, Metadata: "about", Screens: []Screen{{
		Outline: []Point{{X: 1, Y: 1}, {X: 4, Y: 1}, {X: 4, Y: 3}},
		Covers:  [][]Point{{{X: 2, Y: 2}, {X: 5, Y: 2}, {X: 5, Y: 4}, {X: 2, Y: 4}}},
	}}}
	if strings.Contains(Render(scene), screenMapID) {
		t.Error("the design records its screens")
	}
	for _, style := range []string{"", FrameStyleHUD, FrameStyleSchematic} {
		scene.Frame.Style = style
		m, ok, err := ReadScreenMap([]byte(RenderLight(scene)))
		if err != nil || !ok || len(m.Screens) != 1 {
			t.Fatalf("frame %q: the light has the screens %v (%t, error %v)", style, m, ok, err)
		}
		// The frame moves and shrinks the design, and the screens follow it.
		x, y, scale := scene.Frame.Placement(scene.Width, scene.Height)
		for _, test := range []struct{ got, want Point }{
			{m.Design[2], Point{X: 10, Y: 6}},
			{m.Screens[0].Outline[1], Point{X: 4, Y: 1}},
			{m.Screens[0].Covers[0][3], Point{X: 2, Y: 4}},
		} {
			if want := (Point{X: x + scale*test.want.X, Y: y + scale*test.want.Y}); math.Hypot(test.got.X-want.X, test.got.Y-want.Y) > 1e-3 {
				t.Errorf("frame %q: a corner is at %v, want %v", style, test.got, want)
			}
		}
	}

	scene.Screens = []Screen{}
	if m, ok, err := ReadScreenMap([]byte(RenderLight(scene))); err != nil || !ok || len(m.Screens) != 0 {
		t.Errorf("a design without screens has %v (%t, error %v)", m, ok, err)
	}
	scene.Screens = nil
	if _, ok, err := ReadScreenMap([]byte(RenderLight(scene))); err != nil || ok {
		t.Errorf("a design that marks no screens records them (error %v)", err)
	}
	for _, text := range []string{"{", `{"design":[]}`, `{"design":[{"X":0,"Y":0},{"X":1,"Y":0},{"X":1,"Y":1}],"screens":[{"outline":[]}]}`} {
		if _, _, err := ReadScreenMap([]byte(`<svg><metadata id="hexgrid-screens">` + text + `</metadata></svg>`)); err == nil {
			t.Errorf("ReadScreenMap accepted %s", text)
		}
	}
}
