// Package districtcmd implements the district subcommand of hexgrid, which
// generates a district map and writes it to an SVG file.
package districtcmd

import (
	"github.com/sector-f/hexgrid/cmd/hexgrid/internal/flagvalue"
	"github.com/sector-f/hexgrid/cmd/hexgrid/internal/optflags"
	"github.com/sector-f/hexgrid/cmd/hexgrid/internal/sceneoutput"
	"github.com/sector-f/hexgrid/generators/district"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

// districtCLIOptions contains the settings of the district subcommand. Files
// belongs here rather than in district.Options because the generator returns SVG
// text and performs no file I/O.
type districtCLIOptions struct {
	// Files holds the paths of the files that the subcommand writes.
	sceneoutput.Files
	// Generator contains the settings used to generate the SVG contents.
	Generator district.Options
}

// districtFlags holds the values of the district subcommand's flags.
type districtFlags struct {
	// cli receives the flags that need no further parsing.
	cli districtCLIOptions
	// seed is the raw value of --seed, which the options method parses.
	seed string
}

// bindDistrictFlags defines the district flags on flags and returns the struct
// that the flags write into.
func bindDistrictFlags(flags *pflag.FlagSet) *districtFlags {
	f := &districtFlags{cli: districtCLIOptions{Files: sceneoutput.Files{Output: "district.svg"}, Generator: district.DefaultOptions()}}
	opts := &f.cli.Generator

	f.cli.Bind(flags)
	optflags.BindCanvas(flags, &opts.Canvas)
	optflags.BindOutline(flags, &opts.Canvas)
	optflags.BindPalette(flags, &opts.Palette, "Color of the buildings and streets.", "Color of the district borders and their junctions.")
	optflags.BindLattice(flags, &opts.Lattice)
	optflags.BindBackgroundGrid(flags, &opts.BackgroundGrid)
	optflags.BindFrame(flags, &opts.FrameOptions, "DISTRICTS", "HUBS", "BUILDINGS", "STREETS", "JUNCTIONS")

	flags.IntVar(&opts.DistrictCount, "district-count", opts.DistrictCount, "Number of districts.")
	flags.IntVar(&opts.BorderLines, "border-lines", opts.BorderLines, "Number of parallel traces in each district border (1-3).")
	flags.IntVar(&opts.BorderStep, "border-step", opts.BorderStep, "Shortest distance in lattice steps between two turns of a district border (1-4).")
	flags.IntVar(&opts.GridWeight, "grid-weight", opts.GridWeight, "Relative probability of a district with a regular street grid.")
	flags.IntVar(&opts.HubWeight, "hub-weight", opts.HubWeight, "Relative probability of a district with a landmark and radiating avenues.")
	flags.IntVar(&opts.IndustrialWeight, "industrial-weight", opts.IndustrialWeight, "Relative probability of a district with large buildings and routed bundles.")
	flags.IntVar(&opts.ParkWeight, "park-weight", opts.ParkWeight, "Relative probability of a sparse district with trails.")
	flags.Float64Var(&opts.BuildingDensity, "building-density", opts.BuildingDensity, "Probability from 0 to 1 that a free position in a grid district holds a building.")
	flags.IntVar(&opts.MinStreetSpacing, "min-street-spacing", opts.MinStreetSpacing, "Minimum number of lattice steps between parallel streets in a grid district (2-8).")
	flags.IntVar(&opts.MaxStreetSpacing, "max-street-spacing", opts.MaxStreetSpacing, "Maximum number of lattice steps between parallel streets in a grid district (2-8).")

	flags.Float64Var(&opts.Light.Borders, "border-light", opts.Light.Borders, "Brightness of the district borders in --light-output, from 0 to 1.")
	flags.Float64Var(&opts.Light.Junctions, "junction-light", opts.Light.Junctions, "Brightness of the junctions on the borders in --light-output, from 0 to 1.")
	flags.Float64Var(&opts.Light.Landmarks, "landmark-light", opts.Light.Landmarks, "Brightness of the large buildings in --light-output, from 0 to 1.")
	flags.Float64Var(&opts.Light.Buildings, "building-light", opts.Light.Buildings, "Brightness of the other buildings in --light-output, from 0 to 1.")
	flags.Float64Var(&opts.Light.Avenues, "avenue-light", opts.Light.Avenues, "Brightness of the streets with two or three traces in --light-output, from 0 to 1.")
	flags.Float64Var(&opts.Light.Streets, "street-light", opts.Light.Streets, "Brightness of the streets and trails with one trace in --light-output, from 0 to 1.")
	flags.Float64Var(&opts.Light.Nodes, "node-light", opts.Light.Nodes, "Brightness of the small hexagons where streets meet or start in --light-output, from 0 to 1.")
	flags.Float64Var(&opts.Light.Tiles, "tile-light", opts.Light.Tiles, "Brightness of the shield or holo tiles in --light-output, from 0 to 1.")

	flags.StringVar(&f.seed, "seed", flagvalue.RandomSeedText, "Integer seed for reproducible output, or 'random' for a different map each run.")
	return f
}

// options returns the settings that the parsed flags describe. The caller must
// parse the flag set that bindDistrictFlags received before it calls options.
func (f *districtFlags) options() (districtCLIOptions, error) {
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

// NewCommand builds the district subcommand.
func NewCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "district",
		Short: "Generate a city-map-like SVG of districts",
		Long: "Generate a randomized city map. The generator divides the canvas into districts, draws the district borders as bundles of accent-colored traces, and fills each district with buildings and streets in a grid, hub, industrial, or park style.\n\n" +
			"All dimension flags use inches.",
		Args: cobra.NoArgs,
	}
	f := bindDistrictFlags(cmd.Flags())
	cmd.RunE = func(cmd *cobra.Command, _ []string) error {
		opts, err := f.options()
		if err != nil {
			return err
		}
		scene, err := district.GenerateScene(optflags.NoticeContext(cmd), opts.Generator)
		if err != nil {
			return err
		}
		return opts.Write(scene, "district")
	}
	return cmd
}
