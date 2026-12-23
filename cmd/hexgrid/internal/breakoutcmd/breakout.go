// Package breakoutcmd implements the breakout subcommand of hexgrid, which
// generates a routed circuit board and writes it to an SVG file.
package breakoutcmd

import (
	"errors"
	"fmt"
	"os"

	"github.com/sector-f/hexgrid/cmd/hexgrid/internal/flagvalue"
	"github.com/sector-f/hexgrid/cmd/hexgrid/internal/optflags"
	"github.com/sector-f/hexgrid/generators/breakout"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

// breakoutCLIOptions contains the settings of the breakout subcommand. Output
// belongs here rather than in breakout.Options because the generator returns SVG
// text and performs no file I/O.
type breakoutCLIOptions struct {
	// Output is the path where the subcommand writes the generated SVG.
	Output string
	// Generator contains the settings used to generate the SVG contents.
	Generator breakout.Options
}

// breakoutFlags holds the values of the breakout subcommand's flags.
type breakoutFlags struct {
	// cli receives the flags that need no further parsing.
	cli breakoutCLIOptions
	// seed is the raw value of --seed, which the options method parses.
	seed string
}

// bindBreakoutFlags defines the breakout flags on flags and returns the struct
// that the flags write into.
func bindBreakoutFlags(flags *pflag.FlagSet) *breakoutFlags {
	f := &breakoutFlags{cli: breakoutCLIOptions{Output: "breakout.svg", Generator: breakout.DefaultOptions()}}
	opts := &f.cli.Generator

	flags.StringVarP(&f.cli.Output, "output", "o", f.cli.Output, "Output SVG filename.")
	optflags.BindCanvas(flags, &opts.Canvas)
	optflags.BindOutline(flags, &opts.Canvas)
	optflags.BindPalette(flags, &opts.Palette, "Color of the board.", "Color of the branches that carry a signal.")
	optflags.BindLattice(flags, &opts.Lattice)
	optflags.BindBackgroundGrid(flags, &opts.BackgroundGrid)
	optflags.BindFrame(flags, &opts.FrameOptions, "CHIPS", "PADS", "PINS", "JUNCTIONS")

	flags.IntVar(&opts.MinChips, "min-chips", opts.MinChips, "Minimum number of chips. The board has fewer if there is no room.")
	flags.IntVar(&opts.MaxChips, "max-chips", opts.MaxChips, "Maximum number of chips (at most 100).")
	flags.IntVar(&opts.MinChipSize, "min-chip-size", opts.MinChipSize, "Smallest distance from the center of a chip to its sides, in lattice steps (at least 2).")
	flags.IntVar(&opts.MaxChipSize, "max-chip-size", opts.MaxChipSize, "Largest distance from the center of a chip to its sides, in lattice steps (at most 12).")
	flags.IntVar(&opts.ConnectorCount, "connector-count", opts.ConnectorCount, "Number of connectors that the generator tries to place along the edges of the board (0-50).")
	flags.IntVar(&opts.MinPadSpacing, "min-pad-spacing", opts.MinPadSpacing, "Smallest distance between neighboring pads, in lattice steps (at least 3).")
	flags.IntVar(&opts.MaxPadSpacing, "max-pad-spacing", opts.MaxPadSpacing, "Largest distance between neighboring pads, in lattice steps (at most 12).")
	flags.Float64Var(&opts.PartShare, "part-share", opts.PartShare, "Share of the pads that are larger parts, from 0 to 1.")
	flags.Float64Var(&opts.Wander, "wander", opts.Wander, "How much the traces wander on their way, from 0 to 1.")
	flags.IntVar(&opts.MaxTraceLines, "max-trace-lines", opts.MaxTraceLines, "Largest number of parallel traces in a bundle (1-5).")
	flags.Float64Var(&opts.AccentShare, "accent-share", opts.AccentShare, "Approximate share of the pads that connect to an accent-colored branch, from 0 to 1.")

	flags.StringVar(&f.seed, "seed", flagvalue.RandomSeedText, "Integer seed for reproducible output, or 'random' for a different board each run.")
	return f
}

// options returns the settings that the parsed flags describe. The caller must
// parse the flag set that bindBreakoutFlags received before it calls options.
func (f *breakoutFlags) options() (breakoutCLIOptions, error) {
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

// NewCommand builds the breakout subcommand.
func NewCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "breakout",
		Short: "Generate an SVG of a routed circuit board",
		Long: "Generate a randomized circuit board on which a few large chips connect to hundreds of pads. Bundles of traces leave the sides of the chips and branch again and again, until a single trace reaches each pad.\n\n" +
			"All dimension flags use inches.",
		Args: cobra.NoArgs,
	}
	f := bindBreakoutFlags(cmd.Flags())
	cmd.RunE = func(cmd *cobra.Command, _ []string) error {
		opts, err := f.options()
		if err != nil {
			return err
		}
		svgText, err := breakout.GenerateContext(optflags.NoticeContext(cmd), opts.Generator)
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
