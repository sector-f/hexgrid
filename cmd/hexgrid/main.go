// Command hexgrid generates hexagonal artwork as SVG files, it renders designs as
// lit screens, and it serves web interfaces for the generators.
//
// All dimensional options are expressed in inches, except the label font size,
// which is expressed in points, and the landscape generator's world, which is
// expressed in kilometers and meters.
package main

import (
	"os"

	"github.com/sector-f/hexgrid/cmd/hexgrid/internal/breakoutcmd"
	"github.com/sector-f/hexgrid/cmd/hexgrid/internal/circuitcmd"
	"github.com/sector-f/hexgrid/cmd/hexgrid/internal/citycmd"
	"github.com/sector-f/hexgrid/cmd/hexgrid/internal/collisioncmd"
	"github.com/sector-f/hexgrid/cmd/hexgrid/internal/consolecmd"
	"github.com/sector-f/hexgrid/cmd/hexgrid/internal/containmentcmd"
	"github.com/sector-f/hexgrid/cmd/hexgrid/internal/contourcmd"
	"github.com/sector-f/hexgrid/cmd/hexgrid/internal/corecmd"
	"github.com/sector-f/hexgrid/cmd/hexgrid/internal/dendritecmd"
	"github.com/sector-f/hexgrid/cmd/hexgrid/internal/districtcmd"
	"github.com/sector-f/hexgrid/cmd/hexgrid/internal/drainagecmd"
	"github.com/sector-f/hexgrid/cmd/hexgrid/internal/faultcmd"
	"github.com/sector-f/hexgrid/cmd/hexgrid/internal/hardwarecmd"
	"github.com/sector-f/hexgrid/cmd/hexgrid/internal/hivecmd"
	"github.com/sector-f/hexgrid/cmd/hexgrid/internal/kowlooncmd"
	"github.com/sector-f/hexgrid/cmd/hexgrid/internal/landscapecmd"
	"github.com/sector-f/hexgrid/cmd/hexgrid/internal/motherboardcmd"
	"github.com/sector-f/hexgrid/cmd/hexgrid/internal/pcbcmd"
	"github.com/sector-f/hexgrid/cmd/hexgrid/internal/pulsecmd"
	"github.com/sector-f/hexgrid/cmd/hexgrid/internal/rupturecmd"
	"github.com/sector-f/hexgrid/cmd/hexgrid/internal/screencmd"
	"github.com/sector-f/hexgrid/cmd/hexgrid/internal/serpentcmd"
	"github.com/sector-f/hexgrid/cmd/hexgrid/internal/servecmd"
	"github.com/sector-f/hexgrid/cmd/hexgrid/internal/sigilcmd"
	"github.com/sector-f/hexgrid/cmd/hexgrid/internal/stackcmd"
	"github.com/sector-f/hexgrid/cmd/hexgrid/internal/truchetcmd"
	"github.com/sector-f/hexgrid/cmd/hexgrid/internal/vaultcmd"
	"github.com/sector-f/hexgrid/cmd/hexgrid/internal/viruscmd"
	"github.com/sector-f/hexgrid/cmd/hexgrid/internal/voidcmd"
	"github.com/spf13/cobra"
)

// newRootCommand builds the hexgrid command and its subcommands. Each call returns
// a new command tree that holds its own flag values.
func newRootCommand() *cobra.Command {
	root := &cobra.Command{
		Use:   "hexgrid",
		Short: "Generate hexagonal artwork as SVG",
		Long:  "hexgrid generates hexagonal circuit-board, PCB, motherboard, routed-board, district-map, isometric-city, night-street, control-console, exploded-machine, display-wall, Truchet-tile, drainage-network, dendrite, data-vault, sigil, processor-core, dragon, honeycomb, topographic-map, landscape, fractured-substrate, ruptured-line, containment-machine, circuit-void, particle-collision, wavefront-interference, and network-outbreak artwork as SVG files. It can also render a design as a photo of a lit screen.",
		// Cobra would otherwise print the flag list when generation or file
		// output fails.
		SilenceUsage:      true,
		CompletionOptions: cobra.CompletionOptions{DisableDefaultCmd: true},
	}
	root.AddCommand(
		circuitcmd.NewCommand(),
		pcbcmd.NewCommand(),
		motherboardcmd.NewCommand(),
		breakoutcmd.NewCommand(),
		districtcmd.NewCommand(),
		citycmd.NewCommand(),
		kowlooncmd.NewCommand(),
		consolecmd.NewCommand(),
		stackcmd.NewCommand(),
		truchetcmd.NewCommand(),
		drainagecmd.NewCommand(),
		dendritecmd.NewCommand(),
		vaultcmd.NewCommand(),
		sigilcmd.NewCommand(),
		corecmd.NewCommand(),
		serpentcmd.NewCommand(),
		hivecmd.NewCommand(),
		contourcmd.NewCommand(),
		landscapecmd.NewCommand(),
		faultcmd.NewCommand(),
		rupturecmd.NewCommand(),
		containmentcmd.NewCommand(),
		voidcmd.NewCommand(),
		hardwarecmd.NewCommand(),
		collisioncmd.NewCommand(),
		pulsecmd.NewCommand(),
		viruscmd.NewCommand(),
		screencmd.NewCommand(),
		servecmd.NewCommand(),
	)
	return root
}

func main() {
	// Cobra prints the error message before Execute returns it.
	if err := newRootCommand().Execute(); err != nil {
		os.Exit(1)
	}
}
