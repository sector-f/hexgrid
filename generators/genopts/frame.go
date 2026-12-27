package genopts

import (
	"context"
	"fmt"
	"math"
	"slices"
	"strconv"

	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/geometry"
)

// FrameNone is the name of the frame style that draws no frame.
const FrameNone = "none"

// These are the names of the frame fields that every generator has. A
// hexgrid.FrameLabel with one of these names replaces the text of the field.
const (
	FrameTitleName    = "TITLE"
	FrameSubtitleName = "SUBTITLE"
	FrameSeedName     = "SEED"
)

// FrameOptions holds the frame around the design and the wear of the print. JSON
// leaves out every field with its zero value, so the metadata of an SVG without
// a frame or wear does not change.
type FrameOptions struct {
	// Frame is the style of the frame: "schematic" or "hud". An empty value and
	// "none" draw no frame, and Normalize replaces "none" with an empty value.
	// The frame does not change the design, which the renderer draws smaller
	// inside the frame.
	Frame string `json:",omitempty"`
	// FrameLabels replaces or hides texts that the frame has automatically, and
	// it adds others.
	FrameLabels []hexgrid.FrameLabel `json:",omitempty"`
	// Wear is how much ink is missing, from 0 to 1.
	Wear float64 `json:",omitempty"`
}

// Normalize checks every field.
func (f FrameOptions) Normalize() (FrameOptions, error) {
	switch f.Frame {
	case FrameNone:
		f.Frame = ""
	case "", hexgrid.FrameStyleSchematic, hexgrid.FrameStyleHUD:
	default:
		return f, fmt.Errorf("frame must be %s, %s, or %s", FrameNone, hexgrid.FrameStyleSchematic, hexgrid.FrameStyleHUD)
	}
	if len(f.FrameLabels) == 0 {
		f.FrameLabels = nil
	}
	if err := hexgrid.ValidateFrameLabels(f.FrameLabels); err != nil {
		return f, err
	}
	if math.IsNaN(f.Wear) || f.Wear < 0 || f.Wear > 1 {
		return f, fmt.Errorf("wear must be from 0 to 1")
	}
	return f, nil
}

// FrameDesign is what a generator knows about its design that a frame shows.
type FrameDesign struct {
	// Title is the name of the kind of design, and Subtitle describes it in a
	// few words.
	Title, Subtitle string
	// Facts holds the numbers that describe the design.
	Facts []hexgrid.FrameField
	// Color and AccentColor are the colors of the frame.
	Color, AccentColor string
	Seed               int64
	// AlgorithmVersion is the version of the generator.
	AlgorithmVersion int
}

// Apply adds the frame and the wear to a finished scene. The frame shows the
// facts of the design and the measurements that every design has. If the design
// has a narrower top or bottom edge, Apply leaves out the frame and reports that
// through Notify. Without a frame, the scene still holds its fields.
func (f FrameOptions) Apply(ctx context.Context, scene hexgrid.Scene, design FrameDesign) hexgrid.Scene {
	if f.Wear > 0 {
		scene.Wear = geometry.Wear{Amount: f.Wear, Seed: foldSeed(design.Seed)}
	}
	style := f.Frame
	if style == "" && len(f.FrameLabels) > 0 {
		Notify(ctx, "The frame labels have no effect without a frame.")
	}
	if style != "" && !scene.Options.Outline.IsRectangle(scene.Options.Width) {
		Notify(ctx, "A frame needs straight sides, so this design has none.")
		style = ""
	}
	fields := []hexgrid.FrameField{
		{Role: geometry.FrameRoleTitle, Name: FrameTitleName, Text: design.Title},
		{Role: geometry.FrameRoleSubtitle, Name: FrameSubtitleName, Text: design.Subtitle},
	}
	fields = append(fields, design.Facts...)
	// A landscape has no traces.
	if slices.ContainsFunc(scene.Layers, func(l hexgrid.Layer) bool { return len(l.Traces)+len(l.FreeTraces) > 0 }) {
		fields = append(fields, hexgrid.FrameField{Role: geometry.FrameRoleFact, Name: "TRACE LENGTH", Measure: hexgrid.MeasureTraceLength})
	}
	fields = append(fields,
		hexgrid.FrameField{Role: geometry.FrameRoleSeed, Name: FrameSeedName, Text: strconv.FormatInt(design.Seed, 10)},
		hexgrid.FrameField{Role: geometry.FrameRoleDetail, Name: "SHEET", Measure: hexgrid.MeasureSheet},
		hexgrid.FrameField{Role: geometry.FrameRoleDetail, Name: "PITCH", Measure: hexgrid.MeasurePitch},
		hexgrid.FrameField{Role: geometry.FrameRoleDetail, Name: "REV", Text: strconv.Itoa(design.AlgorithmVersion)},
	)
	scene.Frame = hexgrid.Frame{
		Style:       style,
		Color:       design.Color,
		AccentColor: design.AccentColor,
		Fields:      fields,
		Labels:      f.FrameLabels,
		Code:        uint64(design.Seed),
	}
	return scene
}

// Fact returns a frame field that describes the design.
func Fact(name string, value any) hexgrid.FrameField {
	return hexgrid.FrameField{Role: geometry.FrameRoleFact, Name: name, Text: fmt.Sprint(value)}
}

// Share returns part and its percentage of total, such as "12 (30%)".
func Share(part, total int) string {
	if total == 0 {
		return strconv.Itoa(part)
	}
	return fmt.Sprintf("%d (%.0f%%)", part, 100*float64(part)/float64(total))
}

// Cells returns a length as a number of grid cells.
func Cells(n int) string {
	return fmt.Sprintf("%d CELLS", n)
}

// foldSeed folds the seed of a generator into the 32 bits of the seeds of the
// tiles and of the wear.
func foldSeed(seed int64) uint32 {
	s := uint64(seed)
	return uint32(s) ^ uint32(s>>32)
}
