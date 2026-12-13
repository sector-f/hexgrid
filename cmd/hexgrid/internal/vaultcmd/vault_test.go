package vaultcmd

import (
	"testing"

	"github.com/sector-f/hexgrid/generators/vault"
	"github.com/spf13/pflag"
)

// parseVaultArgs parses args in the way that the vault subcommand does.
func parseVaultArgs(args []string) (vaultCLIOptions, error) {
	flags := pflag.NewFlagSet("vault", pflag.ContinueOnError)
	f := bindVaultFlags(flags)
	if err := flags.Parse(args); err != nil {
		return vaultCLIOptions{}, err
	}
	return f.options()
}

func TestVaultOptionsDefaults(t *testing.T) {
	opts, err := parseVaultArgs(nil)
	if err != nil {
		t.Fatal(err)
	}
	if opts.Output != "vault.svg" {
		t.Errorf("output = %q, want vault.svg", opts.Output)
	}
	if opts.Generator.Seed != nil {
		t.Errorf("seed = %d, want nil for a random seed", *opts.Generator.Seed)
	}
	if want := vault.DefaultOptions(); opts.Generator != want {
		t.Errorf("generator options = %+v, want the defaults %+v", opts.Generator, want)
	}
}

func TestVaultOptionsSupportsEveryOption(t *testing.T) {
	opts, err := parseVaultArgs([]string{
		"--orientation=flat",
		"--accent-color=#ff00ff",
		"--accent-glow",
		"--vault-count=4",
		"--walls=3",
		"--gates-per-wall=3",
		"--wall-lines=2",
		"--corridor-step=3",
		"--straightness=0.2",
		"--intrusion-routes=3",
		"--trunks-per-vault=4",
		"--trunk-lines=1",
		"--pad-traces-per-vault=10",
		"--pitch=0.2",
		"--show-background-grid",
		"--seed=42",
	})
	if err != nil {
		t.Fatal(err)
	}
	g := opts.Generator
	if g.Orientation != "flat" || g.AccentColor != "#ff00ff" || !g.AccentGlow {
		t.Errorf("style options = (%q, %q, %v), want (flat, #ff00ff, true)", g.Orientation, g.AccentColor, g.AccentGlow)
	}
	if g.VaultCount != 4 || g.Walls != 3 || g.GatesPerWall != 3 || g.WallLines != 2 {
		t.Errorf("vault options = (%d, %d, %d, %d), want (4, 3, 3, 2)", g.VaultCount, g.Walls, g.GatesPerWall, g.WallLines)
	}
	if g.CorridorStep != 3 || g.Straightness != 0.2 {
		t.Errorf("maze options = (%d, %g), want (3, 0.2)", g.CorridorStep, g.Straightness)
	}
	if g.IntrusionRoutes != 3 || g.TrunksPerVault != 4 || g.TrunkLines != 1 || g.PadTracesPerVault != 10 {
		t.Errorf("route options = (%d, %d, %d, %d), want (3, 4, 1, 10)", g.IntrusionRoutes, g.TrunksPerVault, g.TrunkLines, g.PadTracesPerVault)
	}
	if g.Pitch != 0.2 || !g.ShowBackgroundGrid {
		t.Errorf("grid options = (%g, %v), want (0.2, true)", g.Pitch, g.ShowBackgroundGrid)
	}
	if g.Seed == nil || *g.Seed != 42 {
		t.Errorf("seed = %v, want a pointer to 42", g.Seed)
	}
}

func TestVaultOptionsRejectsEmptyOutput(t *testing.T) {
	if _, err := parseVaultArgs([]string{"--output="}); err == nil {
		t.Error("expected an error for an empty output path")
	}
}
