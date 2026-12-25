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
	"github.com/sector-f/hexgrid/generators/sigil"
)

//go:embed web/sigil.html
var sigilHTML string

var sigilTemplate = newPageTemplate("sigil", sigilHTML)

// sigilColorPresets is the color preset menu of the sigil page.
var sigilColorPresets = func() []colorPreset {
	o := sigil.DefaultOptions()
	return sharedColorPresetsFor(o.Canvas, o.Palette, o.BackgroundGrid)
}()

// sigilRequest is the JSON request of the sigil page. The page names each
// option after its field in sigil.Options, and the request decodes it into
// the embedded Options. encoding/json matches the names without regard to
// case, so a request may also spell them in lower camel case. The fields
// below Options take the place of the Options fields with the same names.
type sigilRequest struct {
	sigil.Options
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
	// The Options fields with these names leave themselves out of JSON when
	// they are zero, so that the generation metadata of a sigil without
	// branches stays the same. The page fills its inputs from the JSON form of
	// the defaults, so the request repeats the fields without that tag.
	// options copies them into Options.
	ComponentBranchGroups int
	PadBranchGroups       int
	Overgrowth            float64
}

// defaultSigilRequest returns the request that describes
// sigil.DefaultOptions.
func defaultSigilRequest() sigilRequest { return newSigilRequest(sigil.DefaultOptions()) }

// newSigilRequest returns the request that describes o.
func newSigilRequest(o sigil.Options) sigilRequest {
	request := sigilRequest{Options: o, outlineWidths: outlineWidthsOf(o.Canvas), frameOptions: frameOptionsOf(o.FrameOptions), TileDamage: o.TileDamage, ComponentBranchGroups: o.ComponentBranchGroups, PadBranchGroups: o.PadBranchGroups, Overgrowth: o.Overgrowth}
	request.Seed, request.SeedSet = seedText(o.Seed)
	return request
}

// decodeSigilRequest reads one JSON request object from body. The fields that
// the object omits keep the values that defaultSigilRequest gives them.
func decodeSigilRequest(body io.Reader) (sigilRequest, error) {
	request := defaultSigilRequest()
	if err := decodeJSON(body, &request); err != nil {
		return sigilRequest{}, err
	}
	return request, nil
}

func handleSigilPage(w http.ResponseWriter, r *http.Request) {
	servePage(w, sigilTemplate, sigilColorPresets, defaultSigilRequest())
}

func handleSigilGenerate(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxRequestBody)
	request, err := decodeSigilRequest(r.Body)
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid request: "+err.Error())
		return
	}

	options, err := request.options()
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, err.Error())
		return
	}

	serveScene(w, r, "sigil image", func(ctx context.Context) (hexgrid.Scene, error) {
		return sigil.GenerateScene(ctx, options)
	})
}

// options converts the request into generator options. It enforces the server's
// resource limits and the checks that apply only to web requests, and it leaves
// the other checks to sigil.Options.Validate.
func (r sigilRequest) options() (sigil.Options, error) {
	options := r.Options
	options.Canvas = r.outlineWidths.apply(options.Canvas)
	options.FrameOptions = r.frameOptions.options()
	options.TileDamage = r.TileDamage
	if err := checkPalette(options.Palette); err != nil {
		return sigil.Options{}, err
	}
	if !paintPattern.MatchString(options.BreachColor) {
		return sigil.Options{}, fmt.Errorf("breach color must be a hex color or a CSS color name")
	}
	grid, err := trimGridColor(options.BackgroundGrid)
	if err != nil {
		return sigil.Options{}, err
	}
	options.BackgroundGrid = grid
	if err := checkBackground(options.Canvas); err != nil {
		return sigil.Options{}, err
	}

	var seed *int64
	if r.SeedSet {
		if strings.TrimSpace(r.Seed) == "" {
			return sigil.Options{}, fmt.Errorf("the seed is empty, so enter a whole number")
		}
		parsedSeed, err := strconv.ParseInt(strings.TrimSpace(r.Seed), 10, 64)
		if err != nil {
			return sigil.Options{}, fmt.Errorf("the seed must be a whole number that fits in a signed 64-bit integer")
		}
		seed = &parsedSeed
	}

	options.Seed = seed
	options.ComponentBranchGroups = r.ComponentBranchGroups
	options.PadBranchGroups = r.PadBranchGroups
	options.Overgrowth = r.Overgrowth
	// The limits come before Validate, because the cost of validation and of
	// generation grows with the number of lattice cells.
	if err := checkSigilLimits(options); err != nil {
		return sigil.Options{}, err
	}
	if err := options.Validate(); err != nil {
		return sigil.Options{}, err
	}
	return options, nil
}

// checkSigilLimits enforces the server's resource limits on sigil options.
// The sigil page applies it to the options that it builds from a request, and
// the editor applies it to the options of an imported SVG. Callers
// apply it before Options.Validate, because the cost of validation and of
// generation grows with the number of lattice cells.
func checkSigilLimits(o sigil.Options) error {
	return checkCanvasLimits(o.Canvas, o.Pitch)
}
