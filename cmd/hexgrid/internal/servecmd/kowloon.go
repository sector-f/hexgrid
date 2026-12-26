package servecmd

import (
	"context"
	_ "embed"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"unicode"

	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/generators/kowloon"
)

//go:embed web/kowloon.html
var kowloonHTML string

var kowloonTemplate = newPageTemplate("kowloon", kowloonHTML)

// kowloonColorPresets is the color preset menu of the kowloon page. Its presets fill in
// all five colors, so the page does not offer the shared presets, which have two.
var kowloonColorPresets = func() []colorPreset {
	o := kowloon.DefaultOptions()
	defaults := sharedColorPresetsFor(o.Canvas, o.Palette, o.BackgroundGrid)[0]
	defaults.Second, defaults.Third, defaults.Lamp = strings.ToLower(o.SecondColor), strings.ToLower(o.ThirdColor), strings.ToLower(o.LampColor)
	const night = "#07070f"
	return []colorPreset{
		defaults,
		{Name: "harbor", Label: "Harbor (blue, pink, and cyan)", Base: "#4f6fb0", Accent: "#ff2f92", Second: "#27e0f0", Third: "#ff4a3a", Lamp: "#ffb02e", Grid: "#1c2740", Background: night},
		{Name: "jade", Label: "Jade (violet, green, and pink)", Base: "#6a58b0", Accent: "#3df2b4", Second: "#ff5fd2", Third: "#5ab8ff", Lamp: "#ffd23f", Grid: "#262040", Background: night},
		{Name: "rust", Label: "Rust (brown, red, and teal)", Base: "#8a6450", Accent: "#ff4b2e", Second: "#28d8d0", Third: "#ff3f7a", Lamp: "#ffb347", Grid: "#33251e", Background: night},
		{Name: "lagoon", Label: "Lagoon (teal, red, and mint)", Base: "#2f8088", Accent: "#ff3b30", Second: "#35e8c8", Third: "#ff8a2a", Lamp: "#ffe08a", Grid: "#123034", Background: night},
		{Name: "crimson", Label: "Crimson (dark red and sky blue)", Base: "#8c3350", Accent: "#ff2b4e", Second: "#38dfff", Third: "#ff5a34", Lamp: "#ff9d5c", Grid: "#34131e", Background: night},
	}
}()

// kowloonRequest is the JSON request of the kowloon page. The page names each
// option after its field in kowloon.Options, and the request decodes it into
// the embedded Options. encoding/json matches the names without regard to
// case, so a request may also spell them in lower camel case. The fields
// below Options take the place of the Options fields with the same names.
type kowloonRequest struct {
	kowloon.Options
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
	// Words is the text of the words input. options splits it into Options.Words.
	Words string
	// Seed is the text of the seed input, and SeedSet reports whether the
	// fixed-seed checkbox is checked. options parses Seed into Options.Seed.
	Seed    string
	SeedSet bool
}

// defaultKowloonRequest returns the request that describes
// kowloon.DefaultOptions.
func defaultKowloonRequest() kowloonRequest { return newKowloonRequest(kowloon.DefaultOptions()) }

// newKowloonRequest returns the request that describes o.
func newKowloonRequest(o kowloon.Options) kowloonRequest {
	request := kowloonRequest{Options: o, outlineWidths: outlineWidthsOf(o.Canvas), frameOptions: frameOptionsOf(o.FrameOptions), TileDamage: o.TileDamage, viewOptions: defaultViewOptions(), Words: strings.Join(o.Words, ", ")}
	request.Seed, request.SeedSet = seedText(o.Seed)
	return request
}

// decodeKowloonRequest reads one JSON request object from body. The fields that
// the object omits keep the values that defaultKowloonRequest gives them.
func decodeKowloonRequest(body io.Reader) (kowloonRequest, error) {
	request := defaultKowloonRequest()
	if err := decodeJSON(body, &request); err != nil {
		return kowloonRequest{}, err
	}
	return request, nil
}

func handleKowloonPage(w http.ResponseWriter, r *http.Request) {
	servePage(w, kowloonTemplate, kowloonColorPresets, defaultKowloonRequest())
}

func handleKowloonGenerate(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxRequestBody)
	request, err := decodeKowloonRequest(r.Body)
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid request: "+err.Error())
		return
	}

	options, err := request.options()
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, err.Error())
		return
	}

	serveView(w, r, "kowloon image", request, request.viewOptions, func(ctx context.Context) (hexgrid.Scene, error) {
		return kowloon.GenerateScene(ctx, options)
	})
}

// options converts the request into generator options. It enforces the server's
// resource limits and the checks that apply only to web requests, and it leaves
// the other checks to kowloon.Options.Validate.
func (r kowloonRequest) options() (kowloon.Options, error) {
	options := r.Options
	options.Canvas = r.outlineWidths.apply(options.Canvas)
	options.FrameOptions = r.frameOptions.options()
	options.TileDamage = r.TileDamage
	options.Words = strings.FieldsFunc(r.Words, func(char rune) bool { return char == ',' || unicode.IsSpace(char) })
	if len(options.Words) == 0 {
		options.Words = nil
	}
	if err := checkPalette(options.Palette); err != nil {
		return kowloon.Options{}, err
	}
	for _, color := range []string{options.SecondColor, options.ThirdColor, options.LampColor} {
		if !paintPattern.MatchString(color) {
			return kowloon.Options{}, fmt.Errorf("the colors of the signs and lamps must be hex colors or CSS color names")
		}
	}
	grid, err := trimGridColor(options.BackgroundGrid)
	if err != nil {
		return kowloon.Options{}, err
	}
	options.BackgroundGrid = grid
	if err := checkBackground(options.Canvas); err != nil {
		return kowloon.Options{}, err
	}

	var seed *int64
	if r.SeedSet {
		if strings.TrimSpace(r.Seed) == "" {
			return kowloon.Options{}, fmt.Errorf("the seed is empty, so enter a whole number")
		}
		parsedSeed, err := strconv.ParseInt(strings.TrimSpace(r.Seed), 10, 64)
		if err != nil {
			return kowloon.Options{}, fmt.Errorf("the seed must be a whole number that fits in a signed 64-bit integer")
		}
		seed = &parsedSeed
	}

	options.Seed = seed
	// The limits come before Validate, because the cost of validation and of
	// generation grows with the number of lattice cells.
	if err := checkKowloonLimits(options); err != nil {
		return kowloon.Options{}, err
	}
	if err := options.Validate(); err != nil {
		return kowloon.Options{}, err
	}
	return options, nil
}

// checkKowloonLimits enforces the server's resource limits on kowloon options.
// The kowloon page applies it to the options that it builds from a request, and
// the editor applies it to the options of an imported SVG. Callers
// apply it before Options.Validate, because the cost of validation and of
// generation grows with the number of lattice cells.
func checkKowloonLimits(o kowloon.Options) error { return checkCanvasLimits(o.Canvas, o.Pitch) }
