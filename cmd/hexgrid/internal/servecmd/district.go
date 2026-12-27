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
	"github.com/sector-f/hexgrid/generators/district"
)

//go:embed web/district.html
var districtHTML string

var districtTemplate = newPageTemplate("district", districtHTML)

// districtColorPresets is the color preset menu of the district page.
var districtColorPresets = func() []colorPreset {
	o := district.DefaultOptions()
	return sharedColorPresetsFor(o.Canvas, o.Palette, o.BackgroundGrid)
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
	// outlineWidths holds the outline widths, which the JSON form of Options
	// leaves out when they are zero. options copies them into Options.
	outlineWidths
	// viewOptions adds the light view and the screen view to the page.
	viewOptions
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

// defaultDistrictRequest returns the request that describes
// district.DefaultOptions.
func defaultDistrictRequest() districtRequest { return newDistrictRequest(district.DefaultOptions()) }

// newDistrictRequest returns the request that describes o.
func newDistrictRequest(o district.Options) districtRequest {
	request := districtRequest{Options: o, outlineWidths: outlineWidthsOf(o.Canvas), frameOptions: frameOptionsOf(o.FrameOptions), TileDamage: o.TileDamage, viewOptions: defaultViewOptions()}
	request.Seed, request.SeedSet = seedText(o.Seed)
	return request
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

	serveView(w, r, "district image", request, request.viewOptions, func(ctx context.Context) (hexgrid.Scene, error) {
		return district.GenerateScene(ctx, options)
	})
}

// options converts the request into generator options. It enforces the server's
// resource limits and the checks that apply only to web requests, and it leaves
// the other checks to district.Options.Validate.
func (r districtRequest) options() (district.Options, error) {
	options := r.Options
	options.Canvas = r.outlineWidths.apply(options.Canvas)
	options.FrameOptions = r.frameOptions.options()
	options.TileDamage = r.TileDamage
	if err := checkPalette(options.Palette); err != nil {
		return district.Options{}, err
	}
	grid, err := trimGridColor(options.BackgroundGrid)
	if err != nil {
		return district.Options{}, err
	}
	options.BackgroundGrid = grid
	if err := checkBackground(options.Canvas); err != nil {
		return district.Options{}, err
	}

	var seed *int64
	if r.SeedSet {
		if strings.TrimSpace(r.Seed) == "" {
			return district.Options{}, fmt.Errorf("the seed is empty, so enter a whole number")
		}
		parsedSeed, err := strconv.ParseInt(strings.TrimSpace(r.Seed), 10, 64)
		if err != nil {
			return district.Options{}, fmt.Errorf("the seed must be a whole number that fits in a signed 64-bit integer")
		}
		seed = &parsedSeed
	}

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
	if err := checkCanvasLimits(o.Canvas, o.Pitch); err != nil {
		return err
	}
	if o.DistrictCount > maxWebDistrictCount {
		return fmt.Errorf("district count cannot exceed %d", maxWebDistrictCount)
	}
	return nil
}
