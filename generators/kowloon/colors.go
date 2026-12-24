package kowloon

import (
	"image/color"
	"math"
	"strconv"
)

// reddest returns the color of the signs whose hue is nearest to red, for tail lights.
// It is the accent color if none of them is a hexadecimal number with a hue.
func reddest(colors [colorCount]string) int {
	best, nearest := accent, math.Inf(1)
	for i := accent; i < colorCount; i++ {
		c, ok := parseHexColor(colors[i])
		if !ok {
			continue
		}
		high, low := max(c.R, c.G, c.B), min(c.R, c.G, c.B)
		if high == low {
			continue
		}
		// distance is how far the hue is from red, where 1 is as far as yellow or
		// magenta and 3 is cyan.
		var distance float64
		spread := float64(high - low)
		switch high {
		case c.R:
			distance = float64(max(c.G, c.B)-low) / spread
		case c.G:
			distance = 2 + float64(int(c.B)-int(c.R))/spread
		default:
			distance = 2 + float64(int(c.G)-int(c.R))/spread
		}
		if distance < nearest {
			best, nearest = i, distance
		}
	}
	return best
}

// parseHexColor parses a color in the form #rgb or #rrggbb.
func parseHexColor(text string) (color.RGBA, bool) {
	if len(text) == 4 && text[0] == '#' {
		text = string([]byte{'#', text[1], text[1], text[2], text[2], text[3], text[3]})
	}
	if len(text) != 7 || text[0] != '#' {
		return color.RGBA{}, false
	}
	n, err := strconv.ParseUint(text[1:], 16, 32)
	return color.RGBA{uint8(n >> 16), uint8(n >> 8), uint8(n), 255}, err == nil
}
