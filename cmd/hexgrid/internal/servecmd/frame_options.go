package servecmd

import (
	"cmp"
	"context"
	"fmt"
	"net/http"

	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/generators/genopts"
	"github.com/sector-f/hexgrid/geometry"
)

// frameOptions holds the frame and the wear of a request whose page includes the
// frameFields template. The fields of genopts.FrameOptions leave themselves out
// of JSON when they have their zero value, but the page fills its inputs from
// the JSON form of the defaults. A request embeds frameOptions, whose fields
// take the place of the FrameOptions fields in JSON, and its options method
// converts them with options.
type frameOptions struct {
	Frame       string
	FrameLabels []hexgrid.FrameLabel
	Wear        float64
}

func (f frameOptions) options() genopts.FrameOptions {
	options := genopts.FrameOptions{Frame: f.Frame, FrameLabels: f.FrameLabels, Wear: f.Wear}
	if options.Frame == genopts.FrameNone {
		options.Frame = ""
	}
	if len(options.FrameLabels) == 0 {
		options.FrameLabels = nil
	}
	return options
}

// frameOptionsOf returns the frame options of f, for the default request of a
// page.
func frameOptionsOf(f genopts.FrameOptions) frameOptions {
	return frameOptions{Frame: cmp.Or(f.Frame, genopts.FrameNone), FrameLabels: append([]hexgrid.FrameLabel{}, f.FrameLabels...), Wear: f.Wear}
}

// frameField describes one automatic text of a frame, so that a page can show it
// in the input that replaces it.
type frameField struct {
	Name      string `json:"name"`
	Automatic string `json:"automatic"`
}

// frameFieldsOf returns the automatic texts of a frame. It leaves out the labels
// that the user added.
func frameFieldsOf(f geometry.Frame) []frameField {
	var fields []frameField
	for _, field := range f.Fields {
		if field.Automatic != "" {
			fields = append(fields, frameField{Name: field.Name, Automatic: field.Automatic})
		}
	}
	return fields
}

// serveScene is like serveGeneration, but it receives the scene of a design
// instead of its SVG, so that the response can also describe the frame. The name
// of the design is for the error message.
func serveScene(w http.ResponseWriter, r *http.Request, name string, generate func(context.Context) (hexgrid.Scene, error)) {
	serveInSlot(w, r, func(ctx context.Context) (generateResponse, error) {
		var notices []string
		scene, err := generate(genopts.WithNotices(ctx, func(message string) { notices = append(notices, message) }))
		if err != nil {
			return generateResponse{}, err
		}
		visual, err := hexgrid.BuildGeometry(scene)
		if err != nil {
			return generateResponse{}, fmt.Errorf("render %s: %w", name, err)
		}
		return generateResponse{SVG: geometry.Render(visual), Notices: notices, Frame: frameFieldsOf(visual.Frame)}, nil
	})
}
