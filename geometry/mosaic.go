package geometry

import (
	"fmt"
	"image/color"
	"math"
	"strconv"
	"strings"

	svgo "github.com/ajstarks/svgo"
	"golang.org/x/image/colornames"
)

// Mosaic describes tiles that fill the cells of the grid behind the design.
// Every tile has one flat color, which is a lighter or darker shade of Color.
// The renderer draws the tiles above the background fill and below the grid
// lines. The zero Mosaic draws nothing.
type Mosaic struct {
	// Color is the color that the shades vary around, as a hex color or a CSS
	// color name. If it is empty, there are no tiles.
	Color string
	// Variation is how far the lightness of the tiles varies, from 0 for tiles
	// that all have the same color to 1. At 0.5, the darkest tiles have half
	// the brightness of Color, and the lightest ones have half as much again.
	// Black has no lighter shades.
	Variation float64
	// Radius is the circumradius of the tiles, in inches. The spacing of the
	// tiles is the pitch of the scene's Grid.
	Radius float64
	// Seed selects the shade of each tile. The shade of a tile depends only on
	// Seed and on the tile's grid position, so it stays the same if the size of
	// the canvas changes.
	Seed uint32
}

// mosaicShades is the number of different shades. The renderer draws all the
// tiles of one shade as one path, which keeps the SVG small.
const mosaicShades = 16

// Validate returns an error if the color, the variation, or the radius of a
// mosaic that draws tiles is not valid.
func (m Mosaic) Validate() error {
	if m.Color == "" {
		return nil
	}
	if _, err := parseColor(m.Color); err != nil {
		return fmt.Errorf("tile color: %w", err)
	}
	if math.IsNaN(m.Variation) || m.Variation < 0 || m.Variation > 1 {
		return fmt.Errorf("tile variation must be between 0 and 1")
	}
	if math.IsNaN(m.Radius) || math.IsInf(m.Radius, 0) || m.Radius <= 0 {
		return fmt.Errorf("tile radius must be finite and greater than zero")
	}
	return nil
}

// parseColor reads a color such as #ff8800 or #f80, or a CSS color name. The
// mosaic computes with its color, so it needs the values that the name of a
// color stands for.
func parseColor(s string) (color.RGBA, error) {
	name := strings.ToLower(strings.TrimSpace(s))
	if c, ok := colornames.Map[name]; ok {
		return c, nil
	}
	if digits, ok := strings.CutPrefix(name, "#"); ok {
		if len(digits) == 3 {
			digits = string([]byte{digits[0], digits[0], digits[1], digits[1], digits[2], digits[2]})
		}
		if n, err := strconv.ParseUint(digits, 16, 32); err == nil && len(digits) == 6 {
			return color.RGBA{R: uint8(n >> 16), G: uint8(n >> 8), B: uint8(n), A: 255}, nil
		}
	}
	return color.RGBA{}, fmt.Errorf("%q is neither a hex color, such as #20202a, nor a CSS color name", s)
}

// HexColor returns Color as a hex color with six digits, such as #008080 for
// teal.
func (m Mosaic) HexColor() (string, error) {
	c, err := parseColor(m.Color)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("#%02x%02x%02x", c.R, c.G, c.B), nil
}

// shades returns the colors of the tiles, from the darkest to the lightest.
func (m Mosaic) shades() ([mosaicShades]string, error) {
	var shades [mosaicShades]string
	c, err := parseColor(m.Color)
	if err != nil {
		return shades, err
	}
	// A shade keeps the hue of the color, so its brightest channel limits how
	// light it can be.
	darkest, lightest := 1-m.Variation, 1+m.Variation
	if brightest := max(c.R, c.G, c.B); brightest > 0 {
		lightest = min(lightest, 255/float64(brightest))
	}
	for i := range shades {
		scale := darkest + (lightest-darkest)*float64(i)/(mosaicShades-1)
		channel := func(v uint8) int { return int(math.Round(float64(v) * scale)) }
		shades[i] = fmt.Sprintf("#%02x%02x%02x", channel(c.R), channel(c.G), channel(c.B))
	}
	return shades, nil
}

// shadeOf returns the index of the shade of the tile at a grid position.
func (m Mosaic) shadeOf(q, r int) int {
	// These are the constants of the SplitMix64 generator, which turns similar
	// inputs into unrelated outputs.
	// The seed needs a round of its own. Added to q, it would only move the
	// pattern sideways.
	var h uint64
	for _, v := range []int{int(m.Seed), q, r} {
		h += 0x9e3779b97f4a7c15 + uint64(int64(v))
		h = (h ^ h>>30) * 0xbf58476d1ce4e5b9
		h = (h ^ h>>27) * 0x94d049bb133111eb
		h ^= h >> 31
	}
	return int(h % mosaicShades)
}

// drawMosaic draws the tiles. Like the background grid, the tiles run past the
// edges of the canvas, unless the grid omits partial hexagons.
func drawMosaic(canvas *svgo.SVG, scene Scene) {
	m := scene.Mosaic
	if m.Color == "" {
		return
	}
	shades, err := m.shades()
	if err != nil {
		return
	}
	var paths [mosaicShades]strings.Builder
	for _, cell := range gridCells(scene.Width, scene.Height, scene.Grid.Pitch, scene.Orientation, -m.Radius) {
		if !scene.Outline.Contains(cell.center, scene.Width, scene.Height, -m.Radius) {
			continue
		}
		if scene.Grid.OmitPartial && !hexagonFullyInsideOutline(
			cell.center.X, cell.center.Y, m.Radius, 0,
			scene.Width, scene.Height, scene.Orientation, scene.Outline,
		) {
			continue
		}
		path := &paths[m.shadeOf(cell.q, cell.r)]
		for i, v := range HexVertices(cell.center.X, cell.center.Y, m.Radius, scene.Orientation) {
			fmt.Fprintf(path, "%c%d %d", "ML"[min(i, 1)], userUnits(v.X), userUnits(v.Y))
		}
		path.WriteByte('Z')
	}
	canvas.Group(`id="background-tiles"`, `stroke="none"`)
	for i := range paths {
		if paths[i].Len() > 0 {
			canvas.Path(paths[i].String(), fmt.Sprintf(`fill="%s"`, shades[i]))
		}
	}
	canvas.Gend()
}
