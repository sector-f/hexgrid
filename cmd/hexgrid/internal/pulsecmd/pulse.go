// Package pulsecmd implements the pulse subcommand of hexgrid, which generates
// interfering hexagonal wavefronts and writes them to an SVG file.
package pulsecmd

import (
	"errors"
	"fmt"
	"os"

	"github.com/sector-f/hexgrid/cmd/hexgrid/internal/flagvalue"
	"github.com/sector-f/hexgrid/cmd/hexgrid/internal/optflags"
	"github.com/sector-f/hexgrid/generators/pulse"
	"github.com/sector-f/hexgrid/view"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

// pulseCLIOptions contains the settings of the pulse subcommand. Output belongs
// here rather than in pulse.Options because the generator returns SVG text and
// performs no file I/O.
type pulseCLIOptions struct {
	// Output is the path where the subcommand writes the generated SVG.
	Output string
	// Generator contains the settings used to generate the SVG contents.
	Generator pulse.Options
}

// pulseFlags holds the values of the pulse subcommand's flags.
type pulseFlags struct {
	// cli receives the flags that need no further parsing.
	cli pulseCLIOptions
	// seed is the raw value of --seed, which the options method parses.
	seed string
}

// bindPulseFlags defines the pulse flags on flags and returns the struct that
// the flags write into.
func bindPulseFlags(flags *pflag.FlagSet) *pulseFlags {
	f := &pulseFlags{cli: pulseCLIOptions{Output: "pulse.svg", Generator: pulse.DefaultOptions()}}
	opts := &f.cli.Generator

	flags.StringVarP(&f.cli.Output, "output", "o", f.cli.Output, "Output SVG filename.")
	optflags.BindCanvas(flags, &opts.Canvas)
	optflags.BindOutline(flags, &opts.Canvas)
	optflags.BindPalette(flags, &opts.Palette, "Color of the base emitters and their rings.", "Color of the accent emitter and its rings.")
	optflags.BindLattice(flags, &opts.Lattice)
	optflags.BindBackgroundGrid(flags, &opts.BackgroundGrid)

	flags.IntVar(&opts.Emitters, "emitters", opts.Emitters, "Number of base emitters (0-12); the generator always adds one accent emitter.")
	flags.IntVar(&opts.RingSpacing, "ring-spacing", opts.RingSpacing, "Number of lattice steps between neighboring rings of one emitter (2-6).")
	flags.IntVar(&opts.MinRings, "min-rings", opts.MinRings, "Minimum number of rings of each base emitter (1-40).")
	flags.IntVar(&opts.MaxRings, "max-rings", opts.MaxRings, "Maximum number of rings of each base emitter (1-40).")
	flags.IntVar(&opts.AccentRings, "accent-rings", opts.AccentRings, "Number of rings of the accent emitter (1-40).")
	flags.IntVar(&opts.BaseLines, "base-lines", opts.BaseLines, "Number of parallel traces in each ring of a base emitter (1-3).")
	flags.IntVar(&opts.AccentLines, "accent-lines", opts.AccentLines, "Number of parallel traces in each ring of the accent emitter (1-3).")
	flags.IntVar(&opts.GapMargin, "gap-margin", opts.GapMargin, "Number of extra cells (0-3) that a broken ring gives up on each side of the cells where it loses to a stronger ring.")
	flags.BoolVar(&opts.Align, "align", opts.Align, "Place the emitters so that the sides of all rings lie on shared lattice lines.")

	flags.Float64Var(&opts.JunctionScale, "junction-scale", opts.JunctionScale, "Radius of the filled junctions where rings meet in phase, as a fraction of the pitch.")

	flags.StringVar(&f.seed, "seed", flagvalue.RandomSeedText, "Integer seed for reproducible output, or 'random' for a different image each run.")
	return f
}

// options returns the settings that the parsed flags describe. The caller must
// parse the flag set that bindPulseFlags received before it calls options.
func (f *pulseFlags) options() (pulseCLIOptions, error) {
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

// NewCommand builds the pulse subcommand.
func NewCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "pulse",
		Short: "Generate an SVG of interfering wavefronts",
		Long: "Generate interfering hexagonal wavefronts. Several emitters send out concentric hexagonal rings. Where two rings meet in phase, the generator joins them at a junction component and merges them into one bundle wherever they run along the same cells. Where two rings meet out of phase, the generator breaks the weaker ring and leaves terminal pads at the gap.\n\n" +
			"All dimension flags use inches.",
		Args: cobra.NoArgs,
	}
	f := bindPulseFlags(cmd.Flags())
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
		scene, err := pulse.GenerateScene(cmd.Context(), opts.Generator)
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
