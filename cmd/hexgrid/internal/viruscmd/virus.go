// Package viruscmd implements the virus subcommand of hexgrid, which simulates
// a virus spreading through a computer network and writes the result to an SVG
// file.
package viruscmd

import (
	"errors"
	"fmt"
	"os"

	"github.com/sector-f/hexgrid/cmd/hexgrid/internal/flagvalue"
	"github.com/sector-f/hexgrid/cmd/hexgrid/internal/optflags"
	"github.com/sector-f/hexgrid/generators/virus"
	"github.com/sector-f/hexgrid/view"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

// virusCLIOptions contains the settings of the virus subcommand. Output belongs
// here rather than in virus.Options because the generator returns SVG text and
// performs no file I/O.
type virusCLIOptions struct {
	// Output is the path where the subcommand writes the generated SVG.
	Output string
	// Generator contains the settings used to generate the SVG contents.
	Generator virus.Options
}

// virusFlags holds the values of the virus subcommand's flags.
type virusFlags struct {
	// cli receives the flags that need no further parsing.
	cli virusCLIOptions
	// seed is the raw value of --seed, which the options method parses.
	seed string
}

// bindVirusFlags defines the virus flags on flags and returns the struct that
// the flags write into.
func bindVirusFlags(flags *pflag.FlagSet) *virusFlags {
	f := &virusFlags{cli: virusCLIOptions{Output: "virus.svg", Generator: virus.DefaultOptions()}}
	opts := &f.cli.Generator

	flags.StringVarP(&f.cli.Output, "output", "o", f.cli.Output, "Output SVG filename.")
	optflags.BindCanvas(flags, &opts.Canvas)
	optflags.BindOutline(flags, &opts.Canvas)
	optflags.BindPalette(flags, &opts.Palette, "Color of the network: the devices and the links that the virus has not used.", "Color of the virus; a hex color also yields lighter recent and darker old infections.")
	optflags.BindLattice(flags, &opts.Lattice)
	optflags.BindBackgroundGrid(flags, &opts.BackgroundGrid)

	flags.IntVar(&opts.Subnets, "subnets", opts.Subnets, "Number of subnets to place; fewer if the canvas has no room for more.")
	flags.BoolVar(&opts.GrowFromCenter, "grow-from-center", opts.GrowFromCenter, "Grow the subnets outward from the core instead of spreading them over the whole canvas.")
	flags.IntVar(&opts.MinDevices, "min-devices", opts.MinDevices, "Minimum number of devices in each subnet, including its firewall and distribution switch (at least 2).")
	flags.IntVar(&opts.MaxDevices, "max-devices", opts.MaxDevices, "Maximum number of devices in each subnet; each subnet holds a random number in the range, as far as they fit.")
	flags.Float64Var(&opts.IoTReduction, "iot-reduction", opts.IoTReduction, "Fraction (0-1) of the printers, cameras, and sensors to replace with other devices.")
	flags.Float64Var(&opts.DeviceSpacing, "device-spacing", opts.DeviceSpacing, "Smallest extra clearance between the outlines of any two devices, in inches.")
	flags.IntVar(&opts.Steps, "steps", opts.Steps, "Number of simulation steps since the first infection.")
	flags.Float64Var(&opts.Virulence, "virulence", opts.Virulence, "Factor for the chance that an infected device infects a neighbor in each step.")
	flags.BoolVar(&opts.AgeRings, "age-rings", opts.AgeRings, "Draw larger overlays with more rings inside the devices that the virus infected earlier.")
	flags.BoolVar(&opts.FlowLines, "flow-lines", opts.FlowLines, "Draw the links that carried the virus with more traces where they infected more devices.")
	flags.BoolVar(&opts.Packets, "packets", opts.Packets, "Draw a stub beside each link that is carrying the virus toward a clean device.")
	flags.BoolVar(&opts.Heat, "heat", opts.Heat, "Draw recent infections brighter and old infections darker.")
	flags.BoolVar(&opts.SubnetLabels, "subnet-labels", opts.SubnetLabels, "Label the core, the routers, and the firewalls with address ranges that follow the backbone, where the labels fit.")
	flags.StringVar(&opts.OriginLabel, "origin-label", opts.OriginLabel, "Text of the label beside the device where the outbreak started, where the label fits; an empty text leaves the device unlabeled.")
	flags.BoolVar(&opts.HostLabels, "host-labels", opts.HostLabels, "Label the switches and the databases with host names after their subnet's own /24, where the labels fit.")
	flags.StringVar(&opts.LabelFont, "label-font", opts.LabelFont, "Label font family.")
	flags.Float64Var(&opts.LabelFontSize, "label-font-size", opts.LabelFontSize, "Label font size in points.")

	flags.StringVar(&f.seed, "seed", flagvalue.RandomSeedText, "Integer seed for reproducible output, or 'random' for a different image each run.")
	return f
}

// options returns the settings that the parsed flags describe. The caller must
// parse the flag set that bindVirusFlags received before it calls options.
func (f *virusFlags) options() (virusCLIOptions, error) {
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

// NewCommand builds the virus subcommand.
func NewCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "virus",
		Short: "Generate an SVG of a virus spreading through a network",
		Long: "Simulate a computer virus spreading through a network. The generator divides the canvas into subnets, fills each subnet with switches, servers, workstations, and smaller devices, and links the subnets to a core router. It then infects one workstation and lets the virus spread for --steps steps. The image shows how long ago each device was infected, which links carried the virus, and the payloads that are still on their way. With the same seed, a larger --steps shows the same outbreak later on.\n\n" +
			"All dimension flags use inches.",
		Args: cobra.NoArgs,
	}
	f := bindVirusFlags(cmd.Flags())
	v := optflags.BindView(cmd.Flags())
	cmd.RunE = func(cmd *cobra.Command, _ []string) error {
		opts, err := f.options()
		if err != nil {
			return err
		}
		viewOptions, err := v.Options()
		if err != nil {
			return err
		}
		scene, err := virus.GenerateScene(cmd.Context(), opts.Generator)
		if err != nil {
			return err
		}
		svgText, err := view.Render(scene, viewOptions)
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
