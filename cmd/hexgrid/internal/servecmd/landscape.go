package servecmd

import (
	"context"
	_ "embed"
	"fmt"
	"io"
	"math"
	"net/http"
	"strconv"
	"strings"

	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/generators/landscape"
)

//go:embed web/landscape.html
var landscapeHTML string

var landscapeTemplate = newPageTemplate("landscape", landscapeHTML)

// maxLandscapeWorldArea is the largest world area, in square kilometers, that
// the landscape page accepts. The generator builds the terrain on a raster
// with a fixed resolution, so the cost of the terrain grows with the area of
// the world whatever the canvas. A world of this size takes roughly 10
// seconds.
const maxLandscapeWorldArea = 6400

// maxLandscapeRays is the largest number of rays that the landscape page lets
// one image cast. The generator casts Samples squared rays through each cell
// of the lattice, and the default image casts about 216,000 rays in roughly
// 1.5 seconds.
const maxLandscapeRays = 1_500_000

// landscapeColorPresets is the color preset menu of the landscape page. The
// page fills in the land and water colors from the base and accent colors of
// each preset, and it leaves the sky and sun colors alone.
var landscapeColorPresets = func() []colorPreset {
	o := landscape.DefaultOptions()
	return pageColorPresets(colorPreset{Base: o.LandColor, Accent: o.WaterColor, Background: o.Background})
}()

// landscapeRequest is the JSON request of the landscape page. The page names
// each option after its field in landscape.Options, and the request decodes it
// into the embedded Options. encoding/json matches the names without regard
// to case, so a request may also spell them in lower camel case. The fields
// below Options take the place of the Options fields with the same names.
type landscapeRequest struct {
	landscape.Options
	// outlineWidths holds the outline widths, which the JSON form of Options
	// leaves out when they are zero. options copies them into Options.
	outlineWidths
	// frameOptions holds the frame and the wear, which JSON also leaves out when
	// they are zero. options copies them into Options.
	frameOptions
	// Seed is the text of the seed input, and SeedSet reports whether the
	// fixed-seed checkbox is checked. options parses Seed into Options.Seed.
	Seed    string
	SeedSet bool
}

// defaultLandscapeRequest returns the request that describes
// landscape.DefaultOptions.
func defaultLandscapeRequest() landscapeRequest {
	return newLandscapeRequest(landscape.DefaultOptions())
}

// newLandscapeRequest returns the request that describes o.
func newLandscapeRequest(o landscape.Options) landscapeRequest {
	request := landscapeRequest{Options: o, outlineWidths: outlineWidthsOf(o.Canvas), frameOptions: frameOptionsOf(o.FrameOptions)}
	request.Seed, request.SeedSet = seedText(o.Seed)
	return request
}

// decodeLandscapeRequest reads one JSON request object from body. The fields
// that the object omits keep the values that defaultLandscapeRequest gives
// them.
func decodeLandscapeRequest(body io.Reader) (landscapeRequest, error) {
	request := defaultLandscapeRequest()
	if err := decodeJSON(body, &request); err != nil {
		return landscapeRequest{}, err
	}
	return request, nil
}

func handleLandscapePage(w http.ResponseWriter, r *http.Request) {
	servePage(w, landscapeTemplate, landscapeColorPresets, defaultLandscapeRequest())
}

func handleLandscapeGenerate(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxRequestBody)
	request, err := decodeLandscapeRequest(r.Body)
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid request: "+err.Error())
		return
	}

	options, err := request.options()
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, err.Error())
		return
	}

	serveScene(w, r, "landscape image", func(ctx context.Context) (hexgrid.Scene, error) {
		return landscape.GenerateScene(ctx, options)
	})
}

// options converts the request into generator options. It enforces the server's
// resource limits and the checks that apply only to web requests, and it leaves
// the other checks to landscape.Options.Validate.
func (r landscapeRequest) options() (landscape.Options, error) {
	if err := checkBackground(r.Canvas); err != nil {
		return landscape.Options{}, err
	}

	var seed *int64
	if r.SeedSet {
		if strings.TrimSpace(r.Seed) == "" {
			return landscape.Options{}, fmt.Errorf("the seed is empty, so enter a whole number")
		}
		parsedSeed, err := strconv.ParseInt(strings.TrimSpace(r.Seed), 10, 64)
		if err != nil {
			return landscape.Options{}, fmt.Errorf("the seed must be a whole number that fits in a signed 64-bit integer")
		}
		seed = &parsedSeed
	}

	options := r.Options
	options.Canvas = r.outlineWidths.apply(options.Canvas)
	options.FrameOptions = r.frameOptions.options()
	options.Seed = seed
	// The limits come before Validate, because the cost of validation and of
	// generation grows with the number of lattice cells.
	if err := checkLandscapeLimits(options); err != nil {
		return landscape.Options{}, err
	}
	if err := options.Validate(); err != nil {
		return landscape.Options{}, err
	}
	return options, nil
}

// checkLandscapeLimits enforces the server's resource limits on landscape
// options. It applies before Options.Validate, because the cost of validation
// and of generation grows with the number of lattice cells.
func checkLandscapeLimits(o landscape.Options) error {
	if err := checkCanvasLimits(o.Canvas, o.Pitch); err != nil {
		return err
	}
	if o.WorldWidth*o.WorldHeight > maxLandscapeWorldArea {
		return fmt.Errorf("the world area cannot exceed %d square kilometers, because the terrain takes longer to build in a larger world", maxLandscapeWorldArea)
	}
	// A cell of the lattice covers sqrt(3)/2 times the pitch squared.
	design := o.Canvas.Design()
	cells := design.Width * design.Height / (math.Sqrt(3) / 2 * o.Pitch * o.Pitch)
	if rays := cells * float64(o.Samples*o.Samples); rays > maxLandscapeRays {
		return fmt.Errorf("the image would cast about %.0f rays, and the limit is %d; increase the pitch, reduce the canvas, or reduce the samples", rays, maxLandscapeRays)
	}
	return nil
}
