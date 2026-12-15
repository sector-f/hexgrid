// Package landscapecmd implements the landscape subcommand of hexgrid, which
// generates a halftone of a landscape in perspective and writes it to an SVG
// file.
package landscapecmd

import (
	"errors"
	"fmt"
	"os"

	"github.com/sector-f/hexgrid/cmd/hexgrid/internal/flagvalue"
	"github.com/sector-f/hexgrid/generators/landscape"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

// landscapeCLIOptions contains the settings of the landscape subcommand.
// Output belongs here rather than in landscape.Options because the generator
// returns SVG text and performs no file I/O.
type landscapeCLIOptions struct {
	// Output is the path where the subcommand writes the generated SVG.
	Output string
	// Generator contains the settings used to generate the SVG contents.
	Generator landscape.Options
}

// landscapeFlags holds the values of the landscape subcommand's flags.
type landscapeFlags struct {
	// cli receives the flags that need no further parsing.
	cli landscapeCLIOptions
	// seed is the raw value of --seed, which the options method parses.
	seed string
}

// bindLandscapeFlags defines the landscape flags on flags and returns the
// struct that the flags write into.
func bindLandscapeFlags(flags *pflag.FlagSet) *landscapeFlags {
	f := &landscapeFlags{cli: landscapeCLIOptions{Output: "landscape.svg", Generator: landscape.DefaultOptions()}}
	opts := &f.cli.Generator

	flags.StringVarP(&f.cli.Output, "output", "o", f.cli.Output, "Output SVG filename.")
	flags.Float64VarP(&opts.Width, "width", "W", opts.Width, "Canvas width in inches.")
	flags.Float64VarP(&opts.Height, "height", "H", opts.Height, "Canvas height in inches.")
	flags.StringVar(&opts.Orientation, "orientation", opts.Orientation, "Hexagon orientation: 'pointy' or 'flat'.")
	flags.StringVar(&opts.LandColor, "land-color", opts.LandColor, "Hex color of the land.")
	flags.StringVar(&opts.WaterColor, "water-color", opts.WaterColor, "Hex color of the water.")
	flags.StringVar(&opts.SkyColor, "sky-color", opts.SkyColor, "Hex color of the sky. The haze mixes the colors of distant land and water into this color.")
	flags.StringVar(&opts.SunColor, "sun-color", opts.SunColor, "Hex color of the sun.")
	flags.StringVar(&opts.Background, "background", opts.Background, "Canvas background fill; use 'none' or 'transparent' for no fill.")
	flags.BoolVar(&opts.LandGlow, "land-glow", opts.LandGlow, "Enable neon glow on the land.")
	flags.BoolVar(&opts.WaterGlow, "water-glow", opts.WaterGlow, "Enable neon glow on the water.")
	flags.BoolVar(&opts.SkyGlow, "sky-glow", opts.SkyGlow, "Enable neon glow on the sky.")
	flags.BoolVar(&opts.SunGlow, "sun-glow", opts.SunGlow, "Enable neon glow on the sun. Pass --sun-glow=false to turn it off.")
	flags.Float64Var(&opts.GlowBlurRadius, "glow-blur-radius", opts.GlowBlurRadius, "Neon glow Gaussian blur radius, in inches.")
	flags.Float64Var(&opts.GlowOpacity, "glow-opacity", opts.GlowOpacity, "Neon glow opacity from 0 to 1.")

	flags.Float64Var(&opts.WorldWidth, "world-width", opts.WorldWidth, "Size of the world from west to east, in kilometers (1-500).")
	flags.Float64Var(&opts.WorldHeight, "world-height", opts.WorldHeight, "Size of the world from south to north, in kilometers (1-500).")
	flags.Float64Var(&opts.FeatureSize, "feature-size", opts.FeatureSize, "Size of the largest hills and mountain ranges, in kilometers (1-200).")
	flags.Float64Var(&opts.Mountains, "mountains", opts.Mountains, "Weight of the mountain ranges against the rolling hills (0-4). Pass 0 to leave only the hills.")
	flags.Float64Var(&opts.Warp, "warp", opts.Warp, "How far the landforms bend, as a fraction of the feature size (0-2).")
	flags.Float64Var(&opts.Erosion, "erosion", opts.Erosion, "How deeply the rivers cut their valleys (0-10). Pass 0 to turn the erosion off.")
	flags.Float64Var(&opts.Relief, "relief", opts.Relief, "Height of the highest point above the sea, in meters (10-10000).")
	flags.Float64Var(&opts.WaterFraction, "water-fraction", opts.WaterFraction, "Fraction of the world that lies under the sea (0-0.9).")
	flags.Float64Var(&opts.Island, "island", opts.Island, "How far the edges of the world sink below the sea, which makes the world an island (0-1). Pass 0 to leave the edges as the terrain makes them.")
	flags.Float64Var(&opts.MinLakeArea, "min-lake-area", opts.MinLakeArea, "Area of the smallest lake, in square kilometers (0-1000).")
	flags.Float64Var(&opts.Detail, "detail", opts.Detail, "Height of the fine bumps on the land, in meters (0-1000). Pass 0 to turn the detail off.")
	flags.Float64Var(&opts.DetailSize, "detail-size", opts.DetailSize, "Size of the largest bumps of the detail, in kilometers (0.05-10).")
	flags.Float64Var(&opts.Waves, "waves", opts.Waves, "Steepness of the waves on the water (0-1). Pass 0 to make the water a flat mirror.")

	flags.Float64Var(&opts.CameraX, "camera-x", opts.CameraX, "Distance of the camera east of the middle of the world, in kilometers. Pass a negative value to move it west.")
	flags.Float64Var(&opts.CameraY, "camera-y", opts.CameraY, "Distance of the camera north of the middle of the world, in kilometers. Pass a negative value to move it south.")
	flags.Float64Var(&opts.CameraHeight, "camera-height", opts.CameraHeight, "Height of the camera above the ground or water under it, in meters (1-100000).")
	flags.Float64Var(&opts.CameraHeading, "camera-heading", opts.CameraHeading, "Compass direction in which the camera looks, in degrees: 0 is north and 90 is east.")
	flags.Float64Var(&opts.CameraTilt, "camera-tilt", opts.CameraTilt, "Angle of the camera above the horizon, in degrees (-90-90). Pass a negative value to look down.")
	flags.Float64Var(&opts.FieldOfView, "field-of-view", opts.FieldOfView, "Angle that the width of the canvas covers, in degrees (1-150).")

	flags.Float64Var(&opts.SunAzimuth, "sun-azimuth", opts.SunAzimuth, "Compass direction of the sun, in degrees: 0 is north and 90 is east.")
	flags.Float64Var(&opts.SunElevation, "sun-elevation", opts.SunElevation, "Angle of the sun above the horizon, in degrees (-10-90).")
	flags.Float64Var(&opts.SunSize, "sun-size", opts.SunSize, "Angular radius of the sun's disc, in degrees (0-20). Pass 0 to hide the disc.")
	flags.Float64Var(&opts.HazeDistance, "haze-distance", opts.HazeDistance, "Distance over which the haze hides about 63% of the land and water, in kilometers (0-10000). Pass 0 to turn the haze off.")
	flags.IntVar(&opts.HazeLevels, "haze-levels", opts.HazeLevels, "Number of colors from the land or water color to the sky color that the haze uses (2-32).")

	flags.Float64Var(&opts.HalftoneMinScale, "halftone-min-scale", opts.HalftoneMinScale, "Size of the smallest dots, as a fraction of full size (0.1-1).")
	flags.IntVar(&opts.Samples, "samples", opts.Samples, "Number of rays through each cell along each axis (1-6). More samples make smoother edges and take longer.")
	flags.Float64Var(&opts.Pitch, "pitch", opts.Pitch, "Center-to-center spacing of neighboring grid positions, in inches.")
	flags.Float64Var(&opts.Grout, "grout", opts.Grout, "Width of the gap between the hexagons of neighboring cells, in inches.")
	flags.Float64Var(&opts.ComponentStrokeWidth, "component-stroke-width", opts.ComponentStrokeWidth, "Hexagon outline width, in inches.")

	flags.StringVar(&f.seed, "seed", flagvalue.RandomSeedText, "Integer seed for reproducible output, or 'random' for a different landscape each run.")
	return f
}

// options returns the settings that the parsed flags describe. The caller must
// parse the flag set that bindLandscapeFlags received before it calls options.
func (f *landscapeFlags) options() (landscapeCLIOptions, error) {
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

// NewCommand builds the landscape subcommand.
func NewCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "landscape",
		Short: "Generate an SVG of a landscape in perspective",
		Long: "Generate a randomized landscape seen from a camera. The generator builds a world of hills and mountain ranges, lets rivers cut valleys into it, and floods its lowest parts with a sea and lakes. It then casts rays from the camera through the cells of the hexagonal lattice and draws each cell as a dot whose size shows how bright the land, the water, the sky, or the sun is there. Haze mixes the colors of distant land and water into the color of the sky.\n\n" +
			"The canvas flags use inches. The world flags use kilometers for distances and meters for heights, and the angle flags use degrees. The world's coordinates have their origin at the middle of the world, with x growing toward the east and y growing toward the north.",
		Args: cobra.NoArgs,
	}
	f := bindLandscapeFlags(cmd.Flags())
	cmd.RunE = func(cmd *cobra.Command, _ []string) error {
		opts, err := f.options()
		if err != nil {
			return err
		}
		svgText, err := landscape.Generate(opts.Generator)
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
