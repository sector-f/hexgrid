package servecmd

import (
	"encoding/json"
	"fmt"
	"hash/fnv"
	"strconv"
	"strings"

	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/generators/genopts"
	"github.com/sector-f/hexgrid/geometry"
)

// maxEditorFrameFields is the largest number of frame fields that a layout can
// hold for an imported design.
const maxEditorFrameFields = 32

// editorFrameLabel is a text of the frame that the user replaced, hid, or added,
// as hexgrid.FrameLabel describes.
type editorFrameLabel struct {
	Name string `json:"name"`
	Text string `json:"text"`
}

// editorFrameSource holds what the generator of an imported design knew about
// it. The facts are true only as long as the user does not change the design.
type editorFrameSource struct {
	Fields []editorFrameField `json:"fields"`
	// Code is the decimal form of hexgrid.Frame.Code, because JavaScript rounds
	// large numbers.
	Code string `json:"code"`
	// Drawing is the fingerprint of the design that the generator made.
	Drawing string `json:"drawing"`
}

// editorFrameField is a hexgrid.FrameField in JSON.
type editorFrameField struct {
	Role    geometry.FrameRole   `json:"role"`
	Name    string               `json:"name"`
	Text    string               `json:"text"`
	Measure hexgrid.FrameMeasure `json:"measure,omitempty"`
}

// fingerprint returns a number that depends on the components and the traces of
// the layout. It does not depend on their colors and sizes in inches, on the
// labels, or on the order of the layers, because the facts about a design stay
// true if those change.
func (r editorRequest) fingerprint() uint64 {
	// Each layer counts as the position of its first item in the layout, so
	// that moving a whole layer up or down changes nothing.
	order := make(map[int]int)
	layer := func(index int) int {
		if _, ok := order[index]; !ok {
			order[index] = len(order)
		}
		return order[index]
	}
	components := append([]editorComponent{}, r.Components...)
	for i := range components {
		components[i].Layer = layer(components[i].Layer)
	}
	traces := append([]editorTrace{}, r.Traces...)
	for i := range traces {
		traces[i].Layer = layer(traces[i].Layer)
	}
	hash := fnv.New64a()
	// Encoding fails only for a number that is not finite, which a decoded
	// request cannot hold.
	_ = json.NewEncoder(hash).Encode([]any{components, traces})
	return hash.Sum64()
}

// sceneFrame returns the frame of the layout, and the names of the facts that
// the frame leaves out because the user changed the design since the import. The
// frame of a changed design, or of a design that the user drew, shows only what
// the server can find out from the drawing.
func (r editorRequest) sceneFrame() (hexgrid.Frame, []string, error) {
	if r.Frame == genopts.FrameNone {
		return hexgrid.Frame{}, nil, nil
	}
	frame := hexgrid.Frame{Style: r.Frame, Color: r.FrameColor, AccentColor: r.FrameAccentColor}
	replaced := make(map[string]bool)
	for _, label := range r.FrameLabels {
		frame.Labels = append(frame.Labels, hexgrid.FrameLabel(label))
		replaced[strings.ToUpper(strings.TrimSpace(label.Name))] = true
	}

	drawing := r.fingerprint()
	source := r.FrameSource
	if source == nil {
		source = &editorFrameSource{Fields: []editorFrameField{{Role: geometry.FrameRoleTitle, Name: genopts.FrameTitleName, Text: "UNTITLED"}}}
	}
	if len(source.Fields) > maxEditorFrameFields {
		return hexgrid.Frame{}, nil, fmt.Errorf("a design can have at most %d frame fields", maxEditorFrameFields)
	}
	if source.Drawing == strconv.FormatUint(drawing, 16) {
		for _, field := range source.Fields {
			frame.Fields = append(frame.Fields, hexgrid.FrameField(field))
		}
		code, err := strconv.ParseUint(source.Code, 10, 64)
		if err != nil {
			return hexgrid.Frame{}, nil, fmt.Errorf("invalid frame code %q", source.Code)
		}
		frame.Code = code
		return frame, nil, nil
	}

	var outdated []string
	for _, field := range source.Fields {
		switch {
		case field.Role == geometry.FrameRoleTitle || field.Role == geometry.FrameRoleSubtitle:
			frame.Fields = append(frame.Fields, hexgrid.FrameField(field))
		case field.Measure == "" && !replaced[field.Name]:
			outdated = append(outdated, field.Name)
		}
	}
	frame.Fields = append(frame.Fields,
		hexgrid.FrameField{Role: geometry.FrameRoleFact, Name: "PARTS", Measure: hexgrid.MeasureParts},
		hexgrid.FrameField{Role: geometry.FrameRoleFact, Name: "TRACE LENGTH", Measure: hexgrid.MeasureTraceLength},
		hexgrid.FrameField{Role: geometry.FrameRoleDetail, Name: "SHEET", Measure: hexgrid.MeasureSheet},
		hexgrid.FrameField{Role: geometry.FrameRoleDetail, Name: "PITCH", Measure: hexgrid.MeasurePitch},
	)
	frame.Code = drawing
	return frame, outdated, nil
}

// frameNotices returns the notices about facts that the frame leaves out.
func frameNotices(outdated []string) []string {
	if len(outdated) == 0 {
		return nil
	}
	return []string{fmt.Sprintf("You changed the design, so the frame leaves out %s. You can add your own text for them.", strings.Join(outdated, ", "))}
}

// importFrame copies the frame and the wear of an imported scene into the
// layout. If the generator does not describe its designs, the frame has the name
// of the generator as its title.
func (r *editorRequest) importFrame(scene hexgrid.Scene, generator string) {
	f := scene.Frame
	if f.Style != "" {
		r.Frame = f.Style
	}
	r.Wear, r.WearSeed = scene.Wear.Amount, scene.Wear.Seed
	for _, label := range f.Labels {
		r.FrameLabels = append(r.FrameLabels, editorFrameLabel(label))
	}

	color, accent := f.Color, f.AccentColor
	if color == "" {
		color = r.Layers[0].Color
		accent = r.Layers[min(1, len(r.Layers)-1)].Color
	}
	r.FrameColor, r.FrameAccentColor = inputColor(color), inputColor(accent)

	source := &editorFrameSource{Code: strconv.FormatUint(f.Code, 10)}
	for _, field := range f.Fields {
		source.Fields = append(source.Fields, editorFrameField(field))
	}
	if len(source.Fields) == 0 {
		// Without the drawing's fingerprint, the frame shows the facts that the
		// server can find out.
		source.Fields = []editorFrameField{{Role: geometry.FrameRoleTitle, Name: genopts.FrameTitleName, Text: strings.ToUpper(generator)}}
	} else {
		source.Drawing = strconv.FormatUint(r.fingerprint(), 16)
	}
	r.FrameSource = source
}

// inputColor returns a color in the form that a color input accepts, which cannot
// show the name of a color. It returns white for a name that CSS does not know.
func inputColor(color string) string {
	if hex, err := (geometry.Tiles{Color: color}).HexColor(); err == nil {
		return hex
	}
	return "#ffffff"
}

// editorPlacement is where the canvas shows the design: the position of its top
// left corner, in inches, and its scale. A frame shrinks the design, and the page
// needs the placement to find a cell of the grid on the canvas.
type editorPlacement struct {
	X     float64 `json:"x"`
	Y     float64 `json:"y"`
	Scale float64 `json:"scale"`
}

func placementOf(visual geometry.Scene) editorPlacement {
	x, y, scale := visual.Frame.Placement(visual.Width, visual.Height)
	return editorPlacement{X: x, Y: y, Scale: scale}
}
