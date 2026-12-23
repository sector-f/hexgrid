package hexgrid

import (
	"errors"
	"fmt"
	"math"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/sector-f/hexgrid/geometry"
)

// These are the styles of a Frame.
const (
	FrameStyleSchematic = geometry.FrameStyleSchematic
	FrameStyleHUD       = geometry.FrameStyleHUD
)

// FrameMeasure selects a text that the renderer finds out from the finished
// drawing.
type FrameMeasure string

const (
	// MeasureTraceLength is the length of all lines that the traces draw. The
	// lines of a bundle count separately, and the outlines of the components do
	// not count.
	MeasureTraceLength FrameMeasure = "trace-length"
	// MeasureParts is the number of cells that hold a visible component.
	MeasureParts FrameMeasure = "parts"
	// MeasurePitch is the distance between neighboring cells on the canvas.
	MeasurePitch FrameMeasure = "pitch"
	// MeasureSheet is the size of the canvas.
	MeasureSheet FrameMeasure = "sheet"
)

// FrameField is one text of a Frame.
type FrameField struct {
	Role geometry.FrameRole
	// Name is the caption of the field, such as "HOSTS". It must be unique
	// within the frame, without regard to case.
	Name string
	// Text is the text of the field, unless Measure is set.
	Text    string
	Measure FrameMeasure
}

// FrameLabel replaces the text of the field with the same name, without regard
// to case. An empty text hides the field. If no field has the name, the frame
// shows the label as an additional fact.
type FrameLabel struct {
	Name string
	Text string
}

// Frame is a border with text around the design. Its zero value is no frame.
// The frame does not change the design: Render draws the design smaller, inside
// the frame, and the canvas keeps its size. A scene whose outline is narrower
// than its canvas cannot have a frame.
type Frame struct {
	// Style is one of the FrameStyle constants.
	Style string
	// Color is the color of the lines and most of the text, and AccentColor is
	// the color of the rest.
	Color, AccentColor string
	// Fields holds the texts that describe the design and the drawing, and
	// Labels holds the user's changes to them. A generator fills in the fields
	// even if Style is empty, so that the editor can add a frame later.
	Fields []FrameField
	Labels []FrameLabel
	// Code is the number that the block of small hexagons in the corner of the
	// frame encodes, such as the seed of the design.
	Code uint64
}

// These limits keep the text of a frame legible.
const (
	maxFrameLabels    = 32
	maxFrameNameRunes = 24
	maxFrameTextRunes = 60
)

// ValidateFrameLabels reports whether each label has a name of its own, and
// whether the names and the texts are short enough for a frame.
func ValidateFrameLabels(labels []FrameLabel) error {
	if len(labels) > maxFrameLabels {
		return fmt.Errorf("a frame can have at most %d labels", maxFrameLabels)
	}
	seen := make(map[string]bool)
	for _, label := range labels {
		name := frameName(label.Name)
		switch {
		case name == "":
			return errors.New("a frame label needs a name")
		case seen[name]:
			return fmt.Errorf("the frame has more than one label %q", name)
		case utf8.RuneCountInString(name) > maxFrameNameRunes:
			return fmt.Errorf("the name of the frame label %q is longer than %d characters", name, maxFrameNameRunes)
		case utf8.RuneCountInString(label.Text) > maxFrameTextRunes:
			return fmt.Errorf("the text of the frame label %q is longer than %d characters", name, maxFrameTextRunes)
		case strings.ContainsFunc(name+label.Text, isUndrawable):
			return fmt.Errorf("the frame label %q holds a character that cannot be drawn", name)
		}
		seen[name] = true
	}
	return nil
}

// isUndrawable reports whether an SVG cannot hold the character.
func isUndrawable(r rune) bool {
	return unicode.IsControl(r) || r == utf8.RuneError || r == '\ufffe' || r == '\uffff'
}

// frameName returns the form of a name that the frame draws.
func frameName(name string) string { return strings.ToUpper(strings.TrimSpace(name)) }

