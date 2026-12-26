package servecmd

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/cmd/hexgrid/internal/rasterize"
	"github.com/sector-f/hexgrid/cmd/hexgrid/internal/screenimage"
	"github.com/sector-f/hexgrid/generators/genopts"
	"github.com/sector-f/hexgrid/geometry"
	"github.com/sector-f/hexgrid/internal/weblimit"
	"github.com/sector-f/hexgrid/screen"
)

// The views of a design that a page can show.
const (
	// viewDesign shows the SVG of the design.
	viewDesign = "design"
	// viewLight shows the light that each part of the design gives off.
	viewLight = "light"
	// viewScreen shows the design as a lit screen behind glass.
	viewScreen = "screen"
)

const (
	// maxPreviewPixels is the size of the largest preview of the screen view that
	// has more than the lowest resolution.
	maxPreviewPixels = 2_500_000
)

// screenSlots limits how many pictures the screen view renders at the same time.
// Each one uses all processors and a lot of memory.
var screenSlots = weblimit.NewSlots(1)

// viewOptions selects what a generation request returns besides the design.
//
// The request type of a generator that records the light of its parts embeds
// viewOptions, its default request sets it to defaultViewOptions(), and its handler
// calls serveView. That gives its page the view switch, the settings of the screen
// view, and a section for the light, for which the page defines the lightFields
// and lightHint templates.
type viewOptions struct {
	// View is one of the view constants.
	View string
	// Screen holds the settings of the screen view. If its DPI is 0, the server
	// chooses a resolution that suits a preview.
	Screen screen.Options
}

// hasViews marks the requests that embed viewOptions, for servePage.
func (viewOptions) hasViews() {}

func defaultViewOptions() viewOptions {
	options := viewOptions{View: viewDesign, Screen: screen.DefaultOptions()}
	options.Screen.DPI = 0
	return options
}

// viewResponse holds what a response has besides the SVG of the design, for the
// view that the request asks for.
type viewResponse struct {
	// Light is the SVG of the light of the design, for the light view.
	Light string `json:"light,omitempty"`
	// Image is the JPEG file of the screen view.
	Image []byte `json:"image,omitempty"`
	// Picture is the name under which the server remembers the preview of the screen
	// view, for handleScreenPart. It is empty for an exported picture.
	Picture string `json:"picture,omitempty"`
}

// render returns what the view needs. visual is the geometry of scene, and svg is
// the SVG of the design.
func (v viewOptions) render(ctx context.Context, scene hexgrid.Scene, visual geometry.Scene, svg string) (viewResponse, error) {
	if v.View == viewDesign {
		return viewResponse{}, nil
	}
	light, err := hexgrid.RenderLight(scene)
	if err != nil {
		return viewResponse{}, fmt.Errorf("render the light: %w", err)
	}
	if v.View == viewLight {
		return viewResponse{Light: light}, nil
	}
	return screenJPEG(ctx, svg, light, visual.Width, visual.Height, v.Screen)
}

// recordScreen adds the settings of the screen view to the metadata of a design. It
// leaves out the resolution, because the server chooses that for each picture.
func recordScreen(metadata string, o screen.Options) (string, error) {
	var m hexgrid.GenerationMetadata
	if err := json.Unmarshal([]byte(metadata), &m); err != nil {
		return "", fmt.Errorf("decode generation metadata: %w", err)
	}
	o.DPI = 0
	var err error
	if m.Screen, err = json.Marshal(o); err != nil {
		return "", fmt.Errorf("encode screen settings: %w", err)
	}
	encoded, err := json.Marshal(m)
	if err != nil {
		return "", fmt.Errorf("encode generation metadata: %w", err)
	}
	return string(encoded), nil
}

