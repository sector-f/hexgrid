package servecmd

import (
	"context"
	_ "embed"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"

	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/generators/contour"
)

//go:embed web/contour.html
var contourHTML string

var contourTemplate = newPageTemplate("contour", contourHTML)

// maxContourArea is the largest canvas area, in square inches, that the
// contour page accepts. The generator builds the terrain on a raster with a
// fixed resolution, so the cost of the terrain grows with the area of the
// canvas whatever the pitch. A canvas of this size takes roughly 15 seconds.
const maxContourArea = 2500

// contourColorPresets is the color preset menu of the contour page. The
// contour map has no background grid, so the page uses only the base and
// accent colors of each preset.
var contourColorPresets = func() []colorPreset {
	o := contour.DefaultOptions()
	return pageColorPresets(colorPreset{Base: o.BaseColor, Accent: o.AccentColor, Background: o.Background})
}()

// contourRequest is the JSON request of the contour page. The page names each
// option after its field in contour.Options, and the request decodes it into
// the embedded Options. encoding/json matches the names without regard to
// case, so a request may also spell them in lower camel case. The fields below
// Options take the place of the Options fields with the same names.
type contourRequest struct {
	contour.Options
	// outlineWidths holds the outline widths, which the JSON form of Options
	// leaves out when they are zero. options copies them into Options.
	outlineWidths
	// TileDamage takes the place of the field of Options, which JSON leaves out
	// when it is zero. options copies it into Options.
	TileDamage float64
	// frameOptions holds the frame and the wear, which JSON also leaves out when
	// they are zero. options copies them into Options.
	frameOptions
	// Seed is the text of the seed input, and SeedSet reports whether the
	// fixed-seed checkbox is checked. options parses Seed into Options.Seed.
	Seed    string
	SeedSet bool
}

// defaultContourRequest returns the request that describes
// contour.DefaultOptions.
func defaultContourRequest() contourRequest { return newContourRequest(contour.DefaultOptions()) }

// newContourRequest returns the request that describes o.
func newContourRequest(o contour.Options) contourRequest {
	request := contourRequest{Options: o, outlineWidths: outlineWidthsOf(o.Canvas), frameOptions: frameOptionsOf(o.FrameOptions), TileDamage: o.TileDamage}
	request.Seed, request.SeedSet = seedText(o.Seed)
	return request
}

// decodeContourRequest reads one JSON request object from body. The fields
// that the object omits keep the values that defaultContourRequest gives them.
func decodeContourRequest(body io.Reader) (contourRequest, error) {
	request := defaultContourRequest()
	if err := decodeJSON(body, &request); err != nil {
		return contourRequest{}, err
	}
	return request, nil
}

func handleContourPage(w http.ResponseWriter, r *http.Request) {
	servePage(w, contourTemplate, contourColorPresets, defaultContourRequest())
}

func handleContourGenerate(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxRequestBody)
	request, err := decodeContourRequest(r.Body)
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid request: "+err.Error())
		return
	}

	options, err := request.options()
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, err.Error())
		return
	}

	serveScene(w, r, "contour image", func(ctx context.Context) (hexgrid.Scene, error) {
		return contour.GenerateScene(ctx, options)
	})
}

// options converts the request into generator options. It enforces the server's
// resource limits and the checks that apply only to web requests, and it leaves
// the other checks to contour.Options.Validate.
func (r contourRequest) options() (contour.Options, error) {
	if err := checkPalette(r.Palette); err != nil {
		return contour.Options{}, err
	}
	if err := checkBackground(r.Canvas); err != nil {
		return contour.Options{}, err
	}

	var seed *int64
	if r.SeedSet {
		if strings.TrimSpace(r.Seed) == "" {
			return contour.Options{}, fmt.Errorf("the seed is empty, so enter a whole number")
		}
		parsedSeed, err := strconv.ParseInt(strings.TrimSpace(r.Seed), 10, 64)
		if err != nil {
			return contour.Options{}, fmt.Errorf("the seed must be a whole number that fits in a signed 64-bit integer")
		}
		seed = &parsedSeed
	}

	options := r.Options
	options.Canvas = r.outlineWidths.apply(options.Canvas)
	options.FrameOptions = r.frameOptions.options()
	options.TileDamage = r.TileDamage
	options.Seed = seed
	// The limits come before Validate, because the cost of validation and of
	// generation grows with the number of lattice cells.
	if err := checkContourLimits(options); err != nil {
		return contour.Options{}, err
	}
	if err := options.Validate(); err != nil {
		return contour.Options{}, err
	}
	return options, nil
}

// checkContourLimits enforces the server's resource limits on contour
// options. The contour page applies it to the options that it builds from a
// request, and the editor applies it to the options of an imported SVG.
// Callers apply it before Options.Validate, because the cost of validation
// and of generation grows with the number of lattice cells.
func checkContourLimits(o contour.Options) error {
	if err := checkCanvasLimits(o.Canvas, o.Pitch); err != nil {
		return err
	}
	if design := o.Canvas.Design(); design.Width*design.Height > maxContourArea {
		return fmt.Errorf("the canvas area cannot exceed %d square inches, because the terrain takes longer to build on a larger canvas", maxContourArea)
	}
	return nil
}
