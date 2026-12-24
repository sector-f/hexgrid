// Package kowloon generates a crowded neighborhood at night, which takes after the
// Walled City of Kowloon, on a hexagonal lattice in isometric perspective. Traces
// along the three lattice directions draw the edges of the buildings and of
// everything in the streets, and components are the lights. The neon signs are
// written in an alphabet that the seed invents, in which each letter stands for a
// letter from A to Z.
package kowloon

import (
	"fmt"
	"math"
	"slices"
	"strings"

	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/generators/genopts"
)

// These constants are the values of Options.Place.
const (
	// PlaceAuto lets the seed choose one of the other places.
	PlaceAuto = "auto"
	// PlaceAlley is a narrow passage that turns twice between tall buildings.
	PlaceAlley = "alley"
	// PlaceMarket is a square with stalls and tables.
	PlaceMarket = "market"
	// PlaceCourtyard is a yard with a small temple and a gate.
	PlaceCourtyard = "courtyard"
	// PlaceCanal is a canal with boats and a footbridge.
	PlaceCanal = "canal"
	// PlaceRailway is a street beside an elevated railway.
	PlaceRailway = "railway"
	// PlaceStairs is a stairway that climbs along a building.
	PlaceStairs = "stairs"
	// PlaceSideAlley is a street from which an alley leads between two buildings.
	PlaceSideAlley = "side-alley"
	// PlaceInsideCorner is a street that turns in front of two buildings.
	PlaceInsideCorner = "inside-corner"
	// PlaceStreetCorner is a building with a street on two sides.
	PlaceStreetCorner = "street-corner"
	// PlaceCutaway is a block of houses that is cut open, so that it shows the rooms
	// and the alleys inside.
	PlaceCutaway = "cutaway"
)

// places lists every place that the seed can choose.
var places = []string{
	PlaceAlley, PlaceMarket, PlaceCourtyard, PlaceCanal, PlaceRailway,
	PlaceStairs, PlaceSideAlley, PlaceInsideCorner, PlaceStreetCorner, PlaceCutaway,
}

// Places returns the values of Options.Place, which start with PlaceAuto.
func Places() []string { return append([]string{PlaceAuto}, places...) }

// These constants are the values of Options.Reflections.
const (
	// ReflectionsFaint shows the light of the signs on the ground as small, dim
	// hexagons, which are larger where the light is stronger.
	ReflectionsFaint = "faint"
	// ReflectionsNone draws no reflections.
	ReflectionsNone = "none"
)

const (
	// maxSignCount is the largest number of hanging signs.
	maxSignCount = 200
	// MaxWordLength is the number of letters in the longest word that fits on a sign.
	MaxWordLength = 10
	// maxWords is the largest number of words in the options.
	maxWords = 200
)

// Options contains the settings used to generate a neighborhood. All dimensions are
// expressed in inches.
type Options struct {
	// Canvas holds the canvas size, the hexagon orientation, and the background.
	// The orientation must be "flat", because only then do lattice lines run
	// vertically.
	genopts.Canvas
	// Palette holds two of the five colors and the glow settings. BaseColor draws
	// the buildings, and AccentColor is the first color of the signs. The accent
	// glow applies to all the colors except BaseColor.
	genopts.Palette
	// SecondColor and ThirdColor are the other colors of the signs. LampColor is
	// the color of most windows and headlights, and of some signs. None of them may
	// be empty.
	SecondColor string
	ThirdColor  string
	LampColor   string
	// Lattice holds the pitch and the sizes of the components and traces. The
	// sizes of the components scale with the pitch. The drawing has no bundles and
	// no terminal pads, so TraceSpacing, NodeRadius, and TerminalStyle have no
	// effect.
	genopts.Lattice
	// BackgroundGrid controls the background hexagon grid.
	genopts.BackgroundGrid
	// FrameOptions holds the frame around the design and the wear of the print.
	genopts.FrameOptions

	// Place is one of the Place constants.
	Place string
	// SignCount is the number of hanging signs that the generator tries to put on
	// the walls (0-200). The signs above the shops do not count.
	// In PlaceCutaway, a third of the signs hang on the outside wall, and the others
	// hang in the alleys.
	SignCount int
	// Busyness is how much of the walls is busy and lit, from 0 to 1. It sets how
	// many windows are lit, how many shops are open, and how many buildings are
	// dark.
	Busyness float64
	// Reflections is ReflectionsFaint or ReflectionsNone.
	Reflections string
	// Words lists what the signs say. Each word has 1 to MaxWordLength letters from
	// A to Z. A sign uses only a word that fits on it, so the small signs above the
	// shops use only short words. If Words is empty, the signs use a built-in list.
	Words []string `json:",omitempty"`

	// Light sets how bright the parts of the picture are in the output of
	// hexgrid.RenderLight. It has no effect on the output of hexgrid.Render. The
	// zero Light means DefaultLight. Normalization replaces DefaultLight with the
	// zero Light, and JSON leaves that out.
	Light Light `json:",omitzero"`

	// Seed makes generation reproducible. If it is nil, the generator chooses a
	// new seed for each generation.
	Seed *int64
}

