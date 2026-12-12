// Package dendritecmd implements the dendrite subcommand of hexgrid, which
// generates dendrite trees and writes it to an SVG file.
package dendritecmd

import (
	"errors"
	"fmt"
	"os"

	"github.com/sector-f/hexgrid/cmd/hexgrid/internal/flagvalue"
	"github.com/sector-f/hexgrid/generators/dendrite"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

// dendriteCLIOptions contains the settings of the dendrite subcommand. Output
// belongs here rather than in dendrite.Options because the generator returns
// SVG text and performs no file I/O.
type dendriteCLIOptions struct {
	// Output is the path where the subcommand writes the generated SVG.
	Output string
	// Generator contains the settings used to generate the SVG contents.
	Generator dendrite.Options
}

// dendriteFlags holds the values of the dendrite subcommand's flags.
type dendriteFlags struct {
	// cli receives the flags that need no further parsing.
	cli dendriteCLIOptions
	// seed is the raw value of --seed, which the options method parses.
	seed string
}

// bindDendriteFlags defines the dendrite flags on flags and returns the struct
// that the flags write into.
func bindDendriteFlags(flags *pflag.FlagSet) *dendriteFlags {
	f := &dendriteFlags{cli: dendriteCLIOptions{Output: "dendrite.svg", Generator: dendrite.DefaultOptions()}}
	opts := &f.cli.Generator

	flags.StringVarP(&f.cli.Output, "output", "o", f.cli.Output, "Output SVG filename.")
	flags.Float64VarP(&opts.Width, "width", "W", opts.Width, "Canvas width in inches.")
	flags.Float64VarP(&opts.Height, "height", "H", opts.Height, "Canvas height in inches.")
	flags.StringVar(&opts.Orientation, "orientation", opts.Orientation, "Hexagon orientation: 'pointy' or 'flat'.")
	flags.StringVar(&opts.BaseColor, "base-color", opts.BaseColor, "Color of most branches and of their components.")
	flags.StringVar(&opts.AccentColor, "accent-color", opts.AccentColor, "Color of the main branches.")
	flags.StringVar(&opts.GridColor, "grid-color", opts.GridColor, "Background hexagon grid color; defaults to --base-color.")
	flags.StringVar(&opts.Background, "background", opts.Background, "Canvas background fill; use 'none' or 'transparent' for no fill.")
	flags.BoolVar(&opts.BaseGlow, "base-glow", opts.BaseGlow, "Enable neon glow on the base-color branches and components.")
	flags.Float64Var(&opts.BaseGlowBlurRadius, "base-glow-blur-radius", opts.BaseGlowBlurRadius, "Base-color neon glow Gaussian blur radius, in inches.")
	flags.Float64Var(&opts.BaseGlowOpacity, "base-glow-opacity", opts.BaseGlowOpacity, "Base-color neon glow opacity from 0 to 1.")
	flags.BoolVar(&opts.AccentGlow, "accent-glow", opts.AccentGlow, "Enable neon glow on the main branches.")
	flags.Float64Var(&opts.AccentGlowBlurRadius, "accent-glow-blur-radius", opts.AccentGlowBlurRadius, "Accent-color neon glow Gaussian blur radius, in inches.")
	flags.Float64Var(&opts.AccentGlowOpacity, "accent-glow-opacity", opts.AccentGlowOpacity, "Accent-color neon glow opacity from 0 to 1.")

	flags.StringVar(&opts.Growth, "growth", opts.Growth, "Growth algorithm: 'aggregation' (diffusion-limited aggregation) or 'colonization' (space colonization).")
	flags.IntVar(&opts.RootCount, "root-count", opts.RootCount, "Number of roots, each of which grows one tree (1-12).")
	flags.StringVar(&opts.RootPlacement, "root-placement", opts.RootPlacement, "Where the roots are: 'center', 'scattered', 'edge', 'top', 'bottom', 'left', or 'right'.")
	flags.IntVar(&opts.GrowthStep, "growth-step", opts.GrowthStep, "Number of lattice steps between two places where a branch can turn or fork (1-4).")
	flags.Float64Var(&opts.Density, "density", opts.Density, "How much of the canvas the trees fill, from 0 to 1: the filled fraction of the growth cells for aggregation, or the attractor probability for colonization.")
	flags.Float64Var(&opts.Stickiness, "stickiness", opts.Stickiness, "Probability that a random walker sticks to a tree that it touches, from 0.01 to 1 (aggregation only).")
	flags.IntVar(&opts.Reach, "reach", opts.Reach, "Distance in growth cells at which an attractor pulls on a branch (2-16; colonization only).")
	flags.IntVar(&opts.BranchThreshold, "branch-threshold", opts.BranchThreshold, "Number of growth cells that a branch must hold beyond a cell before the cell is drawn (1-1000).")
	flags.IntVar(&opts.MaxLines, "max-lines", opts.MaxLines, "Number of parallel traces in the branches of the highest Strahler order (1-3).")
	flags.IntVar(&opts.AccentTrees, "accent-trees", opts.AccentTrees, "Number of trees, largest first, whose main branch uses the accent color (0-12).")

	flags.Float64Var(&opts.Pitch, "pitch", opts.Pitch, "Center-to-center spacing of neighboring grid positions, in inches.")
	flags.Float64Var(&opts.ComponentStrokeWidth, "component-stroke-width", opts.ComponentStrokeWidth, "Component outline width, in inches.")
	flags.Float64Var(&opts.ComponentMiddleHexagonScale, "component-middle-hexagon-scale", opts.ComponentMiddleHexagonScale, "Middle component hexagon size as a fraction of the outer radius.")
	flags.Float64Var(&opts.ComponentInnerHexagonScale, "component-inner-hexagon-scale", opts.ComponentInnerHexagonScale, "Inner component hexagon size as a fraction of the outer radius.")
	flags.Float64Var(&opts.TraceStrokeWidth, "trace-stroke-width", opts.TraceStrokeWidth, "Trace width, in inches.")
	flags.Float64Var(&opts.TraceSpacing, "trace-spacing", opts.TraceSpacing, "Perpendicular centerline spacing between parallel traces, in inches.")
	flags.Float64Var(&opts.NodeRadius, "node-radius", opts.NodeRadius, "Radius of the hollow terminal pads at the branch tips, in inches.")
	flags.BoolVar(&opts.ShowBackgroundGrid, "show-background-grid", opts.ShowBackgroundGrid, "Draw the background hexagonal grid.")
	flags.Float64Var(&opts.GridStrokeWidth, "grid-stroke-width", opts.GridStrokeWidth, "Background grid outline width, in inches.")

	flags.StringVar(&f.seed, "seed", flagvalue.RandomSeedText, "Integer seed for reproducible output, or 'random' for different trees each run.")
	return f
}

// options returns the settings that the parsed flags describe. The caller must
// parse the flag set that bindDendriteFlags received before it calls options.
func (f *dendriteFlags) options() (dendriteCLIOptions, error) {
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

// NewCommand builds the dendrite subcommand.
func NewCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "dendrite",
		Short: "Generate an SVG of branching dendrites",
		Long: "Generate randomized dendrites. The generator grows one branching tree from each root, either by diffusion-limited aggregation, which gives lightning and coral shapes, or by space colonization, which gives roots and neural arbors. Each branch's number of parallel traces follows its Strahler order, and the main branch of each large tree uses the accent color.\n\n" +
			"All dimension flags use inches.",
		Args: cobra.NoArgs,
	}
	f := bindDendriteFlags(cmd.Flags())
	cmd.RunE = func(cmd *cobra.Command, _ []string) error {
		opts, err := f.options()
		if err != nil {
			return err
		}
		svgText, err := dendrite.Generate(opts.Generator)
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
