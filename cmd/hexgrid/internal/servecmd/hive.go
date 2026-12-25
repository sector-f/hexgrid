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
	"github.com/sector-f/hexgrid/generators/hive"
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

// defaultHiveRequest returns the request that describes hive.DefaultOptions.
func defaultHiveRequest() hiveRequest { return newHiveRequest(hive.DefaultOptions()) }

// newHiveRequest returns the request that describes o.
func newHiveRequest(o hive.Options) hiveRequest {
	request := hiveRequest{Options: o, outlineWidths: outlineWidthsOf(o.Canvas), frameOptions: frameOptionsOf(o.FrameOptions), TileDamage: o.TileDamage}
	request.Seed, request.SeedSet = seedText(o.Seed)
	return request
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

	serveScene(w, r, "hive image", func(ctx context.Context) (hexgrid.Scene, error) {
		return hive.GenerateScene(ctx, options)
	})
}

// options converts the request into generator options. It enforces the server's
// resource limits and the checks that apply only to web requests, and it leaves
// the other checks to hive.Options.Validate.
func (r hiveRequest) options() (hive.Options, error) {
	if err := checkPalette(r.Palette); err != nil {
		return hive.Options{}, err
	}
	if err := checkBackground(r.Canvas); err != nil {
		return hive.Options{}, err
	}

	var seed *int64
	if r.SeedSet {
		if strings.TrimSpace(r.Seed) == "" {
			return hive.Options{}, fmt.Errorf("the seed is empty, so enter a whole number")
		}
		parsedSeed, err := strconv.ParseInt(strings.TrimSpace(r.Seed), 10, 64)
		if err != nil {
			return hive.Options{}, fmt.Errorf("the seed must be a whole number that fits in a signed 64-bit integer")
		}
		seed = &parsedSeed
	}

	options := r.Options
	options.Canvas = r.outlineWidths.apply(options.Canvas)
	options.FrameOptions = r.frameOptions.options()
	options.TileDamage = r.TileDamage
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
	return checkCanvasLimits(o.Canvas, o.Pitch)
}
