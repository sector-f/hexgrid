// Package vaultcmd implements the vault subcommand of hexgrid, which generates
// a data-vault map and writes it to an SVG file.
package vaultcmd

import (
	"errors"
	"fmt"
	"os"

	"github.com/sector-f/hexgrid/cmd/hexgrid/internal/flagvalue"
	"github.com/sector-f/hexgrid/cmd/hexgrid/internal/optflags"
	"github.com/sector-f/hexgrid/generators/vault"
	"github.com/sector-f/hexgrid/view"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

// vaultCLIOptions contains the settings of the vault subcommand. Output
// belongs here rather than in vault.Options because the generator returns
// SVG text and performs no file I/O.
type vaultCLIOptions struct {
	// Output is the path where the subcommand writes the generated SVG.
	Output string
	// Generator contains the settings used to generate the SVG contents.
	Generator vault.Options
}

// vaultFlags holds the values of the vault subcommand's flags.
type vaultFlags struct {
	// cli receives the flags that need no further parsing.
	cli vaultCLIOptions
	// seed is the raw value of --seed, which the options method parses.
	seed string
}

// bindVaultFlags defines the vault flags on flags and returns the struct
// that the flags write into.
func bindVaultFlags(flags *pflag.FlagSet) *vaultFlags {
	f := &vaultFlags{cli: vaultCLIOptions{Output: "vault.svg", Generator: vault.DefaultOptions()}}
	opts := &f.cli.Generator

	flags.StringVarP(&f.cli.Output, "output", "o", f.cli.Output, "Output SVG filename.")
	optflags.BindCanvas(flags, &opts.Canvas)
	optflags.BindOutline(flags, &opts.Canvas)
	optflags.BindPalette(flags, &opts.Palette, "Color of the vault walls, the maze walls, and the trunk lines.", "Color of the intrusion routes.")
	optflags.BindLattice(flags, &opts.Lattice)
	optflags.BindBackgroundGrid(flags, &opts.BackgroundGrid)

	flags.IntVar(&opts.VaultCount, "vault-count", opts.VaultCount, "Number of vaults (1-8). The generator places fewer if the canvas has no room for more.")
	flags.IntVar(&opts.Walls, "walls", opts.Walls, "Number of concentric walls around each core (1-8).")
	flags.IntVar(&opts.GatesPerWall, "gates-per-wall", opts.GatesPerWall, "Number of gates, which are openings, in each wall (1-4).")
	flags.IntVar(&opts.WallLines, "wall-lines", opts.WallLines, "Number of parallel traces in each wall (1-3).")
	flags.IntVar(&opts.CorridorStep, "corridor-step", opts.CorridorStep, "Side length in lattice steps of the triangles that form the maze, which sets the width of the passages (2-4).")
	flags.Float64Var(&opts.Straightness, "straightness", opts.Straightness, "Probability from 0 to 1 that the maze continues a passage straight ahead.")
	flags.IntVar(&opts.IntrusionRoutes, "intrusion-routes", opts.IntrusionRoutes, "Number of vaults (0-8) that get an intrusion route from the canvas edge through the maze to the core. Pass 0 to leave ordinary mazes.")
	flags.IntVar(&opts.TrunksPerVault, "trunks-per-vault", opts.TrunksPerVault, "Best-effort number of trunk lines (0-6) that end at each vault. Pass 0 to omit the trunk lines.")
	flags.IntVar(&opts.TrunkLines, "trunk-lines", opts.TrunkLines, "Number of parallel traces in each trunk line (1-3).")

	flags.StringVar(&f.seed, "seed", flagvalue.RandomSeedText, "Integer seed for reproducible output, or 'random' for a different map each run.")
	return f
}

// options returns the settings that the parsed flags describe. The caller must
// parse the flag set that bindVaultFlags received before it calls options.
func (f *vaultFlags) options() (vaultCLIOptions, error) {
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

// NewCommand builds the vault subcommand.
func NewCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "vault",
		Short: "Generate an SVG that resembles a map of data vaults",
		Long: "Generate a randomized map of data vaults. Each vault is a core inside concentric hexagonal walls, and a maze fills the bands between the walls. The passages of the maze are the open space between its walls, and gates are openings in the walls. Intrusion routes in the accent color run from the canvas edge, through an opening in a vault's outer wall and along the passages, to the core. Trunk lines connect several vaults.\n\n" +
			"All dimension flags use inches.",
		Args: cobra.NoArgs,
	}
	f := bindVaultFlags(cmd.Flags())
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
		scene, err := vault.GenerateScene(cmd.Context(), opts.Generator)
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
