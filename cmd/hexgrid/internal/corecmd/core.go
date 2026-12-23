// Package corecmd implements the core subcommand of hexgrid, which
// generates a processor core with its wires and writes it to an SVG file.
package corecmd

import (
	"errors"
	"fmt"
	"os"

	"github.com/sector-f/hexgrid/cmd/hexgrid/internal/flagvalue"
	"github.com/sector-f/hexgrid/cmd/hexgrid/internal/optflags"
	"github.com/sector-f/hexgrid/generators/core"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

// coreCLIOptions contains the settings of the core subcommand. Output
// belongs here rather than in core.Options because the generator returns SVG
// text and performs no file I/O.
type coreCLIOptions struct {
	// Output is the path where the subcommand writes the generated SVG.
	Output string
	// Generator contains the settings used to generate the SVG contents.
	Generator core.Options
}

// coreFlags holds the values of the core subcommand's flags.
type coreFlags struct {
	// cli receives the flags that need no further parsing.
	cli coreCLIOptions
	// seed is the raw value of --seed, which the options method parses.
	seed string
}

// bindCoreFlags defines the core flags on flags and returns the struct
// that the flags write into.
func bindCoreFlags(flags *pflag.FlagSet) *coreFlags {
	f := &coreFlags{cli: coreCLIOptions{Output: "core.svg", Generator: core.DefaultOptions()}}
	opts := &f.cli.Generator

	flags.StringVarP(&f.cli.Output, "output", "o", f.cli.Output, "Output SVG filename.")
	optflags.BindCanvas(flags, &opts.Canvas)
	optflags.BindOutline(flags, &opts.Canvas)
	optflags.BindPalette(flags, &opts.Palette, "Color of the wires and the core.", "Color of the wires that carry a signal and of the brightest parts of the core.")
	optflags.BindLattice(flags, &opts.Lattice)
	optflags.BindBackgroundGrid(flags, &opts.BackgroundGrid)
	optflags.BindFrame(flags, &opts.FrameOptions, "SHAPE", "WIRES", "LIVE", "SYMMETRY")

	flags.StringVar(&opts.Layout, "layout", opts.Layout, "Layout: 'emblem', which stands in the middle of the canvas, 'page', whose wires cover the canvas, or 'auto', which lets the seed choose.")
	flags.StringVar(&opts.Shape, "shape", opts.Shape, "Shape of the core: 'hexagon', 'triangle', 'bar', 'diamond', 'row', 'triad', 'flower', 'split', or 'auto', which lets the seed choose.")
	flags.StringVar(&opts.Fill, "fill", opts.Fill, "Pattern inside the core: 'halftone', 'honeycomb', 'parts', 'rings', 'sectors', 'nested', 'meters', or 'auto', which lets the seed choose.")
	flags.StringVar(&opts.Rim, "rim", opts.Rim, "Rim around an emblem: 'none', 'line', 'dots', or 'auto', which lets the seed choose.")
	flags.IntVar(&opts.Symmetry, "symmetry", opts.Symmetry, "How often the wiring repeats around the core: 1, 2, 3, or 6, or 0 to let the seed choose. The shape can limit it.")
	flags.Float64Var(&opts.MinCoreSize, "min-core-size", opts.MinCoreSize, "Smallest size of the core, as a share of the emblem or of the shorter side of a page (at least 0.1).")
	flags.Float64Var(&opts.MaxCoreSize, "max-core-size", opts.MaxCoreSize, "Largest size of the core, as a share of the emblem or of the shorter side of a page (at most 0.8).")
	flags.IntVar(&opts.MinWireSpacing, "min-wire-spacing", opts.MinWireSpacing, "Smallest distance between neighboring pins of the core, in lattice steps (at least 2).")
	flags.IntVar(&opts.MaxWireSpacing, "max-wire-spacing", opts.MaxWireSpacing, "Largest distance between neighboring pins of the core, in lattice steps (at most 12).")
	flags.Float64Var(&opts.Tangle, "tangle", opts.Tangle, "How far the wires run around the core, from 0 to 1.")
	flags.Float64Var(&opts.AccentShare, "accent-share", opts.AccentShare, "Approximate share of the wires that have the accent color, from 0 to 1.")

	flags.StringVar(&f.seed, "seed", flagvalue.RandomSeedText, "Integer seed for reproducible output, or 'random' for a different core each run.")
	return f
}

// options returns the settings that the parsed flags describe. The caller must
// parse the flag set that bindCoreFlags received before it calls options.
func (f *coreFlags) options() (coreCLIOptions, error) {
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

// NewCommand builds the core subcommand.
func NewCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "core",
		Short: "Generate an SVG of a processor core and its wiring",
		Long: "Generate a processor core with a dense pattern inside it and a tangle of wires around it. The core is an emblem in the middle of the canvas, or its wires cover the whole canvas and run off the edges.\n\n" +
			"All dimension flags use inches.",
		Args: cobra.NoArgs,
	}
	f := bindCoreFlags(cmd.Flags())
	cmd.RunE = func(cmd *cobra.Command, _ []string) error {
		opts, err := f.options()
		if err != nil {
			return err
		}
		svgText, err := core.GenerateContext(optflags.NoticeContext(cmd), opts.Generator)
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
