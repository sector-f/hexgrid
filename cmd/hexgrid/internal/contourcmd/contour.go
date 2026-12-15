// Package contourcmd implements the contour subcommand of hexgrid, which
// generates a topographic map and writes it to an SVG file.
package contourcmd

import (
	"errors"
	"fmt"
	"os"

	"github.com/sector-f/hexgrid/cmd/hexgrid/internal/flagvalue"
	"github.com/sector-f/hexgrid/generators/contour"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

// contourCLIOptions contains the settings of the contour subcommand. Output
// belongs here rather than in contour.Options because the generator returns
// SVG text and performs no file I/O.
type contourCLIOptions struct {
	// Output is the path where the subcommand writes the generated SVG.
	Output string
	// Generator contains the settings used to generate the SVG contents.
	Generator contour.Options
}

// contourFlags holds the values of the contour subcommand's flags.
type contourFlags struct {
	// cli receives the flags that need no further parsing.
	cli contourCLIOptions
	// seed is the raw value of --seed, which the options method parses.
	seed string
}

// bindContourFlags defines the contour flags on flags and returns the struct
// that the flags write into.
func bindContourFlags(flags *pflag.FlagSet) *contourFlags {
	f := &contourFlags{cli: contourCLIOptions{Output: "contour.svg", Generator: contour.DefaultOptions()}}
	opts := &f.cli.Generator

	flags.StringVarP(&f.cli.Output, "output", "o", f.cli.Output, "Output SVG filename.")
	flags.Float64VarP(&opts.Width, "width", "W", opts.Width, "Canvas width in inches.")
	flags.Float64VarP(&opts.Height, "height", "H", opts.Height, "Canvas height in inches.")
	flags.StringVar(&opts.Orientation, "orientation", opts.Orientation, "Hexagon orientation: 'pointy' or 'flat'.")
	flags.StringVar(&opts.BaseColor, "base-color", opts.BaseColor, "Color of the land.")
	flags.StringVar(&opts.AccentColor, "accent-color", opts.AccentColor, "Color of the water and the rivers.")
	flags.StringVar(&opts.Background, "background", opts.Background, "Canvas background fill; use 'none' or 'transparent' for no fill.")
	flags.BoolVar(&opts.BaseGlow, "base-glow", opts.BaseGlow, "Enable neon glow on the land.")
	flags.Float64Var(&opts.BaseGlowBlurRadius, "base-glow-blur-radius", opts.BaseGlowBlurRadius, "Base-color neon glow Gaussian blur radius, in inches.")
	flags.Float64Var(&opts.BaseGlowOpacity, "base-glow-opacity", opts.BaseGlowOpacity, "Base-color neon glow opacity from 0 to 1.")
	flags.BoolVar(&opts.AccentGlow, "accent-glow", opts.AccentGlow, "Enable neon glow on the water and the rivers. Pass --accent-glow=false to turn it off.")
	flags.Float64Var(&opts.AccentGlowBlurRadius, "accent-glow-blur-radius", opts.AccentGlowBlurRadius, "Accent-color neon glow Gaussian blur radius, in inches.")
	flags.Float64Var(&opts.AccentGlowOpacity, "accent-glow-opacity", opts.AccentGlowOpacity, "Accent-color neon glow opacity from 0 to 1.")

	flags.Float64Var(&opts.FeatureSize, "feature-size", opts.FeatureSize, "Size of the largest hills and mountain ranges, in inches (0.5-100).")
	flags.Float64Var(&opts.Mountains, "mountains", opts.Mountains, "Weight of the mountain ranges against the rolling hills (0-4). Pass 0 to leave only the hills.")
	flags.Float64Var(&opts.Warp, "warp", opts.Warp, "How far the landforms bend, as a fraction of the feature size (0-2).")
	flags.Float64Var(&opts.Erosion, "erosion", opts.Erosion, "How deeply the rivers cut their valleys (0-10). Pass 0 to turn the erosion off.")

	flags.Float64Var(&opts.WaterFraction, "water-fraction", opts.WaterFraction, "Fraction of the cells that lie under the sea (0.01-0.9).")
	flags.Float64Var(&opts.MinLakeArea, "min-lake-area", opts.MinLakeArea, "Area of the smallest lake or body of sea water, in square inches (0-100). The largest body of sea water always stays.")
	flags.Float64Var(&opts.RiverArea, "river-area", opts.RiverArea, "Area that must drain through a cell for a river to run through it, in square inches (0-1000). Pass 0 to draw no rivers.")

	flags.StringVar(&opts.LandStyle, "land-style", opts.LandStyle, "Style of the land: 'contours', 'halftone', or 'hillshade'.")
	flags.StringVar(&opts.WaterStyle, "water-style", opts.WaterStyle, "Style of the water: 'contours', 'rings', or 'halftone'.")
	flags.IntVar(&opts.ContourLevels, "contour-levels", opts.ContourLevels, "Number of contour intervals between the sea and the highest point (2-200).")
	flags.IntVar(&opts.IndexEvery, "index-every", opts.IndexEvery, "Make every nth contour line an index line (0-50). Pass 0 to draw no index lines.")
	flags.IntVar(&opts.ContourLines, "contour-lines", opts.ContourLines, "Number of parallel lines in each contour line (1-4).")
	flags.IntVar(&opts.IndexLines, "index-lines", opts.IndexLines, "Number of parallel lines in each index line (1-4).")
	flags.Float64Var(&opts.WaterInterval, "water-interval", opts.WaterInterval, "Depth interval of the depth contours and the water halftone, as a multiple of the contour interval on land (0.1-10).")
	flags.IntVar(&opts.WaterLines, "water-lines", opts.WaterLines, "Greatest number of depth contours or rings, including the shore (1-100).")
	flags.IntVar(&opts.HalftoneLevels, "halftone-levels", opts.HalftoneLevels, "Number of dot sizes on land in the halftone land style (2-100).")
	flags.Float64Var(&opts.HalftoneMinScale, "halftone-min-scale", opts.HalftoneMinScale, "Size of the smallest halftone dots, as a fraction of full size (0.1-1).")
	flags.Float64Var(&opts.HillshadeRelief, "hillshade-relief", opts.HillshadeRelief, "Factor by which the hillshade land style exaggerates the slopes (1-200).")

	flags.Float64Var(&opts.Pitch, "pitch", opts.Pitch, "Center-to-center spacing of neighboring grid positions, in inches.")
	flags.Float64Var(&opts.Grout, "grout", opts.Grout, "Width of the gap between the hexagons of neighboring cells, in inches.")
	flags.Float64Var(&opts.ComponentStrokeWidth, "component-stroke-width", opts.ComponentStrokeWidth, "Hexagon outline width, in inches.")
	flags.Float64Var(&opts.TraceStrokeWidth, "trace-stroke-width", opts.TraceStrokeWidth, "Width of each line of a contour, in inches.")
	flags.Float64Var(&opts.TraceSpacing, "trace-spacing", opts.TraceSpacing, "Perpendicular centerline spacing between the lines of a contour, in inches.")

	flags.StringVar(&f.seed, "seed", flagvalue.RandomSeedText, "Integer seed for reproducible output, or 'random' for a different map each run.")
	return f
}

// options returns the settings that the parsed flags describe. The caller must
// parse the flag set that bindContourFlags received before it calls options.
func (f *contourFlags) options() (contourCLIOptions, error) {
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

// NewCommand builds the contour subcommand.
func NewCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "contour",
		Short: "Generate an SVG of a topographic map",
		Long: "Generate a randomized topographic map. The generator builds a landscape of hills and mountain ranges, lets rivers cut valleys into it, and floods its lowest part with a sea. It draws the land as contour lines, as a halftone of the height, or as a hillshade halftone, and it draws the water in the accent color as depth contours, as rings along the shore, or as a halftone of the depth. Rivers run downhill into the water as rows of accent-colored dots.\n\n" +
			"All dimension flags use inches, and all area flags use square inches.",
		Args: cobra.NoArgs,
	}
	f := bindContourFlags(cmd.Flags())
	cmd.RunE = func(cmd *cobra.Command, _ []string) error {
		opts, err := f.options()
		if err != nil {
			return err
		}
		svgText, err := contour.Generate(opts.Generator)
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
