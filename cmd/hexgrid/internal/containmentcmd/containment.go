// Package containmentcmd implements the containment subcommand of hexgrid, which
// generates parallel lines with containments and writes them to an SVG file.
package containmentcmd

import (
	"github.com/sector-f/hexgrid/cmd/hexgrid/internal/flagvalue"
	"github.com/sector-f/hexgrid/cmd/hexgrid/internal/optflags"
	"github.com/sector-f/hexgrid/cmd/hexgrid/internal/sceneoutput"
	"github.com/sector-f/hexgrid/generators/containment"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

// containmentCLIOptions contains the settings of the containment subcommand. Files
// belongs here rather than in containment.Options because the generator returns SVG
// text and performs no file I/O.
type containmentCLIOptions struct {
	// Files holds the paths of the files that the subcommand writes.
	sceneoutput.Files
	// Generator contains the settings used to generate the SVG contents.
	Generator containment.Options
}

// containmentFlags holds the values of the containment subcommand's flags.
type containmentFlags struct {
	// cli receives the flags that need no further parsing.
	cli containmentCLIOptions
	// seed is the raw value of --seed, which the options method parses.
	seed string
}

// bindContainmentFlags defines the containment flags on flags and returns the struct
// that the flags write into.
func bindContainmentFlags(flags *pflag.FlagSet) *containmentFlags {
	f := &containmentFlags{cli: containmentCLIOptions{Files: sceneoutput.Files{Output: "containment.svg"}, Generator: containment.DefaultOptions()}}
	opts := &f.cli.Generator

	f.cli.Bind(flags)
	optflags.BindCanvas(flags, &opts.Canvas)
	optflags.BindOutline(flags, &opts.Canvas)
	optflags.BindPalette(flags, &opts.Palette, "Color of the machine.", "Color of the specimen, and of the parts of the machine that it has taken over.")
	flags.StringVar(&opts.SecondColor, "second-color", opts.SecondColor, "Color of the magnets, their cables, and some of the emitters. The base glow also applies to it.")
	optflags.BindLattice(flags, &opts.Lattice)
	optflags.BindBackgroundGrid(flags, &opts.BackgroundGrid)
	optflags.BindFrame(flags, &opts.FrameOptions, "SPECIMEN", "EMITTERS", "MAGNETS", "DAMAGED SECTIONS")

	flags.StringVar(&opts.Specimen, "specimen", opts.Specimen, "What the machine holds: 'mirrored', a body with limbs whose sides are mirror images, 'three-way' or 'six-way', a body that looks the same from so many directions, 'crystal', shells without limbs, or 'auto', which lets the seed choose.")
	flags.Float64Var(&opts.Size, "size", opts.Size, "About how much of the shorter side of the canvas the opening in the middle spans, from 0.2 to 0.9.")
	flags.StringVar(&opts.Magnets, "magnets", opts.Magnets, "Places of the six largest hexagons: 'sides', 'corners', 'none', or 'auto', which lets the seed choose.")
	flags.BoolVar(&opts.Cables, "cables", opts.Cables, "Draw thick cables from the magnets to the edge of the canvas.")
	flags.IntVar(&opts.Damaged, "damaged", opts.Damaged, "Number of damaged sections, from 0 to 6, or -1 to let the seed choose none or one.")
	flags.IntVar(&opts.MinLineSpacing, "min-line-spacing", opts.MinLineSpacing, "Smallest distance between neighboring lines, in lines of the lattice (at least 2).")
	flags.IntVar(&opts.MaxLineSpacing, "max-line-spacing", opts.MaxLineSpacing, "Largest distance between neighboring lines, in lines of the lattice (at most 8). The seed chooses one distance for each kind of section.")

	flags.Float64Var(&opts.Light.Lines, "line-light", opts.Light.Lines, "Brightness of the lines of the machine and of the faint hexagons around the middle in --light-output, from 0 to 1.")
	flags.Float64Var(&opts.Light.Tips, "tip-light", opts.Light.Tips, "Brightness of the dots at the inner ends of the lines in --light-output, from 0 to 1.")
	flags.Float64Var(&opts.Light.Emitters, "emitter-light", opts.Light.Emitters, "Brightness of the hexagons on the lines in --light-output, from 0 to 1.")
	flags.Float64Var(&opts.Light.Magnets, "magnet-light", opts.Light.Magnets, "Brightness of the magnets in --light-output, from 0 to 1.")
	flags.Float64Var(&opts.Light.Cables, "cable-light", opts.Light.Cables, "Brightness of the cables in --light-output, from 0 to 1.")
	flags.Float64Var(&opts.Light.Body, "body-light", opts.Light.Body, "Brightness of the body and the joints of the specimen in --light-output, from 0 to 1.")
	flags.Float64Var(&opts.Light.Limbs, "limb-light", opts.Light.Limbs, "Brightness of the limbs of the specimen and of the dots at their ends in --light-output, from 0 to 1.")
	flags.Float64Var(&opts.Light.Tiles, "tile-light", opts.Light.Tiles, "Brightness of the shield or holo tiles in --light-output, from 0 to 1.")

	flags.StringVar(&f.seed, "seed", flagvalue.RandomSeedText, "Integer seed for reproducible output, or 'random' for a different picture each run.")
	return f
}

// options returns the settings that the parsed flags describe. The caller must
// parse the flag set that bindContainmentFlags received before it calls options.
func (f *containmentFlags) options() (containmentCLIOptions, error) {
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

// NewCommand builds the containment subcommand.
func NewCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "containment",
		Short: "Generate an SVG of a machine that holds something in place",
		Long: "Generate a machine that surrounds something in the middle of the canvas from all six sides, without touching it. Rows of emitters and large magnets point at a specimen, which can be a symmetric creature or a crystal. Some machines have a damaged section.\n\n" +
			"All dimension flags use inches.",
		Args: cobra.NoArgs,
	}
	f := bindContainmentFlags(cmd.Flags())
	cmd.RunE = func(cmd *cobra.Command, _ []string) error {
		opts, err := f.options()
		if err != nil {
			return err
		}
		scene, err := containment.GenerateScene(optflags.NoticeContext(cmd), opts.Generator)
		if err != nil {
			return err
		}
		return opts.Write(scene, "containment")
	}
	return cmd
}
