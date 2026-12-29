// Package screenimage renders the SVG of a design as a picture of a lit screen. The
// screen subcommand and the web interface share it, so both give the same picture.
package screenimage

import (
	"context"
	"errors"
	"fmt"
	"image"
	"slices"
	"sync"

	"github.com/sector-f/hexgrid/cmd/hexgrid/internal/rasterize"
	"github.com/sector-f/hexgrid/geometry"
	"github.com/sector-f/hexgrid/screen"
)

// Render draws the SVG of a design and the SVG of its light, which
// hexgrid.RenderLight returns, and combines them with screen.Render.
func Render(ctx context.Context, design, light []byte, o screen.Options) (*image.RGBA, error) {
	picture, _, err := RenderWhole(ctx, nil, design, light, o)
	return picture, err
}

// RenderWhole does the same as Render, and it also returns the surroundings that
// RenderPart needs. It uses the pixels that cache remembers.
func RenderWhole(ctx context.Context, cache *Cache, design, light []byte, o screen.Options) (*image.RGBA, *screen.Surroundings, error) {
	if err := o.Validate(); err != nil {
		return nil, nil, err
	}
	pictures, err := draw(design, light, o, func(svg []byte) (image.Image, error) {
		return cache.svg(ctx, svg, o.DPI)
	})
	if err != nil {
		return nil, nil, err
	}
	return screen.RenderWhole(ctx, pictures, o)
}

// RenderPart renders a part of the picture that RenderWhole returned the surroundings
// of, from the same SVGs.
func RenderPart(ctx context.Context, cache *Cache, design, light []byte, around *screen.Surroundings, part screen.Part) (*image.RGBA, error) {
	area := around.Area(part)
	pictures, err := draw(design, light, around.Options(), func(svg []byte) (image.Image, error) {
		return cache.area(ctx, svg, part.Whole, area)
	})
	if err != nil {
		return nil, err
	}
	return around.RenderPart(ctx, pictures, part)
}

// draw converts the SVGs to the pictures that the effect needs, at the same time. It leaves
// out their glows, because the effect adds a glow of its own. If all conversions fail for the
// same reason, such as a missing rsvg-convert, the error gives that reason once and names
// none of the SVGs.
func draw(design, light []byte, o screen.Options, convert func(svg []byte) (image.Image, error)) (screen.Pictures, error) {
	var pictures screen.Pictures
	if o.UsesScreens() {
		screens, ok, err := geometry.ReadScreenMap(light)
		if err != nil {
			return pictures, err
		}
		if !ok {
			return pictures, errors.New("the light of the design does not say where its screens are; only the console and deco generators record that, and a light SVG from an older version of hexgrid lacks it, so generate it again or apply the effect to the whole image")
		}
		pictures.Screens = screens
	}
	type conversion struct {
		name    string
		svg     []byte
		picture *image.Image
		err     error
	}
	conversions := []*conversion{
		{name: "design", svg: design, picture: &pictures.Design},
		{name: "light", svg: light, picture: &pictures.Light},
	}
	if o.Background > 0 {
		conversions = append(conversions, &conversion{name: "parts", svg: rasterize.WithoutBackground(design), picture: &pictures.Parts})
	}
	var wait sync.WaitGroup
	for _, c := range conversions {
		wait.Go(func() { *c.picture, c.err = convert(c.svg) })
	}
	wait.Wait()
	first := conversions[0].err
	if first != nil && !slices.ContainsFunc(conversions, func(c *conversion) bool { return c.err == nil || c.err.Error() != first.Error() }) {
		return pictures, first
	}
	var failures []error
	for _, c := range conversions {
		if c.err != nil {
			failures = append(failures, fmt.Errorf("draw the %s: %w", c.name, c.err))
		}
	}
	return pictures, errors.Join(failures...)
}
