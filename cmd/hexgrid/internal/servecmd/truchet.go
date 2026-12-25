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
	"github.com/sector-f/hexgrid/generators/truchet"
)

//go:embed web/truchet.html
var truchetHTML string

var truchetTemplate = newPageTemplate("truchet", truchetHTML)

// truchetColorPresets is the color preset menu of the Truchet page.
var truchetColorPresets = func() []colorPreset {
	o := truchet.DefaultOptions()
	return sharedColorPresetsFor(o.Canvas, o.Palette, o.BackgroundGrid)
}()

// truchetRequest is the JSON request of the truchet page. The page names each
// option after its field in truchet.Options, and the request decodes it into
// the embedded Options. encoding/json matches the names without regard to
// case, so a request may also spell them in lower camel case. The fields
// below Options take the place of the Options fields with the same names.
type truchetRequest struct {
	truchet.Options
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

// defaultTruchetRequest returns the request that describes
// truchet.DefaultOptions.
func defaultTruchetRequest() truchetRequest { return newTruchetRequest(truchet.DefaultOptions()) }

// newTruchetRequest returns the request that describes o.
func newTruchetRequest(o truchet.Options) truchetRequest {
	request := truchetRequest{Options: o, outlineWidths: outlineWidthsOf(o.Canvas), frameOptions: frameOptionsOf(o.FrameOptions), TileDamage: o.TileDamage}
	request.Seed, request.SeedSet = seedText(o.Seed)
	return request
}

// decodeTruchetRequest reads one JSON request object from body. The fields that
// the object omits keep the values that defaultTruchetRequest gives them.
func decodeTruchetRequest(body io.Reader) (truchetRequest, error) {
	request := defaultTruchetRequest()
	if err := decodeJSON(body, &request); err != nil {
		return truchetRequest{}, err
	}
	return request, nil
}

func handleTruchetPage(w http.ResponseWriter, r *http.Request) {
	servePage(w, truchetTemplate, truchetColorPresets, defaultTruchetRequest())
}

func handleTruchetGenerate(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxRequestBody)
	request, err := decodeTruchetRequest(r.Body)
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid request: "+err.Error())
		return
	}

	options, err := request.options()
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, err.Error())
		return
	}

	serveScene(w, r, "truchet image", func(ctx context.Context) (hexgrid.Scene, error) {
		return truchet.GenerateScene(ctx, options)
	})
}

// options converts the request into generator options. It enforces the server's
// resource limits and the checks that apply only to web requests, and it leaves
// the other checks to truchet.Options.Validate.
func (r truchetRequest) options() (truchet.Options, error) {
	options := r.Options
	options.Canvas = r.outlineWidths.apply(options.Canvas)
	options.FrameOptions = r.frameOptions.options()
	options.TileDamage = r.TileDamage
	if err := checkPalette(options.Palette); err != nil {
		return truchet.Options{}, err
	}
	grid, err := trimGridColor(options.BackgroundGrid)
	if err != nil {
		return truchet.Options{}, err
	}
	options.BackgroundGrid = grid
	if err := checkBackground(options.Canvas); err != nil {
		return truchet.Options{}, err
	}

	var seed *int64
	if r.SeedSet {
		if strings.TrimSpace(r.Seed) == "" {
			return truchet.Options{}, fmt.Errorf("the seed is empty, so enter a whole number")
		}
		parsedSeed, err := strconv.ParseInt(strings.TrimSpace(r.Seed), 10, 64)
		if err != nil {
			return truchet.Options{}, fmt.Errorf("the seed must be a whole number that fits in a signed 64-bit integer")
		}
		seed = &parsedSeed
	}

	options.Seed = seed
	// The limits come before Validate, because the cost of validation and of
	// generation grows with the number of lattice cells.
	if err := checkTruchetLimits(options); err != nil {
		return truchet.Options{}, err
	}
	if err := options.Validate(); err != nil {
		return truchet.Options{}, err
	}
	return options, nil
}

// checkTruchetLimits enforces the server's resource limits on truchet options.
// The truchet page applies it to the options that it builds from a request, and
// the editor applies it to the options of an imported SVG. Callers
// apply it before Options.Validate, because the cost of validation and of
// generation grows with the number of lattice cells.
func checkTruchetLimits(o truchet.Options) error {
	return checkCanvasLimits(o.Canvas, o.Pitch)
}
