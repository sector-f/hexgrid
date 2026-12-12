package servecmd

import (
	"context"
	_ "embed"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"

	"github.com/sector-f/hexgrid/generators/district"
	"github.com/sector-f/hexgrid/internal/weblimit"
)

//go:embed web/district.html
var districtHTML string

var districtTemplate = newPageTemplate("district", districtHTML)

// districtColorPresets is the color preset menu of the district page.
var districtColorPresets = func() []colorPreset {
	o := district.DefaultOptions()
	return pageColorPresets(colorPreset{Base: o.BaseColor, Accent: o.AccentColor, Grid: o.GridColor, Background: o.Background})
}()

// maxWebDistrictCount is the largest district count that a web request may ask
// for. The cost of generation grows with the product of the district count and
// the number of lattice cells.
const maxWebDistrictCount = 200

// districtRequest is the JSON request of the district page. The page names each
// option after its field in district.Options, and the request decodes it into
// the embedded Options. encoding/json matches the names without regard to
// case, so a request may also spell them in lower camel case. The fields
// below Options take the place of the Options fields with the same names.
type districtRequest struct {
	district.Options
	// Seed is the text of the seed input, and SeedSet reports whether the
	// fixed-seed checkbox is checked. options parses Seed into Options.Seed.
	Seed    string
	SeedSet bool
}

// defaultDistrictRequest returns the request that describes
// district.DefaultOptions.
func defaultDistrictRequest() districtRequest {
	return districtRequest{Options: district.DefaultOptions()}
}

// decodeDistrictRequest reads one JSON request object from body. The fields that
// the object omits keep the values that defaultDistrictRequest gives them.
func decodeDistrictRequest(body io.Reader) (districtRequest, error) {
	request := defaultDistrictRequest()
	if err := decodeJSON(body, &request); err != nil {
		return districtRequest{}, err
	}
	return request, nil
}

func handleDistrictPage(w http.ResponseWriter, r *http.Request) {
	servePage(w, districtTemplate, districtColorPresets, defaultDistrictRequest())
}

func handleDistrictGenerate(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxRequestBody)
	request, err := decodeDistrictRequest(r.Body)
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
		return district.GenerateContext(ctx, options)
	})
}

// options converts the request into generator options. It enforces the server's
// resource limits and the checks that apply only to web requests, and it leaves
// the other checks to district.Options.Validate.
func (r districtRequest) options() (district.Options, error) {
	gridColor := strings.TrimSpace(r.GridColor)
	if !paintPattern.MatchString(r.BaseColor) || !paintPattern.MatchString(r.AccentColor) {
		return district.Options{}, fmt.Errorf("base and accent colors must be hex colors or CSS color names")
	}
	if gridColor != "" && !paintPattern.MatchString(gridColor) {
		return district.Options{}, fmt.Errorf("grid color must be a hex color or a CSS color name")
	}
	if r.Background != "none" && r.Background != "transparent" && !paintPattern.MatchString(r.Background) {
		return district.Options{}, fmt.Errorf("background must be none, transparent, a hex color, or a CSS color name")
	}

	var seed *int64
	if r.SeedSet {
		if strings.TrimSpace(r.Seed) == "" {
			return district.Options{}, fmt.Errorf("enter an integer seed or turn off the fixed-seed option")
		}
		parsedSeed, err := strconv.ParseInt(strings.TrimSpace(r.Seed), 10, 64)
		if err != nil {
			return district.Options{}, fmt.Errorf("seed must be a signed 64-bit integer")
		}
		seed = &parsedSeed
	}

	options := r.Options
	options.GridColor = gridColor
	options.Seed = seed
	// The limits come before Validate, because the cost of validation and of
	// generation grows with the number of lattice cells.
	if err := checkDistrictLimits(options); err != nil {
		return district.Options{}, err
	}
	if err := options.Validate(); err != nil {
		return district.Options{}, err
	}
	return options, nil
}

// checkDistrictLimits enforces the server's resource limits on district options.
// The district page applies it to the options that it builds from a request, and
// the editor applies it to the options of an imported SVG. Callers
// apply it before Options.Validate, because the cost of validation and of
// generation grows with the number of lattice cells.
func checkDistrictLimits(o district.Options) error {
	if o.Width > 100 || o.Height > 100 {
		return fmt.Errorf("canvas width and height cannot exceed 100 inches")
	}
	if err := weblimit.CheckLatticeCells(o.Width, o.Height, o.Pitch); err != nil {
		return err
	}
	if o.DistrictCount > maxWebDistrictCount {
		return fmt.Errorf("district count cannot exceed %d", maxWebDistrictCount)
	}
	return nil
}
