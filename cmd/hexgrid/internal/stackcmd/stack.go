// Package stackcmd implements the stack subcommand of hexgrid, which
// generates an exploded view of a machine and writes it to an SVG file.
package stackcmd

import (
	"errors"
	"fmt"
	"os"

	"github.com/sector-f/hexgrid/cmd/hexgrid/internal/flagvalue"
	"github.com/sector-f/hexgrid/cmd/hexgrid/internal/optflags"
	"github.com/sector-f/hexgrid/generators/stack"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

// stackCLIOptions contains the settings of the stack subcommand. Output
// belongs here rather than in stack.Options because the generator returns SVG
// text and performs no file I/O.
type stackCLIOptions struct {
	// Output is the path where the subcommand writes the generated SVG.
	Output string
	// Generator contains the settings used to generate the SVG contents.
	Generator stack.Options
}

// stackFlags holds the values of the stack subcommand's flags.
type stackFlags struct {
	// cli receives the flags that need no further parsing.
	cli stackCLIOptions
	// seed is the raw value of --seed, which the options method parses.
	seed string
}

// bindStackFlags defines the stack flags on flags and returns the struct
// that the flags write into.
func bindStackFlags(flags *pflag.FlagSet) *stackFlags {
	f := &stackFlags{cli: stackCLIOptions{Output: "stack.svg", Generator: stack.DefaultOptions()}}
	opts := &f.cli.Generator

	flags.StringVarP(&f.cli.Output, "output", "o", f.cli.Output, "Output SVG filename.")
	optflags.BindFixedCanvas(flags, &opts.Canvas)
	optflags.BindOutline(flags, &opts.Canvas)
	optflags.BindPalette(flags, &opts.Palette, "Color of the layers.", "Color of the vertical links, the processors, and the hottest parts.")
	optflags.BindLattice(flags, &opts.Lattice)
	optflags.BindBackgroundGrid(flags, &opts.BackgroundGrid)
	optflags.BindFrame(flags, &opts.FrameOptions, "STRUCTURE", "LAYERS", "BLOCKS", "LINKS")

	flags.StringVar(&opts.Structure, "structure", opts.Structure, "Arrangement of the layers: 'tower', 'tiles', 'stairs', 'pyramid', 'pair', 'slabs', or 'auto', which lets the seed choose.")
	flags.IntVar(&opts.LayerCount, "layer-count", opts.LayerCount, "Number of layers (2-12). The stack has fewer if they do not fit on the canvas.")
	flags.IntVar(&opts.LinkCount, "link-count", opts.LinkCount, "Number of vertical links that the generator tries to draw from each layer, or from each tile of a layer, to the one above (0-100).")
	flags.IntVar(&opts.ProcessorWeight, "processor-weight", opts.ProcessorWeight, "How often a layer shows a processor that traces fan out from, relative to the other kinds of layers.")
	flags.IntVar(&opts.MemoryWeight, "memory-weight", opts.MemoryWeight, "How often a layer shows rows of memory modules, relative to the other kinds of layers.")
	flags.IntVar(&opts.BlockWeight, "block-weight", opts.BlockWeight, "How often a layer shows blocks of many sizes, relative to the other kinds of layers.")
	flags.IntVar(&opts.HeatWeight, "heat-weight", opts.HeatWeight, "How often a layer shows a halftone with hot spots, relative to the other kinds of layers.")
	flags.IntVar(&opts.RibbonWeight, "ribbon-weight", opts.RibbonWeight, "How often a layer shows ribbons of parallel traces, relative to the other kinds of layers.")
	flags.IntVar(&opts.MeshWeight, "mesh-weight", opts.MeshWeight, "How often a layer shows a grid of connected components, relative to the other kinds of layers.")
	flags.IntVar(&opts.RoutingWeight, "routing-weight", opts.RoutingWeight, "How often a layer shows winding traces, relative to the other kinds of layers.")

	flags.StringVar(&f.seed, "seed", flagvalue.RandomSeedText, "Integer seed for reproducible output, or 'random' for a different stack each run.")
	return f
}

// options returns the settings that the parsed flags describe. The caller must
// parse the flag set that bindStackFlags received before it calls options.
func (f *stackFlags) options() (stackCLIOptions, error) {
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

// NewCommand builds the stack subcommand.
func NewCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "stack",
		Short: "Generate an SVG of an exploded view of a machine",
		Long: "Generate a randomized exploded view of a machine: circuit layers that float above each other in isometric perspective, with processors, memory, and other parts on them and vertical links between them.\n\n" +
			"All dimension flags use inches.",
		Args: cobra.NoArgs,
	}
	f := bindStackFlags(cmd.Flags())
	cmd.RunE = func(cmd *cobra.Command, _ []string) error {
		opts, err := f.options()
		if err != nil {
			return err
		}
		svgText, err := stack.GenerateContext(optflags.NoticeContext(cmd), opts.Generator)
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
