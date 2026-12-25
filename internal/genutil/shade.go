package genutil

import "github.com/sector-f/hexgrid/geometry"

// Shade returns a mix of color and the background with the given share of color. A
// transparent background counts as nearly black.
func Shade(color, background string, share float64) string {
	if background == "none" || background == "transparent" {
		background = "#0b0b16"
	}
	mixed, err := geometry.MixColors(color, background, 1-share)
	if err != nil {
		return color
	}
	return mixed
}
