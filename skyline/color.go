package skyline

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"golang.org/x/image/colornames"
)

type rgb [3]float64

var (
	black = rgb{}
	white = rgb{255, 255, 255}
)

// parseColor reads a color such as #ff8800 or #f80, or a CSS color name. The
// renderer mixes colors, so it needs their values and cannot pass other CSS
// notations through to the SVG.
func parseColor(s string) (rgb, error) {
	s = strings.ToLower(strings.TrimSpace(s))
	if c, ok := colornames.Map[s]; ok {
		return rgb{float64(c.R), float64(c.G), float64(c.B)}, nil
	}
	if digits, ok := strings.CutPrefix(s, "#"); ok {
		if len(digits) == 3 {
			digits = string([]byte{digits[0], digits[0], digits[1], digits[1], digits[2], digits[2]})
		}
		if n, err := strconv.ParseUint(digits, 16, 32); err == nil && len(digits) == 6 {
			return rgb{float64(n >> 16), float64(n >> 8 & 255), float64(n & 255)}, nil
		}
	}
	return rgb{}, fmt.Errorf("the tilted and city views cannot use the color %q; use a color such as #ff8800 or a CSS color name", s)
}

// noPaint reports whether an SVG paint value draws nothing.
func noPaint(s string) bool {
	s = strings.ToLower(strings.TrimSpace(s))
	return s == "" || s == "none" || s == "transparent"
}

func (c rgb) String() string {
	return fmt.Sprintf("#%02x%02x%02x", int(math.Round(c[0])), int(math.Round(c[1])), int(math.Round(c[2])))
}

func (c rgb) mix(d rgb, t float64) rgb {
	t = max(0, min(1, t))
	return rgb{c[0] + (d[0]-c[0])*t, c[1] + (d[1]-c[1])*t, c[2] + (d[2]-c[2])*t}
}

// light reports whether dark lines show better on the color than light lines.
func (c rgb) light() bool { return 0.299*c[0]+0.587*c[1]+0.114*c[2] > 128 }

// palette holds the colors that the renderer derives from the scene and from
// the sky.
type palette struct {
	sky, horizon, sun, sunset, fog rgb
	ground                         rgb
	// bare reports that the page has neither a sky nor a background, so the
	// ground is transparent.
	bare bool
	// print reports that the ground is light. The walls then have a lit side
	// and a shaded side in full color, as in a screen print, and nothing glows.
	print bool
	dark  rgb // walls that face away from the light, and the backs of signs
	lamps []rgb
	signs []rgb
}

// newPalette derives the colors. The colors argument holds the different colors
// of the scene's layers, in the order of the layers.
func newPalette(o Options, background string, colors []rgb) (palette, error) {
	var p palette
	var err error
	read := func(s string, fallback rgb) rgb {
		if s == "" || err != nil {
			return fallback
		}
		var c rgb
		c, err = parseColor(s)
		return c
	}
	noSky := o.Sky == SkyNone
	nothing := rgb{14, 14, 24}
	p.sky = read(o.SkyColor, nothing)
	p.ground = p.sky
	if noSky {
		p.ground = nothing
	}
	if !noPaint(background) {
		p.ground = read(background, nothing)
	} else {
		p.bare = noSky
	}
	p.horizon = read(o.HorizonColor, p.ground)
	p.sun = read(o.SunColor, rgb{255, 228, 94})
	p.sunset = read(o.SunsetColor, p.sun)
	p.fog = read(o.FogColor, p.ground)
	if err != nil {
		return p, err
	}

	base, accent := white, white
	if len(colors) > 0 {
		base, accent = colors[0], colors[len(colors)-1]
	}
	p.print = p.ground.light()
	if p.print {
		p.dark = base.mix(black, 0.35)
		p.lamps = []rgb{p.ground.mix(white, 0.3), p.sun.mix(p.ground, 0.25)}
		p.signs = []rgb{p.sunset.mix(white, 0.3), p.ground}
		return p, nil
	}
	p.dark = p.ground.mix(base, 0.04)
	p.lamps = []rgb{{255, 210, 122}, {255, 210, 122}, base.mix(white, 0.5), accent.mix(white, 0.5)}
	p.signs = []rgb{accent, p.sun}
	for i := len(colors) - 2; i >= 0 && len(p.signs) < 5; i-- {
		p.signs = append(p.signs, colors[i])
	}
	return p, nil
}

func hash(n ...uint64) uint64 {
	h := uint64(14695981039346656037)
	for _, v := range n {
		h ^= v
		h *= 0x9E3779B97F4A7C15
		h ^= h >> 29
	}
	return h
}

// chance turns a hash into a number from 0 to 1.
func chance(h uint64) float64 { return float64(hash(h, 3)>>11) / (1 << 53) }
