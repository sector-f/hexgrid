package circuit

import (
	"testing"

	"github.com/sector-f/hexgrid/internal/svgtest"
)

func TestLabelFontColorFallsBackToColor(t *testing.T) {
	opts := DefaultOptions()
	opts.Color = "#111111"
	if got := componentLabelFontColor(opts); got != "#111111" {
		t.Errorf("label color with an empty FontColor = %q, want Color", got)
	}
	opts.FontColor = "#222222"
	if got := componentLabelFontColor(opts); got != "#222222" {
		t.Errorf("label color = %q, want FontColor", got)
	}
}

func TestEmptyLabelWordListUsesDefaultWords(t *testing.T) {
	opts := DefaultOptions()
	opts.ShowLabels = true
	opts.LabelProbability = 1.0
	opts.LabelFont = "DejaVu Sans Mono"
	opts.LabelWordList = []string{}
	opts.Seed = new(int64(42))

	got, _, _, err := Generate(opts)
	if err != nil {
		t.Fatal(err)
	}
	opts.LabelWordList = nil
	want, _, _, err := Generate(opts)
	if err != nil {
		t.Fatal(err)
	}
	if got != want {
		t.Error("an empty word list and a nil word list produced different output")
	}
	if len(svgtest.CheckWellFormed(t, got).Texts) == 0 {
		t.Error("an empty word list produced no labels")
	}
}

func TestNegativeComponentCountIsRejected(t *testing.T) {
	opts := DefaultOptions()
	opts.ComponentCount = -1
	if _, _, _, err := Generate(opts); err == nil {
		t.Error("expected a negative component count to be rejected")
	}
}
