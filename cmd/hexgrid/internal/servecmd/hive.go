package servecmd

import (
	"context"
	_ "embed"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"

	"github.com/sector-f/hexgrid/generators/hive"
	"github.com/sector-f/hexgrid/internal/weblimit"
)

//go:embed web/hive.html
var hiveHTML string

var hiveTemplate = newPageTemplate("hive", hiveHTML)

// hiveColorPresets is the color preset menu of the hive page. The hive has no
// background grid, so the page uses only the base and accent colors of each
// preset.
var hiveColorPresets = func() []colorPreset {
	o := hive.DefaultOptions()
	return pageColorPresets(colorPreset{Base: o.BaseColor, Accent: o.AccentColor, Background: o.Background})
}()

// hiveRequest is the JSON request of the hive page. The page names each
// option after its field in hive.Options, and the request decodes it into the
// embedded Options. encoding/json matches the names without regard to case,
// so a request may also spell them in lower camel case. The fields below
// Options take the place of the Options fields with the same names.
type hiveRequest struct {
	hive.Options
	// Seed is the text of the seed input, and SeedSet reports whether the
	// fixed-seed checkbox is checked. options parses Seed into Options.Seed.
	Seed    string
	SeedSet bool
}

// defaultHiveRequest returns the request that describes hive.DefaultOptions.
func defaultHiveRequest() hiveRequest {
	return hiveRequest{Options: hive.DefaultOptions()}
}

// decodeHiveRequest reads one JSON request object from body. The fields that
// the object omits keep the values that defaultHiveRequest gives them.
func decodeHiveRequest(body io.Reader) (hiveRequest, error) {
	request := defaultHiveRequest()
	if err := decodeJSON(body, &request); err != nil {
		return hiveRequest{}, err
	}
	return request, nil
}

func handleHivePage(w http.ResponseWriter, r *http.Request) {
	servePage(w, hiveTemplate, hiveColorPresets, defaultHiveRequest())
}

func handleHiveGenerate(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxRequestBody)
	request, err := decodeHiveRequest(r.Body)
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
		return hive.GenerateContext(ctx, options)
	})
}

// options converts the request into generator options. It enforces the server's
// resource limits and the checks that apply only to web requests, and it leaves
// the other checks to hive.Options.Validate.
func (r hiveRequest) options() (hive.Options, error) {
	if !paintPattern.MatchString(r.BaseColor) || !paintPattern.MatchString(r.AccentColor) {
		return hive.Options{}, fmt.Errorf("base and accent colors must be hex colors or CSS color names")
	}
	if r.Background != "none" && r.Background != "transparent" && !paintPattern.MatchString(r.Background) {
		return hive.Options{}, fmt.Errorf("background must be none, transparent, a hex color, or a CSS color name")
	}

	var seed *int64
	if r.SeedSet {
		if strings.TrimSpace(r.Seed) == "" {
			return hive.Options{}, fmt.Errorf("enter an integer seed or turn off the fixed-seed option")
		}
		parsedSeed, err := strconv.ParseInt(strings.TrimSpace(r.Seed), 10, 64)
		if err != nil {
			return hive.Options{}, fmt.Errorf("seed must be a signed 64-bit integer")
		}
		seed = &parsedSeed
	}

	options := r.Options
	options.Seed = seed
	// The limits come before Validate, because the cost of validation and of
	// generation grows with the number of lattice cells.
	if err := checkHiveLimits(options); err != nil {
		return hive.Options{}, err
	}
	if err := options.Validate(); err != nil {
		return hive.Options{}, err
	}
	return options, nil
}

// checkHiveLimits enforces the server's resource limits on hive options. The
// hive page applies it to the options that it builds from a request, and the
// editor applies it to the options of an imported SVG. Callers apply it before
// Options.Validate, because the cost of validation and of generation grows
// with the number of lattice cells.
func checkHiveLimits(o hive.Options) error {
	if o.Width > 100 || o.Height > 100 {
		return fmt.Errorf("canvas width and height cannot exceed 100 inches")
	}
	if err := weblimit.CheckLatticeCells(o.Width, o.Height, o.Pitch); err != nil {
		return err
	}
	return nil
}
