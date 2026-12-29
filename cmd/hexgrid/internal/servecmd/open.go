package servecmd

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"

	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/generators/breakout"
	"github.com/sector-f/hexgrid/generators/circuit"
	"github.com/sector-f/hexgrid/generators/city"
	"github.com/sector-f/hexgrid/generators/collision"
	"github.com/sector-f/hexgrid/generators/console"
	"github.com/sector-f/hexgrid/generators/containment"
	"github.com/sector-f/hexgrid/generators/contour"
	"github.com/sector-f/hexgrid/generators/core"
	"github.com/sector-f/hexgrid/generators/dendrite"
	"github.com/sector-f/hexgrid/generators/district"
	"github.com/sector-f/hexgrid/generators/drainage"
	"github.com/sector-f/hexgrid/generators/fault"
	"github.com/sector-f/hexgrid/generators/hardware"
	"github.com/sector-f/hexgrid/generators/hive"
	"github.com/sector-f/hexgrid/generators/kowloon"
	"github.com/sector-f/hexgrid/generators/landscape"
	"github.com/sector-f/hexgrid/generators/motherboard"
	"github.com/sector-f/hexgrid/generators/pcb"
	"github.com/sector-f/hexgrid/generators/pulse"
	"github.com/sector-f/hexgrid/generators/rupture"
	"github.com/sector-f/hexgrid/generators/serpent"
	"github.com/sector-f/hexgrid/generators/sigil"
	"github.com/sector-f/hexgrid/generators/stack"
	"github.com/sector-f/hexgrid/generators/truchet"
	"github.com/sector-f/hexgrid/generators/vault"
	"github.com/sector-f/hexgrid/generators/virus"
	"github.com/sector-f/hexgrid/generators/void"
)

// This file opens an SVG on the page of the generator that made it. The page sends
// the metadata of the SVG, and the server returns the settings that the page shows.

// settingsReader returns the request that regenerates an SVG from its metadata, and
// warnings about ways in which the result can differ from the SVG.
type settingsReader func(m hexgrid.GenerationMetadata) (any, []string, error)

// settingsReaders maps the name of each generator to its reader.
var settingsReaders = map[string]settingsReader{
	"breakout":    settingsReaderFor("breakout", breakout.OptionsFromMetadata, breakout.ErrAlgorithmVersionMismatch, newBreakoutRequest),
	"circuit":     settingsReaderFor("circuit", circuit.OptionsFromMetadata, circuit.ErrAlgorithmVersionMismatch, newCircuitRequest),
	"city":        settingsReaderFor("city", city.OptionsFromMetadata, city.ErrAlgorithmVersionMismatch, newCityRequest),
	"console":     settingsReaderFor("console", console.OptionsFromMetadata, console.ErrAlgorithmVersionMismatch, newConsoleRequest),
	"contour":     settingsReaderFor("contour", contour.OptionsFromMetadata, contour.ErrAlgorithmVersionMismatch, newContourRequest),
	"core":        settingsReaderFor("core", core.OptionsFromMetadata, core.ErrAlgorithmVersionMismatch, newCoreRequest),
	"dendrite":    settingsReaderFor("dendrite", dendrite.OptionsFromMetadata, dendrite.ErrAlgorithmVersionMismatch, newDendriteRequest),
	"district":    settingsReaderFor("district", district.OptionsFromMetadata, district.ErrAlgorithmVersionMismatch, newDistrictRequest),
	"drainage":    settingsReaderFor("drainage", drainage.OptionsFromMetadata, drainage.ErrAlgorithmVersionMismatch, newDrainageRequest),
	"fault":       settingsReaderFor("fault", fault.OptionsFromMetadata, fault.ErrAlgorithmVersionMismatch, newFaultRequest),
	"hive":        settingsReaderFor("hive", hive.OptionsFromMetadata, hive.ErrAlgorithmVersionMismatch, newHiveRequest),
	"kowloon":     settingsReaderFor("kowloon", kowloon.OptionsFromMetadata, kowloon.ErrAlgorithmVersionMismatch, newKowloonRequest),
	"landscape":   settingsReaderFor("landscape", landscape.OptionsFromMetadata, landscape.ErrAlgorithmVersionMismatch, newLandscapeRequest),
	"motherboard": settingsReaderFor("motherboard", motherboard.OptionsFromMetadata, motherboard.ErrAlgorithmVersionMismatch, newMotherboardRequest),
	"pcb":         settingsReaderFor("pcb", pcb.OptionsFromMetadata, pcb.ErrAlgorithmVersionMismatch, newPCBRequest),
	"rupture":     settingsReaderFor("rupture", rupture.OptionsFromMetadata, rupture.ErrAlgorithmVersionMismatch, newRuptureRequest),
	"hardware":    settingsReaderFor("hardware", hardware.OptionsFromMetadata, hardware.ErrAlgorithmVersionMismatch, newHardwareRequest),
	"void":        settingsReaderFor("void", void.OptionsFromMetadata, void.ErrAlgorithmVersionMismatch, newVoidRequest),
	"containment": settingsReaderFor("containment", containment.OptionsFromMetadata, containment.ErrAlgorithmVersionMismatch, newContainmentRequest),
	"collision":   settingsReaderFor("collision", collision.OptionsFromMetadata, collision.ErrAlgorithmVersionMismatch, newCollisionRequest),
	"pulse":       settingsReaderFor("pulse", pulse.OptionsFromMetadata, pulse.ErrAlgorithmVersionMismatch, newPulseRequest),
	"serpent":     settingsReaderFor("serpent", serpent.OptionsFromMetadata, serpent.ErrAlgorithmVersionMismatch, newSerpentRequest),
	"sigil":       settingsReaderFor("sigil", sigil.OptionsFromMetadata, sigil.ErrAlgorithmVersionMismatch, newSigilRequest),
	"stack":       settingsReaderFor("stack", stack.OptionsFromMetadata, stack.ErrAlgorithmVersionMismatch, newStackRequest),
	"truchet":     settingsReaderFor("truchet", truchet.OptionsFromMetadata, truchet.ErrAlgorithmVersionMismatch, newTruchetRequest),
	"vault":       settingsReaderFor("vault", vault.OptionsFromMetadata, vault.ErrAlgorithmVersionMismatch, newVaultRequest),
	"virus":       settingsReaderFor("virus", virus.OptionsFromMetadata, virus.ErrAlgorithmVersionMismatch, newVirusRequest),
}

