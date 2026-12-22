package servecmd

import (
	"cmp"
	"fmt"
	"strings"

	"github.com/sector-f/hexgrid/generators/genopts"
	"github.com/sector-f/hexgrid/internal/weblimit"
)

// This file holds the checks that the generator pages apply to the options
// that the generators share through the genopts package. The genopts Normalize
// methods check whether the values are valid. These functions add the checks
// that apply only to web requests: the server accepts only the colors that its
// pages can send, and it limits the cost of each request.

// maxCanvasInches is the largest canvas width or height that the server
// accepts, in inches.
const maxCanvasInches = 100

// checkCanvasLimits enforces the server's resource limits on the canvas of a
// generator that lays out a lattice with the given pitch. Callers apply it
// before the generator's Validate method, because the cost of validation and of
// generation grows with the number of lattice cells.
func checkCanvasLimits(c genopts.Canvas, pitch float64) error {
	if c.Width > maxCanvasInches || c.Height > maxCanvasInches {
		return fmt.Errorf("canvas width and height cannot exceed %d inches", maxCanvasInches)
	}
	design := c.Design()
	return weblimit.CheckLatticeCells(design.Width, design.Height, pitch)
}

// checkBackground returns an error if the canvas background is neither "none",
// "transparent", a hex color, nor a CSS color name.
func checkBackground(c genopts.Canvas) error {
	if c.Background != "none" && c.Background != "transparent" && !paintPattern.MatchString(c.Background) {
		return fmt.Errorf("background must be none, transparent, a hex color, or a CSS color name")
	}
	return nil
}

// checkPalette returns an error if the base color or the accent color is
// neither a hex color nor a CSS color name.
func checkPalette(p genopts.Palette) error {
	if !paintPattern.MatchString(p.BaseColor) || !paintPattern.MatchString(p.AccentColor) {
		return fmt.Errorf("base and accent colors must be hex colors or CSS color names")
	}
	return nil
}

// trimGridColor returns g with the surrounding spaces removed from its grid
// color. It returns an error if the trimmed grid color is neither empty, a hex
// color, nor a CSS color name. An empty grid color uses the base color. The
// Normalize method of g checks the color of the tiles.
func trimGridColor(g genopts.BackgroundGrid) (genopts.BackgroundGrid, error) {
	g.GridColor = strings.TrimSpace(g.GridColor)
	if g.GridColor != "" && !paintPattern.MatchString(g.GridColor) {
		return g, fmt.Errorf("grid color must be a hex color or a CSS color name")
	}
	return g, nil
}

// outlineWidths holds the outline widths, the scale, and the line weight of a request whose page includes the
// outlineFields template. The TopWidth and BottomWidth fields of genopts.Canvas
// leave themselves out of JSON when they are zero, but the page fills its
// inputs from the JSON form of the defaults. A request embeds outlineWidths,
// whose fields take the place of the Canvas fields in JSON, and its options
// method copies them into the Canvas with apply.
type outlineWidths struct {
	TopWidth    float64
	BottomWidth float64
	Scale       float64
	LineWeight  float64
}

// apply returns c with the outline widths of w.
func (w outlineWidths) apply(c genopts.Canvas) genopts.Canvas {
	c.TopWidth, c.BottomWidth = w.TopWidth, w.BottomWidth
	c.Scale, c.LineWeight = w.Scale, w.LineWeight
	// The options hold the normal size and weight as zero.
	if c.Scale == 1 {
		c.Scale = 0
	}
	if c.LineWeight == 1 {
		c.LineWeight = 0
	}
	return c
}

// outlineWidthsOf returns the outline widths of c, for the default request of
// a page.
func outlineWidthsOf(c genopts.Canvas) outlineWidths {
	return outlineWidths{TopWidth: c.TopWidth, BottomWidth: c.BottomWidth, Scale: cmp.Or(c.Scale, 1), LineWeight: cmp.Or(c.LineWeight, 1)}
}

// sharedColorPresetsFor returns the color preset menu of a generator page whose
// default colors come from the shared options of the generator's
// DefaultOptions.
func sharedColorPresetsFor(c genopts.Canvas, p genopts.Palette, g genopts.BackgroundGrid) []colorPreset {
	return pageColorPresets(colorPreset{Base: p.BaseColor, Accent: p.AccentColor, Grid: g.GridColor, Background: c.Background})
}
