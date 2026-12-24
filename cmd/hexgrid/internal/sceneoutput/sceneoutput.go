// Package sceneoutput writes the SVG of a scene and the SVG of its light, for the
// subcommands of the generators that record how bright their parts are.
package sceneoutput

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/sector-f/hexgrid"
	"github.com/spf13/pflag"
)

// Files holds the paths of the files that a subcommand writes.
type Files struct {
	// Output is the path of the generated SVG.
	Output string
	// LightOutput is the path of the SVG of the light, or an empty string to write
	// none.
	LightOutput string
}

// Bind defines the --output and --light-output flags on flags. The value of
// f.Output is the default.
func (f *Files) Bind(flags *pflag.FlagSet) {
	flags.StringVarP(&f.Output, "output", "o", f.Output, "Output SVG filename.")
	flags.StringVar(&f.LightOutput, "light-output", "", "Also write an SVG that shows only the light that each part gives off, to this file.")
}

// Validate reports whether the paths are acceptable.
func (f Files) Validate() error {
	if f.Output == "" {
		return errors.New("--output cannot be empty")
	}
	if f.LightOutput != "" && filepath.Clean(f.LightOutput) == filepath.Clean(f.Output) {
		return errors.New("--light-output and --output cannot be the same file")
	}
	return nil
}

// Write renders the scene and writes the files. name is what the error messages
// call the design.
func (f Files) Write(scene hexgrid.Scene, name string) error {
	svg, err := hexgrid.Render(scene)
	if err != nil {
		return fmt.Errorf("render %s: %w", name, err)
	}
	if err := os.WriteFile(f.Output, []byte(svg), 0o666); err != nil {
		return fmt.Errorf("write output file: %w", err)
	}
	if f.LightOutput == "" {
		return nil
	}
	light, err := hexgrid.RenderLight(scene)
	if err != nil {
		return fmt.Errorf("render the light of the %s: %w", name, err)
	}
	if err := os.WriteFile(f.LightOutput, []byte(light), 0o666); err != nil {
		return fmt.Errorf("write light output file: %w", err)
	}
	return nil
}
