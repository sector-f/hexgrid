// Package pcbcmd implements the pcb subcommand of hexgrid, which generates PCB
// artwork and writes it to an SVG file.
package pcbcmd

import (
	"errors"
	"fmt"
	"os"

	"github.com/sector-f/hexgrid/cmd/hexgrid/internal/flagvalue"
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
	flags.Float64VarP(&opts.Generator.Width, "width", "W", opts.Generator.Width, "Canvas width in inches.")
	flags.Float64VarP(&opts.Generator.Height, "height", "H", opts.Generator.Height, "Canvas height in inches.")
	flags.StringVar(&opts.Generator.BaseColor, "base-color", opts.Generator.BaseColor, "Color for ordinary components, source contacts, and signal traces.")
	flags.StringVar(&opts.Generator.GridColor, "grid-color", opts.Generator.GridColor, "Background hexagon grid color; defaults to --base-color.")
	flags.StringVar(&opts.Generator.AccentColor, "accent-color", opts.Generator.AccentColor, "Color exclusively for power feeds and connected power-entry cores.")
	flags.StringVar(&opts.Generator.Background, "background", opts.Generator.Background, "Canvas background fill; use 'none' or 'transparent' for no fill.")
	flags.BoolVar(&opts.Generator.BaseGlow, "base-glow", opts.Generator.BaseGlow, "Enable neon glow on base-color components and signal traces.")
	flags.Float64Var(&opts.Generator.BaseGlowBlurRadius, "base-glow-blur-radius", opts.Generator.BaseGlowBlurRadius, "Base-color neon glow Gaussian blur radius, in inches.")
	flags.Float64Var(&opts.Generator.BaseGlowOpacity, "base-glow-opacity", opts.Generator.BaseGlowOpacity, "Base-color neon glow opacity from 0 to 1.")
	flags.BoolVar(&opts.Generator.AccentGlow, "accent-glow", opts.Generator.AccentGlow, "Enable neon glow on accent-color power and inter-cluster traces.")
	flags.Float64Var(&opts.Generator.AccentGlowBlurRadius, "accent-glow-blur-radius", opts.Generator.AccentGlowBlurRadius, "Accent-color neon glow Gaussian blur radius, in inches.")
	flags.Float64Var(&opts.Generator.AccentGlowOpacity, "accent-glow-opacity", opts.Generator.AccentGlowOpacity, "Accent-color neon glow opacity from 0 to 1.")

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

	flags.Float64Var(&opts.Generator.Pitch, "pitch", opts.Generator.Pitch, "Center-to-center spacing of neighboring grid positions, in inches.")
	flags.Float64Var(&opts.Generator.ComponentRadius, "component-radius", opts.Generator.ComponentRadius, "Base cluster-component circumradius and fallback for cluster radius bounds, in inches.")
	flags.Float64Var(&opts.Generator.PowerSourceComponentRadius, "power-source-component-radius", opts.Generator.PowerSourceComponentRadius, "Fixed circumradius for physical power-source contacts, in inches.")
	flags.Float64Var(&opts.Generator.ComponentMinRadius, "component-min-radius", opts.Generator.ComponentMinRadius, "Minimum randomized cluster-component circumradius, in inches; zero falls back to --component-radius.")
	flags.Float64Var(&opts.Generator.ComponentMaxRadius, "component-max-radius", opts.Generator.ComponentMaxRadius, "Maximum randomized cluster-component circumradius, in inches; zero falls back to --component-radius.")
	flags.Float64Var(&opts.Generator.ComponentStrokeWidth, "component-stroke-width", opts.Generator.ComponentStrokeWidth, "Component outline width, in inches.")
	flags.Float64Var(&opts.Generator.ComponentMiddleHexagonScale, "component-middle-hexagon-scale", opts.Generator.ComponentMiddleHexagonScale, "Middle component hexagon size as a fraction of the outer radius.")
	flags.Float64Var(&opts.Generator.ComponentInnerHexagonScale, "component-inner-hexagon-scale", opts.Generator.ComponentInnerHexagonScale, "Inner component hexagon size as a fraction of the outer radius.")

	flags.Float64Var(&opts.Generator.TraceStrokeWidth, "trace-stroke-width", opts.Generator.TraceStrokeWidth, "Signal trace width, in inches.")
	flags.Float64Var(&opts.Generator.TraceSpacing, "trace-spacing", opts.Generator.TraceSpacing, "Perpendicular centerline spacing between parallel traces, in inches.")
	flags.Float64Var(&opts.Generator.NodeRadius, "node-radius", opts.Generator.NodeRadius, "Radius of hollow terminal pads, in inches.")

	flags.BoolVar(&opts.Generator.ShowBackgroundGrid, "show-background-grid", opts.Generator.ShowBackgroundGrid, "Draw the background hexagonal grid.")
	flags.BoolVar(&opts.Generator.OmitPartialGridHexagons, "omit-partial-grid-hexagons", opts.Generator.OmitPartialGridHexagons, "Omit background hexagons whose outlines would be clipped by the canvas edge.")
	flags.Float64Var(&opts.Generator.GridRadius, "grid-radius", opts.Generator.GridRadius, "Circumradius of background grid hexagons, in inches.")
	flags.Float64Var(&opts.Generator.GridStrokeWidth, "grid-stroke-width", opts.Generator.GridStrokeWidth, "Background grid outline width, in inches; zero disables grid outlines.")

	flags.IntVar(&opts.Generator.TopPowerSourceCount, "top-power-source-count", opts.Generator.TopPowerSourceCount, "Number of potential power-source positions along the top edge.")
	flags.IntVar(&opts.Generator.BottomPowerSourceCount, "bottom-power-source-count", opts.Generator.BottomPowerSourceCount, "Number of potential power-source positions along the bottom edge.")
	f.powerSourceSpacing = string(opts.Generator.PowerSourceSpacing)
	flags.StringVar(&f.powerSourceSpacing, "power-source-spacing", f.powerSourceSpacing, "Spacing between active contacts: 'separated' leaves an empty position between them; 'adjacent' permits neighbors.")
	f.powerSourceStyle = string(opts.Generator.PowerSourceStyle)
	flags.StringVar(&f.powerSourceStyle, "power-source-style", f.powerSourceStyle, "Base-layer style for rendered power contacts: 'single', 'double', or 'filled'.")
	flags.BoolVar(&opts.Generator.ConstrainComponentsToPowerSourceSpan, "constrain-components-to-power-source-span", opts.Generator.ConstrainComponentsToPowerSourceSpan, "Keep ordinary components and their traces horizontally between the leftmost and rightmost active power sources.")
	flags.BoolVar(&opts.Generator.ConstrainLayoutToPowerSourceTrapezoid, "constrain-layout-to-power-source-trapezoid", opts.Generator.ConstrainLayoutToPowerSourceTrapezoid, "Keep components and all routes inside the trapezoid bounded by the top and bottom power-source rows.")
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
		svgText, _, _, err := pcb.Generate(opts.Generator)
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
