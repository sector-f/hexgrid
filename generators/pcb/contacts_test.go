package pcb

import (
	"strings"
	"testing"

	"github.com/sector-f/hexgrid/generators/genopts"
	"github.com/sector-f/hexgrid/internal/gridgeom"
)

// TestDefaultContactCountShrinksToFit checks that the generator lowers only a
// default contact count, and that it reports the change.
func TestDefaultContactCountShrinksToFit(t *testing.T) {
	var notices []string
	ctx := genopts.WithNotices(t.Context(), func(message string) { notices = append(notices, message) })
	generate := func(change func(*Options)) error {
		notices = nil
		o := DefaultOptions()
		o.Seed = new(int64(4))
		o.Width, o.Height, o.Scale = 18, 24, 2
		change(&o)
		_, _, _, err := GenerateContext(ctx, o)
		return err
	}

	if err := generate(func(*Options) {}); err != nil {
		t.Fatal(err)
	}
	if len(notices) != 2 || !strings.Contains(notices[0], "of the 10 top contacts") || !strings.Contains(notices[1], "of the 10 bottom contacts") {
		t.Errorf("notices = %q, want one for each edge", notices)
	}
	if err := generate(func(o *Options) { o.Scale = 1 }); err != nil || len(notices) != 0 {
		t.Errorf("without a scale: error %v and notices %q, want neither", err, notices)
	}
	for name, change := range map[string]func(*Options){
		"an exact default count": func(o *Options) { o.ExactTopPowerSources = true },
		"another count":          func(o *Options) { o.BottomPowerSourceCount = 11 },
	} {
		if err := generate(change); err == nil {
			t.Errorf("%s that does not fit gives no error", name)
		}
	}
}

// TestDefaultContactsStayAtANarrowEdge checks that the row of a default number
// of contacts does not move into the board when its edge is narrow.
func TestDefaultContactsStayAtANarrowEdge(t *testing.T) {
	o := DefaultOptions()
	for _, bottomWidth := range []float64{9.5, 8, 6, 5} {
		o.BottomWidth = bottomWidth
		top, bottom, err := powerSourcePositions(o)
		if err != nil {
			t.Fatalf("bottom width %g: %v", bottomWidth, err)
		}
		if len(top) != 10 || len(bottom) == 0 || len(bottom) > 10 {
			t.Errorf("bottom width %g: %d top and %d bottom contacts", bottomWidth, len(top), len(bottom))
		}
		// Three rows cover less than two pitches.
		y := gridgeom.PositionToPoint(bottom[0].Q, bottom[0].R, o.Width, o.Height, o.Pitch, "pointy").Y
		if y < o.Height-o.ConnectorInset-2.7*o.Pitch {
			t.Errorf("bottom width %g: the bottom contacts are at %g of %g inches", bottomWidth, y, o.Height)
		}
	}
}
