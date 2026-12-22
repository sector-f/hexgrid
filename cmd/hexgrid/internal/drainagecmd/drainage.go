// Package drainagecmd implements the drainage subcommand of hexgrid, which
// generates a drainage network and writes it to an SVG file.
package drainagecmd

import (
	"errors"
	"fmt"
	"os"

	"github.com/sector-f/hexgrid/cmd/hexgrid/internal/flagvalue"
	"github.com/sector-f/hexgrid/cmd/hexgrid/internal/optflags"
	"github.com/sector-f/hexgrid/generators/drainage"
	"github.com/sector-f/hexgrid/view"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

// drainageCLIOptions contains the settings of the drainage subcommand. Output
// belongs here rather than in drainage.Options because the generator returns
// SVG text and performs no file I/O.
type drainageCLIOptions struct {
	// Output is the path where the subcommand writes the generated SVG.
	Output string
	// Generator contains the settings used to generate the SVG contents.
	Generator drainage.Options
}

// drainageFlags holds the values of the drainage subcommand's flags.
type drainageFlags struct {
	// cli receives the flags that need no further parsing.
	cli drainageCLIOptions
	// seed is the raw value of --seed, which the options method parses.
	seed string
}

// bindDrainageFlags defines the drainage flags on flags and returns the struct
// that the flags write into.
func bindDrainageFlags(flags *pflag.FlagSet) *drainageFlags {
	f := &drainageFlags{cli: drainageCLIOptions{Output: "drainage.svg", Generator: drainage.DefaultOptions()}}
	opts := &f.cli.Generator

	flags.StringVarP(&f.cli.Output, "output", "o", f.cli.Output, "Output SVG filename.")
	optflags.BindCanvas(flags, &opts.Canvas)
	optflags.BindOutline(flags, &opts.Canvas)
	optflags.BindPalette(flags, &opts.Palette, "Color of most channels and of their components.", "Color of the main stems.")
	optflags.BindLattice(flags, &opts.Lattice)
	optflags.BindBackgroundGrid(flags, &opts.BackgroundGrid)

	flags.IntVar(&opts.OutletCount, "outlet-count", opts.OutletCount, "Number of outlets on the canvas edge (1-12).")
	flags.StringVar(&opts.OutletEdge, "outlet-edge", opts.OutletEdge, "Canvas edge that holds the outlets: 'any', 'top', 'bottom', 'left', or 'right'.")
	flags.IntVar(&opts.ChannelStep, "channel-step", opts.ChannelStep, "Number of lattice steps between two places where a channel can turn or branch (1-4).")
	flags.IntVar(&opts.ChannelThreshold, "channel-threshold", opts.ChannelThreshold, "Number of drainage cells that must drain through a cell before it holds a channel (1-1000).")
	flags.Float64Var(&opts.Roughness, "roughness", opts.Roughness, "Weight of the random noise in the terrain, from 0 to 1. Rough terrain makes the channels wind more.")
	flags.IntVar(&opts.MaxLines, "max-lines", opts.MaxLines, "Number of parallel traces in the channels of the highest stream order (1-3).")
	flags.IntVar(&opts.AccentRivers, "accent-rivers", opts.AccentRivers, "Number of basins, largest first, whose main stem uses the accent color (0-12).")

	flags.StringVar(&f.seed, "seed", flagvalue.RandomSeedText, "Integer seed for reproducible output, or 'random' for a different network each run.")
	return f
}

// options returns the settings that the parsed flags describe. The caller must
// parse the flag set that bindDrainageFlags received before it calls options.
func (f *drainageFlags) options() (drainageCLIOptions, error) {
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

// NewCommand builds the drainage subcommand.
func NewCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "drainage",
		Short: "Generate an SVG that resembles a drainage network",
		Long: "Generate a randomized drainage network. The generator builds a random terrain, lets every part of the canvas drain to a few outlets on the canvas edge, and draws the channels that collect the most flow. Each channel's number of parallel traces follows its Strahler stream order, and the main stem of each large basin uses the accent color.\n\n" +
			"All dimension flags use inches.",
		Args: cobra.NoArgs,
	}
	f := bindDrainageFlags(cmd.Flags())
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
		scene, err := drainage.GenerateScene(cmd.Context(), opts.Generator)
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
