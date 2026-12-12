// Package truchetcmd implements the truchet subcommand of hexgrid, which
// generates a Truchet-tile pattern and writes it to an SVG file.
package truchetcmd

import (
	"errors"
	"fmt"
	"os"

	"github.com/sector-f/hexgrid/cmd/hexgrid/internal/flagvalue"
	"github.com/sector-f/hexgrid/generators/truchet"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

// truchetCLIOptions contains the settings of the truchet subcommand. Output
// belongs here rather than in truchet.Options because the generator returns SVG
// text and performs no file I/O.
type truchetCLIOptions struct {
	// Output is the path where the subcommand writes the generated SVG.
	Output string
	// Generator contains the settings used to generate the SVG contents.
	Generator truchet.Options
}

// truchetFlags holds the values of the truchet subcommand's flags.
type truchetFlags struct {
	// cli receives the flags that need no further parsing.
	cli truchetCLIOptions
	// seed is the raw value of --seed, which the options method parses.
	seed string
}

// bindTruchetFlags defines the truchet flags on flags and returns the struct
// that the flags write into.
func bindTruchetFlags(flags *pflag.FlagSet) *truchetFlags {
	f := &truchetFlags{cli: truchetCLIOptions{Output: "truchet.svg", Generator: truchet.DefaultOptions()}}
	opts := &f.cli.Generator

	flags.StringVarP(&f.cli.Output, "output", "o", f.cli.Output, "Output SVG filename.")
	flags.Float64VarP(&opts.Width, "width", "W", opts.Width, "Canvas width in inches.")
	flags.Float64VarP(&opts.Height, "height", "H", opts.Height, "Canvas height in inches.")
	flags.StringVar(&opts.Orientation, "orientation", opts.Orientation, "Hexagon orientation: 'pointy' or 'flat'.")
	flags.StringVar(&opts.BaseColor, "base-color", opts.BaseColor, "Color of most curves and of the components.")
	flags.StringVar(&opts.AccentColor, "accent-color", opts.AccentColor, "Color of the highlighted closed loops.")
	flags.StringVar(&opts.GridColor, "grid-color", opts.GridColor, "Background hexagon grid color; defaults to --base-color.")
	flags.StringVar(&opts.Background, "background", opts.Background, "Canvas background fill; use 'none' or 'transparent' for no fill.")
	flags.BoolVar(&opts.BaseGlow, "base-glow", opts.BaseGlow, "Enable neon glow on the base-color curves and components.")
	flags.Float64Var(&opts.BaseGlowBlurRadius, "base-glow-blur-radius", opts.BaseGlowBlurRadius, "Base-color neon glow Gaussian blur radius, in inches.")
	flags.Float64Var(&opts.BaseGlowOpacity, "base-glow-opacity", opts.BaseGlowOpacity, "Base-color neon glow opacity from 0 to 1.")
	flags.BoolVar(&opts.AccentGlow, "accent-glow", opts.AccentGlow, "Enable neon glow on the accent loops.")
	flags.Float64Var(&opts.AccentGlowBlurRadius, "accent-glow-blur-radius", opts.AccentGlowBlurRadius, "Accent-color neon glow Gaussian blur radius, in inches.")
	flags.Float64Var(&opts.AccentGlowOpacity, "accent-glow-opacity", opts.AccentGlowOpacity, "Accent-color neon glow opacity from 0 to 1.")

	flags.Float64Var(&opts.StraightProbability, "straight-probability", opts.StraightProbability, "Probability from 0 to 1 that a tile has a straight line through its center.")
	flags.Float64Var(&opts.OuterArcProbability, "outer-arc-probability", opts.OuterArcProbability, "Probability from 0 to 1 that an arc follows the tile's edge instead of curving around its center.")
	flags.Float64Var(&opts.EmptyTileProbability, "empty-tile-probability", opts.EmptyTileProbability, "Probability from 0 to 1 that a tile has no arcs.")
	flags.IntVar(&opts.MinLines, "min-lines", opts.MinLines, "Minimum number of parallel traces in a curve (1-3).")
	flags.IntVar(&opts.MaxLines, "max-lines", opts.MaxLines, "Maximum number of parallel traces in a curve (1-3).")
	flags.Float64Var(&opts.AccentLoopProbability, "accent-loop-probability", opts.AccentLoopProbability, "Probability from 0 to 1 that a closed loop uses the accent color.")
	flags.Float64Var(&opts.ViaProbability, "via-probability", opts.ViaProbability, "Probability from 0 to 1 that a position on a curve holds a small component.")
	flags.Float64Var(&opts.CenterProbability, "center-probability", opts.CenterProbability, "Probability from 0 to 1 that a free tile center holds a component.")

	flags.Float64Var(&opts.Pitch, "pitch", opts.Pitch, "Center-to-center spacing of neighboring grid positions, in inches. Tiles are four steps apart.")
	flags.Float64Var(&opts.ComponentStrokeWidth, "component-stroke-width", opts.ComponentStrokeWidth, "Component outline width, in inches.")
	flags.Float64Var(&opts.ComponentMiddleHexagonScale, "component-middle-hexagon-scale", opts.ComponentMiddleHexagonScale, "Middle component hexagon size as a fraction of the outer radius.")
	flags.Float64Var(&opts.ComponentInnerHexagonScale, "component-inner-hexagon-scale", opts.ComponentInnerHexagonScale, "Inner component hexagon size as a fraction of the outer radius.")
	flags.Float64Var(&opts.TraceStrokeWidth, "trace-stroke-width", opts.TraceStrokeWidth, "Trace width, in inches.")
	flags.Float64Var(&opts.TraceSpacing, "trace-spacing", opts.TraceSpacing, "Perpendicular centerline spacing between parallel traces, in inches.")
	flags.Float64Var(&opts.NodeRadius, "node-radius", opts.NodeRadius, "Radius of the hollow terminal pads where curves end, in inches.")
	flags.BoolVar(&opts.ShowBackgroundGrid, "show-background-grid", opts.ShowBackgroundGrid, "Draw the background hexagonal grid.")
	flags.Float64Var(&opts.GridStrokeWidth, "grid-stroke-width", opts.GridStrokeWidth, "Background grid outline width, in inches.")

	flags.StringVar(&f.seed, "seed", flagvalue.RandomSeedText, "Integer seed for reproducible output, or 'random' for a different pattern each run.")
	return f
}

// options returns the settings that the parsed flags describe. The caller must
// parse the flag set that bindTruchetFlags received before it calls options.
func (f *truchetFlags) options() (truchetCLIOptions, error) {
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

// NewCommand builds the truchet subcommand.
func NewCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "truchet",
		Short: "Generate a hexagonal Truchet-tile SVG",
		Long: "Generate a randomized Truchet pattern. The generator covers the canvas with hexagonal tiles, and each tile joins the midpoints of its sides in pairs, so that the traces of neighboring tiles combine into long, non-crossing curves and closed loops.\n\n" +
			"All dimension flags use inches.",
		Args: cobra.NoArgs,
	}
	f := bindTruchetFlags(cmd.Flags())
	cmd.RunE = func(cmd *cobra.Command, _ []string) error {
		opts, err := f.options()
		if err != nil {
			return err
		}
		svgText, err := truchet.Generate(opts.Generator)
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
