// Package rupturecmd implements the rupture subcommand of hexgrid, which
// generates parallel lines with ruptures and writes them to an SVG file.
package rupturecmd

import (
	"github.com/sector-f/hexgrid/cmd/hexgrid/internal/flagvalue"
	"github.com/sector-f/hexgrid/cmd/hexgrid/internal/optflags"
	"github.com/sector-f/hexgrid/cmd/hexgrid/internal/sceneoutput"
	"github.com/sector-f/hexgrid/generators/rupture"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

// ruptureCLIOptions contains the settings of the rupture subcommand. Files
// belongs here rather than in rupture.Options because the generator returns SVG
// text and performs no file I/O.
type ruptureCLIOptions struct {
	// Files holds the paths of the files that the subcommand writes.
	sceneoutput.Files
	// Generator contains the settings used to generate the SVG contents.
	Generator rupture.Options
}

// ruptureFlags holds the values of the rupture subcommand's flags.
type ruptureFlags struct {
	// cli receives the flags that need no further parsing.
	cli ruptureCLIOptions
	// seed is the raw value of --seed, which the options method parses.
	seed string
}

// bindRuptureFlags defines the rupture flags on flags and returns the struct
// that the flags write into.
func bindRuptureFlags(flags *pflag.FlagSet) *ruptureFlags {
	f := &ruptureFlags{cli: ruptureCLIOptions{Files: sceneoutput.Files{Output: "rupture.svg"}, Generator: rupture.DefaultOptions()}}
	opts := &f.cli.Generator

	f.cli.Bind(flags)
	optflags.BindCanvas(flags, &opts.Canvas)
	optflags.BindOutline(flags, &opts.Canvas)
	optflags.BindPalette(flags, &opts.Palette, "Color of most of the lines.", "Color of everything hot: the lines near a rupture, their broken ends, the hexagons of a cluster, and the splinters.")
	flags.StringVar(&opts.SecondColor, "second-color", opts.SecondColor, "Color of the other lines. The base glow also applies to it.")
	optflags.BindLattice(flags, &opts.Lattice)
	optflags.BindBackgroundGrid(flags, &opts.BackgroundGrid)
	optflags.BindFrame(flags, &opts.FrameOptions, "KIND", "RUPTURES", "BROKEN LINES", "BENT LINES")

	flags.StringVar(&opts.Kind, "kind", opts.Kind, "Kind of ruptures: 'cluster', a group of bright hexagons, 'tear', an empty gap, or 'auto', which lets the seed choose.")
	flags.IntVar(&opts.Count, "count", opts.Count, "Number of ruptures that the generator tries to place, from 1 to 8, or 0 to let the seed choose.")
	flags.Float64Var(&opts.Size, "size", opts.Size, "About how much of the shorter side of the canvas a rupture spans, from 0.1 to 1. Several ruptures are smaller.")
	flags.IntVar(&opts.MinLineSpacing, "min-line-spacing", opts.MinLineSpacing, "Smallest distance between neighboring lines, in lines of the lattice (at least 2).")
	flags.IntVar(&opts.MaxLineSpacing, "max-line-spacing", opts.MaxLineSpacing, "Largest distance between neighboring lines, in lines of the lattice (at most 12). The seed chooses one distance for the whole picture.")
	flags.Float64Var(&opts.SecondShare, "second-share", opts.SecondShare, "Approximate share of the lines that have the second color, from 0 to 1.")
	flags.Float64Var(&opts.Splinters, "splinters", opts.Splinters, "How many small hexagons drift away from the ruptures, from 0 to 1.")

	flags.Float64Var(&opts.Light.Lines, "line-light", opts.Light.Lines, "Brightness of the calm lines in --light-output, from 0 to 1.")
	flags.Float64Var(&opts.Light.HotLines, "hot-line-light", opts.Light.HotLines, "Brightness of the parts of the lines near a rupture in --light-output, from 0 to 1.")
	flags.Float64Var(&opts.Light.Ends, "end-light", opts.Light.Ends, "Brightness of the dots at the broken ends in --light-output, from 0 to 1.")
	flags.Float64Var(&opts.Light.Bodies, "body-light", opts.Light.Bodies, "Brightness of the outlines of the hexagons of a cluster in --light-output, from 0 to 1.")
	flags.Float64Var(&opts.Light.Cores, "core-light", opts.Light.Cores, "Brightness of the insides of these hexagons in --light-output, from 0 to 1.")
	flags.Float64Var(&opts.Light.Splinters, "splinter-light", opts.Light.Splinters, "Brightness of the splinters in --light-output, from 0 to 1.")
	flags.Float64Var(&opts.Light.Tiles, "tile-light", opts.Light.Tiles, "Brightness of the shield or holo tiles in --light-output, from 0 to 1.")

	flags.StringVar(&f.seed, "seed", flagvalue.RandomSeedText, "Integer seed for reproducible output, or 'random' for a different picture each run.")
	return f
}

// options returns the settings that the parsed flags describe. The caller must
// parse the flag set that bindRuptureFlags received before it calls options.
func (f *ruptureFlags) options() (ruptureCLIOptions, error) {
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

// NewCommand builds the rupture subcommand.
func NewCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "rupture",
		Short: "Generate an SVG of parallel lines that something breaks through",
		Long: "Generate calm, parallel lines that cross the whole canvas, and one or more ruptures that break through them. The lines near a rupture bend around it and light up, and the lines in its way snap. A rupture is a cluster of bright hexagons or an empty tear.\n\n" +
			"All dimension flags use inches.",
		Args: cobra.NoArgs,
	}
	f := bindRuptureFlags(cmd.Flags())
	cmd.RunE = func(cmd *cobra.Command, _ []string) error {
		opts, err := f.options()
		if err != nil {
			return err
		}
		scene, err := rupture.GenerateScene(optflags.NoticeContext(cmd), opts.Generator)
		if err != nil {
			return err
		}
		return opts.Write(scene, "rupture")
	}
	return cmd
}
