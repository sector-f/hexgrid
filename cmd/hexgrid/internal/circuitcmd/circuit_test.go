package circuitcmd

import (
	"reflect"
	"slices"
	"testing"

	"github.com/spf13/pflag"
)

// parseCircuitArgs parses args in the way that the circuit subcommand does.
func parseCircuitArgs(args []string) (circuitCLIOptions, error) {
	flags := pflag.NewFlagSet("circuit", pflag.ContinueOnError)
	f := bindCircuitFlags(flags)
	if err := flags.Parse(args); err != nil {
		return circuitCLIOptions{}, err
	}
	return f.options(flags)
}

func TestCircuitOptionsAcceptsGenerationAttempts(t *testing.T) {
	options, err := parseCircuitArgs([]string{"--generation-attempts=6"})
	if err != nil {
		t.Fatal(err)
	}
	if options.Generator.GenerationAttempts != 6 {
		t.Fatalf("generation attempts = %d, want 6", options.Generator.GenerationAttempts)
	}
}

func TestCircuitOptionsAcceptsSeparateGridColor(t *testing.T) {
	options, err := parseCircuitArgs([]string{"--color", "#123456", "--grid-color", "#abcdef"})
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

func TestCircuitOptionsAcceptsLabelFlags(t *testing.T) {
	options, err := parseCircuitArgs([]string{
		"--label-font-size=11.5",
		"--label-distance=0.05",
		"--font-color=#abcdef",
		"--label-inside-components",
		"--label-words=alpha, beta",
	})
	if err != nil {
		t.Fatal(err)
	}
	got := options.Generator
	if got.LabelFontSize != 11.5 || got.LabelDistance != 0.05 {
		t.Errorf("label size and distance = %g and %g, want 11.5 and 0.05", got.LabelFontSize, got.LabelDistance)
	}
	if got.FontColor != "#abcdef" {
		t.Errorf("font color = %q, want #abcdef", got.FontColor)
	}
	if !got.LabelInsideComponents {
		t.Error("labels inside components were not enabled")
	}
	if want := []string{"alpha", "beta"}; !slices.Equal(got.LabelWordList, want) {
		t.Errorf("label words = %q, want %q", got.LabelWordList, want)
	}
}

func TestCircuitOptionsDefaultsToGeneratorDefaults(t *testing.T) {
	options, err := parseCircuitArgs(nil)
	if err != nil {
		t.Fatal(err)
	}
	if want := defaultCircuitCLIOptions(); !reflect.DeepEqual(options, want) {
		t.Errorf("options = %+v, want %+v", options, want)
	}
}

func TestCircuitOptionsDisablesAutoRoutingPitchWhenPitchIsSet(t *testing.T) {
	options, err := parseCircuitArgs([]string{"--routing-pitch=0.7"})
	if err != nil {
		t.Fatal(err)
	}
	if options.Generator.AutoRoutingPitch {
		t.Error("automatic routing pitch is still enabled")
	}
}

func TestCircuitOptionsRejectsInvalidValues(t *testing.T) {
	for _, argument := range []string{
		"--output=",
		"--seed=seed",
		"--track-count-weights=50,,50",
		"--label-words=alpha,,beta",
	} {
		if _, err := parseCircuitArgs([]string{argument}); err == nil {
			t.Errorf("%s: expected an error", argument)
		}
	}
}
