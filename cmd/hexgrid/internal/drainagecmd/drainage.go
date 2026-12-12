// Package drainagecmd implements the drainage subcommand of hexgrid, which
// generates a drainage network and writes it to an SVG file.
package drainagecmd

import (
	"errors"
	"fmt"
	"os"

	"github.com/sector-f/hexgrid/cmd/hexgrid/internal/flagvalue"
	"github.com/sector-f/hexgrid/generators/drainage"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

// drainageCLIOptions contains the settings of the drainage subcommand. Output
// belongs here rather than in drainage.Options because the generator returns
// SVG text and performs no file I/O.
type drainageCLIOptions struct {
	// Output is the path where the subcommand writes the generated SVG.
	Output string
	// Generator contains the settings used to generate the SVG contents.
	Generator drainage.Options
}

// drainageFlags holds the values of the drainage subcommand's flags.
type drainageFlags struct {
	// cli receives the flags that need no further parsing.
	cli drainageCLIOptions
	// seed is the raw value of --seed, which the options method parses.
	seed string
}

// bindDrainageFlags defines the drainage flags on flags and returns the struct
// that the flags write into.
func bindDrainageFlags(flags *pflag.FlagSet) *drainageFlags {
	f := &drainageFlags{cli: drainageCLIOptions{Output: "drainage.svg", Generator: drainage.DefaultOptions()}}
	opts := &f.cli.Generator

	flags.StringVarP(&f.cli.Output, "output", "o", f.cli.Output, "Output SVG filename.")
	flags.Float64VarP(&opts.Width, "width", "W", opts.Width, "Canvas width in inches.")
	flags.Float64VarP(&opts.Height, "height", "H", opts.Height, "Canvas height in inches.")
	flags.StringVar(&opts.Orientation, "orientation", opts.Orientation, "Hexagon orientation: 'pointy' or 'flat'.")
	flags.StringVar(&opts.BaseColor, "base-color", opts.BaseColor, "Color of most channels and of their components.")
	flags.StringVar(&opts.AccentColor, "accent-color", opts.AccentColor, "Color of the main stems.")
	flags.StringVar(&opts.GridColor, "grid-color", opts.GridColor, "Background hexagon grid color; defaults to --base-color.")
	flags.StringVar(&opts.Background, "background", opts.Background, "Canvas background fill; use 'none' or 'transparent' for no fill.")
	flags.BoolVar(&opts.BaseGlow, "base-glow", opts.BaseGlow, "Enable neon glow on the base-color channels and components.")
	flags.Float64Var(&opts.BaseGlowBlurRadius, "base-glow-blur-radius", opts.BaseGlowBlurRadius, "Base-color neon glow Gaussian blur radius, in inches.")
	flags.Float64Var(&opts.BaseGlowOpacity, "base-glow-opacity", opts.BaseGlowOpacity, "Base-color neon glow opacity from 0 to 1.")
	flags.BoolVar(&opts.AccentGlow, "accent-glow", opts.AccentGlow, "Enable neon glow on the main stems.")
	flags.Float64Var(&opts.AccentGlowBlurRadius, "accent-glow-blur-radius", opts.AccentGlowBlurRadius, "Accent-color neon glow Gaussian blur radius, in inches.")
	flags.Float64Var(&opts.AccentGlowOpacity, "accent-glow-opacity", opts.AccentGlowOpacity, "Accent-color neon glow opacity from 0 to 1.")

	flags.IntVar(&opts.OutletCount, "outlet-count", opts.OutletCount, "Number of outlets on the canvas edge (1-12).")
	flags.StringVar(&opts.OutletEdge, "outlet-edge", opts.OutletEdge, "Canvas edge that holds the outlets: 'any', 'top', 'bottom', 'left', or 'right'.")
	flags.IntVar(&opts.ChannelStep, "channel-step", opts.ChannelStep, "Number of lattice steps between two places where a channel can turn or branch (1-4).")
	flags.IntVar(&opts.ChannelThreshold, "channel-threshold", opts.ChannelThreshold, "Number of drainage cells that must drain through a cell before it holds a channel (1-1000).")
	flags.Float64Var(&opts.Roughness, "roughness", opts.Roughness, "Weight of the random noise in the terrain, from 0 to 1. Rough terrain makes the channels wind more.")
	flags.IntVar(&opts.MaxLines, "max-lines", opts.MaxLines, "Number of parallel traces in the channels of the highest stream order (1-3).")
	flags.IntVar(&opts.AccentRivers, "accent-rivers", opts.AccentRivers, "Number of basins, largest first, whose main stem uses the accent color (0-12).")

	flags.Float64Var(&opts.Pitch, "pitch", opts.Pitch, "Center-to-center spacing of neighboring grid positions, in inches.")
	flags.Float64Var(&opts.ComponentStrokeWidth, "component-stroke-width", opts.ComponentStrokeWidth, "Component outline width, in inches.")
	flags.Float64Var(&opts.ComponentMiddleHexagonScale, "component-middle-hexagon-scale", opts.ComponentMiddleHexagonScale, "Middle component hexagon size as a fraction of the outer radius.")
	flags.Float64Var(&opts.ComponentInnerHexagonScale, "component-inner-hexagon-scale", opts.ComponentInnerHexagonScale, "Inner component hexagon size as a fraction of the outer radius.")
	flags.Float64Var(&opts.TraceStrokeWidth, "trace-stroke-width", opts.TraceStrokeWidth, "Trace width, in inches.")
	flags.Float64Var(&opts.TraceSpacing, "trace-spacing", opts.TraceSpacing, "Perpendicular centerline spacing between parallel traces, in inches.")
	flags.Float64Var(&opts.NodeRadius, "node-radius", opts.NodeRadius, "Radius of the hollow terminal pads at the channel sources, in inches.")
	flags.BoolVar(&opts.ShowBackgroundGrid, "show-background-grid", opts.ShowBackgroundGrid, "Draw the background hexagonal grid.")
	flags.Float64Var(&opts.GridStrokeWidth, "grid-stroke-width", opts.GridStrokeWidth, "Background grid outline width, in inches.")

	flags.StringVar(&f.seed, "seed", flagvalue.RandomSeedText, "Integer seed for reproducible output, or 'random' for a different network each run.")
	return f
}

// options returns the settings that the parsed flags describe. The caller must
// parse the flag set that bindDrainageFlags received before it calls options.
func (f *drainageFlags) options() (drainageCLIOptions, error) {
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

// NewCommand builds the drainage subcommand.
func NewCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "drainage",
		Short: "Generate an SVG that resembles a drainage network",
		Long: "Generate a randomized drainage network. The generator builds a random terrain, lets every part of the canvas drain to a few outlets on the canvas edge, and draws the channels that collect the most flow. Each channel's number of parallel traces follows its Strahler stream order, and the main stem of each large basin uses the accent color.\n\n" +
			"All dimension flags use inches.",
		Args: cobra.NoArgs,
	}
	f := bindDrainageFlags(cmd.Flags())
	cmd.RunE = func(cmd *cobra.Command, _ []string) error {
		opts, err := f.options()
		if err != nil {
			return err
		}
		svgText, err := drainage.Generate(opts.Generator)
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
