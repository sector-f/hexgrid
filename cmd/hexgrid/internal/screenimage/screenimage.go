// Package screenimage renders the SVG of a design as a picture of a lit screen. The
// screen subcommand and the web interface share it, so both give the same picture.
package screenimage

import (
	"context"
	"errors"
	"fmt"
	"image"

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
// the effect adds a glow of its own.
func draw(design, light []byte, convert func(svg []byte) (image.Image, error)) ([2]image.Image, error) {
	var pictures [2]image.Image
	failures := make(chan error, len(pictures))
	for i, svg := range [][]byte{design, light} {
		go func() {
			var err error
			if pictures[i], err = convert(rasterize.WithoutGlow(svg)); err != nil {
				err = fmt.Errorf("draw the %s: %w", [...]string{"design", "light"}[i], err)
			}
			failures <- err
		}()
	}
	return pictures, errors.Join(<-failures, <-failures)
}
