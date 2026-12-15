// Package landscape generates artwork that shows a landscape in perspective,
// as a halftone on the hexagonal lattice. It builds terrain in memory, floods
// its lowest parts with a sea and lakes, and casts rays from a camera through
// the cells of the lattice to find the land, the water, the sky, or the sun
// behind each cell. Each cell becomes a filled hexagon whose size shows how
// bright the scene is there, like a dot of a printed photograph.
//
// The lattice lies flat on the canvas, so the dots keep the same spacing
// however far away the land is. Haze mixes the colors of distant land and
// water into the color of the sky.
package landscape

import (
	"fmt"
	"math"
	"regexp"
	"strings"
)

// Options contains the settings used to generate a landscape. The canvas and
// the lattice are measured in inches. The world is measured in kilometers,
// except for heights, which are measured in meters. Angles are measured in
// degrees.
//
// The world uses coordinates with their origin at the middle of the world. X
// grows toward the east, and Y grows toward the north. A compass heading of 0
// points north, and a heading of 90 points east.
type Options struct {
	// Width and Height are the physical dimensions of the SVG canvas.
	Width  float64
	Height float64
	// Orientation is "pointy" or "flat", and it selects the orientation of the
	// hexagons.
	Orientation string

	// LandColor, WaterColor, SkyColor, and SunColor are the colors of the
	// land, the water, the sky, and the sun. Each is a #RGB or #RRGGBB hex
	// color, because the generator mixes the land and water colors with the
	// sky color to draw the haze.
	LandColor  string
	WaterColor string
	SkyColor   string
	SunColor   string
	// Background is the canvas fill. The values "none" and "transparent" leave
	// the canvas transparent.
	Background string

	// LandGlow, WaterGlow, SkyGlow, and SunGlow add a neon bloom to the land,
	// the water, the sky, and the sun.
	LandGlow  bool
	WaterGlow bool
	SkyGlow   bool
	SunGlow   bool
	// GlowBlurRadius is the Gaussian blur standard deviation of every glow, in
	// inches.
	GlowBlurRadius float64
	// GlowOpacity is the opacity of every glow, from 0 to 1.
	GlowOpacity float64

	// WorldWidth and WorldHeight are the size of the world from west to east
	// and from south to north, in kilometers (1-500). Beyond the edges of the
	// world, the sea continues to the horizon.
	WorldWidth  float64
	WorldHeight float64
	// FeatureSize is the size of the largest hills and mountain ranges, in
	// kilometers (1-200).
	FeatureSize float64
	// Mountains is the weight of the mountain ranges against the rolling
	// hills (0-4). A value of 0 leaves only the hills.
	Mountains float64
	// Warp is how far the generator bends the landforms, as a fraction of
	// FeatureSize (0-2).
	Warp float64
	// Erosion is how deeply the rivers cut their valleys into the land
	// (0-10). A value of 0 turns the erosion off.
	Erosion float64
	// Relief is the height of the highest point of the world above the sea,
	// in meters (10-10000).
	Relief float64
	// WaterFraction is the fraction of the world that lies under the sea
	// (0-0.9).
	WaterFraction float64
	// Island sinks the edges of the world below the sea, so that the world
	// becomes an island (0-1). A value of 0 leaves the edges as the terrain
	// makes them.
	Island float64
	// MinLakeArea is the area of the smallest lake, in square kilometers
	// (0-1000). A basin without an outlet that is smaller than this stays
	// dry.
	MinLakeArea float64
	// Detail is the height of the fine bumps that the generator adds to the
	// land, in meters (0-1000). The heightmap has one pixel for each 100
	// meters, so without this detail the ground near the camera looks smooth.
	// A value of 0 turns the detail off.
	Detail float64
	// DetailSize is the size of the largest bumps of the detail, in
	// kilometers (0.05-10).
	DetailSize float64
	// Waves is the steepness of the waves on the water (0-1). Waves break up
	// the reflections, so that the sun glitters on the water. A value of 0
	// leaves the water as flat as a mirror.
	Waves float64

	// CameraX and CameraY are the position of the camera in the world, in
	// kilometers. The camera must lie inside the world.
	CameraX float64
	CameraY float64
	// CameraHeight is the height of the camera above the ground or the water
	// under it, in meters (1-100000).
	CameraHeight float64
	// CameraHeading is the compass direction in which the camera looks
	// (-360-360).
	CameraHeading float64
	// CameraTilt is how far the camera looks above the horizon (-90-90). A
	// negative tilt looks down.
	CameraTilt float64
	// FieldOfView is the angle that the width of the canvas covers (1-150).
	FieldOfView float64

	// SunAzimuth is the compass direction of the sun (-360-360).
	SunAzimuth float64
	// SunElevation is the angle of the sun above the horizon (-10-90). If
	// the sun lies below the horizon, it lights only the sky.
	SunElevation float64
	// SunSize is the angular radius of the disc of the sun (0-20). The real
	// sun is about 0.27 degrees across, which is too small to show on most
	// canvases. A value of 0 hides the disc but keeps the light.
	SunSize float64

	// HazeDistance is the distance over which the haze hides about 63% of
	// the land and the water, in kilometers (0-10000). A value of 0 turns the
	// haze off.
	HazeDistance float64
	// HazeLevels is the number of colors between the land or water color and
	// the sky color that the haze uses (2-32).
	HazeLevels int

	// HalftoneMinScale is the size of the smallest dots, as a fraction of the
	// full cell size (0.1-1).
	HalftoneMinScale float64
	// Samples is the number of rays that the generator casts through each
	// cell along each axis (1-6). The generator averages the rays, so more
	// samples make smoother edges and take longer.
	Samples int

	// Pitch is the center-to-center spacing of neighboring lattice positions.
	Pitch float64
	// Grout is the width of the dark gap between the hexagons of two
	// neighboring cells. The generator sets the radius of the hexagons so
	// that the gap has this width.
	Grout float64
	// ComponentStrokeWidth is the outline width of the hexagons.
	ComponentStrokeWidth float64

	// Seed makes generation reproducible. If it is nil, the generator chooses a
	// new seed for each generation.
	Seed *int64
}

