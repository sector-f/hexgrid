// Package screencmd implements the screen subcommand of hexgrid, which renders a
// design as a lit screen behind glass.
package screencmd

import (
	"fmt"
	"image"
	"os"
	"path/filepath"
	"strings"

	"github.com/sector-f/hexgrid/cmd/hexgrid/internal/screenimage"
	"github.com/sector-f/hexgrid/screen"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

// screenCLIOptions contains the settings of the screen subcommand.
type screenCLIOptions struct {
	// Output is the path where the subcommand writes the picture.
	Output string
	// Screen contains the settings of the effect.
	Screen screen.Options
}

// bindScreenFlags defines the screen flags on flags and returns the struct that
// the flags write into.
func bindScreenFlags(flags *pflag.FlagSet) *screenCLIOptions {
	f := &screenCLIOptions{Output: "screen.jpg", Screen: screen.DefaultOptions()}
	o := &f.Screen
	flags.StringVarP(&f.Output, "output", "o", f.Output, "Output filename, which must end in .jpg or .png.")
	flags.IntVar(&o.DPI, "dpi", o.DPI, "Resolution in pixels per inch, a multiple of 75 up to 600. A lower resolution is faster, and the picture looks the same apart from the finest details.")
	flags.Uint64Var(&o.Seed, "seed", o.Seed, "Integer seed that selects where the picture is brighter and darker, and where the marks on the glass are.")

	flags.StringVar(&o.TubeArea, "tube-area", o.TubeArea, "What has the faults of a picture tube: 'image' for the whole picture, or 'screens' for each screen in the design on its own. Only the console and deco generators mark their screens.")
	flags.Float64Var(&o.Aberration, "aberration", o.Aberration, "Distance between the red or blue light and its place at the left and right edges of the picture, or of each screen.")
	flags.Float64Var(&o.ScanLines, "scan-lines", o.ScanLines, "How dark the gaps between the scan lines are, from 0 to 1.")
	flags.Float64Var(&o.ScanLinePitch, "scan-line-pitch", o.ScanLinePitch, "Distance between scan lines.")
	flags.Float64Var(&o.Blur, "blur", o.Blur, "Blur of the picture.")

	flags.Float64Var(&o.Glow, "glow", o.Glow, "Strength of the light around the lit parts.")
	flags.Float64Var(&o.GlowReach, "glow-reach", o.GlowReach, "How far the glow spreads. A lower value keeps it closer to the lit parts.")
	flags.Float64Var(&o.GlowSaturation, "glow-saturation", o.GlowSaturation, "How much more colorful the glow is than the lit parts.")
	flags.Float64Var(&o.BlackDepth, "black-depth", o.BlackDepth, "How much the faint parts of the glow darken, which keeps the empty areas black.")
	flags.Float64Var(&o.Lines, "lines", o.Lines, "Extra light of thin lines, which would otherwise look weak beside the lamps.")
	flags.Float64Var(&o.LineSize, "line-size", o.LineSize, "Size of the largest solid hexagon that looks like a line, which is almost white, from its center to a corner. Larger shapes keep their color. An area of dense parallel lines counts as one shape.")
	flags.BoolVar(&o.AllLines, "all-lines", o.AllLines, "Make every solid shape look like a line, whatever its size. --line-size then has no effect.")
	flags.Float64Var(&o.Exposure, "exposure", o.Exposure, "Brightness of the lit parts.")
	flags.Float64Var(&o.Uneven, "uneven", o.Uneven, "How much the brightness drifts across the picture, from 0 to 2.")

	flags.Float64Var(&o.Background, "background", o.Background, "Light that the background gives off, from 0 to 1. The background grid and the mosaic and regions tiles belong to the background.")
	flags.Float64Var(&o.Ambient, "ambient", o.Ambient, "Light of the room, which shows the parts that give off little or no light.")
	flags.StringVar(&o.GlassArea, "glass-area", o.GlassArea, "What is behind glass, which has the reflections and the grime: 'image' or 'screens', as for --tube-area.")
	flags.Float64Var(&o.Reflection, "reflection", o.Reflection, "Strength of the reflections on the glass.")
	flags.Float64Var(&o.ReflectionAngle, "reflection-angle", o.ReflectionAngle, "Direction in which the glass shifts the reflection of the screen, in degrees from 0 to 360. An angle of 0 is to the right, and 90 is down.")
	flags.Float64Var(&o.ReflectionDistance, "reflection-distance", o.ReflectionDistance, "How far the glass shifts the reflection of the screen.")
	flags.Float64Var(&o.Grime, "grime", o.Grime, "Amount of dirt, hairlines, and specks on the glass, from 0 to 2.")
	flags.Float64Var(&o.Grain, "grain", o.Grain, "Strength of the noise of the camera.")
	return f
}

// encoderFor returns the function that encodes a picture for a file name.
func encoderFor(name string) (func(picture image.Image, dpi float64) ([]byte, error), error) {
	switch strings.ToLower(filepath.Ext(name)) {
	case ".jpg", ".jpeg":
		return screenimage.EncodeJPEG, nil
	case ".png":
		return screenimage.EncodePNG, nil
	}
	return nil, fmt.Errorf("the name of the output file must end in .jpg or .png, not %q", filepath.Ext(name))
}

// NewCommand builds the screen subcommand.
func NewCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "screen DESIGN LIGHT",
		Short: "Render a design as a lit screen behind glass",
		Long: "Render a design as if it were a photo of a lit screen behind glass. DESIGN is an SVG of a design, and LIGHT is the SVG of its light, which generators with a --light-output flag write.\n\n" +
			"All dimension flags use inches. A value of 0 turns an effect off. The rsvg-convert program must be installed.",
		Args: cobra.ExactArgs(2),
	}
	opts := bindScreenFlags(cmd.Flags())
	cmd.RunE = func(cmd *cobra.Command, args []string) error {
		encode, err := encoderFor(opts.Output)
		if err != nil {
			return err
		}
		if err := opts.Screen.Validate(); err != nil {
			return err
		}

		design, err := os.ReadFile(args[0])
		if err != nil {
			return err
		}
		light, err := os.ReadFile(args[1])
		if err != nil {
			return err
		}
		picture, err := screenimage.Render(cmd.Context(), design, light, opts.Screen)
		if err != nil {
			return fmt.Errorf("render screen: %w", err)
		}
		data, err := encode(picture, float64(opts.Screen.DPI))
		if err != nil {
			return fmt.Errorf("encode picture: %w", err)
		}
		if err := os.WriteFile(opts.Output, data, 0o666); err != nil {
			return fmt.Errorf("write output file: %w", err)
		}
		return nil
	}
	return cmd
}