// buildFrame converts the frame of a scene, and it fills in the texts that come
// from the finished drawing. visual is the drawing, without the frame.
func buildFrame(scene Scene, visual geometry.Scene) (geometry.Frame, error) {
	f := scene.Frame
	switch f.Style {
	case "":
		return geometry.Frame{}, nil
	case FrameStyleSchematic, FrameStyleHUD:
	default:
		return geometry.Frame{}, fmt.Errorf("unknown frame %q; use %s or %s", f.Style, FrameStyleSchematic, FrameStyleHUD)
	}
	if !scene.Options.Outline.IsRectangle(scene.Options.Width) {
		return geometry.Frame{}, errors.New("a design with a narrower top or bottom edge cannot have a frame")
	}
	for _, color := range []string{f.Color, f.AccentColor} {
		if !isValidColor(color) {
			return geometry.Frame{}, fmt.Errorf("frame color %q must be a #RGB or #RRGGBB hex color or a color name of 1 to 32 ASCII letters", color)
		}
	}
	if err := ValidateFrameLabels(f.Labels); err != nil {
		return geometry.Frame{}, err
	}

	frame := geometry.Frame{Style: f.Style, Color: f.Color, AccentColor: f.AccentColor, Code: f.Code}
	// The scale of the design depends on the style of the frame.
	visual.Frame = frame
	labels := make(map[string]string)
	for _, label := range f.Labels {
		labels[frameName(label.Name)] = strings.TrimSpace(label.Text)
	}
	fields := make(map[string]bool)
	for _, field := range f.Fields {
		name := frameName(field.Name)
		if strings.ContainsFunc(name+field.Text, isUndrawable) {
			return geometry.Frame{}, fmt.Errorf("the frame field %q holds a character that cannot be drawn", name)
		}
		text := field.Text
		if field.Measure != "" {
			text = measureText(field.Measure, scene, visual)
		}
		built := geometry.FrameField{Role: field.Role, Name: name, Text: text, Automatic: text}
		if label, ok := labels[name]; ok {
			built.Text = label
		}
		fields[name] = true
		frame.Fields = append(frame.Fields, built)
	}
	for _, label := range f.Labels {
		if name := frameName(label.Name); !fields[name] {
			frame.Fields = append(frame.Fields, geometry.FrameField{Role: geometry.FrameRoleFact, Name: name, Text: labels[name]})
		}
	}

	facts := 0
	for _, field := range frame.Fields {
		if field.Role == geometry.FrameRoleFact && field.Text != "" {
			facts++
		}
	}
	if facts > geometry.MaxFrameFacts {
		return geometry.Frame{}, fmt.Errorf("the frame has room for %d facts, but it has %d; hide some of them", geometry.MaxFrameFacts, facts)
	}
	return frame, nil
}

func measureText(measure FrameMeasure, scene Scene, visual geometry.Scene) string {
	switch measure {
	case MeasureTraceLength:
		feet := geometry.TraceLength(visual) / 12
		if feet < 9.95 {
			return fmt.Sprintf("%.1f FT", feet)
		}
		return fmt.Sprintf("%.0f FT", feet)
	case MeasureParts:
		cells := make(map[GridPosition]bool)
		for _, layer := range scene.Layers {
			for _, component := range layer.Components {
				if !component.Hidden {
					cells[component.Position] = true
				}
			}
		}
		return fmt.Sprint(len(cells))
	case MeasurePitch:
		_, _, scale := visual.Frame.Placement(visual.Width, visual.Height)
		return shortNumber(visual.Grid.Pitch*scale) + " IN"
	case MeasureSheet:
		return shortNumber(visual.Width) + "×" + shortNumber(visual.Height) + " IN"
	default:
		return ""
	}
}

// shortNumber formats a length with at most two decimals, or with two
// significant digits if it is smaller than that.
func shortNumber(v float64) string {
	if v < 0.1 {
		return fmt.Sprintf("%.2g", v)
	}
	return fmt.Sprintf("%g", math.Round(v*100)/100)
}
