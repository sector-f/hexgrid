// Package sigilcmd implements the sigil subcommand of hexgrid, which generates
// a sigil and writes it to an SVG file.
package sigilcmd

import (
	"errors"
	"fmt"
	"os"

	"github.com/sector-f/hexgrid/cmd/hexgrid/internal/flagvalue"
	"github.com/sector-f/hexgrid/generators/sigil"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

// sigilCLIOptions contains the settings of the sigil subcommand. Output
// belongs here rather than in sigil.Options because the generator returns
// SVG text and performs no file I/O.
type sigilCLIOptions struct {
	// Output is the path where the subcommand writes the generated SVG.
	Output string
	// Generator contains the settings used to generate the SVG contents.
	Generator sigil.Options
}

// sigilFlags holds the values of the sigil subcommand's flags.
type sigilFlags struct {
	// cli receives the flags that need no further parsing.
	cli sigilCLIOptions
	// seed is the raw value of --seed, which the options method parses.
	seed string
}

// bindSigilFlags defines the sigil flags on flags and returns the struct
// that the flags write into.
func bindSigilFlags(flags *pflag.FlagSet) *sigilFlags {
	f := &sigilFlags{cli: sigilCLIOptions{Output: "sigil.svg", Generator: sigil.DefaultOptions()}}
	opts := &f.cli.Generator

	flags.StringVarP(&f.cli.Output, "output", "o", f.cli.Output, "Output SVG filename.")
	flags.Float64VarP(&opts.Width, "width", "W", opts.Width, "Canvas width in inches.")
	flags.Float64VarP(&opts.Height, "height", "H", opts.Height, "Canvas height in inches.")
	flags.StringVar(&opts.Orientation, "orientation", opts.Orientation, "Hexagon orientation: 'pointy' or 'flat'.")
	flags.StringVar(&opts.BaseColor, "base-color", opts.BaseColor, "Color of most traces and components.")
	flags.StringVar(&opts.AccentColor, "accent-color", opts.AccentColor, "Color of the accented traces and of the center.")
	flags.StringVar(&opts.GridColor, "grid-color", opts.GridColor, "Background hexagon grid color; defaults to --base-color.")
	flags.StringVar(&opts.Background, "background", opts.Background, "Canvas background fill; use 'none' or 'transparent' for no fill.")
	flags.BoolVar(&opts.BaseGlow, "base-glow", opts.BaseGlow, "Enable neon glow on the base-color traces and components.")
	flags.Float64Var(&opts.BaseGlowBlurRadius, "base-glow-blur-radius", opts.BaseGlowBlurRadius, "Base-color neon glow Gaussian blur radius, in inches.")
	flags.Float64Var(&opts.BaseGlowOpacity, "base-glow-opacity", opts.BaseGlowOpacity, "Base-color neon glow opacity from 0 to 1.")
	flags.BoolVar(&opts.AccentGlow, "accent-glow", opts.AccentGlow, "Enable neon glow on the accent traces and components.")
	flags.Float64Var(&opts.AccentGlowBlurRadius, "accent-glow-blur-radius", opts.AccentGlowBlurRadius, "Accent-color neon glow Gaussian blur radius, in inches.")
	flags.Float64Var(&opts.AccentGlowOpacity, "accent-glow-opacity", opts.AccentGlowOpacity, "Accent-color neon glow opacity from 0 to 1.")
	flags.StringVar(&opts.BreachColor, "breach-color", opts.BreachColor, "Color of the breach routes and of the components on them.")
	flags.BoolVar(&opts.BreachGlow, "breach-glow", opts.BreachGlow, "Enable neon glow on the breach routes.")
	flags.Float64Var(&opts.BreachGlowBlurRadius, "breach-glow-blur-radius", opts.BreachGlowBlurRadius, "Breach neon glow Gaussian blur radius, in inches.")
	flags.Float64Var(&opts.BreachGlowOpacity, "breach-glow-opacity", opts.BreachGlowOpacity, "Breach neon glow opacity from 0 to 1.")

	flags.StringVar(&opts.Symmetry, "symmetry", opts.Symmetry, "Symmetry of the design: 'd6', 'd3', 'd2', or 'mirror'.")
	flags.IntVar(&opts.ComponentGroups, "component-groups", opts.ComponentGroups, "Number of groups of symmetric components (1-40).")
	flags.Float64Var(&opts.CenterRadius, "center-radius", opts.CenterRadius, "Radius of the central component in pitches (0-6); 0 omits it.")
	flags.Float64Var(&opts.MinComponentRadius, "min-component-radius", opts.MinComponentRadius, "Minimum radius of the other components in pitches (0.3-4).")
	flags.Float64Var(&opts.MaxComponentRadius, "max-component-radius", opts.MaxComponentRadius, "Maximum radius of the other components in pitches (0.3-4).")
	flags.IntVar(&opts.ExtraConnections, "extra-connections", opts.ExtraConnections, "Number of additional groups of traces that form loops (0-20).")
	flags.IntVar(&opts.MinLines, "min-lines", opts.MinLines, "Minimum number of parallel traces in a connection (1-3).")
	flags.IntVar(&opts.MaxLines, "max-lines", opts.MaxLines, "Maximum number of parallel traces in a connection (1-3).")
	flags.Float64Var(&opts.RayProbability, "ray-probability", opts.RayProbability, "Probability from 0 to 1 that a group of components sends rays outward.")
	flags.Float64Var(&opts.AccentProbability, "accent-probability", opts.AccentProbability, "Probability from 0 to 1 that a group of traces uses the accent color.")
	flags.BoolVar(&opts.AccentCenter, "accent-center", opts.AccentCenter, "Draw the central component in the accent color; use --accent-center=false to draw it in the base color.")
	flags.Float64Var(&opts.Corruption, "corruption", opts.Corruption, "Probability from 0 to 1 that each component is removed and that each trace is cut, which breaks the symmetry.")
	flags.IntVar(&opts.ComponentBranchGroups, "component-branch-groups", opts.ComponentBranchGroups, "Best-effort number of symmetric groups of branches that end at components (0-20).")
	flags.IntVar(&opts.PadBranchGroups, "pad-branch-groups", opts.PadBranchGroups, "Best-effort number of symmetric groups of branches that end at terminal pads (0-20).")
	flags.Float64Var(&opts.Overgrowth, "overgrowth", opts.Overgrowth, "Probability from 0 to 1 that each trace grows one asymmetric branch.")
	flags.IntVar(&opts.Breaches, "breaches", opts.Breaches, "Number of asymmetric breach routes from the rim to the center, in the breach color (0-8).")

	flags.Float64Var(&opts.Pitch, "pitch", opts.Pitch, "Center-to-center spacing of neighboring grid positions, in inches.")
	flags.Float64Var(&opts.ComponentStrokeWidth, "component-stroke-width", opts.ComponentStrokeWidth, "Component outline width, in inches.")
	flags.Float64Var(&opts.ComponentMiddleHexagonScale, "component-middle-hexagon-scale", opts.ComponentMiddleHexagonScale, "Middle component hexagon size as a fraction of the outer radius.")
	flags.Float64Var(&opts.ComponentInnerHexagonScale, "component-inner-hexagon-scale", opts.ComponentInnerHexagonScale, "Inner component hexagon size as a fraction of the outer radius.")
	flags.Float64Var(&opts.TraceStrokeWidth, "trace-stroke-width", opts.TraceStrokeWidth, "Trace width, in inches.")
	flags.Float64Var(&opts.TraceSpacing, "trace-spacing", opts.TraceSpacing, "Perpendicular centerline spacing between parallel traces, in inches.")
	flags.Float64Var(&opts.NodeRadius, "node-radius", opts.NodeRadius, "Radius of the hollow terminal pads at the ends of the rays, in inches.")
	flags.BoolVar(&opts.ShowBackgroundGrid, "show-background-grid", opts.ShowBackgroundGrid, "Draw the background hexagonal grid.")
	flags.Float64Var(&opts.GridStrokeWidth, "grid-stroke-width", opts.GridStrokeWidth, "Background grid outline width, in inches.")

	flags.StringVar(&f.seed, "seed", flagvalue.RandomSeedText, "Integer seed for reproducible output, or 'random' for a different sigil each run.")
	return f
}

// options returns the settings that the parsed flags describe. The caller must
// parse the flag set that bindSigilFlags received before it calls options.
func (f *sigilFlags) options() (sigilCLIOptions, error) {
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

// NewCommand builds the sigil subcommand.
func NewCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "sigil",
		Short: "Generate a symmetric, emblem-like SVG",
		Long: "Generate a randomized sigil. The generator places hexagonal components of several sizes around a central component and connects them with trace bundles. Every component and trace is repeated by the rotations and mirror images of a symmetry group, so the design reads as an emblem that suits a patch.\n\n" +
			"All dimension flags use inches.",
		Args: cobra.NoArgs,
	}
	f := bindSigilFlags(cmd.Flags())
	cmd.RunE = func(cmd *cobra.Command, _ []string) error {
		opts, err := f.options()
		if err != nil {
			return err
		}
		svgText, err := sigil.Generate(opts.Generator)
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
