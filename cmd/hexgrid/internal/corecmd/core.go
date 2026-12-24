// Package corecmd implements the core subcommand of hexgrid, which
// generates a processor core with its wires and writes it to an SVG file.
package corecmd

import (
	"github.com/sector-f/hexgrid/cmd/hexgrid/internal/flagvalue"
	"github.com/sector-f/hexgrid/cmd/hexgrid/internal/optflags"
	"github.com/sector-f/hexgrid/cmd/hexgrid/internal/sceneoutput"
	"github.com/sector-f/hexgrid/generators/core"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

// coreCLIOptions contains the settings of the core subcommand. Files
// belongs here rather than in core.Options because the generator returns SVG
// text and performs no file I/O.
type coreCLIOptions struct {
	// Files holds the paths of the files that the subcommand writes.
	sceneoutput.Files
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
	f := &coreFlags{cli: coreCLIOptions{Files: sceneoutput.Files{Output: "core.svg"}, Generator: core.DefaultOptions()}}
	opts := &f.cli.Generator

	f.cli.Bind(flags)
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

	flags.Float64Var(&opts.Light.Signals, "signal-light", opts.Light.Signals, "Brightness of the wires that carry a signal in --light-output, from 0 to 1.")
	flags.Float64Var(&opts.Light.Wires, "wire-light", opts.Light.Wires, "Brightness of the other wires in --light-output, from 0 to 1.")
	flags.Float64Var(&opts.Light.Pads, "pad-light", opts.Light.Pads, "Brightness of the pins and pads of the other wires in --light-output, from 0 to 1.")
	flags.Float64Var(&opts.Light.Hot, "hot-light", opts.Light.Hot, "Brightness of the parts of the core in the accent color in --light-output, from 0 to 1.")
	flags.Float64Var(&opts.Light.Warm, "warm-light", opts.Light.Warm, "Brightness of the parts of the core in the base color in --light-output, from 0 to 1.")
	flags.Float64Var(&opts.Light.Cold, "cold-light", opts.Light.Cold, "Brightness of the parts of the core in the darker shade in --light-output, from 0 to 1.")
	flags.Float64Var(&opts.Light.Edges, "edge-light", opts.Light.Edges, "Brightness of the line around the core and of the rim in --light-output, from 0 to 1.")
	flags.Float64Var(&opts.Light.Tiles, "tile-light", opts.Light.Tiles, "Brightness of the shield or holo tiles in --light-output, from 0 to 1.")

	flags.StringVar(&f.seed, "seed", flagvalue.RandomSeedText, "Integer seed for reproducible output, or 'random' for a different core each run.")
	return f
}

// options returns the settings that the parsed flags describe. The caller must
// parse the flag set that bindCoreFlags received before it calls options.
func (f *coreFlags) options() (coreCLIOptions, error) {
	opts := f.cli
	if err := opts.Files.Validate(); err != nil {
		return opts, err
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
		scene, err := core.GenerateScene(optflags.NoticeContext(cmd), opts.Generator)
		if err != nil {
			return err
		}
		return opts.Write(scene, "core")
	}
	return cmd
}
