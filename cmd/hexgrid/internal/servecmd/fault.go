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
	"github.com/sector-f/hexgrid/generators/fault"
)

//go:embed web/fault.html
var faultHTML string

var faultTemplate = newPageTemplate("fault", faultHTML)

// faultColorPresets is the color preset menu of the fault page.
var faultColorPresets = func() []colorPreset {
	o := fault.DefaultOptions()
	return sharedColorPresetsFor(o.Canvas, o.Palette, o.BackgroundGrid)
}()

// faultRequest is the JSON request of the fault page. The page names each
// option after its field in fault.Options, and the request decodes it into
// the embedded Options. encoding/json matches the names without regard to
// case, so a request may also spell them in lower camel case. The fields
// below Options take the place of the Options fields with the same names.
type faultRequest struct {
	fault.Options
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

// defaultFaultRequest returns the request that describes
// fault.DefaultOptions.
func defaultFaultRequest() faultRequest { return newFaultRequest(fault.DefaultOptions()) }

// newFaultRequest returns the request that describes o.
func newFaultRequest(o fault.Options) faultRequest {
	request := faultRequest{Options: o, outlineWidths: outlineWidthsOf(o.Canvas), frameOptions: frameOptionsOf(o.FrameOptions), TileDamage: o.TileDamage}
	request.Seed, request.SeedSet = seedText(o.Seed)
	return request
}

// decodeFaultRequest reads one JSON request object from body. The fields that
// the object omits keep the values that defaultFaultRequest gives them.
func decodeFaultRequest(body io.Reader) (faultRequest, error) {
	request := defaultFaultRequest()
	if err := decodeJSON(body, &request); err != nil {
		return faultRequest{}, err
	}
	return request, nil
}

func handleFaultPage(w http.ResponseWriter, r *http.Request) {
	servePage(w, faultTemplate, faultColorPresets, defaultFaultRequest())
}

func handleFaultGenerate(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxRequestBody)
	request, err := decodeFaultRequest(r.Body)
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid request: "+err.Error())
		return
	}

	options, err := request.options()
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, err.Error())
		return
	}

	serveScene(w, r, "fault image", func(ctx context.Context) (hexgrid.Scene, error) {
		return fault.GenerateScene(ctx, options)
	})
}

// options converts the request into generator options. It enforces the server's
// resource limits and the checks that apply only to web requests, and it leaves
// the other checks to fault.Options.Validate.
func (r faultRequest) options() (fault.Options, error) {
	options := r.Options
	options.Canvas = r.outlineWidths.apply(options.Canvas)
	options.FrameOptions = r.frameOptions.options()
	options.TileDamage = r.TileDamage
	if err := checkPalette(options.Palette); err != nil {
		return fault.Options{}, err
	}
	grid, err := trimGridColor(options.BackgroundGrid)
	if err != nil {
		return fault.Options{}, err
	}
	options.BackgroundGrid = grid
	if err := checkBackground(options.Canvas); err != nil {
		return fault.Options{}, err
	}

	var seed *int64
	if r.SeedSet {
		if strings.TrimSpace(r.Seed) == "" {
			return fault.Options{}, fmt.Errorf("the seed is empty, so enter a whole number")
		}
		parsedSeed, err := strconv.ParseInt(strings.TrimSpace(r.Seed), 10, 64)
		if err != nil {
			return fault.Options{}, fmt.Errorf("the seed must be a whole number that fits in a signed 64-bit integer")
		}
		seed = &parsedSeed
	}

	options.Seed = seed
	// The limits come before Validate, because the cost of validation and of
	// generation grows with the number of lattice cells.
	if err := checkFaultLimits(options); err != nil {
		return fault.Options{}, err
	}
	if err := options.Validate(); err != nil {
		return fault.Options{}, err
	}
	return options, nil
}

// checkFaultLimits enforces the server's resource limits on fault options.
// The fault page applies it to the options that it builds from a request, and
// the editor applies it to the options of an imported SVG. Callers
// apply it before Options.Validate, because the cost of validation and of
// generation grows with the number of lattice cells.
func checkFaultLimits(o fault.Options) error {
	return checkCanvasLimits(o.Canvas, o.Pitch)
}
