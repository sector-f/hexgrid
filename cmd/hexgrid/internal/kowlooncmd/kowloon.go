// Package kowlooncmd implements the kowloon subcommand of hexgrid, which
// generates a crowded neighborhood at night and writes it to an SVG file.
package kowlooncmd

import (
	"fmt"
	"strings"

	"github.com/sector-f/hexgrid/cmd/hexgrid/internal/flagvalue"
	"github.com/sector-f/hexgrid/cmd/hexgrid/internal/optflags"
	"github.com/sector-f/hexgrid/cmd/hexgrid/internal/sceneoutput"
	"github.com/sector-f/hexgrid/generators/kowloon"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

// kowloonCLIOptions contains the settings of the kowloon subcommand. Files
// belongs here rather than in kowloon.Options because the generator returns SVG
// text and performs no file I/O.
type kowloonCLIOptions struct {
	// Files holds the paths of the files that the subcommand writes.
	sceneoutput.Files
	// Generator contains the settings used to generate the SVG contents.
	Generator kowloon.Options
}

// kowloonFlags holds the values of the kowloon subcommand's flags.
type kowloonFlags struct {
	// cli receives the flags that need no further parsing.
	cli kowloonCLIOptions
	// seed is the raw value of --seed, which the options method parses.
	seed string
}

// bindKowloonFlags defines the kowloon flags on flags and returns the struct
// that the flags write into.
func bindKowloonFlags(flags *pflag.FlagSet) *kowloonFlags {
	f := &kowloonFlags{cli: kowloonCLIOptions{Files: sceneoutput.Files{Output: "kowloon.svg"}, Generator: kowloon.DefaultOptions()}}
	opts := &f.cli.Generator

	f.cli.Bind(flags)
	optflags.BindFixedCanvas(flags, &opts.Canvas)
	optflags.BindOutline(flags, &opts.Canvas)
	optflags.BindPalette(flags, &opts.Palette, "Color of the buildings.", "First color of the signs. The accent glow also applies to the second, third, and lamp colors.")
	flags.StringVar(&opts.SecondColor, "second-color", opts.SecondColor, "Second color of the signs.")
	flags.StringVar(&opts.ThirdColor, "third-color", opts.ThirdColor, "Third color of the signs.")
	flags.StringVar(&opts.LampColor, "lamp-color", opts.LampColor, "Color of most windows and headlights, and of some signs.")
	optflags.BindLattice(flags, &opts.Lattice)
	optflags.BindBackgroundGrid(flags, &opts.BackgroundGrid)
	optflags.BindFrame(flags, &opts.FrameOptions, "PLACE", "SIGNS", "OPEN SHOPS", "LIT WINDOWS")

	flags.StringVar(&opts.Place, "place", opts.Place, fmt.Sprintf("Place that the picture shows: %s. With 'auto', the seed chooses one.", strings.Join(kowloon.Places(), ", ")))
	flags.IntVar(&opts.SignCount, "sign-count", opts.SignCount, "Number of hanging signs that the generator tries to put on the walls (0-200).")
	flags.Float64Var(&opts.Busyness, "busyness", opts.Busyness, "How much of the walls is busy and lit, from 0 to 1.")
	flags.StringVar(&opts.Reflections, "reflections", opts.Reflections, "Reflections of the signs on the ground: 'faint' or 'none'.")
	flags.StringSliceVar(&opts.Words, "words", opts.Words, fmt.Sprintf("Words that the signs spell in their invented alphabet, separated by commas. Each has 1 to %d letters from A to Z. By default, the signs use a built-in list.", kowloon.MaxWordLength))

	flags.Float64Var(&opts.Light.Signs, "sign-light", opts.Light.Signs, "Brightness of the signs in --light-output, from 0 to 1.")
	flags.Float64Var(&opts.Light.Windows, "window-light", opts.Light.Windows, "Brightness of the lit windows in --light-output, from 0 to 1.")
	flags.Float64Var(&opts.Light.Shops, "shop-light", opts.Light.Shops, "Brightness of the open shops and the doors in --light-output, from 0 to 1.")
	flags.Float64Var(&opts.Light.Lamps, "lamp-light", opts.Light.Lamps, "Brightness of the lampposts, lanterns, and headlights in --light-output, from 0 to 1.")
	flags.Float64Var(&opts.Light.Scenery, "scenery-light", opts.Light.Scenery, "Brightness of the stalls, vans, boats, trains, landmarks, and furniture in --light-output, from 0 to 1.")
	flags.Float64Var(&opts.Light.Edges, "edge-light", opts.Light.Edges, "Brightness of the edges of the buildings in --light-output, from 0 to 1.")
	flags.Float64Var(&opts.Light.Details, "detail-light", opts.Light.Details, "Brightness of the pipes, balconies, aerials, and dark windows in --light-output, from 0 to 1.")
	flags.Float64Var(&opts.Light.Ground, "ground-light", opts.Light.Ground, "Brightness of the paving, the road markings, and the ripples in --light-output, from 0 to 1.")
	flags.Float64Var(&opts.Light.Reflections, "reflection-light", opts.Light.Reflections, "Brightness of the reflections on the ground in --light-output, from 0 to 1.")
	flags.Float64Var(&opts.Light.Tiles, "tile-light", opts.Light.Tiles, "Brightness of the shield or holo tiles in --light-output, from 0 to 1.")

	flags.StringVar(&f.seed, "seed", flagvalue.RandomSeedText, "Integer seed for reproducible output, or 'random' for a different picture each run.")
	return f
}

// options returns the settings that the parsed flags describe. The caller must
// parse the flag set that bindKowloonFlags received before it calls options.
func (f *kowloonFlags) options() (kowloonCLIOptions, error) {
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

// NewCommand builds the kowloon subcommand.
func NewCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "kowloon",
		Short: "Generate an SVG of a crowded neighborhood at night",
		Long: "Generate a crowded neighborhood at night in isometric perspective, which takes after the Walled City of Kowloon. Neon signs in an invented alphabet hang above alleys, stairs, canals, and streets. Each letter stands for a letter from A to Z, so the signs spell words.\n\n" +
			"All dimension flags use inches.",
		Args: cobra.NoArgs,
	}
	f := bindKowloonFlags(cmd.Flags())
	cmd.RunE = func(cmd *cobra.Command, _ []string) error {
		opts, err := f.options()
		if err != nil {
			return err
		}
		scene, err := kowloon.GenerateScene(optflags.NoticeContext(cmd), opts.Generator)
		if err != nil {
			return err
		}
		return opts.Write(scene, "kowloon")
	}
	return cmd
}
