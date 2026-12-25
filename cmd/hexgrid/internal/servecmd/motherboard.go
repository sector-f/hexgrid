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
	"github.com/sector-f/hexgrid/generators/motherboard"
)

//go:embed web/motherboard.html
var motherboardHTML string

var motherboardTemplate = newPageTemplate("motherboard", motherboardHTML)

// motherboardColorPresets is the color preset menu of the motherboard page.
var motherboardColorPresets = func() []colorPreset {
	o := motherboard.DefaultOptions()
	return sharedColorPresetsFor(o.Canvas, o.Palette, o.BackgroundGrid)
}()

// motherboardRequest is the JSON request of the motherboard page. The page names each
// option after its field in motherboard.Options, and the request decodes it into
// the embedded Options. encoding/json matches the names without regard to
// case, so a request may also spell them in lower camel case. The fields
// below Options take the place of the Options fields with the same names.
type motherboardRequest struct {
	motherboard.Options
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

// defaultMotherboardRequest returns the request that describes
// motherboard.DefaultOptions.
func defaultMotherboardRequest() motherboardRequest {
	return newMotherboardRequest(motherboard.DefaultOptions())
}

// newMotherboardRequest returns the request that describes o.
func newMotherboardRequest(o motherboard.Options) motherboardRequest {
	request := motherboardRequest{Options: o, outlineWidths: outlineWidthsOf(o.Canvas), frameOptions: frameOptionsOf(o.FrameOptions), TileDamage: o.TileDamage}
	request.Seed, request.SeedSet = seedText(o.Seed)
	return request
}

// decodeMotherboardRequest reads one JSON request object from body. The fields that
// the object omits keep the values that defaultMotherboardRequest gives them.
func decodeMotherboardRequest(body io.Reader) (motherboardRequest, error) {
	request := defaultMotherboardRequest()
	if err := decodeJSON(body, &request); err != nil {
		return motherboardRequest{}, err
	}
	return request, nil
}

func handleMotherboardPage(w http.ResponseWriter, r *http.Request) {
	servePage(w, motherboardTemplate, motherboardColorPresets, defaultMotherboardRequest())
}

func handleMotherboardGenerate(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxRequestBody)
	request, err := decodeMotherboardRequest(r.Body)
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid request: "+err.Error())
		return
	}

	options, err := request.options()
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, err.Error())
		return
	}

	serveScene(w, r, "motherboard image", func(ctx context.Context) (hexgrid.Scene, error) {
		return motherboard.GenerateScene(ctx, options)
	})
}

// options converts the request into generator options. It enforces the server's
// resource limits and the checks that apply only to web requests, and it leaves
// the other checks to motherboard.Options.Validate.
func (r motherboardRequest) options() (motherboard.Options, error) {
	options := r.Options
	options.Canvas = r.outlineWidths.apply(options.Canvas)
	options.FrameOptions = r.frameOptions.options()
	options.TileDamage = r.TileDamage
	if err := checkPalette(options.Palette); err != nil {
		return motherboard.Options{}, err
	}
	grid, err := trimGridColor(options.BackgroundGrid)
	if err != nil {
		return motherboard.Options{}, err
	}
	options.BackgroundGrid = grid
	options.FillerColor = strings.TrimSpace(options.FillerColor)
	if options.FillerColor != "" && !paintPattern.MatchString(options.FillerColor) {
		return motherboard.Options{}, fmt.Errorf("filler color must be a hex color or a CSS color name")
	}
	if err := checkBackground(options.Canvas); err != nil {
		return motherboard.Options{}, err
	}

	var seed *int64
	if r.SeedSet {
		if strings.TrimSpace(r.Seed) == "" {
			return motherboard.Options{}, fmt.Errorf("the seed is empty, so enter a whole number")
		}
		parsedSeed, err := strconv.ParseInt(strings.TrimSpace(r.Seed), 10, 64)
		if err != nil {
			return motherboard.Options{}, fmt.Errorf("the seed must be a whole number that fits in a signed 64-bit integer")
		}
		seed = &parsedSeed
	}

	options.Seed = seed
	// The limits come before Validate, because the cost of validation and of
	// generation grows with the number of lattice cells.
	if err := checkMotherboardLimits(options); err != nil {
		return motherboard.Options{}, err
	}
	if err := options.Validate(); err != nil {
		return motherboard.Options{}, err
	}
	return options, nil
}

// checkMotherboardLimits enforces the server's resource limits on motherboard
// options. The motherboard page applies it to the options that it builds from a
// request, and the editor applies it to the options of an imported SVG.
// Callers apply it before Options.Validate, because the cost of validation and
// of generation grows with the number of lattice cells. The canvas bounds the
// numbers of clusters, components, contacts, and traces, so they need no
// limits of their own.
func checkMotherboardLimits(o motherboard.Options) error {
	return checkCanvasLimits(o.Canvas, o.Pitch)
}
