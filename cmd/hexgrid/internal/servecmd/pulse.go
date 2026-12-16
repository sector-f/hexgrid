package servecmd

import (
	"context"
	_ "embed"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"

	"github.com/sector-f/hexgrid/generators/pulse"
	"github.com/sector-f/hexgrid/internal/weblimit"
)

//go:embed web/pulse.html
var pulseHTML string

var pulseTemplate = newPageTemplate("pulse", pulseHTML)

// pulseColorPresets is the color preset menu of the pulse page.
var pulseColorPresets = func() []colorPreset {
	o := pulse.DefaultOptions()
	return pageColorPresets(colorPreset{Base: o.BaseColor, Accent: o.AccentColor, Grid: o.GridColor, Background: o.Background})
}()

// pulseRequest is the JSON request of the pulse page. The page names each
// option after its field in pulse.Options, and the request decodes it into
// the embedded Options. encoding/json matches the names without regard to
// case, so a request may also spell them in lower camel case. The fields
// below Options take the place of the Options fields with the same names.
type pulseRequest struct {
	pulse.Options
	// Seed is the text of the seed input, and SeedSet reports whether the
	// fixed-seed checkbox is checked. options parses Seed into Options.Seed.
	Seed    string
	SeedSet bool
}

// defaultPulseRequest returns the request that describes
// pulse.DefaultOptions.
func defaultPulseRequest() pulseRequest {
	return pulseRequest{Options: pulse.DefaultOptions()}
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

	serveGeneration(w, r, func(ctx context.Context) (string, error) {
		return pulse.GenerateContext(ctx, options)
	})
}

// options converts the request into generator options. It enforces the server's
// resource limits and the checks that apply only to web requests, and it leaves
// the other checks to pulse.Options.Validate.
func (r pulseRequest) options() (pulse.Options, error) {
	gridColor := strings.TrimSpace(r.GridColor)
	if !paintPattern.MatchString(r.BaseColor) || !paintPattern.MatchString(r.AccentColor) {
		return pulse.Options{}, fmt.Errorf("base and accent colors must be hex colors or CSS color names")
	}
	if gridColor != "" && !paintPattern.MatchString(gridColor) {
		return pulse.Options{}, fmt.Errorf("grid color must be a hex color or a CSS color name")
	}
	if r.Background != "none" && r.Background != "transparent" && !paintPattern.MatchString(r.Background) {
		return pulse.Options{}, fmt.Errorf("background must be none, transparent, a hex color, or a CSS color name")
	}

	var seed *int64
	if r.SeedSet {
		if strings.TrimSpace(r.Seed) == "" {
			return pulse.Options{}, fmt.Errorf("enter an integer seed or turn off the fixed-seed option")
		}
		parsedSeed, err := strconv.ParseInt(strings.TrimSpace(r.Seed), 10, 64)
		if err != nil {
			return pulse.Options{}, fmt.Errorf("seed must be a signed 64-bit integer")
		}
		seed = &parsedSeed
	}

	options := r.Options
	options.GridColor = gridColor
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
	if o.Width > 100 || o.Height > 100 {
		return fmt.Errorf("canvas width and height cannot exceed 100 inches")
	}
	if err := weblimit.CheckLatticeCells(o.Width, o.Height, o.Pitch); err != nil {
		return err
	}
	return nil
}
