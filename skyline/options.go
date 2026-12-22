package skyline

import (
	"fmt"
	"math"
	"slices"
	"strings"
)

// Options configures the drawing. The size of the page is the size of the
// scene's canvas, and the colors of the towers, the streets, the grid, and the
// ground come from the scene.
type Options struct {
	// CameraHeight is the angle of the camera above the ground, in degrees.
	// A low camera sees mostly walls, and a high camera sees mostly roofs.
	CameraHeight float64
	// CameraAngle turns the scene under the camera, in degrees.
	CameraAngle float64
	// Zoom magnifies the scene. At 1, about 22 grid cells fit across a square
	// page, or fewer if the design has fewer cells.
	Zoom float64
	// TowerHeight multiplies the height of every tower.
	TowerHeight float64

	// Fog is the amount of fog, from 0 for none to 1.
	Fog float64

	// Shadows reports whether the towers cast shadows on the ground.
	Shadows bool
	// LightAngle is the direction that the light comes from, in degrees
	// clockwise from the horizon: 0 is behind the scene, 90 is the right, 180
	// is behind the camera, and 270 is the left. It shades the walls, and the
	// shadows fall the opposite way.
	LightAngle float64
	// LightHeight is the angle of the light above the ground, in degrees. A
	// low light casts long shadows.
	LightHeight float64

	// Horizon is the place where the ground meets the sky, as a fraction of
	// the page's height from its top edge. At 0, the ground fills the page.
	Horizon float64
	// Sky names the set of background colors, which SkyNames lists. With
	// SkyNone, the scene's own background fills the page, and the drawing has
	// no sun, stars, or distant skyline.
	Sky string
	// The following colors replace the colors of Sky. An empty color keeps
	// the color of Sky. SkyColor is the color far from the sun, HorizonColor
	// is the color around it, and the sun fades from SunColor at its top to
	// SunsetColor at its bottom.
	SkyColor     string
	HorizonColor string
	SunColor     string
	SunsetColor  string
	FogColor     string
	// ShowSun draws the sun and the rings around it. Without it, the sky is
	// a plain gradient. SunX is the place of the sun as a fraction of the
	// page's width, SunHeight is its height above the horizon as a fraction of
	// the sky, and SunSize is its radius as a fraction of the page's shorter
	// side.
	ShowSun   bool
	SunX      float64
	SunHeight float64
	SunSize   float64
	// ShowSkyline draws distant towers along the horizon.
	ShowSkyline bool
	// ShowStars draws stars. A light sky has none.
	ShowStars bool

	// Seed selects the windows, the signs, and the heights of the towers.
	Seed int64 `json:"-"`
}

// SkyNone is the name of the sky that draws no sky.
const SkyNone = "none"

// Sky is a named set of background colors. Each color has the form #rrggbb.
type Sky struct {
	Name         string
	Label        string
	SkyColor     string
	HorizonColor string
	SunColor     string
	SunsetColor  string
	FogColor     string
}

// skies lists the sets of background colors. The first one is the default.
var skies = []Sky{
	{"neon", "Neon (violet and pink)", "#0b0620", "#a81f72", "#ffe45e", "#e81f8f", "#c42c8a"},
	{"smog", "Smog (brown and orange)", "#1c1012", "#e5741f", "#fff1c4", "#ffab48", "#d9752a"},
	{"acid", "Acid (green)", "#020c10", "#1a8a5c", "#f4ffb8", "#3fc466", "#2f9c66"},
	{"night", "Night (blue with a pale moon)", "#05070f", "#24406e", "#f4f7ff", "#9db8e0", "#2c4a78"},
	{"paper", "Paper (cream with a red sun)", "#f3e6cc", "#ebc89d", "#e2483d", "#e2483d", "#f0d2a8"},
}

// Skies returns the sets of background colors that Options.Sky can name. It
// leaves out SkyNone, which has no colors.
func Skies() []Sky { return slices.Clone(skies) }

// SkyNames returns every value that Options.Sky accepts.
func SkyNames() []string {
	var names []string
	for _, s := range skies {
		names = append(names, s.Name)
	}
	return append(names, SkyNone)
}

// DefaultOptions returns the options of a city under a sunset.
func DefaultOptions() Options {
	return Options{
		CameraHeight: 38,
		CameraAngle:  14,
		Zoom:         1,
		TowerHeight:  1,
		Fog:          0.5,
		Shadows:      true,
		LightAngle:   254,
		LightHeight:  60,
		Horizon:      0.5,
		Sky:          skies[0].Name,
		ShowSun:      true,
		SunX:         0.45,
		SunHeight:    0.32,
		SunSize:      0.33,
		ShowSkyline:  true,
		ShowStars:    true,
	}
}

// TiltedOptions returns the options of a view from high above, in which the
// ground fills the page and the towers are low, so that the layout of the
// scene stays easy to read.
func TiltedOptions() Options {
	o := DefaultOptions()
	o.CameraHeight = 62
	o.CameraAngle = 8
	o.Zoom = 0.8
	o.TowerHeight = 0.55
	o.Fog = 0.3
	o.Horizon = 0
	return o
}

// Normalize fills in the colors of the sky and checks every option.
func (o Options) Normalize() (Options, error) {
	for _, f := range []struct {
		name            string
		value           float64
		lowest, highest float64
	}{
		{"camera height", o.CameraHeight, 10, 85},
		{"camera angle", o.CameraAngle, -360, 360},
		{"zoom", o.Zoom, 0.4, 5},
		{"tower height", o.TowerHeight, 0, 3},
		{"fog", o.Fog, 0, 1},
		{"light angle", o.LightAngle, -360, 360},
		{"light height", o.LightHeight, 10, 90},
		{"horizon", o.Horizon, 0, 0.9},
		{"sun position", o.SunX, 0, 1},
		{"sun height", o.SunHeight, 0, 1},
		{"sun size", o.SunSize, 0.02, 1},
	} {
		if math.IsNaN(f.value) || f.value < f.lowest || f.value > f.highest {
			return o, fmt.Errorf("%s must be between %g and %g", f.name, f.lowest, f.highest)
		}
	}
	o.Sky = strings.TrimSpace(o.Sky)
	if o.Sky == "" {
		o.Sky = skies[0].Name
	}
	if !slices.Contains(SkyNames(), o.Sky) {
		return o, fmt.Errorf("unknown sky %q; use one of %s", o.Sky, strings.Join(SkyNames(), ", "))
	}
	sky := skies[0]
	for _, s := range skies {
		if s.Name == o.Sky {
			sky = s
		}
	}
	for _, c := range []struct {
		name  string
		color *string
		none  string
	}{
		{"sky color", &o.SkyColor, sky.SkyColor},
		{"horizon color", &o.HorizonColor, sky.HorizonColor},
		{"sun color", &o.SunColor, sky.SunColor},
		{"sunset color", &o.SunsetColor, sky.SunsetColor},
		// Without a sky, an empty fog color stands for the background.
		{"fog color", &o.FogColor, sky.FogColor},
	} {
		*c.color = strings.TrimSpace(*c.color)
		if *c.color == "" {
			if o.Sky == SkyNone {
				continue
			}
			*c.color = c.none
		}
		if _, err := parseColor(*c.color); err != nil {
			return o, fmt.Errorf("%s: %w", c.name, err)
		}
	}
	return o, nil
}