// settingsReaderFor returns the reader of one generator. newRequest converts options
// into a request of the generator's page. The reader checks the request as the page's
// API does, so that the page can use every request that the reader returns.
func settingsReaderFor[O any, R interface{ options() (O, error) }](
	name string,
	fromMetadata func(hexgrid.GenerationMetadata) (O, error),
	mismatch error,
	newRequest func(O) R,
) settingsReader {
	return func(m hexgrid.GenerationMetadata) (any, []string, error) {
		options, warnings, err := readOptions(name, m, fromMetadata, mismatch)
		if err != nil {
			return nil, nil, err
		}
		request := newRequest(options)
		if _, err := request.options(); err != nil {
			return nil, nil, fmt.Errorf("this page cannot use the settings of the SVG: %w", err)
		}
		if view, ok := any(&request).(interface{ restoreScreen(json.RawMessage) error }); ok && m.Screen != nil {
			if err := view.restoreScreen(m.Screen); err != nil {
				return nil, nil, fmt.Errorf("this page cannot use the screen settings of the SVG: %w", err)
			}
		}
		return request, warnings, nil
	}
}

// readOptions reads the options from the metadata of an SVG with fromMetadata. If the
// SVG comes from a different version of the generator, which fromMetadata reports
// with an error that wraps mismatch, readOptions returns a warning instead.
func readOptions[O any](name string, m hexgrid.GenerationMetadata, fromMetadata func(hexgrid.GenerationMetadata) (O, error), mismatch error) (O, []string, error) {
	options, err := fromMetadata(m)
	if errors.Is(err, mismatch) {
		return options, []string{fmt.Sprintf("This SVG comes from a different version of the %s generator, so the drawing can differ from the image in the file.", name)}, nil
	}
	return options, nil, err
}

// openResponse is the response of the open API: the request that regenerates the
// SVG, and warnings about ways in which the result can differ from it.
type openResponse struct {
	Settings any `json:"settings"`
	// HasScreen reports whether the SVG records the settings of the screen view. If
	// it does not, Settings has the default ones.
	HasScreen bool     `json:"hasScreen"`
	Warnings  []string `json:"warnings,omitempty"`
}

// handleOpen returns the settings of an SVG for the page of the generator in the
// path. The request body is the metadata that the page reads from the SVG.
func handleOpen(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("generator")
	read, ok := settingsReaders[name]
	if !ok {
		writeJSONError(w, http.StatusNotFound, fmt.Sprintf("there is no %q generator", name))
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, maxRequestBody)
	var metadata hexgrid.GenerationMetadata
	if err := decodeJSON(r.Body, &metadata); err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid request: "+err.Error())
		return
	}
	if metadata.Generator != name {
		writeJSONError(w, http.StatusBadRequest, wrongPageMessage(metadata.Generator))
		return
	}
	settings, warnings, err := read(metadata)
	if err != nil {
		writeJSONError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	_ = json.NewEncoder(w).Encode(openResponse{Settings: settings, HasScreen: metadata.Screen != nil, Warnings: warnings})
}

// wrongPageMessage tells the user which page opens the SVGs of a generator.
func wrongPageMessage(generator string) string {
	if generator == editorPage.Name {
		return "This SVG comes from the editor. Open it there instead."
	}
	for _, category := range generatorCategories {
		for _, page := range category.Generators {
			if page.Name == generator {
				place := fmt.Sprintf("on the %s page", page.Title)
				if sceneImporters[generator] != nil {
					place += " or in the editor"
				}
				return fmt.Sprintf("This SVG comes from the %s generator. Open it %s instead.", page.Title, place)
			}
		}
	}
	return fmt.Sprintf("This version of hexgrid has no %q generator.", generator)
}

// seedText returns the text of the seed input for a seed, and whether the seed is
// fixed.
func seedText(seed *int64) (string, bool) {
	if seed == nil {
		return "", false
	}
	return strconv.FormatInt(*seed, 10), true
}
