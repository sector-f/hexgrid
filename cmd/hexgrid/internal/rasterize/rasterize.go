// Package rasterize converts the SVGs of hexgrid to pixels. It runs the
// rsvg-convert program, which is part of librsvg.
package rasterize

import (
	"bytes"
	"context"
	"encoding/xml"
	"errors"
	"fmt"
	"image"
	"image/png"
	"math"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
)

// unitsPerInch is the number of units of the viewBox of an SVG in an inch.
const unitsPerInch = 1000

// maxPixels is the size of the largest picture that SVG draws.
const maxPixels = 200_000_000

// glowFilter matches the attribute that turns on a glow in an SVG of hexgrid.
var glowFilter = regexp.MustCompile(` filter="url\(#[^"]*glow\)"`)

// WithoutGlow returns svg with the glows turned off, which makes it much faster to
// draw.
func WithoutGlow(svg []byte) []byte {
	return glowFilter.ReplaceAll(svg, nil)
}

// SVG draws an SVG of hexgrid at a resolution in pixels per inch.
func SVG(ctx context.Context, svg []byte, dpi int) (image.Image, error) {
	width, height, err := size(svg)
	if err != nil {
		return nil, err
	}
	w, h := math.Round(width*float64(dpi)), math.Round(height*float64(dpi))
	if !(w >= 1 && h >= 1 && w*h <= maxPixels) {
		return nil, fmt.Errorf("cannot draw a picture of %gx%g inches at %d DPI", width, height, dpi)
	}

	var output, messages bytes.Buffer
	cmd := exec.CommandContext(ctx, "rsvg-convert", "--format", "png", "--width", strconv.Itoa(int(w)), "--height", strconv.Itoa(int(h)))
	cmd.Stdin, cmd.Stdout, cmd.Stderr = bytes.NewReader(svg), &output, &messages
	if err := cmd.Run(); err != nil {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		if errors.Is(err, exec.ErrNotFound) {
			return nil, errors.New("rsvg-convert is not installed; it is part of librsvg, which some systems package as librsvg2-bin or librsvg2-tools")
		}
		return nil, fmt.Errorf("rsvg-convert: %w: %s", err, strings.TrimSpace(messages.String()))
	}
	picture, err := png.Decode(&output)
	if err != nil {
		return nil, fmt.Errorf("read the output of rsvg-convert: %w", err)
	}
	return picture, nil
}

// size returns the width and the height of an SVG of hexgrid, in inches.
func size(svg []byte) (width, height float64, err error) {
	decoder := xml.NewDecoder(bytes.NewReader(svg))
	for {
		token, err := decoder.Token()
		if err != nil {
			return 0, 0, fmt.Errorf("the file is not an SVG: %w", err)
		}
		start, ok := token.(xml.StartElement)
		if !ok {
			continue
		}
		if start.Name.Local != "svg" {
			return 0, 0, errors.New("the file is not an SVG")
		}
		for _, attribute := range start.Attr {
			if attribute.Name.Local != "viewBox" {
				continue
			}
			var x, y float64
			if _, err := fmt.Sscan(attribute.Value, &x, &y, &width, &height); err != nil {
				return 0, 0, fmt.Errorf("the SVG has an invalid viewBox: %w", err)
			}
			return width / unitsPerInch, height / unitsPerInch, nil
		}
		return 0, 0, errors.New("the SVG has no viewBox")
	}
}