// DefaultOptions returns the default settings for SVG generation.
func DefaultOptions() Options {
	return Options{
		Width:                10,
		Height:               6,
		Orientation:          "pointy",
		LandColor:            "#F2B035",
		WaterColor:           "#3DF2FF",
		SkyColor:             "#8C7BFF",
		SunColor:             "#FFF4D6",
		Background:           "none",
		SunGlow:              true,
		GlowBlurRadius:       0.03,
		GlowOpacity:          0.35,
		WorldWidth:           40,
		WorldHeight:          40,
		FeatureSize:          8,
		Mountains:            0.9,
		Warp:                 0.4,
		Erosion:              1,
		Relief:               2500,
		WaterFraction:        0.2,
		MinLakeArea:          0.5,
		Detail:               250,
		DetailSize:           0.8,
		Waves:                0.1,
		CameraHeight:         1000,
		CameraTilt:           -6,
		FieldOfView:          60,
		SunAzimuth:           270,
		SunElevation:         20,
		SunSize:              2.5,
		HazeDistance:         20,
		HazeLevels:           8,
		HalftoneMinScale:     0.15,
		Samples:              3,
		Pitch:                0.05,
		Grout:                0.01,
		ComponentStrokeWidth: 0.005,
	}
}

// Validate reports whether the options are acceptable. It returns nil, or the
// error that Generate would return before it starts to build the landscape.
func (o Options) Validate() error {
	_, err := normalizeOptions(o)
	return err
}

// hexColorPattern matches a #RGB or #RRGGBB hex color.
var hexColorPattern = regexp.MustCompile(`^#([0-9A-Fa-f]{3}|[0-9A-Fa-f]{6})$`)

