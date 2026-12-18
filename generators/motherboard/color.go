package motherboard

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

// rotateHue returns color with its hue in the HSL color space rotated by the
// given number of degrees, as a #RRGGBB color. A named color cannot be
// rotated, so rotateHue returns any color that is not a #RGB or #RRGGBB color
// unchanged.
func rotateHue(color string, degrees float64) string {
	red, green, blue, ok := parseHexColor(color)
	if !ok || degrees == 0 {
		return color
	}
	hue, saturation, lightness := rgbToHSL(red, green, blue)
	hue = math.Mod(hue+degrees+360, 360)
	red, green, blue = hslToRGB(hue, saturation, lightness)
	return fmt.Sprintf("#%02X%02X%02X", toByte(red), toByte(green), toByte(blue))
}

// parseHexColor returns the red, green, and blue components of a #RGB or
// #RRGGBB color, each from 0 to 1.
func parseHexColor(color string) (red, green, blue float64, ok bool) {
	hex, ok := strings.CutPrefix(strings.TrimSpace(color), "#")
	if !ok {
		return 0, 0, 0, false
	}
	if len(hex) == 3 {
		hex = string([]byte{hex[0], hex[0], hex[1], hex[1], hex[2], hex[2]})
	}
	if len(hex) != 6 {
		return 0, 0, 0, false
	}
	var channels [3]float64
	for i := range channels {
		value, err := strconv.ParseUint(hex[2*i:2*i+2], 16, 8)
		if err != nil {
			return 0, 0, 0, false
		}
		channels[i] = float64(value) / 255
	}
	return channels[0], channels[1], channels[2], true
}

// rgbToHSL converts a color to its hue in degrees and its saturation and
// lightness from 0 to 1.
func rgbToHSL(red, green, blue float64) (hue, saturation, lightness float64) {
	largest := max(red, green, blue)
	smallest := min(red, green, blue)
	lightness = (largest + smallest) / 2
	chroma := largest - smallest
	if chroma == 0 {
		return 0, 0, lightness
	}
	saturation = chroma / (1 - math.Abs(2*lightness-1))
	switch largest {
	case red:
		hue = math.Mod((green-blue)/chroma+6, 6)
	case green:
		hue = (blue-red)/chroma + 2
	default:
		hue = (red-green)/chroma + 4
	}
	return hue * 60, saturation, lightness
}

// hslToRGB converts a hue in degrees and a saturation and lightness from 0 to
// 1 to red, green, and blue components from 0 to 1.
func hslToRGB(hue, saturation, lightness float64) (red, green, blue float64) {
	chroma := (1 - math.Abs(2*lightness-1)) * saturation
	sector := hue / 60
	second := chroma * (1 - math.Abs(math.Mod(sector, 2)-1))
	switch int(sector) {
	case 0:
		red, green = chroma, second
	case 1:
		red, green = second, chroma
	case 2:
		green, blue = chroma, second
	case 3:
		green, blue = second, chroma
	case 4:
		red, blue = second, chroma
	default:
		red, blue = chroma, second
	}
	offset := lightness - chroma/2
	return red + offset, green + offset, blue + offset
}

func toByte(channel float64) int {
	return int(math.Round(max(0, min(1, channel)) * 255))
}
