// Package motherboardcmd implements the motherboard subcommand of hexgrid,
// which generates motherboard artwork and writes it to an SVG file.
package motherboardcmd

import (
	"errors"
	"fmt"
	"os"

	"github.com/sector-f/hexgrid/cmd/hexgrid/internal/flagvalue"
	"github.com/sector-f/hexgrid/cmd/hexgrid/internal/optflags"
	"github.com/sector-f/hexgrid/generators/motherboard"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

// motherboardCLIOptions contains the settings of the motherboard subcommand.
// Output belongs here rather than in motherboard.Options because the generator
// returns SVG text and performs no file I/O.
type motherboardCLIOptions struct {
	// Output is the path where the subcommand writes the generated SVG.
	Output string
	// Generator contains the settings used to generate the SVG contents.
	Generator motherboard.Options
}

// motherboardFlags holds the values of the motherboard subcommand's flags.
type motherboardFlags struct {
	// cli receives the flags that need no further parsing.
	cli motherboardCLIOptions
	// seed is the raw value of --seed, which the options method parses.
	seed string
}

// bindMotherboardFlags defines the motherboard flags on flags and returns the
// struct that the flags write into.
func bindMotherboardFlags(flags *pflag.FlagSet) *motherboardFlags {
	f := &motherboardFlags{cli: motherboardCLIOptions{Output: "motherboard.svg", Generator: motherboard.DefaultOptions()}}
	opts := &f.cli.Generator

	flags.StringVarP(&f.cli.Output, "output", "o", f.cli.Output, "Output SVG filename.")
	optflags.BindPointyCanvas(flags, &opts.Canvas)
	optflags.BindOutline(flags, &opts.Canvas)
	optflags.BindPalette(flags, &opts.Palette, "Color of the contacts, and of the clusters before their hue variation.", "Color of the power feeds and the inter-cluster traces.")
	optflags.BindLattice(flags, &opts.Lattice)
	optflags.BindBackgroundGrid(flags, &opts.BackgroundGrid)
	optflags.BindFrame(flags, &opts.FrameOptions, "CLUSTERS", "COMPONENTS", "CONTACTS", "POWER FEEDS", "LINKS")

	flags.IntVar(&opts.ClusterCount, "cluster-count", opts.ClusterCount, "Number of clusters.")
	flags.IntVar(&opts.MinComponentsPerCluster, "min-components-per-cluster", opts.MinComponentsPerCluster, "Minimum number of components in each cluster.")
	flags.IntVar(&opts.MaxComponentsPerCluster, "max-components-per-cluster", opts.MaxComponentsPerCluster, "Maximum number of components in each cluster.")
	flags.IntVar(&opts.MinPowerSourcesPerCluster, "min-power-sources-per-cluster", opts.MinPowerSourcesPerCluster, "Minimum number of power feeds per cluster; 0 allows clusters without power.")
	flags.IntVar(&opts.MaxPowerSourcesPerCluster, "max-power-sources-per-cluster", opts.MaxPowerSourcesPerCluster, "Maximum number of power feeds per cluster.")
	flags.IntVar(&opts.TopPowerSourceCount, "top-power-source-count", opts.TopPowerSourceCount, "Number of contacts along the top edge.")
	flags.IntVar(&opts.BottomPowerSourceCount, "bottom-power-source-count", opts.BottomPowerSourceCount, "Number of contacts along the bottom edge.")
	flags.BoolVar(&opts.SeparatePowerSources, "separate-power-sources", opts.SeparatePowerSources, "Leave at least one empty cell between neighboring contacts.")
	flags.IntVar(&opts.Connections, "connections", opts.Connections, "Number of extra signal traces to try to add inside the clusters.")
	flags.IntVar(&opts.InterClusterTraces, "inter-cluster-traces", opts.InterClusterTraces, "Number of accent-colored traces to try to add between neighboring clusters.")
	flags.IntVar(&opts.MaxParallel, "max-parallel", opts.MaxParallel, "Largest number of lines in one trace.")
	flags.Float64Var(&opts.ComponentMinSize, "component-min-size", opts.ComponentMinSize, "Smallest size of a cluster component, as a fraction of --pitch.")
	flags.Float64Var(&opts.ComponentMaxSize, "component-max-size", opts.ComponentMaxSize, "Largest size of a cluster component, as a fraction of --pitch.")
	flags.Float64Var(&opts.PowerSourceSize, "power-source-size", opts.PowerSourceSize, "Size of the contacts, as a fraction of --pitch.")
	flags.Float64Var(&opts.ClusterHueVariation, "cluster-hue-variation", opts.ClusterHueVariation, "Largest hue rotation of a cluster's color from the base color, in degrees; 0 draws every cluster in the base color.")
	flags.Float64Var(&opts.FillerDensity, "filler-density", opts.FillerDensity, "Share, from 0 to 1, of the filler traces that fit on the board to add; 0 adds none.")
	flags.IntVar(&opts.FillerMaxLines, "filler-max-lines", opts.FillerMaxLines, "Largest number of lines in a filler trace.")
	flags.Float64Var(&opts.FillerViaSize, "filler-via-size", opts.FillerViaSize, "Size of the vias at the ends of the filler traces, as a fraction of --pitch.")
	flags.StringVar(&opts.FillerColor, "filler-color", opts.FillerColor, "Color of the filler before its hue variation; defaults to --base-color.")
	flags.Float64Var(&opts.FillerHueVariation, "filler-hue-variation", opts.FillerHueVariation, "Largest hue rotation of the filler color, in degrees; all the filler shares one rotation.")

	flags.StringVar(&f.seed, "seed", flagvalue.RandomSeedText, "Integer seed for reproducible output, or 'random' for a different board each run.")
	return f
}

// options returns the settings that the parsed flags describe. The caller must
// parse the flag set that bindMotherboardFlags received before it calls
// options.
func (f *motherboardFlags) options() (motherboardCLIOptions, error) {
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

// NewCommand builds the motherboard subcommand.
func NewCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "motherboard",
		Short: "Generate a motherboard-inspired SVG",
		Long: "Generate a motherboard-inspired illustration. Clusters of hexagonal components spread evenly over the whole board, signal traces connect the components of each cluster, and accent-colored power feeds run to each cluster from rows of contacts along the top and bottom edges.\n\n" +
			"All dimension flags use inches.",
		Args: cobra.NoArgs,
	}
	f := bindMotherboardFlags(cmd.Flags())
	cmd.RunE = func(cmd *cobra.Command, _ []string) error {
		opts, err := f.options()
		if err != nil {
			return err
		}
		// An explicit count must fit, even if it equals the default.
		opts.Generator.ExactTopPowerSources = exactCount(cmd, "top-power-source-count", opts.Generator.TopPowerSourceCount, motherboard.DefaultOptions().TopPowerSourceCount)
		opts.Generator.ExactBottomPowerSources = exactCount(cmd, "bottom-power-source-count", opts.Generator.BottomPowerSourceCount, motherboard.DefaultOptions().BottomPowerSourceCount)
		svgText, err := motherboard.GenerateContext(optflags.NoticeContext(cmd), opts.Generator)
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

// exactCount reports whether the user set the flag of a contact count to its
// default value. The generator already treats every other count as exact.
func exactCount(cmd *cobra.Command, flag string, count, defaultCount int) bool {
	return cmd.Flags().Changed(flag) && count == defaultCount
}
