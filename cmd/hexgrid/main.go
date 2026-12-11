// Command hexgrid generates hexagonal artwork as SVG files, and it serves web
// interfaces for the generators.
//
// All dimensional options are expressed in inches, except the label font size,
// which is expressed in points.
package main

import (
	"fmt"
	"os"
	"strconv"

	"github.com/spf13/cobra"
)

// randomSeedText is the value of --seed that asks the generator to choose a seed.
const randomSeedText = "random"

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
	root.AddCommand(newCircuitCommand(), newPCBCommand(), newDistrictCommand(), newTruchetCommand(), newDrainageCommand(), newDendriteCommand(), newVaultCommand(), newSigilCommand(), newServeCommand())
	return root
}

// parseSeed parses the value of --seed. It returns nil for randomSeedText.
func parseSeed(value string) (*int64, error) {
	if value == randomSeedText {
		return nil, nil
	}
	seed, err := strconv.ParseInt(value, 10, 64)
	if err != nil {
		return nil, fmt.Errorf("--seed must be an integer or '%s': %w", randomSeedText, err)
	}
	return &seed, nil
}

func main() {
	// Cobra prints the error message before Execute returns it.
	if err := newRootCommand().Execute(); err != nil {
		os.Exit(1)
	}
}
