package servecmd

import (
	"context"
	_ "embed"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"

	"github.com/sector-f/hexgrid/generators/sigil"
	"github.com/sector-f/hexgrid/internal/weblimit"
)

//go:embed web/sigil.html
var sigilHTML string

var sigilTemplate = newPageTemplate("sigil", sigilHTML)

// sigilColorPresets is the color preset menu of the sigil page.
var sigilColorPresets = func() []colorPreset {
	o := sigil.DefaultOptions()
	return pageColorPresets(colorPreset{Base: o.BaseColor, Accent: o.AccentColor, Grid: o.GridColor, Background: o.Background})
}()

// sigilRequest is the JSON request of the sigil page. The page names each
// option after its field in sigil.Options, and the request decodes it into
// the embedded Options. encoding/json matches the names without regard to
// case, so a request may also spell them in lower camel case. The fields
// below Options take the place of the Options fields with the same names.
type sigilRequest struct {
	sigil.Options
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
func defaultSigilRequest() sigilRequest {
	return sigilRequest{Options: sigil.DefaultOptions()}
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

	serveGeneration(w, r, func(ctx context.Context) (string, error) {
		return sigil.GenerateContext(ctx, options)
	})
}

// options converts the request into generator options. It enforces the server's
// resource limits and the checks that apply only to web requests, and it leaves
// the other checks to sigil.Options.Validate.
func (r sigilRequest) options() (sigil.Options, error) {
	gridColor := strings.TrimSpace(r.GridColor)
	if !paintPattern.MatchString(r.BaseColor) || !paintPattern.MatchString(r.AccentColor) || !paintPattern.MatchString(r.BreachColor) {
		return sigil.Options{}, fmt.Errorf("base, accent, and breach colors must be hex colors or CSS color names")
	}
	if gridColor != "" && !paintPattern.MatchString(gridColor) {
		return sigil.Options{}, fmt.Errorf("grid color must be a hex color or a CSS color name")
	}
	if r.Background != "none" && r.Background != "transparent" && !paintPattern.MatchString(r.Background) {
		return sigil.Options{}, fmt.Errorf("background must be none, transparent, a hex color, or a CSS color name")
	}

	var seed *int64
	if r.SeedSet {
		if strings.TrimSpace(r.Seed) == "" {
			return sigil.Options{}, fmt.Errorf("enter an integer seed or turn off the fixed-seed option")
		}
		parsedSeed, err := strconv.ParseInt(strings.TrimSpace(r.Seed), 10, 64)
		if err != nil {
			return sigil.Options{}, fmt.Errorf("seed must be a signed 64-bit integer")
		}
		seed = &parsedSeed
	}

	options := r.Options
	options.GridColor = gridColor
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
	if o.Width > 100 || o.Height > 100 {
		return fmt.Errorf("canvas width and height cannot exceed 100 inches")
	}
	if err := weblimit.CheckLatticeCells(o.Width, o.Height, o.Pitch); err != nil {
		return err
	}
	return nil
}
