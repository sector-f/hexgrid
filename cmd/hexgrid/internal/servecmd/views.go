package servecmd

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"sync"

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
	// export describes the file that the request asks for instead of a preview. It is nil
	// if there is none. It comes from the address of the request.
	export *exportOptions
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
	// file is the exported picture. The response then consists of only this file.
	file *pictureFile
}

// exported returns the file that the response consists of, or nil if the response is JSON.
func (r viewResponse) exported() *pictureFile { return r.file }

// render returns what the view needs. visual is the geometry of the design, and svg is
// its SVG.
func (v viewOptions) render(ctx context.Context, visual geometry.Scene, svg string) (viewResponse, error) {
	if v.View == viewDesign {
		return viewResponse{}, nil
	}
	light := geometry.RenderLight(visual)
	if v.View == viewLight {
		return viewResponse{Light: light}, nil
	}
	if v.export != nil {
		file, err := exportScreen(ctx, svg, light, visual.Width, visual.Height, v.Screen, *v.export)
		return viewResponse{file: file}, err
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

// maxPreviewDrawings is how much memory the server uses to remember the pixels of the
// designs of the last previews. The two or three drawings of a preview need up to 30 MB, and
// those of a part need a similar amount.
const maxPreviewDrawings = 100_000_000

var previewDrawings = screenimage.Cache{MaxBytes: maxPreviewDrawings}

// maxDesigns is the number of designs that the server remembers.
const maxDesigns = 4

// generatedDesign is a design without the settings of the screen view.
type generatedDesign struct {
	visual  geometry.Scene
	notices []string
}

// designStore remembers the designs that the server generated last, so that a change of the
// screen settings does not generate the same design again. Its zero value is empty.
type designStore struct {
	mutex   sync.Mutex
	entries []designEntry
}

type designEntry struct {
	key    string
	design generatedDesign
}

var designs designStore

// designKey returns a text that is the same for two requests if they describe the same
// design. It is empty if the design does not depend only on the request.
func designKey(name string, request any) string {
	encoded, err := json.Marshal(request)
	if err != nil {
		return ""
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(encoded, &fields); err != nil || string(fields["SeedSet"]) != "true" {
		return ""
	}
	delete(fields, "View")
	delete(fields, "Screen")
	if encoded, err = json.Marshal(fields); err != nil {
		return ""
	}
	return name + string(encoded)
}

func (s *designStore) get(key string) (generatedDesign, bool) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	i := slices.IndexFunc(s.entries, func(e designEntry) bool { return e.key == key })
	if key == "" || i < 0 {
		return generatedDesign{}, false
	}
	e := s.entries[i]
	s.entries = slices.Insert(slices.Delete(s.entries, i, i+1), 0, e)
	return e.design, true
}

func (s *designStore) add(key string, design generatedDesign) {
	if key == "" {
		return
	}
	s.mutex.Lock()
	defer s.mutex.Unlock()
	s.entries = slices.Insert(s.entries, 0, designEntry{key, design})
	if len(s.entries) > maxDesigns {
		clear(s.entries[maxDesigns:])
		s.entries = s.entries[:maxDesigns]
	}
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
	serveDesign(w, r, name, nil, defaultViewOptions(), generate)
}

// serveView does the same as serveScene, and it adds the light or the picture that
// view asks for to the response. The metadata of the SVG records the settings of the
// screen view. request is the decoded request. If only its view options differ from those
// of a recent request, the server does not generate the design again.
func serveView(w http.ResponseWriter, r *http.Request, name string, request any, view viewOptions, generate func(context.Context) (hexgrid.Scene, error)) {
	serveDesign(w, r, name, request, view, generate)
}

// serveDesign does the work of serveScene and serveView. request is nil if the page has no
// views.
func serveDesign(w http.ResponseWriter, r *http.Request, name string, request any, view viewOptions, generate func(context.Context) (hexgrid.Scene, error)) {
	if err := view.readExport(r); err != nil {
		writeJSONError(w, http.StatusBadRequest, err.Error())
		return
	}
	serveInSlot(w, r, func(ctx context.Context) (generateResponse, error) {
		// The generator checks this too, but the server can remember the design.
		if err := ctx.Err(); err != nil {
			return generateResponse{}, err
		}
		key := ""
		if request != nil {
			key = designKey(name, request)
		}
		design, ok := designs.get(key)
		if !ok {
			scene, err := generate(genopts.WithNotices(ctx, func(message string) { design.notices = append(design.notices, message) }))
			if err != nil {
				return generateResponse{}, err
			}
			if design.visual, err = hexgrid.BuildGeometry(scene); err != nil {
				return generateResponse{}, fmt.Errorf("render %s: %w", name, err)
			}
			designs.add(key, design)
		}
		visual := design.visual
		if request != nil {
			var err error
			if visual.Metadata, err = recordScreen(visual.Metadata, view.Screen); err != nil {
				return generateResponse{}, err
			}
		}
		response := generateResponse{SVG: geometry.Render(visual), Notices: design.notices, Frame: frameFieldsOf(visual.Frame)}
		var err error
		response.viewResponse, err = view.render(ctx, visual, response.SVG)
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
	var cache *screenimage.Cache
	if preview {
		cache = &previewDrawings
	}
	picture, around, err := screenimage.RenderWhole(ctx, cache, []byte(design), []byte(light), o)
	if err != nil {
		return viewResponse{}, err
	}
	encoded, err := screenimage.EncodeJPEG(picture, float64(o.DPI))
	if err != nil {
		return viewResponse{}, err
	}
	response := viewResponse{Image: encoded}
	if preview {
		response.Picture = previews.add(&screenPreview{design: []byte(design), light: []byte(light), width: width, height: height, options: o, around: around})
	}
	return response, nil
}
