package motherboard

import (
	"strings"
	"testing"

	"github.com/sector-f/hexgrid/generators/genopts"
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
		_, err := GenerateContext(ctx, o)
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
