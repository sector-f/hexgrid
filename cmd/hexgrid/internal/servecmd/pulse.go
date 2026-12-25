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
	"github.com/sector-f/hexgrid/generators/pulse"
)

//go:embed web/pulse.html
var pulseHTML string

var pulseTemplate = newPageTemplate("pulse", pulseHTML)

// pulseColorPresets is the color preset menu of the pulse page.
var pulseColorPresets = func() []colorPreset {
	o := pulse.DefaultOptions()
	return sharedColorPresetsFor(o.Canvas, o.Palette, o.BackgroundGrid)
}()

// pulseRequest is the JSON request of the pulse page. The page names each
// option after its field in pulse.Options, and the request decodes it into
// the embedded Options. encoding/json matches the names without regard to
// case, so a request may also spell them in lower camel case. The fields
// below Options take the place of the Options fields with the same names.
type pulseRequest struct {
	pulse.Options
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

// defaultPulseRequest returns the request that describes
// pulse.DefaultOptions.
func defaultPulseRequest() pulseRequest { return newPulseRequest(pulse.DefaultOptions()) }

// newPulseRequest returns the request that describes o.
func newPulseRequest(o pulse.Options) pulseRequest {
	request := pulseRequest{Options: o, outlineWidths: outlineWidthsOf(o.Canvas), frameOptions: frameOptionsOf(o.FrameOptions), TileDamage: o.TileDamage}
	request.Seed, request.SeedSet = seedText(o.Seed)
	return request
}

// decodePulseRequest reads one JSON request object from body. The fields that
// the object omits keep the values that defaultPulseRequest gives them.
func decodePulseRequest(body io.Reader) (pulseRequest, error) {
	request := defaultPulseRequest()
	if err := decodeJSON(body, &request); err != nil {
		return pulseRequest{}, err
	}
	return request, nil
}

func handlePulsePage(w http.ResponseWriter, r *http.Request) {
	servePage(w, pulseTemplate, pulseColorPresets, defaultPulseRequest())
}

func handlePulseGenerate(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxRequestBody)
	request, err := decodePulseRequest(r.Body)
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid request: "+err.Error())
		return
	}

	options, err := request.options()
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, err.Error())
		return
	}

	serveScene(w, r, "pulse image", func(ctx context.Context) (hexgrid.Scene, error) {
		return pulse.GenerateScene(ctx, options)
	})
}

// options converts the request into generator options. It enforces the server's
// resource limits and the checks that apply only to web requests, and it leaves
// the other checks to pulse.Options.Validate.
func (r pulseRequest) options() (pulse.Options, error) {
	options := r.Options
	options.Canvas = r.outlineWidths.apply(options.Canvas)
	options.FrameOptions = r.frameOptions.options()
	options.TileDamage = r.TileDamage
	if err := checkPalette(options.Palette); err != nil {
		return pulse.Options{}, err
	}
	grid, err := trimGridColor(options.BackgroundGrid)
	if err != nil {
		return pulse.Options{}, err
	}
	options.BackgroundGrid = grid
	if err := checkBackground(options.Canvas); err != nil {
		return pulse.Options{}, err
	}

	var seed *int64
	if r.SeedSet {
		if strings.TrimSpace(r.Seed) == "" {
			return pulse.Options{}, fmt.Errorf("the seed is empty, so enter a whole number")
		}
		parsedSeed, err := strconv.ParseInt(strings.TrimSpace(r.Seed), 10, 64)
		if err != nil {
			return pulse.Options{}, fmt.Errorf("the seed must be a whole number that fits in a signed 64-bit integer")
		}
		seed = &parsedSeed
	}

	options.Seed = seed
	// The limits come before Validate, because the cost of validation and of
	// generation grows with the number of lattice cells.
	if err := checkPulseLimits(options); err != nil {
		return pulse.Options{}, err
	}
	if err := options.Validate(); err != nil {
		return pulse.Options{}, err
	}
	return options, nil
}

// checkPulseLimits enforces the server's resource limits on pulse options.
// The pulse page applies it to the options that it builds from a request, and
// the editor applies it to the options of an imported SVG. Callers apply it
// before Options.Validate, because the cost of validation and of generation
// grows with the number of lattice cells. The number of rings is bounded by
// Validate, so it needs no limit here.
func checkPulseLimits(o pulse.Options) error {
	return checkCanvasLimits(o.Canvas, o.Pitch)
}
