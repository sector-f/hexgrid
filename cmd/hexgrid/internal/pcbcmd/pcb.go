// Package pcbcmd implements the pcb subcommand of hexgrid, which generates PCB
// artwork and writes it to an SVG file.
package pcbcmd

import (
	"errors"
	"fmt"
	"os"

	"github.com/sector-f/hexgrid/cmd/hexgrid/internal/flagvalue"
	"github.com/sector-f/hexgrid/cmd/hexgrid/internal/optflags"
	"github.com/sector-f/hexgrid/generators/pcb"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

// pcbCLIOptions contains the settings of the pcb subcommand. Output belongs here
// rather than in pcb.Options because the generator returns SVG text and performs no
// file I/O.
type pcbCLIOptions struct {
	// Output is the path where the subcommand writes the generated SVG.
	Output string
	// Generator contains the settings used to generate the SVG contents.
	Generator pcb.Options
}

// defaultPCBCLIOptions returns the command-line defaults, including the output filename.
func defaultPCBCLIOptions() pcbCLIOptions {
	return pcbCLIOptions{Output: "pcb.svg", Generator: pcb.DefaultOptions()}
}

// pcbFlags holds the values of the pcb subcommand's flags.
type pcbFlags struct {
	// cli receives the flags that need no further parsing.
	cli pcbCLIOptions

	// The options method converts the following raw flag values.
	seed               string
	powerSourceSpacing string
	powerSourceStyle   string
}

// bindPCBFlags defines the pcb flags on flags and returns the struct that the flags
// write into.
func bindPCBFlags(flags *pflag.FlagSet) *pcbFlags {
	f := &pcbFlags{cli: defaultPCBCLIOptions()}
	opts := &f.cli

	flags.StringVarP(&opts.Output, "output", "o", opts.Output, "Output SVG filename.")
	optflags.BindPointyCanvas(flags, &opts.Generator.Canvas)
	optflags.BindOutline(flags, &opts.Generator.Canvas)
	optflags.BindPalette(flags, &opts.Generator.Palette, "Color for ordinary components, source contacts, and signal traces.", "Color exclusively for power feeds and connected power-entry cores.")
	optflags.BindLattice(flags, &opts.Generator.Lattice)
	optflags.BindBackgroundGrid(flags, &opts.Generator.BackgroundGrid)
	optflags.BindFrame(flags, &opts.Generator.FrameOptions, "CLUSTERS", "COMPONENTS", "CONTACTS", "POWER FEEDS", "LINKS")

	flags.IntVar(&opts.Generator.ComponentCount, "component-count", opts.Generator.ComponentCount, "Number of ordinary components placed in clusters, excluding power-source contacts.")
	flags.IntVar(&opts.Generator.ClusterCount, "cluster-count", opts.Generator.ClusterCount, "Number of major component clusters.")
	flags.IntVar(&opts.Generator.MinComponentsPerCluster, "min-components-per-cluster", opts.Generator.MinComponentsPerCluster, "Minimum number of ordinary components in each cluster.")
	flags.IntVar(&opts.Generator.MinPowerSourcesPerCluster, "min-power-sources-per-cluster", opts.Generator.MinPowerSourcesPerCluster, "Minimum number of active power feeds per cluster; 0 permits unpowered clusters.")
	flags.IntVar(&opts.Generator.MaxPowerSourcesPerCluster, "max-power-sources-per-cluster", opts.Generator.MaxPowerSourcesPerCluster, "Maximum number of active power feeds per cluster (up to 6).")
	flags.IntVar(&opts.Generator.Connections, "connections", opts.Generator.Connections, "Target number of additional intra-cluster signal trace bundles.")
	flags.IntVar(&opts.Generator.DecorativeTraceCount, "decorative-trace-count", opts.Generator.DecorativeTraceCount, "Best-effort target number of decorative traces; zero disables them.")
	flags.IntVar(&opts.Generator.DecorativeTraceMinLength, "decorative-trace-min-length", opts.Generator.DecorativeTraceMinLength, "Minimum decorative trace length in grid steps (3-100).")
	flags.IntVar(&opts.Generator.DecorativeTraceMaxLength, "decorative-trace-max-length", opts.Generator.DecorativeTraceMaxLength, "Maximum decorative trace length in grid steps (3-100).")
	flags.IntVar(&opts.Generator.DecorativeTraceMaxBends, "decorative-trace-max-bends", opts.Generator.DecorativeTraceMaxBends, "Maximum number of bends per decorative trace (1-10).")
	flags.BoolVar(&opts.Generator.InterClusterTraces, "inter-cluster-traces", opts.Generator.InterClusterTraces, "Enable optional randomized accent-colored traces between clusters.")
	flags.IntVar(&opts.Generator.ComponentBranchCount, "component-branch-count", opts.Generator.ComponentBranchCount, "Best-effort number of branch traces that leave a cluster component beside an inter-cluster trace or routed signal trace, split from it at one of its bends, and end at another component; zero disables them.")
	flags.IntVar(&opts.Generator.PadBranchCount, "pad-branch-count", opts.Generator.PadBranchCount, "Best-effort number of branch traces that leave a cluster component beside an inter-cluster trace or routed signal trace, split from it at one of its bends, and end at a terminal pad on an empty cell; zero disables them.")
	flags.IntVar(&opts.Generator.MaxParallel, "max-parallel", opts.Generator.MaxParallel, "Maximum requested tracks per bundle (1-3); bundles automatically use fewer tracks to fit their endpoints.")
	flags.IntVar(&opts.Generator.RouteAttempts, "route-attempts", opts.Generator.RouteAttempts, "Randomized power-feed routing passes per placement.")
	flags.IntVar(&opts.Generator.GenerationAttempts, "generation-attempts", opts.Generator.GenerationAttempts, "Complete board-generation attempts using deterministic fallback seeds (includes the first seed).")

	flags.Float64Var(&opts.Generator.ComponentRadius, "component-radius", opts.Generator.ComponentRadius, "Base cluster-component circumradius and fallback for cluster radius bounds, in inches.")
	flags.Float64Var(&opts.Generator.PowerSourceComponentRadius, "power-source-component-radius", opts.Generator.PowerSourceComponentRadius, "Fixed circumradius for physical power-source contacts, in inches.")
	flags.Float64Var(&opts.Generator.ComponentMinRadius, "component-min-radius", opts.Generator.ComponentMinRadius, "Minimum randomized cluster-component circumradius, in inches; zero falls back to --component-radius.")
	flags.Float64Var(&opts.Generator.ComponentMaxRadius, "component-max-radius", opts.Generator.ComponentMaxRadius, "Maximum randomized cluster-component circumradius, in inches; zero falls back to --component-radius.")

	flags.BoolVar(&opts.Generator.OmitPartialGridHexagons, "omit-partial-grid-hexagons", opts.Generator.OmitPartialGridHexagons, "Omit background hexagons whose outlines would be clipped by the canvas edge.")

	flags.IntVar(&opts.Generator.TopPowerSourceCount, "top-power-source-count", opts.Generator.TopPowerSourceCount, "Number of potential power-source positions along the top edge.")
	flags.IntVar(&opts.Generator.BottomPowerSourceCount, "bottom-power-source-count", opts.Generator.BottomPowerSourceCount, "Number of potential power-source positions along the bottom edge.")
	f.powerSourceSpacing = string(opts.Generator.PowerSourceSpacing)
	flags.StringVar(&f.powerSourceSpacing, "power-source-spacing", f.powerSourceSpacing, "Spacing between active contacts: 'separated' leaves an empty position between them; 'adjacent' permits neighbors.")
	f.powerSourceStyle = string(opts.Generator.PowerSourceStyle)
	flags.StringVar(&f.powerSourceStyle, "power-source-style", f.powerSourceStyle, "Base-layer style for rendered power contacts: 'single' or 'double'.")
	flags.BoolVar(&opts.Generator.ConstrainComponentsToPowerSourceSpan, "constrain-components-to-power-source-span", opts.Generator.ConstrainComponentsToPowerSourceSpan, "Keep ordinary components and their traces horizontally between the leftmost and rightmost active power sources.")
	flags.Float64Var(&opts.Generator.ConnectorInset, "connector-inset", opts.Generator.ConnectorInset, "Requested gap between each enabled power-source row and its nearest canvas edge, in inches.")

	flags.StringVar(&f.seed, "seed", flagvalue.RandomSeedText, "Integer seed for reproducible output, or 'random' for a different pattern each run.")
	return f
}

// options returns the settings that the parsed flags describe. The caller must
// parse flags, which is the set that bindPCBFlags received, before it calls
// options.
func (f *pcbFlags) options(_ *pflag.FlagSet) (pcbCLIOptions, error) {
	opts := f.cli
	if opts.Output == "" {
		return opts, errors.New("--output cannot be empty")
	}
	opts.Generator.PowerSourceSpacing = pcb.PowerSourceSpacing(f.powerSourceSpacing)
	opts.Generator.PowerSourceStyle = pcb.PowerSourceStyle(f.powerSourceStyle)
	seed, err := flagvalue.ParseSeed(f.seed)
	if err != nil {
		return opts, err
	}
	opts.Generator.Seed = seed
	return opts, nil
}

// NewCommand builds the pcb subcommand.
func NewCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "pcb",
		Short: "Generate a PCB-inspired SVG",
		Long: "Generate a randomized PCB-inspired illustration with clustered hexagonal components, local signal traces, and top/bottom power-source rows.\n\n" +
			"All dimension flags use inches.",
		Args: cobra.NoArgs,
	}
	f := bindPCBFlags(cmd.Flags())
	cmd.RunE = func(cmd *cobra.Command, _ []string) error {
		opts, err := f.options(cmd.Flags())
		if err != nil {
			return err
		}
		// An explicit count must fit, even if it equals the default.
		opts.Generator.ExactTopPowerSources = exactCount(cmd, "top-power-source-count", opts.Generator.TopPowerSourceCount, pcb.DefaultOptions().TopPowerSourceCount)
		opts.Generator.ExactBottomPowerSources = exactCount(cmd, "bottom-power-source-count", opts.Generator.BottomPowerSourceCount, pcb.DefaultOptions().BottomPowerSourceCount)
		svgText, _, _, err := pcb.GenerateContext(optflags.NoticeContext(cmd), opts.Generator)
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
