// Package consolecmd implements the console subcommand of hexgrid, which
// generates a control console and writes it to an SVG file.
package consolecmd

import (
	"github.com/sector-f/hexgrid/cmd/hexgrid/internal/flagvalue"
	"github.com/sector-f/hexgrid/cmd/hexgrid/internal/optflags"
	"github.com/sector-f/hexgrid/cmd/hexgrid/internal/sceneoutput"
	"github.com/sector-f/hexgrid/generators/console"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

// consoleCLIOptions contains the settings of the console subcommand. Files
// belongs here rather than in console.Options because the generator returns SVG
// text and performs no file I/O.
type consoleCLIOptions struct {
	// Files holds the paths of the files that the subcommand writes.
	sceneoutput.Files
	// Generator contains the settings used to generate the SVG contents.
	Generator console.Options
}

// consoleFlags holds the values of the console subcommand's flags.
type consoleFlags struct {
	// cli receives the flags that need no further parsing.
	cli consoleCLIOptions
	// seed is the raw value of --seed, which the options method parses.
	seed string
}

// bindConsoleFlags defines the console flags on flags and returns the struct
// that the flags write into.
func bindConsoleFlags(flags *pflag.FlagSet) *consoleFlags {
	f := &consoleFlags{cli: consoleCLIOptions{Files: sceneoutput.Files{Output: "console.svg"}, Generator: console.DefaultOptions()}}
	opts := &f.cli.Generator

	f.cli.Bind(flags)
	optflags.BindFixedCanvas(flags, &opts.Canvas)
	optflags.BindOutline(flags, &opts.Canvas)
	optflags.BindPalette(flags, &opts.Palette, "Color of most panels.", "Color of the panels on alert, and of a few parts of the other panels.")
	optflags.BindLattice(flags, &opts.Lattice)
	optflags.BindBackgroundGrid(flags, &opts.BackgroundGrid)
	optflags.BindFrame(flags, &opts.FrameOptions, "PANELS", "POWERED", "ON ALERT", "LAYOUT")

	flags.StringVar(&opts.Arrangement, "arrangement", opts.Arrangement, "Arrangement of the panels: 'mosaic', 'hero', 'core', 'cockpit', 'rack', or 'auto', which lets the seed choose.")
	flags.IntVar(&opts.PanelCount, "panel-count", opts.PanelCount, "Approximate number of panels.")
	flags.IntVar(&opts.Gap, "gap", opts.Gap, "Distance between the panels, in lattice rows (2-10).")
	flags.StringVar(&opts.Wiring, "wiring", opts.Wiring, "Ribbons of traces between the panels: 'patch-bays' wires the panels to patch bays, 'all' wires every panel to its neighbors, and 'none' draws no ribbons.")
	flags.IntVar(&opts.RibbonLines, "ribbon-lines", opts.RibbonLines, "Number of traces in each ribbon (1-6). A ribbon has fewer if there is no room.")
	flags.StringVar(&opts.MainDisplay, "main-display", opts.MainDisplay, "Contents of the largest panel: 'radar', 'diagram', 'scopes', or 'auto', which lets the seed choose. A rack has no main display.")
	flags.Float64Var(&opts.MinAccentShare, "min-accent-share", opts.MinAccentShare, "Smallest share of the powered area that uses the accent color, from 0 to 1.")
	flags.Float64Var(&opts.MaxAccentShare, "max-accent-share", opts.MaxAccentShare, "Largest share of the powered area that uses the accent color, from 0 to 1.")
	flags.Float64Var(&opts.MinUnpoweredShare, "min-unpowered-share", opts.MinUnpoweredShare, "Smallest share of the panels that have no power, from 0 to 1.")
	flags.Float64Var(&opts.MaxUnpoweredShare, "max-unpowered-share", opts.MaxUnpoweredShare, "Largest share of the panels that have no power, from 0 to 1.")
	flags.IntVar(&opts.ButtonWeight, "button-weight", opts.ButtonWeight, "How often a panel shows large buttons, relative to the other kinds of instruments.")
	flags.IntVar(&opts.KeypadWeight, "keypad-weight", opts.KeypadWeight, "How often a panel shows keypads, relative to the other kinds of instruments.")
	flags.IntVar(&opts.LampWeight, "lamp-weight", opts.LampWeight, "How often a panel shows rows of lamps, relative to the other kinds of instruments.")
	flags.IntVar(&opts.MeterWeight, "meter-weight", opts.MeterWeight, "How often a panel shows level meters, relative to the other kinds of instruments.")
	flags.IntVar(&opts.BarWeight, "bar-weight", opts.BarWeight, "How often a panel shows horizontal bars, relative to the other kinds of instruments.")
	flags.IntVar(&opts.SliderWeight, "slider-weight", opts.SliderWeight, "How often a panel shows sliders, relative to the other kinds of instruments.")
	flags.IntVar(&opts.ScopeWeight, "scope-weight", opts.ScopeWeight, "How often a panel shows line graphs, relative to the other kinds of instruments.")
	flags.IntVar(&opts.RadarWeight, "radar-weight", opts.RadarWeight, "How often a panel shows radar displays, relative to the other kinds of instruments.")
	flags.IntVar(&opts.DiagramWeight, "diagram-weight", opts.DiagramWeight, "How often a panel shows networks of components, relative to the other kinds of instruments.")
	flags.IntVar(&opts.LogWeight, "log-weight", opts.LogWeight, "How often a panel shows lines of text, relative to the other kinds of instruments.")
	flags.IntVar(&opts.VentWeight, "vent-weight", opts.VentWeight, "How often a panel shows ventilation slots, relative to the other kinds of instruments.")
	flags.IntVar(&opts.PatchWeight, "patch-weight", opts.PatchWeight, "How often a panel shows loose patch cords, relative to the other kinds of instruments. The 'patch-bays' wiring places its own patch bays instead.")
	flags.BoolVar(&opts.Labels, "labels", opts.Labels, "Give most of the larger panels a name.")
	flags.StringVar(&opts.LabelFont, "label-font", opts.LabelFont, "Label font family.")
	flags.Float64Var(&opts.LabelFontSize, "label-font-size", opts.LabelFontSize, "Label font size in points.")

	flags.Float64Var(&opts.Light.Lamps, "lamp-light", opts.Light.Lamps, "Brightness of the solid hexagons of the instruments and labels in --light-output, from 0 to 1.")
	flags.Float64Var(&opts.Light.Connectors, "connector-light", opts.Light.Connectors, "Brightness of the solid hexagons where the ribbons meet the panels in --light-output, from 0 to 1.")
	flags.Float64Var(&opts.Light.Panels, "panel-light", opts.Light.Panels, "Brightness of the shield or holo tiles in --light-output, from 0 to 1.")
	flags.Float64Var(&opts.Light.Edges, "edge-light", opts.Light.Edges, "Brightness of the edges of the panels in --light-output, from 0 to 1.")
	flags.Float64Var(&opts.Light.Lines, "line-light", opts.Light.Lines, "Brightness of the other lines in --light-output, from 0 to 1.")
	flags.Float64Var(&opts.Light.Unpowered, "unpowered-light", opts.Light.Unpowered, "Brightness of the panels without power in --light-output, from 0 to 1. Their color is dim, so even at 1 they are darker than the others.")

	flags.StringVar(&f.seed, "seed", flagvalue.RandomSeedText, "Integer seed for reproducible output, or 'random' for a different console each run.")
	return f
}

// options returns the settings that the parsed flags describe. The caller must
// parse the flag set that bindConsoleFlags received before it calls options.
func (f *consoleFlags) options() (consoleCLIOptions, error) {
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

// NewCommand builds the console subcommand.
func NewCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "console",
		Short: "Generate an SVG of a control console",
		Long: "Generate the randomized control console of an imaginary machine. Panels of different sizes hold instruments such as meters, scopes, and radar displays, and ribbons of traces wire the panels to patch bays.\n\n" +
			"All dimension flags use inches, except the label font size, which uses points.",
		Args: cobra.NoArgs,
	}
	f := bindConsoleFlags(cmd.Flags())
	cmd.RunE = func(cmd *cobra.Command, _ []string) error {
		opts, err := f.options()
		if err != nil {
			return err
		}
		scene, err := console.GenerateScene(optflags.NoticeContext(cmd), opts.Generator)
		if err != nil {
			return err
		}
		return opts.Write(scene, "console")
	}
	return cmd
}
