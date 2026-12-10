package main

import (
	"io"
	"slices"
	"testing"
)

func TestParseCircuitOptionsAcceptsGenerationAttempts(t *testing.T) {
	options, err := parseCircuitOptions([]string{"--generation-attempts=6"}, io.Discard)
	if err != nil {
		t.Fatal(err)
	}
	if options.Generator.GenerationAttempts != 6 {
		t.Fatalf("generation attempts = %d, want 6", options.Generator.GenerationAttempts)
	}
}

func TestParseCircuitOptionsAcceptsSeparateGridColor(t *testing.T) {
	options, err := parseCircuitOptions([]string{"--color", "#123456", "--grid-color", "#abcdef"}, io.Discard)
	if err != nil {
		t.Fatal(err)
	}
	if options.Generator.Color != "#123456" {
		t.Fatalf("component/trace color = %q, want #123456", options.Generator.Color)
	}
	if options.Generator.GridColor != "#abcdef" {
		t.Fatalf("grid color = %q, want #abcdef", options.Generator.GridColor)
	}
}

func TestParseCircuitOptionsAcceptsLabelFlags(t *testing.T) {
	options, err := parseCircuitOptions([]string{
		"--label-font-size=10",
		"--label-distance=0.05",
		"--font-color=#123456",
		"--label-inside-components",
		"--label-words=CPU,R&D",
	}, io.Discard)
	if err != nil {
		t.Fatal(err)
	}
	o := options.Generator
	if o.LabelFontSize != 10 || o.LabelDistance != 0.05 || o.FontColor != "#123456" || !o.LabelInsideComponents {
		t.Errorf("label options = (%g, %g, %q, %t), want (10, 0.05, #123456, true)",
			o.LabelFontSize, o.LabelDistance, o.FontColor, o.LabelInsideComponents)
	}
	if want := []string{"CPU", "R&D"}; !slices.Equal(o.LabelWordList, want) {
		t.Errorf("label words = %q, want %q", o.LabelWordList, want)
	}
}

func TestParseCircuitOptionsRejectsAnEmptyLabelWord(t *testing.T) {
	if _, err := parseCircuitOptions([]string{"--label-words=CPU,,EG"}, io.Discard); err == nil {
		t.Error("expected an empty label word to be rejected")
	}
}
