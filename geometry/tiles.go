package geometry

import (
	"fmt"
	"image/color"
	"math"
	"slices"
	"strconv"
	"strings"

	svgo "github.com/ajstarks/svgo"
	"golang.org/x/image/colornames"
)

// These constants are the values of Tiles.Style.
const (
	// TileStyleMosaic fills every cell of the grid with a random shade of
	// Tiles.Color.
	TileStyleMosaic = "mosaic"
	// TileStyleRegions is a mosaic in which the tiles of each region of the
	// scene lean toward the color of the region.
	TileStyleRegions = "regions"
	// TileStyleShield makes each region look like a force field: its border
	// glows, and its cells fade toward the background away from the border.
	TileStyleShield = "shield"
	// TileStyleHolo is TileStyleShield with fainter cells and with scan lines,
	// which run in different directions in regions that touch.
	TileStyleHolo = "holo"
)

// Tiles describes the tiles that fill the cells of the grid behind the design.
// The renderer draws the tiles above the background fill and below the grid
// lines. The zero Tiles draws nothing.
type Tiles struct {
	// Style is one of the TileStyle constants. If it is empty, there are no
	// tiles. TileStyleMosaic draws every cell, and the other styles need the
	// regions of the scene.
	Style string
	// Color is the color that the shades of the mosaic and region styles vary
	// around, as a hex color or a CSS color name.
	Color string
	// Variation is how far the lightness of the tiles varies in the mosaic and
	// region styles, from 0 for tiles that all have the same color to 1. At 0.5,
	// the darkest tiles of a mosaic have half the brightness of Color, and the
	// lightest ones have half as much again. Black has no lighter shades. The
	// region style varies a third as much, so that its regions stay distinct.
	Variation float64
	// Radius is the circumradius of the tiles of the mosaic and region styles,
	// in inches. The spacing of the tiles is the pitch of the scene's Grid.
	Radius float64
	// Opacity is the opacity of the shield and holo styles. It is greater than 0
	// and at most 1. At 1, they can compete with the lines of the design.
	Opacity float64
	// Damage is how much of the holo style is broken, from 0 to 1. Damage comes
	// in clusters of cells that are dark, that lack most of their scan lines, or
	// that are stuck on bright.
	Damage float64
	// Seed selects the shade of each tile and the place of the damage. Both
	// depend only on Seed and on the tile's grid position, so they stay the same
	// if the size of the canvas changes.
	Seed uint32
}

// mosaicShades is the number of different shades. The renderer draws all the
// tiles of one shade as one path, which keeps the SVG small.
const mosaicShades = 16

