// Golden files in testdata/ hold the expected SVG output. To regenerate them
// after an intentional output change, run:
//
//	go test ./generators/circuit -run Golden -update
//
// Review the resulting diff before committing it.

package circuit

import (
	"strings"
	"testing"

	"github.com/sector-f/hexgrid/internal/goldentest"
	"github.com/sector-f/hexgrid/internal/svgtest"
)

func TestDefaultGolden(t *testing.T) {
	opts := DefaultOptions()
	opts.Seed = 42
	opts.SeedSet = true

	filename := "testdata/golden.svg"

	got, _, _, err := Generate(opts)
	if err != nil {
		t.Fatal(err)
	}

	svgtest.CheckWellFormed(t, got)
	goldentest.Assert(t, filename, []byte(got))
}

func TestDefaultGoldenDeterministicRouteCost(t *testing.T) {
	opts := DefaultOptions()
	opts.UseDeterministicRouteCost = true
	opts.Seed = 42
	opts.SeedSet = true

	filename := "testdata/golden_deterministic.svg"

	got, _, _, err := Generate(opts)
	if err != nil {
		t.Fatal(err)
	}

	svgtest.CheckWellFormed(t, got)
	goldentest.Assert(t, filename, []byte(got))
}

func TestDefaultGoldenWithLabels(t *testing.T) {
	opts := DefaultOptions()
	opts.ShowLabels = true
	opts.LabelProbability = 1.0
	opts.LabelFont = "DejaVu Sans Mono"
	opts.Seed = 42
	opts.SeedSet = true

	filename := "testdata/golden_labels.svg"

	got, _, _, err := Generate(opts)
	if err != nil {
		t.Fatal(err)
	}

	svgtest.CheckWellFormed(t, got)
	goldentest.Assert(t, filename, []byte(got))
}

func TestLabelsWithMarkupCharactersAreWellFormed(t *testing.T) {
	opts := DefaultOptions()
	opts.ShowLabels = true
	opts.LabelProbability = 1.0
	opts.LabelFont = "DejaVu Sans Mono"
	opts.LabelWordList = []string{"R&D", "<IN>", "A&B<C"}
	opts.LabelWordListSet = true
	opts.Seed = 42
	opts.SeedSet = true

	got, _, _, err := Generate(opts)
	if err != nil {
		t.Fatal(err)
	}

	doc := svgtest.CheckWellFormed(t, got)
	if len(doc.Texts) == 0 {
		t.Fatal("rendered SVG contains no label text")
	}
	allowed := map[string]bool{"R&D": true, "<IN>": true, "A&B<C": true}
	for _, text := range doc.Texts {
		// Labels may carry a numeric suffix, which the generator adds after a space.
		word, _, _ := strings.Cut(text, " ")
		if !allowed[word] {
			t.Errorf("label text %q does not come from the custom word list", text)
		}
	}
}
