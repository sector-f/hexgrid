package geometry

import (
	"encoding/json"
	"encoding/xml"
	"fmt"
	"math"
	"regexp"
	"slices"
)

// Screen is a part of a design that shows a screen, such as a display on a console. Render ignores
// it, and RenderLight records it, so that a program can treat it as a screen of its own.
type Screen struct {
	// Outline holds the corners of the screen. It can extend past the edges of the design.
	Outline []Point `json:"outline"`
	// Covers holds the corners of shapes in front of the screen, which hide parts of it.
	Covers [][]Point `json:"covers,omitempty"`
}

// Validate reports whether the screen has usable shapes.
func (s Screen) Validate() error {
	for _, shape := range slices.Concat([][]Point{s.Outline}, s.Covers) {
		if len(shape) < 3 {
			return fmt.Errorf("a shape has %d corners, but it needs at least 3", len(shape))
		}
		for _, p := range shape {
			if math.IsNaN(p.X-p.X) || math.IsNaN(p.Y-p.Y) {
				return fmt.Errorf("a corner at (%g, %g) is not finite", p.X, p.Y)
			}
		}
	}
	return nil
}

// ScreenMap holds the places of the screens in a picture of a design. All coordinates are in
// inches from the upper left corner of the picture.
type ScreenMap struct {
	// Design holds the corners of the area that the design fills. No screen is visible outside of
	// it.
	Design  []Point  `json:"design"`
	Screens []Screen `json:"screens"`
}

// screenMapID is the ID of the <metadata> element that holds a ScreenMap.
const screenMapID = "hexgrid-screens"

// screenMap returns the places of the screens in the picture of the scene, whose frame can shrink
// the design.
func (s Scene) screenMap() ScreenMap {
	left, top, scale := s.Frame.Placement(s.Width, s.Height)
	place := func(points []Point) []Point {
		placed := make([]Point, len(points))
		for i, p := range points {
			// More digits would only make the file larger.
			placed[i] = Point{X: math.Round((left+scale*p.X)*1e4) / 1e4, Y: math.Round((top+scale*p.Y)*1e4) / 1e4}
		}
		return placed
	}
	m := ScreenMap{Design: place(s.Outline.Polygon(s.Width, s.Height)), Screens: []Screen{}}
	for _, screen := range s.Screens {
		placed := Screen{Outline: place(screen.Outline)}
		for _, cover := range screen.Covers {
			placed.Covers = append(placed.Covers, place(cover))
		}
		m.Screens = append(m.Screens, placed)
	}
	return m
}

// screenMapElement returns the <metadata> element that holds the screens of the scene, or an empty
// string if its generator does not mark screens.
func screenMapElement(scene Scene) string {
	if !scene.lightOnly || scene.Screens == nil {
		return ""
	}
	encoded, err := json.Marshal(scene.screenMap())
	if err != nil {
		// JSON cannot hold coordinates that are not finite, and such a scene has no picture either.
		return ""
	}
	// The text consists of numbers and fixed names, so it has nothing to escape.
	return fmt.Sprintf(`<metadata id="%s">%s</metadata>`, screenMapID, encoded)
}

var screenMapPattern = regexp.MustCompile(`(?s)<metadata id="` + screenMapID + `">(.*?)</metadata>`)

// ReadScreenMap returns the places of the screens that RenderLight recorded in an SVG. ok is false
// if the SVG does not record any, because its generator does not mark screens.
func ReadScreenMap(light []byte) (m ScreenMap, ok bool, err error) {
	match := screenMapPattern.FindSubmatch(light)
	if match == nil {
		return ScreenMap{}, false, nil
	}
	var text string
	if err := xml.Unmarshal(match[0], &text); err != nil {
		return ScreenMap{}, false, fmt.Errorf("decode the screens: %w", err)
	}
	if err := json.Unmarshal([]byte(text), &m); err != nil {
		return ScreenMap{}, false, fmt.Errorf("decode the screens: %w", err)
	}
	for i, screen := range append(slices.Clone(m.Screens), Screen{Outline: m.Design}) {
		if err := screen.Validate(); err != nil {
			return ScreenMap{}, false, fmt.Errorf("screen %d: %w", i, err)
		}
	}
	return m, true, nil
}