// DefaultOptions returns the default settings for SVG generation.
func DefaultOptions() Options {
	return Options{
		Canvas: genopts.Canvas{
			Width:       10,
			Height:      14,
			Orientation: "flat",
			Background:  "none",
		},
		Palette: genopts.Palette{
			BaseColor:            "#4F6FB0",
			AccentColor:          "#FF2F92",
			BaseGlowBlurRadius:   0.02,
			BaseGlowOpacity:      0.4,
			BaseGlowStyle:        hexgrid.GlowStyleSoft,
			AccentGlowBlurRadius: 0.014,
			AccentGlowOpacity:    0.3,
			AccentGlowStyle:      hexgrid.GlowStyleLaser,
		},
		SecondColor: "#27E0F0",
		ThirdColor:  "#FF4A3A",
		LampColor:   "#FFB02E",
		Lattice: genopts.Lattice{
			Pitch:                       0.09,
			ComponentStrokeWidth:        0.009,
			ComponentMiddleHexagonScale: 0.60,
			ComponentInnerHexagonScale:  0.34,
			TraceStrokeWidth:            0.018,
			TraceSpacing:                0.024,
			NodeRadius:                  0.007,
			TerminalStyle:               hexgrid.TerminalStyleHollow,
		},
		BackgroundGrid: genopts.BackgroundGrid{
			GridStrokeWidth: 0.003,
			GridScale:       0.92,
			TileOptions:     genopts.DefaultTileOptions(),
		},
		Place:       PlaceAuto,
		SignCount:   14,
		Busyness:    0.6,
		Reflections: ReflectionsFaint,
		Light:       DefaultLight(),
	}
}

// Validate reports whether the options are acceptable. It returns nil, or the
// error that Generate would return before it starts to lay out the picture.
func (o Options) Validate() error {
	_, err := normalizeOptions(o)
	return err
}

// normalizeOptions normalizes the shared options, as the Normalize method of
// each genopts type describes, and it checks the options of this generator.
func normalizeOptions(o Options) (Options, error) {
	if o.Orientation == "" {
		o.Orientation = "flat"
	}
	var err error
	if o.Canvas, err = o.Canvas.Normalize(); err != nil {
		return o, err
	}
	if o.Orientation != "flat" {
		return o, fmt.Errorf("this generator needs the flat orientation, because its walls follow vertical lattice lines")
	}
	if o.Palette, err = o.Palette.Normalize(); err != nil {
		return o, err
	}
	for _, color := range []struct {
		name  string
		value *string
	}{{"second", &o.SecondColor}, {"third", &o.ThirdColor}, {"lamp", &o.LampColor}} {
		if *color.value = strings.TrimSpace(*color.value); *color.value == "" {
			return o, fmt.Errorf("%s color cannot be empty", color.name)
		}
	}
	if o.Lattice, err = o.Lattice.Normalize(); err != nil {
		return o, err
	}
	if o.BackgroundGrid, err = o.BackgroundGrid.Normalize(); err != nil {
		return o, err
	}
	if o.FrameOptions, err = o.FrameOptions.Normalize(); err != nil {
		return o, err
	}

	if !slices.Contains(Places(), o.Place) {
		return o, fmt.Errorf("place must be one of %s", strings.Join(Places(), ", "))
	}
	if o.SignCount < 0 || o.SignCount > maxSignCount {
		return o, fmt.Errorf("sign count must be between 0 and %d", maxSignCount)
	}
	if math.IsNaN(o.Busyness) || o.Busyness < 0 || o.Busyness > 1 {
		return o, fmt.Errorf("busyness must be between 0 and 1")
	}
	if o.Reflections != ReflectionsFaint && o.Reflections != ReflectionsNone {
		return o, fmt.Errorf("reflections must be %q or %q", ReflectionsFaint, ReflectionsNone)
	}
	if o.Words, err = normalizeWords(o.Words); err != nil {
		return o, err
	}
	if o.Light, err = o.Light.normalize(); err != nil {
		return o, err
	}

	// Lines run along neighboring edges of the lattice, and the gaps between them
	// must stay visible.
	if o.TraceStrokeWidth >= o.Pitch/2 {
		return o, fmt.Errorf("trace stroke width must be less than half of the pitch, but %g is not less than %g / 2", o.TraceStrokeWidth, o.Pitch)
	}
	return o, nil
}

// normalizeWords returns the words in upper case and without surrounding spaces. It
// leaves out empty words.
func normalizeWords(words []string) ([]string, error) {
	var result []string
	for _, word := range words {
		word = strings.ToUpper(strings.TrimSpace(word))
		if word == "" {
			continue
		}
		if len(word) > MaxWordLength || strings.Trim(word, "ABCDEFGHIJKLMNOPQRSTUVWXYZ") != "" {
			return nil, fmt.Errorf("the word %q must have 1 to %d letters from A to Z", word, MaxWordLength)
		}
		result = append(result, word)
	}
	if len(result) > maxWords {
		return nil, fmt.Errorf("there can be at most %d words", maxWords)
	}
	return result, nil
}

// colors returns the colors of the layers, in the order of the color constants.
func (o Options) colors() [colorCount]string {
	return [colorCount]string{o.BaseColor, o.AccentColor, o.SecondColor, o.ThirdColor, o.LampColor}
}
