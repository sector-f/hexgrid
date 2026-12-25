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
	"github.com/sector-f/hexgrid/generators/serpent"
)

//go:embed web/serpent.html
var serpentHTML string

var serpentTemplate = newPageTemplate("serpent", serpentHTML)

// serpentColorPresets is the color preset menu of the serpent page.
var serpentColorPresets = func() []colorPreset {
	o := serpent.DefaultOptions()
	return sharedColorPresetsFor(o.Canvas, o.Palette, o.BackgroundGrid)
}()

// serpentRequest is the JSON request of the serpent page. The page names each
// option after its field in serpent.Options, and the request decodes it into
// the embedded Options. encoding/json matches the names without regard to
// case, so a request may also spell them in lower camel case. The fields
// below Options take the place of the Options fields with the same names.
type serpentRequest struct {
	serpent.Options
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

// defaultSerpentRequest returns the request that describes
// serpent.DefaultOptions.
func defaultSerpentRequest() serpentRequest { return newSerpentRequest(serpent.DefaultOptions()) }

// newSerpentRequest returns the request that describes o.
func newSerpentRequest(o serpent.Options) serpentRequest {
	request := serpentRequest{Options: o, outlineWidths: outlineWidthsOf(o.Canvas), frameOptions: frameOptionsOf(o.FrameOptions), TileDamage: o.TileDamage}
	request.Seed, request.SeedSet = seedText(o.Seed)
	return request
}

// decodeSerpentRequest reads one JSON request object from body. The fields that
// the object omits keep the values that defaultSerpentRequest gives them.
func decodeSerpentRequest(body io.Reader) (serpentRequest, error) {
	request := defaultSerpentRequest()
	if err := decodeJSON(body, &request); err != nil {
		return serpentRequest{}, err
	}
	return request, nil
}

func handleSerpentPage(w http.ResponseWriter, r *http.Request) {
	servePage(w, serpentTemplate, serpentColorPresets, defaultSerpentRequest())
}

func handleSerpentGenerate(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxRequestBody)
	request, err := decodeSerpentRequest(r.Body)
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid request: "+err.Error())
		return
	}

	options, err := request.options()
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, err.Error())
		return
	}

	serveScene(w, r, "serpent image", func(ctx context.Context) (hexgrid.Scene, error) {
		return serpent.GenerateScene(ctx, options)
	})
}

// options converts the request into generator options. It enforces the server's
// resource limits and the checks that apply only to web requests, and it leaves
// the other checks to serpent.Options.Validate.
func (r serpentRequest) options() (serpent.Options, error) {
	options := r.Options
	options.Canvas = r.outlineWidths.apply(options.Canvas)
	options.FrameOptions = r.frameOptions.options()
	options.TileDamage = r.TileDamage
	if err := checkPalette(options.Palette); err != nil {
		return serpent.Options{}, err
	}
	grid, err := trimGridColor(options.BackgroundGrid)
	if err != nil {
		return serpent.Options{}, err
	}
	options.BackgroundGrid = grid
	if err := checkBackground(options.Canvas); err != nil {
		return serpent.Options{}, err
	}

	var seed *int64
	if r.SeedSet {
		if strings.TrimSpace(r.Seed) == "" {
			return serpent.Options{}, fmt.Errorf("the seed is empty, so enter a whole number")
		}
		parsedSeed, err := strconv.ParseInt(strings.TrimSpace(r.Seed), 10, 64)
		if err != nil {
			return serpent.Options{}, fmt.Errorf("the seed must be a whole number that fits in a signed 64-bit integer")
		}
		seed = &parsedSeed
	}

	options.Seed = seed
	// The limits come before Validate, because the cost of validation and of
	// generation grows with the number of lattice cells.
	if err := checkSerpentLimits(options); err != nil {
		return serpent.Options{}, err
	}
	if err := options.Validate(); err != nil {
		return serpent.Options{}, err
	}
	return options, nil
}

// checkSerpentLimits enforces the server's resource limits on serpent options.
// The serpent page applies it to the options that it builds from a request, and
// the editor applies it to the options of an imported SVG. Callers
// apply it before Options.Validate, because the cost of validation and of
// generation grows with the number of lattice cells.
func checkSerpentLimits(o serpent.Options) error {
	return checkCanvasLimits(o.Canvas, o.Pitch)
}
