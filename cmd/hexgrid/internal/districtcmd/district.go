// Package districtcmd implements the district subcommand of hexgrid, which
// generates a district map and writes it to an SVG file.
package districtcmd

import (
	"errors"
	"fmt"
	"os"

	"github.com/sector-f/hexgrid/cmd/hexgrid/internal/flagvalue"
	"github.com/sector-f/hexgrid/generators/district"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

// districtCLIOptions contains the settings of the district subcommand. Output
// belongs here rather than in district.Options because the generator returns SVG
// text and performs no file I/O.
type districtCLIOptions struct {
	// Output is the path where the subcommand writes the generated SVG.
	Output string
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
	f := &districtFlags{cli: districtCLIOptions{Output: "district.svg", Generator: district.DefaultOptions()}}
	opts := &f.cli.Generator

	flags.StringVarP(&f.cli.Output, "output", "o", f.cli.Output, "Output SVG filename.")
	flags.Float64VarP(&opts.Width, "width", "W", opts.Width, "Canvas width in inches.")
	flags.Float64VarP(&opts.Height, "height", "H", opts.Height, "Canvas height in inches.")
	flags.StringVar(&opts.Orientation, "orientation", opts.Orientation, "Hexagon orientation: 'pointy' or 'flat'.")
	flags.StringVar(&opts.BaseColor, "base-color", opts.BaseColor, "Color of the buildings and streets.")
	flags.StringVar(&opts.AccentColor, "accent-color", opts.AccentColor, "Color of the district borders and their junctions.")
	flags.StringVar(&opts.GridColor, "grid-color", opts.GridColor, "Background hexagon grid color; defaults to --base-color.")
	flags.StringVar(&opts.Background, "background", opts.Background, "Canvas background fill; use 'none' or 'transparent' for no fill.")
	flags.BoolVar(&opts.BaseGlow, "base-glow", opts.BaseGlow, "Enable neon glow on the buildings and streets.")
	flags.Float64Var(&opts.BaseGlowBlurRadius, "base-glow-blur-radius", opts.BaseGlowBlurRadius, "Base-color neon glow Gaussian blur radius, in inches.")
	flags.Float64Var(&opts.BaseGlowOpacity, "base-glow-opacity", opts.BaseGlowOpacity, "Base-color neon glow opacity from 0 to 1.")
	flags.BoolVar(&opts.AccentGlow, "accent-glow", opts.AccentGlow, "Enable neon glow on the district borders.")
	flags.Float64Var(&opts.AccentGlowBlurRadius, "accent-glow-blur-radius", opts.AccentGlowBlurRadius, "Accent-color neon glow Gaussian blur radius, in inches.")
	flags.Float64Var(&opts.AccentGlowOpacity, "accent-glow-opacity", opts.AccentGlowOpacity, "Accent-color neon glow opacity from 0 to 1.")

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

	flags.Float64Var(&opts.Pitch, "pitch", opts.Pitch, "Center-to-center spacing of neighboring grid positions, in inches. Component sizes scale with the pitch.")
	flags.Float64Var(&opts.ComponentStrokeWidth, "component-stroke-width", opts.ComponentStrokeWidth, "Component outline width, in inches.")
	flags.Float64Var(&opts.ComponentMiddleHexagonScale, "component-middle-hexagon-scale", opts.ComponentMiddleHexagonScale, "Middle component hexagon size as a fraction of the outer radius.")
	flags.Float64Var(&opts.ComponentInnerHexagonScale, "component-inner-hexagon-scale", opts.ComponentInnerHexagonScale, "Inner component hexagon size as a fraction of the outer radius.")
	flags.Float64Var(&opts.TraceStrokeWidth, "trace-stroke-width", opts.TraceStrokeWidth, "Trace width, in inches.")
	flags.Float64Var(&opts.TraceSpacing, "trace-spacing", opts.TraceSpacing, "Perpendicular centerline spacing between parallel traces, in inches.")
	flags.Float64Var(&opts.NodeRadius, "node-radius", opts.NodeRadius, "Radius of the hollow terminal pads at dead ends, in inches.")
	flags.BoolVar(&opts.ShowBackgroundGrid, "show-background-grid", opts.ShowBackgroundGrid, "Draw the background hexagonal grid.")
	flags.Float64Var(&opts.GridStrokeWidth, "grid-stroke-width", opts.GridStrokeWidth, "Background grid outline width, in inches.")

	flags.StringVar(&f.seed, "seed", flagvalue.RandomSeedText, "Integer seed for reproducible output, or 'random' for a different map each run.")
	return f
}

// options returns the settings that the parsed flags describe. The caller must
// parse the flag set that bindDistrictFlags received before it calls options.
func (f *districtFlags) options() (districtCLIOptions, error) {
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
		svgText, err := district.Generate(opts.Generator)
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
