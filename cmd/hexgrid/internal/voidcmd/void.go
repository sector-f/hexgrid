// Package voidcmd implements the void subcommand of hexgrid, which
// generates circuit boards around an empty area and writes them to an SVG file.
package voidcmd

import (
	"github.com/sector-f/hexgrid/cmd/hexgrid/internal/flagvalue"
	"github.com/sector-f/hexgrid/cmd/hexgrid/internal/optflags"
	"github.com/sector-f/hexgrid/cmd/hexgrid/internal/sceneoutput"
	"github.com/sector-f/hexgrid/generators/void"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

// voidCLIOptions contains the settings of the void subcommand. Files
// belongs here rather than in void.Options because the generator returns SVG
// text and performs no file I/O.
type voidCLIOptions struct {
	// Files holds the paths of the files that the subcommand writes.
	sceneoutput.Files
	// Generator contains the settings used to generate the SVG contents.
	Generator void.Options
}

// voidFlags holds the values of the void subcommand's flags.
type voidFlags struct {
	// cli receives the flags that need no further parsing.
	cli voidCLIOptions
	// seed is the raw value of --seed, which the options method parses.
	seed string
}

// bindVoidFlags defines the void flags on flags and returns the struct
// that the flags write into.
func bindVoidFlags(flags *pflag.FlagSet) *voidFlags {
	f := &voidFlags{cli: voidCLIOptions{Files: sceneoutput.Files{Output: "void.svg"}, Generator: void.DefaultOptions()}}
	opts := &f.cli.Generator

	f.cli.Bind(flags)
	optflags.BindCanvas(flags, &opts.Canvas)
	optflags.BindOutline(flags, &opts.Canvas)
	optflags.BindPalette(flags, &opts.Palette, "Color of the traces.", "Color of the thing in the void, and of the traces close to it.")
	optflags.BindLattice(flags, &opts.Lattice)
	optflags.BindBackgroundGrid(flags, &opts.BackgroundGrid)
	optflags.BindFrame(flags, &opts.FrameOptions, "CONTENTS", "BUNDLES", "PADS", "BREACHES")

	flags.StringVar(&opts.Kind, "kind", opts.Kind, "What is in the void: 'eclipse', 'rift', 'nothing', or 'auto', which lets the seed choose. With 'full', there is no void.")
	flags.StringVar(&opts.Shape, "shape", opts.Shape, "Shape of the void with --kind nothing: 'rectangle', 'square', 'circle', 'hexagon', 'triangle', or 'auto', which lets the seed choose.")
	flags.StringVar(&opts.Ending, "ending", opts.Ending, "How the traces end with --kind nothing: 'stop', at pads around the void, or 'cut', at its edge, as if someone had erased the rest.")
	flags.StringVar(&opts.From, "from", opts.From, "Where the traces come from: 'edges' for all edges, 'void' for the void itself, one edge ('top', 'bottom', 'left', or 'right'), or one corner ('top-left', 'top-right', 'bottom-left', or 'bottom-right'). From one edge or corner, they run across the canvas, and the void breaks the ones in its way.")
	flags.BoolVar(&opts.Sides, "sides", opts.Sides, "Add traces from the edges beside --from. They have no power if --drain is not 0 and is measured from the edge. This flag has no effect with --from edges or --from void.")
	flags.Float64Var(&opts.Fill, "fill", opts.Fill, "How full the board is with --from void, from 0, for only the traces that start at the void, to 1, for a full board.")
	flags.IntVar(&opts.Breaches, "breaches", opts.Breaches, "Number of bundles that have reached the eclipse, from 0 to 6. This flag has no effect with --from void.")
	flags.StringVar(&opts.Position, "position", opts.Position, "Place of the void: 'center', 'left', 'right', 'top', 'bottom', or 'auto', which lets the seed choose.")
	flags.Float64Var(&opts.Size, "size", opts.Size, "About how much of the shorter side of the canvas the void spans, greater than 0 and at most 1. It sets the width of a rift.")
	flags.IntVar(&opts.Moat, "moat", opts.Moat, "Distance between the traces and the thing in the void, in steps, or 0 for one that suits the kind. With --kind nothing, it has an effect only with --from edges and --ending stop. With --from void, it has no effect.")
	flags.Float64Var(&opts.Spill, "spill", opts.Spill, "How far the accent color reaches into the traces, in steps.")
	flags.Float64Var(&opts.Drain, "drain", opts.Drain, "About how far from the void, or from the edge with --drain-from edge, the traces lose their power, in steps, or 0 if they keep it.")
	flags.StringVar(&opts.DrainFrom, "drain-from", opts.DrainFrom, "Where --drain is measured from: 'void', or 'edge' for the edge or the corner where the traces come from. With 'void', --spill has no effect if --drain is not 0. With --from void, the distance is always measured from the void, and --spill keeps its effect.")
	flags.StringVar(&opts.DeadColor, "dead-color", opts.DeadColor, "Color of the traces without power, which are faint. By default, they have the base color.")
	flags.IntVar(&opts.PadSpacing, "pad-spacing", opts.PadSpacing, "Smallest distance between two pads, at least 2 steps.")
	flags.IntVar(&opts.MaxBundle, "max-bundle", opts.MaxBundle, "Largest number of traces that run side by side.")
	flags.Float64Var(&opts.Wander, "wander", opts.Wander, "How much the traces wander from the straightest way, 0 or greater.")

	flags.Float64Var(&opts.Light.Traces, "trace-light", opts.Light.Traces, "Brightness of the traces in --light-output, from 0 to 1.")
	flags.Float64Var(&opts.Light.Pads, "pad-light", opts.Light.Pads, "Brightness of the pads in --light-output, from 0 to 1.")
	flags.Float64Var(&opts.Light.Object, "object-light", opts.Light.Object, "Brightness of the eclipse or the rift in --light-output, from 0 to 1.")
	flags.Float64Var(&opts.Light.Tiles, "tile-light", opts.Light.Tiles, "Brightness of the shield or holo tiles in --light-output, from 0 to 1.")

	flags.StringVar(&f.seed, "seed", flagvalue.RandomSeedText, "Integer seed for reproducible output, or 'random' for a different picture each run.")
	return f
}

// options returns the settings that the parsed flags describe. The caller must
// parse the flag set that bindVoidFlags received before it calls options.
func (f *voidFlags) options() (voidCLIOptions, error) {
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

// NewCommand builds the void subcommand.
func NewCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "void",
		Short: "Generate an SVG of a circuit board around an empty area",
		Long: "Generate a circuit board whose traces come in from the edges of the canvas and stop around an empty area, or start there. In that area is an eclipse, a rift, or nothing at all.\n\n" +
			"All dimension flags use inches. One step is the length of --pitch.",
		Args: cobra.NoArgs,
	}
	f := bindVoidFlags(cmd.Flags())
	cmd.RunE = func(cmd *cobra.Command, _ []string) error {
		opts, err := f.options()
		if err != nil {
			return err
		}
		scene, err := void.GenerateScene(optflags.NoticeContext(cmd), opts.Generator)
		if err != nil {
			return err
		}
		return opts.Write(scene, "void")
	}
	return cmd
}
