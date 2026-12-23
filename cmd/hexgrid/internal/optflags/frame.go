package optflags

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/generators/genopts"
	"github.com/spf13/pflag"
)

// BindFrame defines --frame, --frame-title, --frame-subtitle, --frame-label, and
// --wear, which write into f. facts lists the names of the facts that the
// generator's frames show, for the help text.
func BindFrame(flags *pflag.FlagSet, f *genopts.FrameOptions, facts ...string) {
	flags.Var((*frameStyleValue)(&f.Frame), "frame", "Border with text around the design: none; schematic, a technical drawing with a title block; or hud, corner brackets with lines of text. The design shrinks to fit inside it, and the canvas keeps its size.")
	flags.Var(&frameLabelValue{labels: &f.FrameLabels, name: genopts.FrameTitleName}, "frame-title", "Title that the frame shows instead of its own; an empty text hides the title.")
	flags.Var(&frameLabelValue{labels: &f.FrameLabels, name: genopts.FrameSubtitleName}, "frame-subtitle", "Subtitle that the frame shows instead of its own; an empty text hides the subtitle.")
	names := append(slices.Clone(facts), "TRACE LENGTH", genopts.FrameSeedName, "SHEET", "PITCH", "REV")
	flags.Var(&frameLabelValue{labels: &f.FrameLabels}, "frame-label", "Text of one label of the frame, as NAME=TEXT; can be repeated. An empty text hides the label, and a new name adds one. The frame's own labels are "+strings.Join(names, ", ")+".")
	flags.Float64Var(&f.Wear, "wear", f.Wear, "How worn the print looks, from 0 to 1. It removes chips and scratches from the design and the frame, so that the background shows through.")
}

// frameStyleValue is the value of --frame. The options hold "none" as an empty
// text.
type frameStyleValue string

func (v *frameStyleValue) String() string { return cmp.Or(string(*v), genopts.FrameNone) }

func (v *frameStyleValue) Type() string { return "string" }

func (v *frameStyleValue) Set(style string) error {
	if style == genopts.FrameNone {
		style = ""
	}
	*v = frameStyleValue(style)
	return nil
}

// frameLabelValue is the value of a flag that sets one frame label each time it
// appears. If name is empty, the flag's argument holds the name too.
type frameLabelValue struct {
	labels *[]hexgrid.FrameLabel
	name   string
}

func (v *frameLabelValue) String() string { return "" }

func (v *frameLabelValue) Type() string {
	if v.name == "" {
		return "name=text"
	}
	return "string"
}

func (v *frameLabelValue) Set(argument string) error {
	name, text := v.name, argument
	if name == "" {
		var ok bool
		if name, text, ok = strings.Cut(argument, "="); !ok || strings.TrimSpace(name) == "" {
			return fmt.Errorf("%q must have the form NAME=TEXT", argument)
		}
	}
	label := hexgrid.FrameLabel{Name: strings.ToUpper(strings.TrimSpace(name)), Text: strings.TrimSpace(text)}
	for i, other := range *v.labels {
		if other.Name == label.Name {
			(*v.labels)[i] = label
			return nil
		}
	}
	*v.labels = append(*v.labels, label)
	return nil
}
