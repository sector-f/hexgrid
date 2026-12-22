// Package truchetcmd implements the truchet subcommand of hexgrid, which
// generates a Truchet-tile pattern and writes it to an SVG file.
package truchetcmd

import (
	"errors"
	"fmt"
	"os"

	"github.com/sector-f/hexgrid/cmd/hexgrid/internal/flagvalue"
	"github.com/sector-f/hexgrid/cmd/hexgrid/internal/optflags"
	"github.com/sector-f/hexgrid/generators/truchet"
	"github.com/sector-f/hexgrid/view"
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
	optflags.BindCanvas(flags, &opts.Canvas)
	optflags.BindOutline(flags, &opts.Canvas)
	optflags.BindPalette(flags, &opts.Palette, "Color of most curves and of the components.", "Color of the highlighted closed loops.")
	optflags.BindLattice(flags, &opts.Lattice)
	optflags.BindBackgroundGrid(flags, &opts.BackgroundGrid)

	flags.Float64Var(&opts.StraightProbability, "straight-probability", opts.StraightProbability, "Probability from 0 to 1 that a tile has a straight line through its center.")
	flags.Float64Var(&opts.OuterArcProbability, "outer-arc-probability", opts.OuterArcProbability, "Probability from 0 to 1 that an arc follows the tile's edge instead of curving around its center.")
	flags.Float64Var(&opts.EmptyTileProbability, "empty-tile-probability", opts.EmptyTileProbability, "Probability from 0 to 1 that a tile has no arcs.")
	flags.IntVar(&opts.MinLines, "min-lines", opts.MinLines, "Minimum number of parallel traces in a curve (1-3).")
	flags.IntVar(&opts.MaxLines, "max-lines", opts.MaxLines, "Maximum number of parallel traces in a curve (1-3).")
	flags.Float64Var(&opts.AccentLoopProbability, "accent-loop-probability", opts.AccentLoopProbability, "Probability from 0 to 1 that a closed loop uses the accent color.")
	flags.Float64Var(&opts.ViaProbability, "via-probability", opts.ViaProbability, "Probability from 0 to 1 that a position on a curve holds a small component.")
	flags.Float64Var(&opts.CenterProbability, "center-probability", opts.CenterProbability, "Probability from 0 to 1 that a free tile center holds a component.")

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
	v := optflags.BindView(cmd.Flags())
	cmd.RunE = func(cmd *cobra.Command, _ []string) error {
		opts, err := f.options()
		if err != nil {
			return err
		}
		viewOptions, err := v.Options()
		if err != nil {
			return err
		}
		scene, err := truchet.GenerateScene(cmd.Context(), opts.Generator)
		if err != nil {
			return err
		}
		svgText, err := view.Render(scene, viewOptions)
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
