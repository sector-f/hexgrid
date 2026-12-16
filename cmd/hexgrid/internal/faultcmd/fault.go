// Package faultcmd implements the fault subcommand of hexgrid, which generates
// fractures in a regular substrate and writes them to an SVG file.
package faultcmd

import (
	"errors"
	"fmt"
	"os"

	"github.com/sector-f/hexgrid/cmd/hexgrid/internal/flagvalue"
	"github.com/sector-f/hexgrid/generators/fault"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

// faultCLIOptions contains the settings of the fault subcommand. Output belongs
// here rather than in fault.Options because the generator returns SVG text and
// performs no file I/O.
type faultCLIOptions struct {
	// Output is the path where the subcommand writes the generated SVG.
	Output string
	// Generator contains the settings used to generate the SVG contents.
	Generator fault.Options
}

// faultFlags holds the values of the fault subcommand's flags.
type faultFlags struct {
	// cli receives the flags that need no further parsing.
	cli faultCLIOptions
	// seed is the raw value of --seed, which the options method parses.
	seed string
}

// bindFaultFlags defines the fault flags on flags and returns the struct that
// the flags write into.
func bindFaultFlags(flags *pflag.FlagSet) *faultFlags {
	f := &faultFlags{cli: faultCLIOptions{Output: "fault.svg", Generator: fault.DefaultOptions()}}
	opts := &f.cli.Generator

	flags.StringVarP(&f.cli.Output, "output", "o", f.cli.Output, "Output SVG filename.")
	flags.Float64VarP(&opts.Width, "width", "W", opts.Width, "Canvas width in inches.")
	flags.Float64VarP(&opts.Height, "height", "H", opts.Height, "Canvas height in inches.")
	flags.StringVar(&opts.Orientation, "orientation", opts.Orientation, "Hexagon orientation: 'pointy' or 'flat'.")
	flags.StringVar(&opts.BaseColor, "base-color", opts.BaseColor, "Color of the substrate.")
	flags.StringVar(&opts.AccentColor, "accent-color", opts.AccentColor, "Color of the fractures and the impact points.")
	flags.StringVar(&opts.GridColor, "grid-color", opts.GridColor, "Background hexagon grid color; defaults to --base-color.")
	flags.StringVar(&opts.Background, "background", opts.Background, "Canvas background fill; use 'none' or 'transparent' for no fill.")
	flags.BoolVar(&opts.BaseGlow, "base-glow", opts.BaseGlow, "Enable neon glow on the substrate.")
	flags.Float64Var(&opts.BaseGlowBlurRadius, "base-glow-blur-radius", opts.BaseGlowBlurRadius, "Base-color neon glow Gaussian blur radius, in inches.")
	flags.Float64Var(&opts.BaseGlowOpacity, "base-glow-opacity", opts.BaseGlowOpacity, "Base-color neon glow opacity from 0 to 1.")
	flags.BoolVar(&opts.AccentGlow, "accent-glow", opts.AccentGlow, "Enable neon glow on the fractures and the impact points.")
	flags.Float64Var(&opts.AccentGlowBlurRadius, "accent-glow-blur-radius", opts.AccentGlowBlurRadius, "Accent-color neon glow Gaussian blur radius, in inches.")
	flags.Float64Var(&opts.AccentGlowOpacity, "accent-glow-opacity", opts.AccentGlowOpacity, "Accent-color neon glow opacity from 0 to 1.")

	flags.IntVar(&opts.SubstrateSpacing, "substrate-spacing", opts.SubstrateSpacing, "Number of lattice steps between neighboring substrate components (3-6).")
	flags.IntVar(&opts.SubstrateAxes, "substrate-axes", opts.SubstrateAxes, "Number of lattice axes along which substrate traces connect the components (1-3).")
	flags.IntVar(&opts.Impacts, "impacts", opts.Impacts, "Number of impact points from which fractures grow (0-20).")
	flags.IntVar(&opts.MinRays, "min-rays", opts.MinRays, "Minimum number of fractures that leave each impact point (1-6).")
	flags.IntVar(&opts.MaxRays, "max-rays", opts.MaxRays, "Maximum number of fractures that leave each impact point (1-6).")
	flags.IntVar(&opts.CrackLength, "crack-length", opts.CrackLength, "Typical number of lattice steps that a fracture travels from its impact point (1-500).")
	flags.Float64Var(&opts.TurnProbability, "turn-probability", opts.TurnProbability, "Probability from 0 to 1 that a fracture turns 60 degrees away from or back to its heading at each step.")
	flags.Float64Var(&opts.BendProbability, "bend-probability", opts.BendProbability, "Probability from 0 to 1 that a fracture keeps its new direction as its heading instead of turning back.")
	flags.Float64Var(&opts.ForkProbability, "fork-probability", opts.ForkProbability, "Probability from 0 to 1 that a fracture forks at each step.")
	flags.IntVar(&opts.TrunkLines, "trunk-lines", opts.TrunkLines, "Number of parallel traces in each fracture that leaves an impact point (1-3).")
	flags.StringVar(&opts.ComponentDamage, "component-damage", opts.ComponentDamage, "What a fracture does to a substrate component that it passes through: 'remove' or 'buckle'.")

	flags.Float64Var(&opts.Pitch, "pitch", opts.Pitch, "Center-to-center spacing of neighboring grid positions, in inches.")
	flags.Float64Var(&opts.ComponentStrokeWidth, "component-stroke-width", opts.ComponentStrokeWidth, "Component outline width, in inches.")
	flags.Float64Var(&opts.ComponentMiddleHexagonScale, "component-middle-hexagon-scale", opts.ComponentMiddleHexagonScale, "Middle component hexagon size as a fraction of the outer radius.")
	flags.Float64Var(&opts.ComponentInnerHexagonScale, "component-inner-hexagon-scale", opts.ComponentInnerHexagonScale, "Inner component hexagon size as a fraction of the outer radius.")
	flags.Float64Var(&opts.TraceStrokeWidth, "trace-stroke-width", opts.TraceStrokeWidth, "Trace width, in inches.")
	flags.Float64Var(&opts.TraceSpacing, "trace-spacing", opts.TraceSpacing, "Perpendicular centerline spacing between parallel traces, in inches.")
	flags.Float64Var(&opts.NodeRadius, "node-radius", opts.NodeRadius, "Radius of the hollow terminal pads at cut traces and fracture tips, in inches.")
	flags.BoolVar(&opts.ShowBackgroundGrid, "show-background-grid", opts.ShowBackgroundGrid, "Draw the background hexagonal grid.")
	flags.Float64Var(&opts.GridStrokeWidth, "grid-stroke-width", opts.GridStrokeWidth, "Background grid outline width, in inches.")

	flags.StringVar(&f.seed, "seed", flagvalue.RandomSeedText, "Integer seed for reproducible output, or 'random' for a different image each run.")
	return f
}

// options returns the settings that the parsed flags describe. The caller must
// parse the flag set that bindFaultFlags received before it calls options.
func (f *faultFlags) options() (faultCLIOptions, error) {
	opts := f.cli
	if opts.Output == "" {
		return opts, errors.New("--output cannot be empty")
	}
	seed, err := flagvalue.ParseSeed(f.seed)
	if err != nil {
		return opts, err
	}
	opts.Generator.Seed = seed
	return opts, nil
}

// NewCommand builds the fault subcommand.
func NewCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "fault",
		Short: "Generate a fractured-substrate SVG",
		Long: "Generate fractures in an ordered substrate. The generator covers the canvas with a regular lattice of small components and straight traces, and then it grows branching fractures from a few impact points. The fractures cut the substrate traces that they cross, and they remove the substrate components that they pass through, or, with --component-damage buckle, make those components buckle into larger ones.\n\n" +
			"All dimension flags use inches.",
		Args: cobra.NoArgs,
	}
	f := bindFaultFlags(cmd.Flags())
	cmd.RunE = func(cmd *cobra.Command, _ []string) error {
		opts, err := f.options()
		if err != nil {
			return err
		}
		svgText, err := fault.Generate(opts.Generator)
		if err != nil {
			return err
		}
		if err := os.WriteFile(opts.Output, []byte(svgText), 0o666); err != nil {
			return fmt.Errorf("write output file: %w", err)
		}
		return nil
	}
	return cmd
}