// normalizeOptions trims the color strings, fills in the defaults for empty
// strings, and checks every value.
func normalizeOptions(o Options) (Options, error) {
	for _, color := range []struct {
		name  string
		value *string
	}{
		{"land color", &o.LandColor},
		{"water color", &o.WaterColor},
		{"sky color", &o.SkyColor},
		{"sun color", &o.SunColor},
	} {
		*color.value = strings.TrimSpace(*color.value)
		if !hexColorPattern.MatchString(*color.value) {
			return o, fmt.Errorf("%s %q must be a #RGB or #RRGGBB hex color", color.name, *color.value)
		}
	}
	o.Background = strings.TrimSpace(o.Background)
	if o.Background == "" {
		o.Background = "none"
	}
	if o.Orientation == "" {
		o.Orientation = "pointy"
	}
	if o.Orientation != "pointy" && o.Orientation != "flat" {
		return o, fmt.Errorf("orientation must be either %q or %q", "pointy", "flat")
	}

	for _, item := range []struct {
		name  string
		value float64
	}{
		{"width", o.Width},
		{"height", o.Height},
		{"pitch", o.Pitch},
		{"grout", o.Grout},
		{"component stroke width", o.ComponentStrokeWidth},
	} {
		if !isFinite(item.value) || item.value <= 0 {
			return o, fmt.Errorf("%s must be finite and greater than zero", item.name)
		}
	}
	if !isFinite(o.GlowBlurRadius) || o.GlowBlurRadius < 0 {
		return o, fmt.Errorf("glow blur radius must be finite and greater than or equal to zero")
	}
	if !isFinite(o.GlowOpacity) || o.GlowOpacity < 0 || o.GlowOpacity > 1 {
		return o, fmt.Errorf("glow opacity must be between 0 and 1")
	}
	glow := o.LandGlow || o.WaterGlow || o.SkyGlow || o.SunGlow
	if glow && (o.GlowBlurRadius == 0 || o.GlowOpacity == 0) {
		return o, fmt.Errorf("glow requires a positive blur radius and opacity")
	}

	for _, item := range []struct {
		name      string
		value     float64
		low, high float64
	}{
		{"world width", o.WorldWidth, 1, 500},
		{"world height", o.WorldHeight, 1, 500},
		{"feature size", o.FeatureSize, 1, 200},
		{"mountains", o.Mountains, 0, 4},
		{"warp", o.Warp, 0, 2},
		{"erosion", o.Erosion, 0, 10},
		{"relief", o.Relief, 10, 10000},
		{"water fraction", o.WaterFraction, 0, 0.9},
		{"island", o.Island, 0, 1},
		{"minimum lake area", o.MinLakeArea, 0, 1000},
		{"detail", o.Detail, 0, 1000},
		{"detail size", o.DetailSize, 0.05, 10},
		{"waves", o.Waves, 0, 1},
		{"camera x", o.CameraX, -o.WorldWidth / 2, o.WorldWidth / 2},
		{"camera y", o.CameraY, -o.WorldHeight / 2, o.WorldHeight / 2},
		{"camera height", o.CameraHeight, 1, 100000},
		{"camera heading", o.CameraHeading, -360, 360},
		{"camera tilt", o.CameraTilt, -90, 90},
		{"field of view", o.FieldOfView, 1, 150},
		{"sun azimuth", o.SunAzimuth, -360, 360},
		{"sun elevation", o.SunElevation, -10, 90},
		{"sun size", o.SunSize, 0, 20},
		{"haze distance", o.HazeDistance, 0, 10000},
		{"halftone minimum scale", o.HalftoneMinScale, 0.1, 1},
	} {
		if !isFinite(item.value) || item.value < item.low || item.value > item.high {
			return o, fmt.Errorf("%s must be from %g to %g", item.name, item.low, item.high)
		}
	}
	for _, item := range []struct {
		name      string
		value     int
		low, high int
	}{
		{"haze level count", o.HazeLevels, 2, 32},
		{"sample count", o.Samples, 1, 6},
	} {
		if item.value < item.low || item.value > item.high {
			return o, fmt.Errorf("%s must be from %d to %d", item.name, item.low, item.high)
		}
	}

	if cellRadius(o) <= 0 {
		return o, fmt.Errorf("grout and component stroke width must together be less than the pitch")
	}
	return o, nil
}

const sqrt3 = 1.7320508075688772935

// cellRadius returns the outer radius of a hexagon of full size. Two
// neighboring hexagons face each other with parallel sides, and the outer
// edges of their outlines are Grout apart.
func cellRadius(o Options) float64 {
	return (o.Pitch - o.Grout - o.ComponentStrokeWidth) / sqrt3
}

func isFinite(value float64) bool {
	return !math.IsNaN(value) && !math.IsInf(value, 0)
}
