package geometry

import (
	"fmt"
	"image/color"
	"math"
	"slices"
)

// RenderLight returns an SVG of the light that the parts of the scene give off.
// It is as large as the SVG that Render returns, and every part is in the same
// place, so that a program can use both to make a picture of the design as a lit
// object.
//
// The canvas is black. Each trace, component, terminal pad, and label has its own
// color, scaled by 1 minus its Dimming in linear light. A part with a Dimming of
// 1 is black, and it still hides the parts below it. The tiles of TileStyleShield
// and TileStyleHolo are light too. The parts have no glow and no white cores,
// because those depend on how the program spreads the light.
//
// The background, the grid, the other tiles, and the frame give off no light, so
// RenderLight omits them. It also omits the metadata.
//
// If the scene marks its screens, the SVG records their places, and ReadScreenMap returns them.
func RenderLight(scene Scene) string {
	scene.lightOnly = true
	scene.Background = "#000"
	scene.GridColor = "none"
	scene.Metadata = ""
	if scene.Tiles.Style != TileStyleShield && scene.Tiles.Style != TileStyleHolo {
		scene.Tiles = Tiles{}
	}
	scene.Layers = slices.Clone(scene.Layers)
	for i := range scene.Layers {
		scene.Layers[i].GlowEnabled = false
	}
	return Render(scene)
}

// dimmed returns the color of a part with the given dimming, and it reports
// whether that differs from the color of the undimmed part. Dimming has no effect
// unless the renderer draws only the light.
func (s Scene) dimmed(paint string, dimming float64) (result string, changed bool) {
	if !s.lightOnly || !(dimming > 0) || isNoPaint(paint) {
		return paint, false
	}
	c, err := parseColor(paint)
	if err != nil {
		// Only the program that shows the SVG could know this color.
		return paint, false
	}
	c = dimRGBA(c, 1-min(1, dimming))
	return fmt.Sprintf("#%02x%02x%02x", c.R, c.G, c.B), true
}

// dimRGBA returns the color of a light with the given share of the brightness of
// c. The channels of a color are not proportional to light, so dimRGBA converts
// them with the transfer functions of sRGB.
func dimRGBA(c color.RGBA, brightness float64) color.RGBA {
	channel := func(v uint8) uint8 {
		light := float64(v) / 255
		if light <= 0.04045 {
			light /= 12.92
		} else {
			light = math.Pow((light+0.055)/1.055, 2.4)
		}
		light *= brightness
		if light <= 0.0031308 {
			light *= 12.92
		} else {
			light = 1.055*math.Pow(light, 1/2.4) - 0.055
		}
		return uint8(math.Round(light * 255))
	}
	return color.RGBA{R: channel(c.R), G: channel(c.G), B: channel(c.B), A: c.A}
}

// labelDimming returns the dimming of the layer's components by their Index, which
// is also the dimming of their labels. It returns nil if the renderer does not
// draw only the light.
func (l Layer) labelDimming(scene Scene) map[int]float64 {
	if !scene.lightOnly || len(l.Labels) == 0 {
		return nil
	}
	dimming := make(map[int]float64, len(l.Components))
	for _, component := range l.Components {
		dimming[component.Index] = component.Dimming
	}
	return dimming
}

// joinStyles joins two lists of CSS declarations, either of which can be empty.
func joinStyles(a, b string) string {
	if a == "" || b == "" {
		return a + b
	}
	return a + ";" + b
}
