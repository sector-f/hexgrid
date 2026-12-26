// Package screenimage renders the SVG of a design as a picture of a lit screen. The
// screen subcommand and the web interface share it, so both give the same picture.
package screenimage

import (
	"context"
	"errors"
	"fmt"
	"image"
	"sync"

	"github.com/sector-f/hexgrid/cmd/hexgrid/internal/rasterize"
	"github.com/sector-f/hexgrid/screen"
)

// Render draws the SVG of a design and the SVG of its light, which
// hexgrid.RenderLight returns, and combines them with screen.Render.
func Render(ctx context.Context, design, light []byte, o screen.Options) (*image.RGBA, error) {
	picture, _, err := RenderWhole(ctx, design, light, o)
	return picture, err
}

// RenderWhole does the same as Render, and it also returns the surroundings that
// RenderPart needs.
func RenderWhole(ctx context.Context, design, light []byte, o screen.Options) (*image.RGBA, *screen.Surroundings, error) {
	if err := o.Validate(); err != nil {
		return nil, nil, err
	}
	pictures, err := draw(design, light, func(svg []byte) (image.Image, error) {
		return rasterize.SVG(ctx, svg, o.DPI)
	})
	if err != nil {
		return nil, nil, err
	}
	return screen.RenderWhole(ctx, pictures[0], pictures[1], o)
}

// RenderPart renders a part of the picture that RenderWhole returned the surroundings
// of, from the same SVGs.
func RenderPart(ctx context.Context, design, light []byte, around *screen.Surroundings, part screen.Part) (*image.RGBA, error) {
	area := around.Area(part)
	pictures, err := draw(design, light, func(svg []byte) (image.Image, error) {
		return rasterize.Area(ctx, svg, part.Whole, area)
	})
	if err != nil {
		return nil, err
	}
	return around.RenderPart(ctx, pictures[0], pictures[1], part)
}

// draw converts both SVGs to pixels at the same time. It leaves out their glows, because
// the effect adds a glow of its own. If both conversions fail for the same reason, such as
// a missing rsvg-convert, the error gives that reason once and names neither SVG.
func draw(design, light []byte, convert func(svg []byte) (image.Image, error)) ([2]image.Image, error) {
	var pictures [2]image.Image
	var failures [2]error
	var wait sync.WaitGroup
	for i, svg := range [][]byte{design, light} {
		wait.Go(func() {
			pictures[i], failures[i] = convert(rasterize.WithoutGlow(svg))
		})
	}
	wait.Wait()
	if failures[0] != nil && failures[1] != nil && failures[0].Error() == failures[1].Error() {
		return pictures, failures[0]
	}
	for i, name := range [...]string{"design", "light"} {
		if failures[i] != nil {
			failures[i] = fmt.Errorf("draw the %s: %w", name, failures[i])
		}
	}
	return pictures, errors.Join(failures[:]...)
}
