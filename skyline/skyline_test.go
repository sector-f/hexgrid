package skyline_test

import (
	"context"
	"math"
	"regexp"
	"strings"
	"testing"

	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/generators/sigil"
	"github.com/sector-f/hexgrid/internal/svgtest"
	"github.com/sector-f/hexgrid/skyline"
)

func scene(t *testing.T, change func(*sigil.Options)) hexgrid.Scene {
	t.Helper()
	seed := int64(3)
	o := sigil.DefaultOptions()
	o.Seed = &seed
	if change != nil {
		change(&o)
	}
	s, err := sigil.GenerateScene(context.Background(), o)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func render(t *testing.T, s hexgrid.Scene, change func(*skyline.Options)) string {
	t.Helper()
	o := skyline.DefaultOptions()
	if change != nil {
		change(&o)
	}
	svg, err := skyline.Render(s, o)
	if err != nil {
		t.Fatal(err)
	}
	svgtest.CheckWellFormed(t, svg)
	if strings.Contains(svg, "NaN") || strings.Contains(svg, "Inf") {
		t.Error("the SVG holds a coordinate that is not a number")
	}
	return svg
}

// TestRenderAcceptsTheLimitsOfEveryOption draws at both ends of each range and
// with every sky, on a dark, a light, and a transparent background.
func TestRenderAcceptsTheLimitsOfEveryOption(t *testing.T) {
	changes := map[string]func(*skyline.Options){
		"lowest": func(o *skyline.Options) {
			o.CameraHeight, o.CameraAngle, o.Zoom, o.TowerHeight, o.Fog = 10, -360, 0.4, 0, 0
			o.LightAngle, o.LightHeight, o.Horizon, o.SunX, o.SunHeight, o.SunSize = -360, 10, 0, 0, 0, 0.02
		},
		"highest": func(o *skyline.Options) {
			o.CameraHeight, o.CameraAngle, o.Zoom, o.TowerHeight, o.Fog = 85, 360, 5, 3, 1
			o.LightAngle, o.LightHeight, o.Horizon, o.SunX, o.SunHeight, o.SunSize = 360, 90, 0.9, 1, 1, 1
		},
	}
	for _, name := range skyline.SkyNames() {
		changes[name] = func(o *skyline.Options) { o.Sky = name }
	}
	for _, background := range []string{"none", "#0b0b16", "ivory"} {
		s := scene(t, func(o *sigil.Options) { o.Background = background })
		for name, change := range changes {
			t.Run(background+"/"+name, func(t *testing.T) { render(t, s, change) })
		}
	}
}

func TestNormalizeRejectsInvalidOptions(t *testing.T) {
	for name, change := range map[string]func(*skyline.Options){
		"camera height": func(o *skyline.Options) { o.CameraHeight = 5 },
		"zoom":          func(o *skyline.Options) { o.Zoom = math.NaN() },
		"fog":           func(o *skyline.Options) { o.Fog = 1.1 },
		"light height":  func(o *skyline.Options) { o.LightHeight = 0 },
		"horizon":       func(o *skyline.Options) { o.Horizon = -0.1 },
		"unknown sky":   func(o *skyline.Options) { o.Sky = "beige" },
		"sun color":     func(o *skyline.Options) { o.SunColor = "url(#x)" },
	} {
		o := skyline.DefaultOptions()
		change(&o)
		if _, err := o.Normalize(); err == nil || !strings.Contains(err.Error(), name) {
			t.Errorf("%s: error = %v, want one that names it", name, err)
		}
	}
}

func TestNormalizeKeepsTheChosenColors(t *testing.T) {
	o := skyline.DefaultOptions()
	o.Sky, o.SunColor = "smog", "gold"
	o, err := o.Normalize()
	if err != nil {
		t.Fatal(err)
	}
	if o.SunColor != "gold" || o.FogColor != "#d9752a" {
		t.Errorf("sun and fog colors = %q, %q, want gold and the fog of the smog sky", o.SunColor, o.FogColor)
	}
}

func TestRenderIsReproducible(t *testing.T) {
	s := scene(t, nil)
	first := render(t, s, nil)
	if render(t, s, nil) != first {
		t.Error("two drawings of the same scene differ")
	}
	if render(t, s, func(o *skyline.Options) { o.Seed = 1 }) == first {
		t.Error("another seed does not change the drawing")
	}
}

// shadow returns the path of the shadows, or an empty string.
func shadow(svg string) string {
	match := regexp.MustCompile(`<path fill="#000"[^>]* d="([^"]*)"`).FindStringSubmatch(svg)
	if match == nil {
		return ""
	}
	return match[1]
}

func TestShadowsFollowTheLight(t *testing.T) {
	s := scene(t, nil)
	left := shadow(render(t, s, nil))
	right := shadow(render(t, s, func(o *skyline.Options) { o.LightAngle = 90 }))
	low := shadow(render(t, s, func(o *skyline.Options) { o.LightHeight = 20 }))
	if left == "" || left == right || left == low {
		t.Error("the shadows do not change with the direction and the height of the light")
	}
	if got := shadow(render(t, s, func(o *skyline.Options) { o.Shadows = false })); got != "" {
		t.Error("the drawing has shadows although they are off")
	}
}

func TestFogAndSkyCanBeTurnedOff(t *testing.T) {
	s := scene(t, nil)
	if svg := render(t, s, nil); !strings.Contains(svg, "city-haze") || !strings.Contains(svg, "city-sun") {
		t.Error("the default drawing has no fog or no sun")
	}
	if svg := render(t, s, func(o *skyline.Options) { o.Fog = 0 }); strings.Contains(svg, "city-haze") || strings.Contains(svg, "city-smog") {
		t.Error("the drawing has fog although its amount is 0")
	}
	bare := render(t, s, func(o *skyline.Options) { o.Sky = skyline.SkyNone })
	for _, id := range []string{"city-sun", "city-sky", "city-earth", "city-haze"} {
		if strings.Contains(bare, id) {
			t.Errorf("the drawing without a sky or a background has %q", id)
		}
	}
}

// TestRenderDrawsUnusualScenes covers a scene without components, one with an
// outline, and one with a color that the renderer cannot mix.
func TestRenderDrawsUnusualScenes(t *testing.T) {
	render(t, hexgrid.Scene{Options: hexgrid.DefaultOptions(), Layers: []hexgrid.Layer{{Name: "base"}}}, nil)
	render(t, scene(t, func(o *sigil.Options) { o.TopWidth, o.ShowBackgroundGrid = 6, true }), nil)

	s := scene(t, nil)
	s.Layers[0].Color = "rgb(1, 2, 3)"
	if _, err := skyline.Render(s, skyline.DefaultOptions()); err == nil || !strings.Contains(err.Error(), "rgb(1, 2, 3)") {
		t.Errorf("error = %v, want one that names the color", err)
	}
}
