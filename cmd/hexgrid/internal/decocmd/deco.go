// Package decocmd implements the deco subcommand of hexgrid, which
// generates walls of panels and displays and writes them to an SVG file.
package decocmd

import (
	"github.com/sector-f/hexgrid/cmd/hexgrid/internal/flagvalue"
	"github.com/sector-f/hexgrid/cmd/hexgrid/internal/optflags"
	"github.com/sector-f/hexgrid/cmd/hexgrid/internal/sceneoutput"
	"github.com/sector-f/hexgrid/generators/deco"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

// decoCLIOptions contains the settings of the deco subcommand. Files
// belongs here rather than in deco.Options because the generator returns SVG
// text and performs no file I/O.
type decoCLIOptions struct {
	// Files holds the paths of the files that the subcommand writes.
	sceneoutput.Files
	// Generator contains the settings used to generate the SVG contents.
	Generator deco.Options
}

// decoFlags holds the values of the deco subcommand's flags.
type decoFlags struct {
	// cli receives the flags that need no further parsing.
	cli decoCLIOptions
	// seed is the raw value of --seed, which the options method parses.
	seed string
}

// bindDecoFlags defines the deco flags on flags and returns the struct
// that the flags write into.
func bindDecoFlags(flags *pflag.FlagSet) *decoFlags {
	f := &decoFlags{cli: decoCLIOptions{Files: sceneoutput.Files{Output: "deco.svg"}, Generator: deco.DefaultOptions()}}
	opts := &f.cli.Generator

	f.cli.Bind(flags)
	optflags.BindCanvas(flags, &opts.Canvas)
	optflags.BindOutline(flags, &opts.Canvas)
	optflags.BindPalette(flags, &opts.Palette, "Color of the metal.", "First color of the displays.")
	optflags.BindLattice(flags, &opts.Lattice)
	optflags.BindBackgroundGrid(flags, &opts.BackgroundGrid)
	optflags.BindFrame(flags, &opts.FrameOptions, "IMAGE", "PANELS", "DISPLAYS", "IMAGE PARTS")

	flags.StringVar(&opts.SecondColor, "second-color", opts.SecondColor, "Second color of the displays.")
	flags.StringVar(&opts.ThirdColor, "third-color", opts.ThirdColor, "Third color of the displays.")
	flags.StringVar(&opts.FourthColor, "fourth-color", opts.FourthColor, "Fourth color of the displays.")
	flags.StringVar(&opts.Image, "image", opts.Image, "What the lit panels show together: 'signal', 'processor', 'none', or 'auto', which lets the seed choose.")
	flags.StringVar(&opts.Position, "position", opts.Position, "Place of the middle of the image: 'center', 'top', 'bottom', 'left', 'right', 'top-left', 'top-right', 'bottom-left', 'bottom-right', or 'auto', which lets the seed choose a place near the center.")
	flags.Float64Var(&opts.Lit, "lit", opts.Lit, "About how many of the panels are lit, from 0 to 1. The panels in the middle of an image are always lit.")
	flags.Float64Var(&opts.ImageShare, "image-share", opts.ImageShare, "About how many of the lit panels far from the middle of the image show a part of it, from 0 to 1.")
	flags.Float64Var(&opts.Metal, "metal", opts.Metal, "How strongly the metal stands out from the background, from 0 to 1.")
	flags.StringVar(&opts.MetalPattern, "metal-pattern", opts.MetalPattern, "Which panels have the same art deco design: 'random', 'uniform', 'rows', 'columns', 'chevrons', 'rings' around the middle of the image, or 'auto', which lets the seed choose.")

	flags.Float64Var(&opts.Light.Metal, "metal-light", opts.Light.Metal, "Brightness of the metal in --light-output, from 0 to 1.")
	flags.Float64Var(&opts.Light.Displays, "display-light", opts.Light.Displays, "Brightness of the displays in --light-output, from 0 to 1.")
	flags.Float64Var(&opts.Light.Tiles, "tile-light", opts.Light.Tiles, "Brightness of the shield or holo tiles in --light-output, from 0 to 1.")

	flags.StringVar(&f.seed, "seed", flagvalue.RandomSeedText, "Integer seed for reproducible output, or 'random' for a different picture each run.")
	return f
}

// options returns the settings that the parsed flags describe. The caller must
// parse the flag set that bindDecoFlags received before it calls options.
func (f *decoFlags) options() (decoCLIOptions, error) {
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

// NewCommand builds the deco subcommand.
func NewCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "deco",
		Short: "Generate an SVG of a wall of art deco panels and displays",
		Long: "Generate a wall of overlapping panels. Most of them have art deco designs. The others are lit displays, which can show one large image together.\n\n" +
			"All dimension flags use inches.",
		Args: cobra.NoArgs,
	}
	f := bindDecoFlags(cmd.Flags())
	cmd.RunE = func(cmd *cobra.Command, _ []string) error {
		opts, err := f.options()
		if err != nil {
			return err
		}
		scene, err := deco.GenerateScene(optflags.NoticeContext(cmd), opts.Generator)
		if err != nil {
			return err
		}
		return opts.Write(scene, "deco")
	}
	return cmd
}
