// Package collisioncmd implements the collision subcommand of hexgrid, which
// generates parallel lines with collisions and writes them to an SVG file.
package collisioncmd

import (
	"github.com/sector-f/hexgrid/cmd/hexgrid/internal/flagvalue"
	"github.com/sector-f/hexgrid/cmd/hexgrid/internal/optflags"
	"github.com/sector-f/hexgrid/cmd/hexgrid/internal/sceneoutput"
	"github.com/sector-f/hexgrid/generators/collision"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

// collisionCLIOptions contains the settings of the collision subcommand. Files
// belongs here rather than in collision.Options because the generator returns SVG
// text and performs no file I/O.
type collisionCLIOptions struct {
	// Files holds the paths of the files that the subcommand writes.
	sceneoutput.Files
	// Generator contains the settings used to generate the SVG contents.
	Generator collision.Options
}

// collisionFlags holds the values of the collision subcommand's flags.
type collisionFlags struct {
	// cli receives the flags that need no further parsing.
	cli collisionCLIOptions
	// seed is the raw value of --seed, which the options method parses.
	seed string
}

// bindCollisionFlags defines the collision flags on flags and returns the struct
// that the flags write into.
func bindCollisionFlags(flags *pflag.FlagSet) *collisionFlags {
	f := &collisionFlags{cli: collisionCLIOptions{Files: sceneoutput.Files{Output: "collision.svg"}, Generator: collision.DefaultOptions()}}
	opts := &f.cli.Generator

	f.cli.Bind(flags)
	optflags.BindCanvas(flags, &opts.Canvas)
	optflags.BindOutline(flags, &opts.Canvas)
	optflags.BindPalette(flags, &opts.Palette, "Color of the wall, most of the tracks, and the lower parts of the bars.", "Color of the tallest bars and of the tracks that lead to them.")
	flags.StringVar(&opts.SecondColor, "second-color", opts.SecondColor, "Color of the middle parts of the bars and of the chambers. The base glow also applies to it.")
	optflags.BindLattice(flags, &opts.Lattice)
	optflags.BindBackgroundGrid(flags, &opts.BackgroundGrid)
	optflags.BindFrame(flags, &opts.FrameOptions, "JETS", "TRACKS", "HITS", "LAYERS")

	flags.Float64Var(&opts.Size, "size", opts.Size, "About how much of the shorter side of the canvas the wall of the detector spans, from 0.3 to 1.")
	flags.IntVar(&opts.Jets, "jets", opts.Jets, "Number of directions in which most of the energy goes, from 1 to 3, or 0 to let the seed choose.")
	flags.Float64Var(&opts.Tracks, "tracks", opts.Tracks, "How many tracks there are, from 0 to 1.")
	flags.Float64Var(&opts.BarHeight, "bar-height", opts.BarHeight, "About how high the tallest bars can be, as a share of the shorter side of the canvas, from 0 to 0.6.")
	flags.BoolVar(&opts.Curl, "curl", opts.Curl, "Draw a track that curls up inside the detector. Pictures with three jets have none.")
	flags.IntVar(&opts.Chambers, "chambers", opts.Chambers, "Number of rows of faint hexagons outside of the wall, from 0 to 5.")

	flags.Float64Var(&opts.Light.Tracks, "track-light", opts.Light.Tracks, "Brightness of the tracks and of the dots on them in --light-output, from 0 to 1.")
	flags.Float64Var(&opts.Light.HotTracks, "hot-track-light", opts.Light.HotTracks, "Brightness of the tracks that lead to the tallest bars, and of the one that curls up in --light-output, from 0 to 1.")
	flags.Float64Var(&opts.Light.Vertex, "vertex-light", opts.Light.Vertex, "Brightness of the hexagon in the middle in --light-output, from 0 to 1.")
	flags.Float64Var(&opts.Light.Wall, "wall-light", opts.Light.Wall, "Brightness of the wall and of the rings inside it in --light-output, from 0 to 1.")
	flags.Float64Var(&opts.Light.Bars, "bar-light", opts.Light.Bars, "Brightness of the bars in --light-output, from 0 to 1.")
	flags.Float64Var(&opts.Light.Chambers, "chamber-light", opts.Light.Chambers, "Brightness of the hexagons outside of the wall in --light-output, from 0 to 1.")
	flags.Float64Var(&opts.Light.Tiles, "tile-light", opts.Light.Tiles, "Brightness of the shield or holo tiles in --light-output, from 0 to 1.")

	flags.StringVar(&f.seed, "seed", flagvalue.RandomSeedText, "Integer seed for reproducible output, or 'random' for a different picture each run.")
	return f
}

// options returns the settings that the parsed flags describe. The caller must
// parse the flag set that bindCollisionFlags received before it calls options.
func (f *collisionFlags) options() (collisionCLIOptions, error) {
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

// NewCommand builds the collision subcommand.
func NewCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "collision",
		Short: "Generate an SVG of a particle collision",
		Long: "Generate the picture that a particle detector takes of a collision. Tracks run from the middle to a hexagonal wall, and the bars on the wall show how much energy arrives there. The tallest bars and the tracks that lead to them have the accent color.\n\n" +
			"All dimension flags use inches.",
		Args: cobra.NoArgs,
	}
	f := bindCollisionFlags(cmd.Flags())
	cmd.RunE = func(cmd *cobra.Command, _ []string) error {
		opts, err := f.options()
		if err != nil {
			return err
		}
		scene, err := collision.GenerateScene(optflags.NoticeContext(cmd), opts.Generator)
		if err != nil {
			return err
		}
		return opts.Write(scene, "collision")
	}
	return cmd
}
