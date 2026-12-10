package main

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/sector-f/hexgrid/generators/circuit"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

// circuitCLIOptions contains the settings of the circuit subcommand. Output belongs
// here rather than in circuit.Options because the generator returns SVG text and
// performs no file I/O.
type circuitCLIOptions struct {
	// Output is the path where the subcommand writes the generated SVG.
	Output string
	// Generator contains the settings used to generate the SVG contents.
	Generator circuit.Options
}

// defaultCircuitCLIOptions returns the command-line defaults, including the output filename.
func defaultCircuitCLIOptions() circuitCLIOptions {
	return circuitCLIOptions{Output: "circuit_motif.svg", Generator: circuit.DefaultOptions()}
}

// circuitFlags holds the values of the circuit subcommand's flags.
type circuitFlags struct {
	// cli receives the flags that need no further parsing.
	cli circuitCLIOptions

	// The options method parses the following raw flag values.
	seed              string
	trackCountWeights string
	labelWords        string
}

// bindCircuitFlags defines the circuit flags on flags and returns the struct that
// the flags write into.
func bindCircuitFlags(flags *pflag.FlagSet) *circuitFlags {
	f := &circuitFlags{cli: defaultCircuitCLIOptions()}
	opts := &f.cli

	flags.StringVarP(&opts.Output, "output", "o", opts.Output, "Output SVG filename.")
	flags.Float64VarP(&opts.Generator.Width, "width", "W", opts.Generator.Width, "Canvas width in inches.")
	flags.Float64VarP(&opts.Generator.Height, "height", "H", opts.Generator.Height, "Canvas height in inches.")
	flags.StringVar(&opts.Generator.Color, "color", opts.Generator.Color, "Stroke color for components and traces.")
	flags.StringVar(&opts.Generator.GridColor, "grid-color", opts.Generator.GridColor, "Background hexagon grid color; defaults to --color.")
	flags.StringVar(&opts.Generator.Background, "background", opts.Generator.Background, "Background fill; use 'none' for transparency.")
	flags.StringVar(&opts.Generator.Orientation, "orientation", opts.Generator.Orientation, "Hexagon orientation: pointy or flat.")
	flags.IntVar(&opts.Generator.ComponentCount, "component-count", opts.Generator.ComponentCount, "Number of hexagonal components.")
	flags.Float64Var(&opts.Generator.ComponentRadius, "component-radius", opts.Generator.ComponentRadius, "Maximum component radius in inches.")
	flags.Float64Var(&opts.Generator.RoutingPitch, "routing-pitch", opts.Generator.RoutingPitch, "Distance between routing lattice points in inches; must accommodate --grid-radius and its gap.")
	flags.Float64Var(&opts.Generator.GridRadius, "grid-radius", opts.Generator.GridRadius, "Circumradius of background grid hexagons in inches; increasing this also requires more room between lattice points.")
	flags.Float64Var(&opts.Generator.GridGap, "grid-gap", opts.Generator.GridGap, "Visible gap between neighboring background hexagon outlines in inches.")
	flags.Float64Var(&opts.Generator.GridWidth, "grid-width", opts.Generator.GridWidth, "Background hexagon outline width in inches.")
	flags.BoolVar(&opts.Generator.OmitPartialGridHexagons, "omit-partial-grid-hexagons", opts.Generator.OmitPartialGridHexagons, "Omit background hexagons whose outlines would be clipped by the canvas edge.")
	flags.IntVar(&opts.Generator.Connections, "connections", opts.Generator.Connections, "Target number of component-to-component trace bundles.")
	flags.IntVar(&opts.Generator.MaxParallel, "max-parallel", opts.Generator.MaxParallel, "Maximum number of parallel traces per bundle.")
	f.trackCountWeights = formatFloatList(opts.Generator.TrackCountWeights)
	flags.StringVar(&f.trackCountWeights, "track-count-weights", f.trackCountWeights, "Comma-separated percentage weights for 1..--max-parallel tracks; count must match --max-parallel and total must be 100.")
	flags.Float64Var(&opts.Generator.ParallelSpacing, "parallel-spacing", opts.Generator.ParallelSpacing, "Perpendicular spacing between parallel traces in inches.")
	flags.Float64Var(&opts.Generator.StrokeWidth, "stroke-width", opts.Generator.StrokeWidth, "Hexagon component outline width in inches.")
	flags.Float64Var(&opts.Generator.TraceWidth, "trace-width", opts.Generator.TraceWidth, "Circuit trace width in inches.")
	flags.Float64Var(&opts.Generator.NodeRadius, "node-radius", opts.Generator.NodeRadius, "Radius of hollow terminal circles in inches.")
	flags.Float64Var(&opts.Generator.TraceClearance, "trace-clearance", opts.Generator.TraceClearance, "Minimum extra separation between traces and other routes or unrelated components, in inches.")
	flags.Float64Var(&opts.Generator.DetailProb, "detail-prob", opts.Generator.DetailProb, "Probability that a sufficiently large component gets inner hexagonal details (0 to 1).")
	flags.IntVar(&opts.Generator.MaxRouteSteps, "max-route-steps", opts.Generator.MaxRouteSteps, "Maximum number of lattice steps in a route.")
	flags.IntVar(&opts.Generator.RouteAttempts, "route-attempts", opts.Generator.RouteAttempts, "Routing attempts per candidate connection.")
	flags.IntVar(&opts.Generator.GenerationAttempts, "generation-attempts", opts.Generator.GenerationAttempts, "Complete layout-generation attempts using deterministic fallback seeds (includes the initial seed).")

	flags.BoolVar(&opts.Generator.ShowLabels, "show-labels", opts.Generator.ShowLabels, "Label components")
	flags.StringVar(&opts.Generator.LabelFont, "label-font", opts.Generator.LabelFont, "Specify font used for labels")
	flags.Float64Var(&opts.Generator.LabelProbability, "label-probability", opts.Generator.LabelProbability, "Specify chance of a component being labeled")
	flags.Float64Var(&opts.Generator.LabelFontSize, "label-font-size", opts.Generator.LabelFontSize, "Label font size in points (1/72 inch).")
	flags.Float64Var(&opts.Generator.LabelDistance, "label-distance", opts.Generator.LabelDistance, "Minimum gap between a component and a label outside it, or minimum inset of a label inside it, in inches.")
	flags.StringVar(&opts.Generator.FontColor, "font-color", opts.Generator.FontColor, "Label text color; defaults to --color.")
	flags.BoolVar(&opts.Generator.LabelInsideComponents, "label-inside-components", opts.Generator.LabelInsideComponents, "Allow a label inside its component when no position outside it fits.")
	flags.StringVar(&f.labelWords, "label-words", "", "Comma-separated words for labels; defaults to a built-in word list.")

	flags.StringVar(&f.seed, "seed", randomSeedText, "Random seed for reproducible output, or 'random' for a different pattern each run.")
	return f
}

