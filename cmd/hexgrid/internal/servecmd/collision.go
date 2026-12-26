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
	"github.com/sector-f/hexgrid/generators/collision"
)

//go:embed web/collision.html
var collisionHTML string

var collisionTemplate = newPageTemplate("collision", collisionHTML)

// collisionColorPresets is the color preset menu of the collision page.
var collisionColorPresets = func() []colorPreset {
	o := collision.DefaultOptions()
	return labColorPresets(o.Canvas, o.Palette, o.SecondColor, o.BackgroundGrid)
}()

// collisionRequest is the JSON request of the collision page. The page names each
// option after its field in collision.Options, and the request decodes it into
// the embedded Options. encoding/json matches the names without regard to
// case, so a request may also spell them in lower camel case. The fields
// below Options take the place of the Options fields with the same names.
type collisionRequest struct {
	collision.Options
	// outlineWidths holds the outline widths, which the JSON form of Options
	// leaves out when they are zero. options copies them into Options.
	outlineWidths
	// TileDamage takes the place of the field of Options, which JSON leaves out
	// when it is zero. options copies it into Options.
	TileDamage float64
	// frameOptions holds the frame and the wear, which JSON also leaves out when
	// they are zero. options copies them into Options.
	frameOptions
	// viewOptions adds the light view and the screen view to the page.
	viewOptions
	// Seed is the text of the seed input, and SeedSet reports whether the
	// fixed-seed checkbox is checked. options parses Seed into Options.Seed.
	Seed    string
	SeedSet bool
}

// defaultCollisionRequest returns the request that describes
// collision.DefaultOptions.
func defaultCollisionRequest() collisionRequest {
	return newCollisionRequest(collision.DefaultOptions())
}

// newCollisionRequest returns the request that describes o.
func newCollisionRequest(o collision.Options) collisionRequest {
	request := collisionRequest{Options: o, outlineWidths: outlineWidthsOf(o.Canvas), frameOptions: frameOptionsOf(o.FrameOptions), TileDamage: o.TileDamage, viewOptions: defaultViewOptions()}
	request.Seed, request.SeedSet = seedText(o.Seed)
	return request
}

// decodeCollisionRequest reads one JSON request object from body. The fields that
// the object omits keep the values that defaultCollisionRequest gives them.
func decodeCollisionRequest(body io.Reader) (collisionRequest, error) {
	request := defaultCollisionRequest()
	if err := decodeJSON(body, &request); err != nil {
		return collisionRequest{}, err
	}
	return request, nil
}

func handleCollisionPage(w http.ResponseWriter, r *http.Request) {
	servePage(w, collisionTemplate, collisionColorPresets, defaultCollisionRequest())
}

func handleCollisionGenerate(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxRequestBody)
	request, err := decodeCollisionRequest(r.Body)
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid request: "+err.Error())
		return
	}

	options, err := request.options()
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, err.Error())
		return
	}

	serveView(w, r, "collision image", request, request.viewOptions, func(ctx context.Context) (hexgrid.Scene, error) {
		return collision.GenerateScene(ctx, options)
	})
}

// options converts the request into generator options. It enforces the server's
// resource limits and the checks that apply only to web requests, and it leaves
// the other checks to collision.Options.Validate.
func (r collisionRequest) options() (collision.Options, error) {
	options := r.Options
	options.Canvas = r.outlineWidths.apply(options.Canvas)
	options.FrameOptions = r.frameOptions.options()
	options.TileDamage = r.TileDamage
	if err := checkPalette(options.Palette); err != nil {
		return collision.Options{}, err
	}
	if !paintPattern.MatchString(options.SecondColor) {
		return collision.Options{}, fmt.Errorf("the second color must be a hex color or a CSS color name")
	}
	grid, err := trimGridColor(options.BackgroundGrid)
	if err != nil {
		return collision.Options{}, err
	}
	options.BackgroundGrid = grid
	if err := checkBackground(options.Canvas); err != nil {
		return collision.Options{}, err
	}

	var seed *int64
	if r.SeedSet {
		if strings.TrimSpace(r.Seed) == "" {
			return collision.Options{}, fmt.Errorf("the seed is empty, so enter a whole number")
		}
		parsedSeed, err := strconv.ParseInt(strings.TrimSpace(r.Seed), 10, 64)
		if err != nil {
			return collision.Options{}, fmt.Errorf("the seed must be a whole number that fits in a signed 64-bit integer")
		}
		seed = &parsedSeed
	}

	options.Seed = seed
	// The limits come before Validate, because the cost of validation and of
	// generation grows with the number of lattice cells.
	if err := checkCollisionLimits(options); err != nil {
		return collision.Options{}, err
	}
	if err := options.Validate(); err != nil {
		return collision.Options{}, err
	}
	return options, nil
}

// checkCollisionLimits enforces the server's resource limits on collision options.
// The collision page applies it to the options that it builds from a request, and
// the editor applies it to the options of an imported SVG. Callers
// apply it before Options.Validate, because the cost of validation and of
// generation grows with the number of lattice cells.
func checkCollisionLimits(o collision.Options) error {
	return checkCanvasLimits(o.Canvas, o.Pitch)
}
