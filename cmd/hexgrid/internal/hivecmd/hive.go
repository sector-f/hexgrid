// Package hivecmd implements the hive subcommand of hexgrid, which generates a
// honeycomb of hexagon clusters and writes it to an SVG file.
package hivecmd

import (
	"errors"
	"fmt"
	"os"

	"github.com/sector-f/hexgrid/cmd/hexgrid/internal/flagvalue"
	"github.com/sector-f/hexgrid/generators/hive"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

// hiveCLIOptions contains the settings of the hive subcommand. Output belongs
// here rather than in hive.Options because the generator returns SVG text and
// performs no file I/O.
type hiveCLIOptions struct {
	// Output is the path where the subcommand writes the generated SVG.
	Output string
	// Generator contains the settings used to generate the SVG contents.
	Generator hive.Options
}

// hiveFlags holds the values of the hive subcommand's flags.
type hiveFlags struct {
	// cli receives the flags that need no further parsing.
	cli hiveCLIOptions
	// seed is the raw value of --seed, which the options method parses.
	seed string
}

// bindHiveFlags defines the hive flags on flags and returns the struct that
// the flags write into.
func bindHiveFlags(flags *pflag.FlagSet) *hiveFlags {
	f := &hiveFlags{cli: hiveCLIOptions{Output: "hive.svg", Generator: hive.DefaultOptions()}}
	opts := &f.cli.Generator

	flags.StringVarP(&f.cli.Output, "output", "o", f.cli.Output, "Output SVG filename.")
	flags.Float64VarP(&opts.Width, "width", "W", opts.Width, "Canvas width in inches.")
	flags.Float64VarP(&opts.Height, "height", "H", opts.Height, "Canvas height in inches.")
	flags.StringVar(&opts.Orientation, "orientation", opts.Orientation, "Hexagon orientation: 'pointy' or 'flat'.")
	flags.StringVar(&opts.BaseColor, "base-color", opts.BaseColor, "Color of the clusters and the ribbons.")
	flags.StringVar(&opts.AccentColor, "accent-color", opts.AccentColor, "Color of the infected cells.")
	flags.StringVar(&opts.Background, "background", opts.Background, "Canvas background fill; use 'none' or 'transparent' for no fill.")
	flags.BoolVar(&opts.BaseGlow, "base-glow", opts.BaseGlow, "Enable neon glow on the clusters and the ribbons.")
	flags.Float64Var(&opts.BaseGlowBlurRadius, "base-glow-blur-radius", opts.BaseGlowBlurRadius, "Base-color neon glow Gaussian blur radius, in inches.")
	flags.Float64Var(&opts.BaseGlowOpacity, "base-glow-opacity", opts.BaseGlowOpacity, "Base-color neon glow opacity from 0 to 1.")
	flags.BoolVar(&opts.AccentGlow, "accent-glow", opts.AccentGlow, "Enable neon glow on the infected cells. Pass --accent-glow=false to turn it off.")
	flags.Float64Var(&opts.AccentGlowBlurRadius, "accent-glow-blur-radius", opts.AccentGlowBlurRadius, "Accent-color neon glow Gaussian blur radius, in inches.")
	flags.Float64Var(&opts.AccentGlowOpacity, "accent-glow-opacity", opts.AccentGlowOpacity, "Accent-color neon glow opacity from 0 to 1.")

	flags.IntVar(&opts.ClusterCount, "cluster-count", opts.ClusterCount, "Number of clusters, including the large ones (1-16). The generator places fewer if the canvas has no room for more.")
	flags.IntVar(&opts.LargeClusters, "large-clusters", opts.LargeClusters, "Number of large clusters (0-16); the other clusters are small satellites.")
	flags.IntVar(&opts.MinLargeClusterCells, "min-large-cluster-cells", opts.MinLargeClusterCells, "Smallest number of cells in a large cluster (1-2000).")
	flags.IntVar(&opts.MaxLargeClusterCells, "max-large-cluster-cells", opts.MaxLargeClusterCells, "Largest number of cells in a large cluster (1-2000).")
	flags.IntVar(&opts.MinClusterCells, "min-cluster-cells", opts.MinClusterCells, "Smallest number of cells in a small cluster (1-2000).")
	flags.IntVar(&opts.MaxClusterCells, "max-cluster-cells", opts.MaxClusterCells, "Largest number of cells in a small cluster (1-2000).")
	flags.IntVar(&opts.HoneyWeight, "honey-weight", opts.HoneyWeight, "Relative weight of honey clusters, which fill a few patches of cells and outline the others (0-100).")
	flags.IntVar(&opts.HalftoneWeight, "halftone-weight", opts.HalftoneWeight, "Relative weight of halftone clusters, which shrink their cells toward their edge (0-100).")
	flags.Float64Var(&opts.HalftoneMinScale, "halftone-min-scale", opts.HalftoneMinScale, "Size of the smallest cells of a halftone cluster or a fringe, as a fraction of full size (0.1-1).")
	flags.Float64Var(&opts.HoneyFill, "honey-fill", opts.HoneyFill, "Fraction of the cells of a honey cluster that its patches fill (0-1).")
	flags.IntVar(&opts.FringeRings, "fringe-rings", opts.FringeRings, "Width in cells of the shrinking fringe of each honey cluster (0-8). Pass 0 to turn the fringe off.")

	flags.IntVar(&opts.InfectedClusters, "infected-clusters", opts.InfectedClusters, "Number of clusters that the accent-color infection spreads into (0-16).")
	flags.Float64Var(&opts.InfectionFraction, "infection-fraction", opts.InfectionFraction, "Fraction of the cells of an infected cluster that the infection covers (0-1). Pass 0 to turn the infection off.")

	flags.BoolVar(&opts.Traces, "traces", opts.Traces, "Connect neighboring clusters with ribbons of parallel traces. Pass --traces=false to draw no ribbons.")
	flags.IntVar(&opts.RibbonTraces, "ribbon-traces", opts.RibbonTraces, "Greatest number of traces in a ribbon (2-8).")
	flags.IntVar(&opts.RibbonLines, "ribbon-lines", opts.RibbonLines, "Number of parallel lines in each trace of a ribbon (1-4).")
	flags.Float64Var(&opts.LoopFill, "loop-fill", opts.LoopFill, "Fraction of each empty space that concentric loops of traces fill (0-1). Pass 1 to fill each space completely, or 0 to draw no loops.")
	flags.IntVar(&opts.LoopLines, "loop-lines", opts.LoopLines, "Number of parallel lines in each loop (1-4).")

	flags.Float64Var(&opts.Pitch, "pitch", opts.Pitch, "Center-to-center spacing of neighboring grid positions, in inches.")
	flags.Float64Var(&opts.Grout, "grout", opts.Grout, "Width of the gap between the hexagons of neighboring cells, in inches.")
	flags.Float64Var(&opts.ComponentStrokeWidth, "component-stroke-width", opts.ComponentStrokeWidth, "Hexagon outline width, in inches.")
	flags.Float64Var(&opts.TraceStrokeWidth, "trace-stroke-width", opts.TraceStrokeWidth, "Trace width, in inches.")
	flags.Float64Var(&opts.TraceSpacing, "trace-spacing", opts.TraceSpacing, "Perpendicular centerline spacing between the lines of a ribbon trace, in inches.")

	flags.StringVar(&f.seed, "seed", flagvalue.RandomSeedText, "Integer seed for reproducible output, or 'random' for a different hive each run.")
	return f
}

// options returns the settings that the parsed flags describe. The caller must
// parse the flag set that bindHiveFlags received before it calls options.
func (f *hiveFlags) options() (hiveCLIOptions, error) {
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

// NewCommand builds the hive subcommand.
func NewCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "hive",
		Short: "Generate an SVG of honeycomb clusters",
		Long: "Generate a randomized hive. Clusters of small filled hexagons sit at random places on an otherwise empty canvas, and the thin gaps between the hexagons form a honeycomb. A honey cluster fills a few patches of its cells and outlines the others, and a halftone cluster shrinks its cells toward its edge. Ribbons of parallel traces connect neighboring clusters, and an infection in the accent color spreads into a cluster from the place where a ribbon enters it.\n\n" +
			"All dimension flags use inches.",
		Args: cobra.NoArgs,
	}
	f := bindHiveFlags(cmd.Flags())
	cmd.RunE = func(cmd *cobra.Command, _ []string) error {
		opts, err := f.options()
		if err != nil {
			return err
		}
		svgText, err := hive.Generate(opts.Generator)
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
