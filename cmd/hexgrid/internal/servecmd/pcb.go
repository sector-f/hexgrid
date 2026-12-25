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
	"github.com/sector-f/hexgrid/generators/pcb"
)

//go:embed web/pcb.html
var pcbHTML string

var pcbTemplate = newPageTemplate("pcb", pcbHTML)

// pcbColorPresets is the color preset menu of the PCB page.
var pcbColorPresets = func() []colorPreset {
	o := pcb.DefaultOptions()
	return sharedColorPresetsFor(o.Canvas, o.Palette, o.BackgroundGrid)
}()

// pcbRequest is the JSON request of the pcb page. The page names each
// option after its field in pcb.Options, and the request decodes it into
// the embedded Options. encoding/json matches the names without regard to
// case, so a request may also spell them in lower camel case. The fields
// below Options take the place of the Options fields with the same names.
type pcbRequest struct {
	pcb.Options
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
	// they are zero, so that the generation metadata of a board without
	// branches stays the same. The page fills its inputs from the JSON form of
	// the defaults, so the request repeats the fields without that tag.
	// options copies them into Options.
	ComponentBranchCount int
	PadBranchCount       int
}

// defaultPCBRequest returns the request that describes
// pcb.DefaultOptions.
func defaultPCBRequest() pcbRequest { return newPCBRequest(pcb.DefaultOptions()) }

// newPCBRequest returns the request that describes o.
func newPCBRequest(o pcb.Options) pcbRequest {
	request := pcbRequest{Options: o, outlineWidths: outlineWidthsOf(o.Canvas), frameOptions: frameOptionsOf(o.FrameOptions), TileDamage: o.TileDamage, ComponentBranchCount: o.ComponentBranchCount, PadBranchCount: o.PadBranchCount}
	request.Seed, request.SeedSet = seedText(o.Seed)
	return request
}

// decodePCBRequest reads one JSON request object from body. The fields that the
// object omits keep the values that defaultPCBRequest gives them.
func decodePCBRequest(body io.Reader) (pcbRequest, error) {
	request := defaultPCBRequest()
	if err := decodeJSON(body, &request); err != nil {
		return pcbRequest{}, err
	}
	return request, nil
}

func handlePCBPage(w http.ResponseWriter, r *http.Request) {
	servePage(w, pcbTemplate, pcbColorPresets, defaultPCBRequest())
}

func handlePCBGenerate(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxRequestBody)
	request, err := decodePCBRequest(r.Body)
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid request: "+err.Error())
		return
	}

	options, err := request.options()
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, err.Error())
		return
	}

	serveScene(w, r, "pcb image", func(ctx context.Context) (hexgrid.Scene, error) {
		scene, _, _, err := pcb.GenerateScene(ctx, options)
		return scene, err
	})
}

// options converts the request into generator options. It enforces the server's
// resource limits and the checks that apply only to web requests, and it leaves
// the other checks to pcb.Options.Validate.
func (r pcbRequest) options() (pcb.Options, error) {
	options := r.Options
	options.Canvas = r.outlineWidths.apply(options.Canvas)
	options.FrameOptions = r.frameOptions.options()
	options.TileDamage = r.TileDamage
	if err := checkPalette(options.Palette); err != nil {
		return pcb.Options{}, err
	}
	grid, err := trimGridColor(options.BackgroundGrid)
	if err != nil {
		return pcb.Options{}, err
	}
	options.BackgroundGrid = grid
	if err := checkBackground(options.Canvas); err != nil {
		return pcb.Options{}, err
	}

	var seed *int64
	if r.SeedSet {
		if strings.TrimSpace(r.Seed) == "" {
			return pcb.Options{}, fmt.Errorf("the seed is empty, so enter a whole number")
		}
		parsedSeed, err := strconv.ParseInt(strings.TrimSpace(r.Seed), 10, 64)
		if err != nil {
			return pcb.Options{}, fmt.Errorf("the seed must be a whole number that fits in a signed 64-bit integer")
		}
		seed = &parsedSeed
	}

	options.Seed = seed
	options.ComponentBranchCount = r.ComponentBranchCount
	options.PadBranchCount = r.PadBranchCount
	// The limits come before Validate, because the cost of validation and of
	// generation grows with the number of lattice cells.
	if err := checkPCBLimits(options); err != nil {
		return pcb.Options{}, err
	}
	if err := options.Validate(); err != nil {
		return pcb.Options{}, err
	}
	return options, nil
}

// checkPCBLimits enforces the server's resource limits on pcb options.
// The pcb page applies it to the options that it builds from a request, and
// the editor applies it to the options of an imported SVG. Callers
// apply it before Options.Validate, because the cost of validation and of
// generation grows with the number of lattice cells.
func checkPCBLimits(o pcb.Options) error {
	if err := checkCanvasLimits(o.Canvas, o.Pitch); err != nil {
		return err
	}
	if o.ComponentCount > 500 {
		return fmt.Errorf("component count cannot exceed 500")
	}
	if o.ClusterCount > 50 {
		return fmt.Errorf("cluster count cannot exceed 50")
	}
	if o.Connections > 1000 {
		return fmt.Errorf("extra connection count cannot exceed 1000")
	}
	if o.RouteAttempts > 1000 {
		return fmt.Errorf("route attempts cannot exceed 1000")
	}
	if o.TopPowerSourceCount > 100 || o.BottomPowerSourceCount > 100 {
		return fmt.Errorf("top and bottom contact counts cannot exceed 100")
	}
	return nil
}
