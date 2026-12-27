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
	"slices"
	"strconv"
	"strings"
)

// unitsPerInch is the number of units of the viewBox of an SVG in an inch.
const unitsPerInch = 1000

const (
	// maxPixels is the size of the largest picture that SVG draws.
	maxPixels = 200_000_000
	// maxSide is the longest side of a picture that librsvg can draw, in pixels.
	maxSide = 32767
)

// glowFilter matches the attribute that turns on a glow in an SVG of hexgrid.
var glowFilter = regexp.MustCompile(` filter="url\(#[^"]*glow\)"`)

// background matches the background of a design, its grid, and its opaque tiles. The tiles of the
// styles shield and holo have an opacity instead. They are lit parts in front of the
// background.
var background = regexp.MustCompile(`(?s)<g id="background-(?:fill"|grid"[^>]*|tiles" stroke="none") ?>.*?</g>`)

// metadata matches the metadata of an SVG, which draws nothing.
var metadata = regexp.MustCompile(`(?s)<metadata\b.*?</metadata>`)

// WithoutMetadata returns svg without the settings that it records. Two SVGs that draw the
// same picture are often equal after that.
func WithoutMetadata(svg []byte) []byte {
	return metadata.ReplaceAll(svg, nil)
}

// WithoutGlow returns svg with the glows turned off, which makes it much faster to
// draw.
func WithoutGlow(svg []byte) []byte {
	return glowFilter.ReplaceAll(svg, nil)
}

// WithoutBackground returns svg without its background, the grid, and the tiles that cover the
// background. These areas are transparent in the result.
func WithoutBackground(svg []byte) []byte {
	return background.ReplaceAll(svg, nil)
}

// CheckSize returns an error if a picture of the given size, which is in inches, has
// too many pixels for SVG.
func CheckSize(width, height float64, dpi int) error {
	w, h := math.Round(width*float64(dpi)), math.Round(height*float64(dpi))
	if w*h > maxPixels || max(w, h) > maxSide {
		return fmt.Errorf("a picture of this canvas at %d DPI has %.0fx%.0f pixels, and the limit is %d megapixels and %d pixels on each side; reduce the canvas size or the resolution", dpi, w, h, maxPixels/1_000_000, maxSide)
	}
	return nil
}

// Size returns the size of the picture that SVG draws, in pixels. width and height are
// the size of the SVG in inches.
func Size(width, height float64, dpi int) image.Point {
	return image.Pt(int(math.Round(width*float64(dpi))), int(math.Round(height*float64(dpi))))
}

// SVG draws an SVG of hexgrid at a resolution in pixels per inch.
func SVG(ctx context.Context, svg []byte, dpi int) (image.Image, error) {
	width, height, err := size(svg)
	if err != nil {
		return nil, err
	}
	if err := CheckSize(width, height, dpi); err != nil {
		return nil, err
	}
	whole := Size(width, height, dpi)
	if whole.X < 1 || whole.Y < 1 {
		return nil, fmt.Errorf("cannot draw a picture of %gx%g inches at %d DPI", width, height, dpi)
	}
	return convert(ctx, svg, whole)
}

var (
	rootTag = regexp.MustCompile(`<svg\b[^>]*>`)
	// rootSize matches the attributes of the root element that Area replaces.
	rootSize = regexp.MustCompile(`\s(viewBox|width|height|preserveAspectRatio)="[^"]*"`)
)

// Area draws only an area of the picture that SVG draws. whole is the size of that
// picture, which Size returns, and area is in its pixels.
func Area(ctx context.Context, svg []byte, whole image.Point, area image.Rectangle) (image.Image, error) {
	width, height, err := size(svg)
	if err != nil {
		return nil, err
	}
	if area.Empty() || !area.In(image.Rectangle{Max: whole}) {
		return nil, fmt.Errorf("the area %v is not inside the picture of %dx%d pixels", area, whole.X, whole.Y)
	}
	if area.Dx()*area.Dy() > maxPixels || max(area.Dx(), area.Dy()) > maxSide {
		return nil, fmt.Errorf("an area of %dx%d pixels is too large", area.Dx(), area.Dy())
	}
	tag := rootTag.FindIndex(svg)
	if tag == nil {
		return nil, errors.New("the file is not an SVG")
	}
	x, y := width*unitsPerInch/float64(whole.X), height*unitsPerInch/float64(whole.Y)
	root := rootSize.ReplaceAll(svg[tag[0]:tag[1]], nil)
	attributes := fmt.Sprintf(` viewBox="%f %f %f %f" width="%d" height="%d" preserveAspectRatio="none"`,
		float64(area.Min.X)*x, float64(area.Min.Y)*y, float64(area.Dx())*x, float64(area.Dy())*y, area.Dx(), area.Dy())
	return convert(ctx, slices.Concat(svg[:tag[0]], []byte("<svg"+attributes), root[len("<svg"):], svg[tag[1]:]), area.Size())
}

// convert returns the picture that PNG makes.
func convert(ctx context.Context, svg []byte, size image.Point) (image.Image, error) {
	file, err := PNG(ctx, svg, size)
	if err != nil {
		return nil, err
	}
	picture, err := png.Decode(bytes.NewReader(file))
	if err != nil {
		return nil, fmt.Errorf("read the output of rsvg-convert: %w", err)
	}
	return picture, nil
}

// SizeForWidth returns the size of the picture of an SVG that is width pixels wide and
// keeps the proportions of the SVG. It also returns the resolution of that picture in
// pixels per inch.
func SizeForWidth(svg []byte, width int) (image.Point, float64, error) {
	w, h, err := size(svg)
	if err != nil {
		return image.Point{}, 0, err
	}
	if !(w > 0 && h > 0) {
		return image.Point{}, 0, errors.New("the SVG has no size")
	}
	pixels := image.Pt(width, HeightForWidth(w, h, width))
	return pixels, float64(width) / w, checkPixels(float64(pixels.X), float64(pixels.Y))
}

// HeightForWidth returns the height of a picture that is pixels wide and has the
// proportions of a canvas of width by height.
func HeightForWidth(width, height float64, pixels int) int {
	return max(int(math.Round(float64(pixels)*height/width)), 1)
}

func checkPixels(width, height float64) error {
	if width < 1 || width*height > maxPixels || max(width, height) > maxSide {
		return fmt.Errorf("a picture of %.0fx%.0f pixels is not possible; the limit is %d megapixels and %d pixels on each side", width, height, maxPixels/1_000_000, maxSide)
	}
	return nil
}

// PNG runs rsvg-convert, which stretches the SVG to size, and returns the PNG file that it
// writes. Areas without a color are transparent.
func PNG(ctx context.Context, svg []byte, size image.Point) ([]byte, error) {
	var output, messages bytes.Buffer
	cmd := exec.CommandContext(ctx, "rsvg-convert", "--format", "png", "--width", strconv.Itoa(size.X), "--height", strconv.Itoa(size.Y))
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
	return output.Bytes(), nil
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
