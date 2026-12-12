// Command hexgrid generates hexagonal artwork as SVG files, and it serves web
// interfaces for the generators.
//
// All dimensional options are expressed in inches, except the label font size,
// which is expressed in points.
package main

import (
	"os"

	"github.com/sector-f/hexgrid/cmd/hexgrid/internal/servecmd"
	"github.com/spf13/cobra"
)

// newRootCommand builds the hexgrid command and its subcommands. Each call returns
// a new command tree that holds its own flag values.
func newRootCommand() *cobra.Command {
	root := &cobra.Command{
		Use:   "hexgrid",
		Short: "Generate hexagonal artwork as SVG",
		Long:  "hexgrid generates hexagonal circuit-board, PCB, district-map, Truchet-tile, drainage-network, dendrite, data-vault, and sigil artwork as SVG files.",
		// Cobra would otherwise print the flag list when generation or file
		// output fails.
		SilenceUsage:      true,
		CompletionOptions: cobra.CompletionOptions{DisableDefaultCmd: true},
	}
	root.AddCommand(newCircuitCommand(), newPCBCommand(), newDistrictCommand(), newTruchetCommand(), newDrainageCommand(), newDendriteCommand(), newVaultCommand(), newSigilCommand(), servecmd.NewCommand())
	return root
}

func main() {
	// Cobra prints the error message before Execute returns it.
	if err := newRootCommand().Execute(); err != nil {
		os.Exit(1)
	}
}
