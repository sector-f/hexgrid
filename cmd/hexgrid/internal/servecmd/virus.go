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
	"github.com/sector-f/hexgrid/generators/virus"
)

//go:embed web/virus.html
var virusHTML string

var virusTemplate = newPageTemplate("virus", virusHTML)

// virusColorPresets is the color preset menu of the virus page.
var virusColorPresets = func() []colorPreset {
	o := virus.DefaultOptions()
	return sharedColorPresetsFor(o.Canvas, o.Palette, o.BackgroundGrid)
}()

// virusRequest is the JSON request of the virus page. The page names each
// option after its field in virus.Options, and the request decodes it into
// the embedded Options. encoding/json matches the names without regard to
// case, so a request may also spell them in lower camel case. The fields
// below Options take the place of the Options fields with the same names.
type virusRequest struct {
	virus.Options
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

// defaultVirusRequest returns the request that describes
// virus.DefaultOptions.
func defaultVirusRequest() virusRequest { return newVirusRequest(virus.DefaultOptions()) }

// newVirusRequest returns the request that describes o.
func newVirusRequest(o virus.Options) virusRequest {
	request := virusRequest{Options: o, outlineWidths: outlineWidthsOf(o.Canvas), TileDamage: o.TileDamage, frameOptions: frameOptionsOf(o.FrameOptions)}
	request.Seed, request.SeedSet = seedText(o.Seed)
	return request
}

// decodeVirusRequest reads one JSON request object from body. The fields that
// the object omits keep the values that defaultVirusRequest gives them.
func decodeVirusRequest(body io.Reader) (virusRequest, error) {
	request := defaultVirusRequest()
	if err := decodeJSON(body, &request); err != nil {
		return virusRequest{}, err
	}
	return request, nil
}

func handleVirusPage(w http.ResponseWriter, r *http.Request) {
	servePage(w, virusTemplate, virusColorPresets, defaultVirusRequest())
}

func handleVirusGenerate(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxRequestBody)
	request, err := decodeVirusRequest(r.Body)
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid request: "+err.Error())
		return
	}

	options, err := request.options()
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, err.Error())
		return
	}

	serveScene(w, r, "virus image", func(ctx context.Context) (hexgrid.Scene, error) {
		return virus.GenerateScene(ctx, options)
	})
}

// options converts the request into generator options. It enforces the server's
// resource limits and the checks that apply only to web requests, and it leaves
// the other checks to virus.Options.Validate.
func (r virusRequest) options() (virus.Options, error) {
	options := r.Options
	options.Canvas = r.outlineWidths.apply(options.Canvas)
	options.TileDamage = r.TileDamage
	options.FrameOptions = r.frameOptions.options()
	if err := checkPalette(options.Palette); err != nil {
		return virus.Options{}, err
	}
	grid, err := trimGridColor(options.BackgroundGrid)
	if err != nil {
		return virus.Options{}, err
	}
	options.BackgroundGrid = grid
	if err := checkBackground(options.Canvas); err != nil {
		return virus.Options{}, err
	}

	var seed *int64
	if r.SeedSet {
		if strings.TrimSpace(r.Seed) == "" {
			return virus.Options{}, fmt.Errorf("the seed is empty, so enter a whole number")
		}
		parsedSeed, err := strconv.ParseInt(strings.TrimSpace(r.Seed), 10, 64)
		if err != nil {
			return virus.Options{}, fmt.Errorf("the seed must be a whole number that fits in a signed 64-bit integer")
		}
		seed = &parsedSeed
	}

	options.Seed = seed
	// The limits come before Validate, because the cost of validation and of
	// generation grows with the number of lattice cells.
	if err := checkVirusLimits(options); err != nil {
		return virus.Options{}, err
	}
	if err := options.Validate(); err != nil {
		return virus.Options{}, err
	}
	return options, nil
}

// checkVirusLimits enforces the server's resource limits on virus options.
// The virus page applies it to the options that it builds from a request, and
// the editor applies it to the options of an imported SVG. Callers apply it
// before Options.Validate, because the cost of validation and of generation
// grows with the number of lattice cells. The canvas bounds the number of
// subnets and the number of devices, so they need no limits of their own.
func checkVirusLimits(o virus.Options) error {
	return checkCanvasLimits(o.Canvas, o.Pitch)
}