// Validate returns an error if the style is unknown or if a field that the
// style uses is not valid.
func (t Tiles) Validate() error {
	switch t.Style {
	case "":
		return nil
	case TileStyleShield, TileStyleHolo:
		if math.IsNaN(t.Opacity) || t.Opacity <= 0 || t.Opacity > 1 {
			return fmt.Errorf("tile opacity must be greater than 0 and at most 1")
		}
		if t.Style == TileStyleHolo && (math.IsNaN(t.Damage) || t.Damage < 0 || t.Damage > 1) {
			return fmt.Errorf("tile damage must be between 0 and 1")
		}
		return nil
	case TileStyleMosaic, TileStyleRegions:
	default:
		return fmt.Errorf("tile style must be %q, %q, %q, or %q", TileStyleMosaic, TileStyleRegions, TileStyleShield, TileStyleHolo)
	}
	if _, err := parseColor(t.Color); err != nil {
		return fmt.Errorf("tile color: %w", err)
	}
	if math.IsNaN(t.Variation) || t.Variation < 0 || t.Variation > 1 {
		return fmt.Errorf("tile variation must be between 0 and 1")
	}
	if math.IsNaN(t.Radius) || math.IsInf(t.Radius, 0) || t.Radius <= 0 {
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
func (t Tiles) HexColor() (string, error) {
	c, err := parseColor(t.Color)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("#%02x%02x%02x", c.R, c.G, c.B), nil
}

// shades returns the colors of the tiles, from the darkest to the lightest.
func (t Tiles) shades() ([mosaicShades]string, error) {
	var shades [mosaicShades]string
	c, err := parseColor(t.Color)
	if err != nil {
		return shades, err
	}
	// A shade keeps the hue of the color, so its brightest channel limits how
	// light it can be.
	darkest, lightest := 1-t.Variation, 1+t.Variation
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
func (t Tiles) shadeOf(q, r int) int {
	return int(tileHash(int(t.Seed), q, r) % mosaicShades)
}

// tileHash returns a number that depends on every value and on their order.
func tileHash(values ...int) uint64 {
	// These are the constants of the SplitMix64 generator, which turns similar
	// inputs into unrelated outputs. Every value needs a round of its own:
	// adding the seed to q, for example, would only move the pattern sideways.
	var h uint64
	for _, v := range values {
		h += 0x9e3779b97f4a7c15 + uint64(int64(v))
		h = (h ^ h>>30) * 0xbf58476d1ce4e5b9
		h = (h ^ h>>27) * 0x94d049bb133111eb
		h ^= h >> 31
	}
	return h
}

// drawTiles draws the tiles. Like the background grid, the tiles run past the
// edges of the canvas, unless the grid omits partial hexagons.
func drawTiles(canvas *svgo.SVG, scene Scene) {
	switch scene.Tiles.Style {
	case TileStyleMosaic:
		drawMosaic(canvas, scene)
	case TileStyleRegions:
		drawRegionMosaic(canvas, scene)
	case TileStyleShield, TileStyleHolo:
		drawRegionLight(canvas, scene)
	}
}

// tileCells returns the grid cells that get a tile of the given circumradius.
func tileCells(scene Scene, radius float64) []gridCell {
	return slices.DeleteFunc(gridCells(scene.Width, scene.Height, scene.Grid.Pitch, scene.Orientation, -radius), func(cell gridCell) bool {
		return !scene.Outline.Contains(cell.center, scene.Width, scene.Height, -radius) ||
			scene.Grid.OmitPartial && !hexagonFullyInsideOutline(
				cell.center.X, cell.center.Y, radius, 0,
				scene.Width, scene.Height, scene.Orientation, scene.Outline,
			)
	})
}

// drawMosaic draws the tiles of TileStyleMosaic.
func drawMosaic(canvas *svgo.SVG, scene Scene) {
	t := scene.Tiles
	shades, err := t.shades()
	if err != nil {
		return
	}
	var paths [mosaicShades]strings.Builder
	for _, cell := range tileCells(scene, t.Radius) {
		writeHexagon(&paths[t.shadeOf(cell.q, cell.r)], cell.center, t.Radius, scene.Orientation)
	}
	canvas.Group(`id="background-tiles"`, `stroke="none"`)
	for i := range paths {
		if paths[i].Len() > 0 {
			canvas.Path(paths[i].String(), fmt.Sprintf(`fill="%s"`, shades[i]))
		}
	}
	canvas.Gend()
}

// writeHexagon adds a closed hexagon to the data of a path.
func writeHexagon(path *strings.Builder, center Point, radius float64, orientation string) {
	for i, v := range HexVertices(center.X, center.Y, radius, orientation) {
		fmt.Fprintf(path, "%c%d %d", "ML"[min(i, 1)], userUnits(v.X), userUnits(v.Y))
	}
	path.WriteByte('Z')
}

// MixColors returns the color that is the given share of the way from a to b, as a
// hex color. The share is from 0 to 1. MixColors returns an error if a or b is
// neither a hex color nor a CSS color name.
func MixColors(a, b string, share float64) (string, error) {
	from, err := parseColor(a)
	if err != nil {
		return "", err
	}
	to, err := parseColor(b)
	if err != nil {
		return "", err
	}
	c := mixRGBA(from, to, share)
	return fmt.Sprintf("#%02x%02x%02x", c.R, c.G, c.B), nil
}
