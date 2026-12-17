package virus

import (
	"fmt"
	"strconv"
	"strings"
)

const (
	// hotLightening is how far the color of recent infections lies from the
	// accent color toward white.
	hotLightening = 0.3
	// coldDarkening is how far the color of old infections lies from the
	// accent color toward black.
	coldDarkening = 0.55
)

// heatColors returns the colors of hot, warm, and cold infections. Warm
// infections use the accent color itself. If the accent color is a hex color,
// hot infections use a lighter version of it and cold infections a darker
// version. A named color cannot be mixed, so all three heats use it as it is.
func heatColors(accent string) (hot, warm, cold string) {
	rgb, ok := parseHexColor(accent)
	if !ok {
		return accent, accent, accent
	}
	return mixColor(rgb, [3]int{255, 255, 255}, hotLightening), accent, mixColor(rgb, [3]int{0, 0, 0}, coldDarkening)
}

// parseHexColor returns the red, green, and blue components of a #RGB or
// #RRGGBB color.
func parseHexColor(color string) ([3]int, bool) {
	hex, ok := strings.CutPrefix(color, "#")
	if !ok {
		return [3]int{}, false
	}
	if len(hex) == 3 {
		hex = string([]byte{hex[0], hex[0], hex[1], hex[1], hex[2], hex[2]})
	}
	if len(hex) != 6 {
		return [3]int{}, false
	}
	var rgb [3]int
	for i := range rgb {
		value, err := strconv.ParseUint(hex[2*i:2*i+2], 16, 8)
		if err != nil {
			return [3]int{}, false
		}
		rgb[i] = int(value)
	}
	return rgb, true
}

// mixColor returns the color that lies the fraction t of the way from a to b,
// as a #RRGGBB color.
func mixColor(a, b [3]int, t float64) string {
	var mixed [3]int
	for i := range mixed {
		mixed[i] = int(float64(a[i]) + t*float64(b[i]-a[i]) + 0.5)
	}
	return fmt.Sprintf("#%02X%02X%02X", mixed[0], mixed[1], mixed[2])
}