// options returns the settings that the parsed flags describe. The caller must
// parse flags, which is the set that bindCircuitFlags received, before it calls
// options.
func (f *circuitFlags) options(flags *pflag.FlagSet) (circuitCLIOptions, error) {
	opts := f.cli
	if opts.Output == "" {
		return opts, errors.New("--output cannot be empty")
	}
	trackCountWeights, err := parseFloatList(f.trackCountWeights)
	if err != nil {
		return opts, fmt.Errorf("invalid --track-count-weights: %w", err)
	}
	opts.Generator.TrackCountWeights = trackCountWeights
	opts.Generator.LabelWordList, err = parseWordList(f.labelWords)
	if err != nil {
		return opts, fmt.Errorf("invalid --label-words: %w", err)
	}
	// If the user sets --routing-pitch, the generator validates that exact pitch.
	// Otherwise, the generator may increase the pitch when necessary.
	opts.Generator.AutoRoutingPitch = !flags.Changed("routing-pitch")
	opts.Generator.Seed, err = parseSeed(f.seed)
	if err != nil {
		return opts, err
	}
	return opts, nil
}

// newCircuitCommand builds the circuit subcommand.
func newCircuitCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "circuit",
		Short: "Generate a circuit-board SVG",
		Long: "Generate a sparse circuit-board motif made from hexagonal components, bundled traces, and hollow terminal pads.\n\n" +
			"All dimension flags use inches, except --label-font-size, which uses points.",
		Args: cobra.NoArgs,
	}
	f := bindCircuitFlags(cmd.Flags())
	cmd.RunE = func(cmd *cobra.Command, _ []string) error {
		opts, err := f.options(cmd.Flags())
		if err != nil {
			return err
		}
		svgText, accepted, _, err := circuit.Generate(opts.Generator)
		if err != nil {
			return err
		}
		if err := os.WriteFile(opts.Output, []byte(svgText), 0o666); err != nil {
			return fmt.Errorf("write output file: %w", err)
		}
		if accepted == 0 {
			fmt.Fprintln(cmd.ErrOrStderr(), "Warning: no bundles fit the collision and routing constraints; try increasing the canvas or routing pitch.")
		}
		return nil
	}
	return cmd
}

// parseFloatList parses comma-separated floating-point values without imposing
// domain-specific constraints. normalizeOptions validates the percentage semantics.
func parseFloatList(value string) ([]float64, error) {
	parts := strings.Split(value, ",")
	values := make([]float64, len(parts))
	for i, part := range parts {
		part = strings.TrimSpace(part)
		if part == "" {
			return nil, fmt.Errorf("item %d is empty", i+1)
		}
		parsed, err := strconv.ParseFloat(part, 64)
		if err != nil {
			return nil, fmt.Errorf("item %d (%q) is not a number: %w", i+1, part, err)
		}
		values[i] = parsed
	}
	return values, nil
}

// formatFloatList serializes numbers as a comma-separated list suitable for a flag default.
func formatFloatList(values []float64) string {
	parts := make([]string, len(values))
	for i, value := range values {
		parts[i] = strconv.FormatFloat(value, 'f', -1, 64)
	}
	return strings.Join(parts, ",")
}

// parseWordList parses comma-separated words. It returns nil for an empty value, so
// that the generator uses its default word list.
func parseWordList(value string) ([]string, error) {
	if value == "" {
		return nil, nil
	}
	words := strings.Split(value, ",")
	for i, word := range words {
		words[i] = strings.TrimSpace(word)
		if words[i] == "" {
			return nil, fmt.Errorf("item %d is empty", i+1)
		}
	}
	return words, nil
}