// restoreScreen replaces the settings of the screen view with the recorded ones. A
// setting that the record lacks, because it is older than the setting, gets its
// default value.
func (v *viewOptions) restoreScreen(recorded json.RawMessage) error {
	restored := defaultViewOptions()
	if err := json.Unmarshal(recorded, &restored.Screen); err != nil {
		return fmt.Errorf("decode screen settings: %w", err)
	}
	restored.Screen.DPI = 0
	if err := restored.validate(); err != nil {
		return err
	}
	v.Screen = restored.Screen
	return nil
}

func (v viewOptions) validate() error {
	switch v.View {
	case viewDesign, viewLight, viewScreen:
	default:
		return fmt.Errorf("view must be %q, %q, or %q", viewDesign, viewLight, viewScreen)
	}
	if v.Screen.DPI == 0 {
		// The scan lines must be wide enough for the lowest resolution that a
		// preview can have.
		v.Screen.DPI = previewResolutions[len(previewResolutions)-1]
	}
	return v.Screen.Validate()
}

// previewResolutions lists the resolutions of the previews, from high to low.
var previewResolutions = [...]int{300, 150, 75}

// previewDPI returns the highest resolution at which the preview of a canvas is
// not too large. The sizes are in inches.
func previewDPI(width, height float64) int {
	for _, dpi := range previewResolutions {
		if width*height*float64(dpi*dpi) <= maxPreviewPixels {
			return dpi
		}
	}
	return previewResolutions[len(previewResolutions)-1]
}

// serveScene waits for a generation slot, calls generate, and writes either the
// SVG and a description of its frame or an error to w. name is what the error
// message calls the design.
func serveScene(w http.ResponseWriter, r *http.Request, name string, generate func(context.Context) (hexgrid.Scene, error)) {
	serveDesign(w, r, name, defaultViewOptions(), generate)
}

// serveView does the same as serveScene, and it adds the light or the picture that
// view asks for to the response. The metadata of the SVG records the settings of the
// screen view.
func serveView(w http.ResponseWriter, r *http.Request, name string, view viewOptions, generate func(context.Context) (hexgrid.Scene, error)) {
	serveDesign(w, r, name, view, func(ctx context.Context) (hexgrid.Scene, error) {
		scene, err := generate(ctx)
		if err != nil {
			return hexgrid.Scene{}, err
		}
		scene.Metadata, err = recordScreen(scene.Metadata, view.Screen)
		return scene, err
	})
}

// serveDesign does the work of serveScene and serveView.
func serveDesign(w http.ResponseWriter, r *http.Request, name string, view viewOptions, generate func(context.Context) (hexgrid.Scene, error)) {
	if err := view.validate(); err != nil {
		writeJSONError(w, http.StatusBadRequest, err.Error())
		return
	}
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
		response := generateResponse{SVG: geometry.Render(visual), Notices: notices, Frame: frameFieldsOf(visual.Frame)}
		response.viewResponse, err = view.render(ctx, scene, visual, response.SVG)
		return response, err
	})
}

// screenJPEG renders the picture of the screen view as a JPEG file. The size of the
// canvas is in inches. If the resolution is 0, the picture is a preview, and the server
// remembers it.
func screenJPEG(ctx context.Context, design, light string, width, height float64, o screen.Options) (viewResponse, error) {
	preview := o.DPI == 0
	if preview {
		o.DPI = previewDPI(width, height)
	}
	if err := rasterize.CheckSize(width, height, o.DPI); err != nil {
		return viewResponse{}, err
	}
	if !screenSlots.Acquire(ctx) {
		return viewResponse{}, ctx.Err()
	}
	defer screenSlots.Release()
	picture, around, err := screenimage.RenderWhole(ctx, []byte(design), []byte(light), o)
	if err != nil {
		return viewResponse{}, err
	}
	encoded, err := screenimage.EncodeJPEG(picture, o.DPI)
	if err != nil {
		return viewResponse{}, err
	}
	response := viewResponse{Image: encoded}
	if preview {
		response.Picture = previews.add(&screenPreview{design: []byte(design), light: []byte(light), width: width, height: height, around: around})
	}
	return response, nil
}
