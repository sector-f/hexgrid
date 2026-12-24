// Package citycmd implements the city subcommand of hexgrid, which
// generates an isometric city and writes it to an SVG file.
package citycmd

import (
	"github.com/sector-f/hexgrid/cmd/hexgrid/internal/flagvalue"
	"github.com/sector-f/hexgrid/cmd/hexgrid/internal/optflags"
	"github.com/sector-f/hexgrid/cmd/hexgrid/internal/sceneoutput"
	"github.com/sector-f/hexgrid/generators/city"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

// cityCLIOptions contains the settings of the city subcommand. Files
// belongs here rather than in city.Options because the generator returns SVG
// text and performs no file I/O.
type cityCLIOptions struct {
	// Files holds the paths of the files that the subcommand writes.
	sceneoutput.Files
	// Generator contains the settings used to generate the SVG contents.
	Generator city.Options
}

// cityFlags holds the values of the city subcommand's flags.
type cityFlags struct {
	// cli receives the flags that need no further parsing.
	cli cityCLIOptions
	// seed is the raw value of --seed, which the options method parses.
	seed string
}

// bindCityFlags defines the city flags on flags and returns the struct
// that the flags write into.
func bindCityFlags(flags *pflag.FlagSet) *cityFlags {
	f := &cityFlags{cli: cityCLIOptions{Files: sceneoutput.Files{Output: "city.svg"}, Generator: city.DefaultOptions()}}
	opts := &f.cli.Generator

	f.cli.Bind(flags)
	optflags.BindFixedCanvas(flags, &opts.Canvas)
	optflags.BindOutline(flags, &opts.Canvas)
	optflags.BindPalette(flags, &opts.Palette, "Color of the buildings.", "Color of the highways and the powered parts of the buildings.")
	optflags.BindLattice(flags, &opts.Lattice)
	optflags.BindBackgroundGrid(flags, &opts.BackgroundGrid)
	optflags.BindFrame(flags, &opts.FrameOptions, "BUILDINGS", "TALLEST", "POWERED", "WINDOWS")

	flags.StringVar(&opts.Layout, "layout", opts.Layout, "Layout of the city: 'page' fills the canvas, and 'block' draws a square piece of the city on a base.")
	flags.IntVar(&opts.DistrictCount, "district-count", opts.DistrictCount, "Approximate number of districts.")
	flags.IntVar(&opts.DowntownWeight, "downtown-weight", opts.DowntownWeight, "Relative share of the ground for districts with tall towers.")
	flags.IntVar(&opts.HousingWeight, "housing-weight", opts.HousingWeight, "Relative share of the ground for districts with rows of similar blocks.")
	flags.IntVar(&opts.IndustrialWeight, "industrial-weight", opts.IndustrialWeight, "Relative share of the ground for districts with low halls, chimneys, and tanks.")
	flags.IntVar(&opts.DataWeight, "data-weight", opts.DataWeight, "Relative share of the ground for districts with rows of server racks.")
	flags.IntVar(&opts.ParkWeight, "park-weight", opts.ParkWeight, "Relative share of the ground for parks with trees and ponds.")
	flags.IntVar(&opts.MinBuildings, "min-buildings", opts.MinBuildings, "Minimum number of buildings that the generator tries to fit in a district.")
	flags.IntVar(&opts.MaxBuildings, "max-buildings", opts.MaxBuildings, "Maximum number of buildings that the generator tries to fit in a district.")
	flags.IntVar(&opts.MinHeight, "min-height", opts.MinHeight, "Height of the lowest buildings, in lattice steps (at least 2).")
	flags.IntVar(&opts.MaxHeight, "max-height", opts.MaxHeight, "Height of the tallest buildings, in lattice steps (at most 120).")
	flags.IntVar(&opts.StreetWidth, "street-width", opts.StreetWidth, "Width of the streets between the buildings, in lattice steps (2-8). The highways are wider.")
	flags.Float64Var(&opts.WindowDensity, "window-density", opts.WindowDensity, "How many of the windows exist, from 0 to 1.")
	flags.IntVar(&opts.OutlineLines, "outline-lines", opts.OutlineLines, "Number of parallel traces along the edges where a building stands in front of something else (1-3).")
	flags.IntVar(&opts.HighwayLines, "highway-lines", opts.HighwayLines, "Number of parallel traces in each highway between the districts (0-3).")

	flags.Float64Var(&opts.Light.Windows, "window-light", opts.Light.Windows, "Brightness of the solid windows in --light-output, from 0 to 1.")
	flags.Float64Var(&opts.Light.DarkWindows, "dark-window-light", opts.Light.DarkWindows, "Brightness of the other windows in --light-output, from 0 to 1.")
	flags.Float64Var(&opts.Light.Lamps, "lamp-light", opts.Light.Lamps, "Brightness of the small solid hexagons on the walls and cables in --light-output, from 0 to 1.")
	flags.Float64Var(&opts.Light.PowerLines, "power-line-light", opts.Light.PowerLines, "Brightness of the power lines up the sides of the towers in --light-output, from 0 to 1.")
	flags.Float64Var(&opts.Light.Highways, "highway-light", opts.Light.Highways, "Brightness of the highways in --light-output, from 0 to 1.")
	flags.Float64Var(&opts.Light.Edges, "edge-light", opts.Light.Edges, "Brightness of the edges of the buildings in --light-output, from 0 to 1.")
	flags.Float64Var(&opts.Light.Details, "detail-light", opts.Light.Details, "Brightness of the lines on the walls and of the equipment on the roofs in --light-output, from 0 to 1.")
	flags.Float64Var(&opts.Light.Ground, "ground-light", opts.Light.Ground, "Brightness of the cables, pipes, tanks, trees, and ponds in --light-output, from 0 to 1.")
	flags.Float64Var(&opts.Light.Tiles, "tile-light", opts.Light.Tiles, "Brightness of the shield or holo tiles in --light-output, from 0 to 1.")

	flags.StringVar(&f.seed, "seed", flagvalue.RandomSeedText, "Integer seed for reproducible output, or 'random' for a different city each run.")
	return f
}

// options returns the settings that the parsed flags describe. The caller must
// parse the flag set that bindCityFlags received before it calls options.
func (f *cityFlags) options() (cityCLIOptions, error) {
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

// NewCommand builds the city subcommand.
func NewCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "city",
		Short: "Generate an SVG of an isometric city",
		Long: "Generate a randomized city in isometric perspective. Traces draw the edges of the buildings, and components mark their corners and windows. Highways divide the city into downtown, housing, industrial, and data districts and parks.\n\n" +
			"All dimension flags use inches.",
		Args: cobra.NoArgs,
	}
	f := bindCityFlags(cmd.Flags())
	cmd.RunE = func(cmd *cobra.Command, _ []string) error {
		opts, err := f.options()
		if err != nil {
			return err
		}
		scene, err := city.GenerateScene(optflags.NoticeContext(cmd), opts.Generator)
		if err != nil {
			return err
		}
		return opts.Write(scene, "city")
	}
	return cmd
}
