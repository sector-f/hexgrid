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
	if err := o.Validate(); err != nil {
		return nil, err
	}
	// Draw both SVGs at the same time. The effect adds a glow of its own.
	var pictures [2]image.Image
	failures := make(chan error, len(pictures))
	for i, svg := range [][]byte{design, light} {
		go func() {
			var err error
			if pictures[i], err = rasterize.SVG(ctx, rasterize.WithoutGlow(svg), o.DPI); err != nil {
				err = fmt.Errorf("draw the %s: %w", [...]string{"design", "light"}[i], err)
			}
			failures <- err
		}()
	}
	if err := errors.Join(<-failures, <-failures); err != nil {
		return nil, err
	}
	return screen.Render(ctx, pictures[0], pictures[1], o)
}
