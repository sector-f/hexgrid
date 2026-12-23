// Package serpentcmd implements the serpent subcommand of hexgrid, which
// generates a dragon made of traces and components and writes it to an SVG file.
package serpentcmd

import (
	"errors"
	"fmt"
	"os"

	"github.com/sector-f/hexgrid/cmd/hexgrid/internal/flagvalue"
	"github.com/sector-f/hexgrid/cmd/hexgrid/internal/optflags"
	"github.com/sector-f/hexgrid/generators/serpent"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

// serpentCLIOptions contains the settings of the serpent subcommand. Output
// belongs here rather than in serpent.Options because the generator returns SVG
// text and performs no file I/O.
type serpentCLIOptions struct {
	// Output is the path where the subcommand writes the generated SVG.
	Output string
	// Generator contains the settings used to generate the SVG contents.
	Generator serpent.Options
}

// serpentFlags holds the values of the serpent subcommand's flags.
type serpentFlags struct {
	// cli receives the flags that need no further parsing.
	cli serpentCLIOptions
	// seed is the raw value of --seed, which the options method parses.
	seed string
}

// bindSerpentFlags defines the serpent flags on flags and returns the struct
// that the flags write into.
func bindSerpentFlags(flags *pflag.FlagSet) *serpentFlags {
	f := &serpentFlags{cli: serpentCLIOptions{Output: "serpent.svg", Generator: serpent.DefaultOptions()}}
	opts := &f.cli.Generator

	flags.StringVarP(&f.cli.Output, "output", "o", f.cli.Output, "Output SVG filename.")
	optflags.BindCanvas(flags, &opts.Canvas)
	optflags.BindOutline(flags, &opts.Canvas)
	optflags.BindPalette(flags, &opts.Palette, "Color of the body and the legs.", "Color of the mane, the fins, the eye, and the pearl.")
	optflags.BindLattice(flags, &opts.Lattice)
	optflags.BindBackgroundGrid(flags, &opts.BackgroundGrid)
	optflags.BindFrame(flags, &opts.FrameOptions, "HEAD", "POSE", "LEGS", "CROSSINGS")

	flags.StringVar(&opts.Pose, "pose", opts.Pose, "Pose: 'wave', 'bends', 'loop', which crosses itself once, 'coiled', or 'auto', which stretches the dragon out on a wide canvas and coils it on others.")
	flags.StringVar(&opts.Head, "head", opts.Head, "Head: 'dragon', 'viper', which has no legs, 'wyrm', 'machine', 'skull', or 'auto', which lets the seed choose.")
	flags.StringVar(&opts.Skin, "skin", opts.Skin, "Pattern along the spine: 'rings', 'links', 'lights', or 'auto', which lets the seed choose.")
	flags.IntVar(&opts.Legs, "legs", opts.Legs, "Largest number of legs, from 0 to 8. There are fewer if they have no room.")
	flags.BoolVar(&opts.Pearl, "pearl", opts.Pearl, "Draw a glowing pearl in front of the head.")
	flags.Float64Var(&opts.CloudCover, "cloud-cover", opts.CloudCover, "How much of the space around the dragon the clouds fill, from 0 to 1. With 0, there are no clouds.")
	flags.StringVar(&opts.CloudStyle, "cloud-style", opts.CloudStyle, "Style of the clouds: 'contours', 'halftone', 'stripes', or 'auto', which lets the seed choose.")

	flags.StringVar(&f.seed, "seed", flagvalue.RandomSeedText, "Integer seed for reproducible output, or 'random' for a different dragon each run.")
	return f
}

// options returns the settings that the parsed flags describe. The caller must
// parse the flag set that bindSerpentFlags received before it calls options.
func (f *serpentFlags) options() (serpentCLIOptions, error) {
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

// NewCommand builds the serpent subcommand.
func NewCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "serpent",
		Short: "Generate an SVG of a dragon that flies through clouds",
		Long: "Generate a dragon whose body is a bundle of traces that runs between chips along its spine. It stretches out or coils over and under itself, and it chases a pearl through the clouds.\n\n" +
			"All dimension flags use inches.",
		Args: cobra.NoArgs,
	}
	f := bindSerpentFlags(cmd.Flags())
	cmd.RunE = func(cmd *cobra.Command, _ []string) error {
		opts, err := f.options()
		if err != nil {
			return err
		}
		svgText, err := serpent.GenerateContext(optflags.NoticeContext(cmd), opts.Generator)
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
