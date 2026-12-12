package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/generators/circuit"
	"github.com/sector-f/hexgrid/generators/dendrite"
	"github.com/sector-f/hexgrid/generators/district"
	"github.com/sector-f/hexgrid/generators/drainage"
	"github.com/sector-f/hexgrid/generators/pcb"
	"github.com/sector-f/hexgrid/generators/sigil"
	"github.com/sector-f/hexgrid/generators/truchet"
	"github.com/sector-f/hexgrid/generators/vault"
)

// importedAnchorLayerName is the name of the hidden layer that holds the
// imported components that no layer draws but that traces start or end at.
const importedAnchorLayerName = "Hidden anchors"

// sceneImporter regenerates the scene of an SVG that a generator made, from the
// generation metadata that the SVG holds. It returns warnings about ways in
// which the scene can differ from the SVG.
type sceneImporter func(ctx context.Context, m hexgrid.GenerationMetadata) (hexgrid.Scene, []string, error)

// sceneImporters maps the name of each generator to its importer.
var sceneImporters = map[string]sceneImporter{
	"circuit": importerFor("circuit", circuit.OptionsFromMetadata, circuit.ErrAlgorithmVersionMismatch, checkCircuitLimits,
		func(ctx context.Context, o circuit.Options) (hexgrid.Scene, error) {
			scene, _, _, err := circuit.GenerateScene(ctx, o)
			return scene, err
		}),
	"pcb": importerFor("pcb", pcb.OptionsFromMetadata, pcb.ErrAlgorithmVersionMismatch, checkPCBLimits,
		func(ctx context.Context, o pcb.Options) (hexgrid.Scene, error) {
			scene, _, _, err := pcb.GenerateScene(ctx, o)
			return scene, err
		}),
	"district": importerFor("district", district.OptionsFromMetadata, district.ErrAlgorithmVersionMismatch, checkDistrictLimits, district.GenerateScene),
	"truchet":  importerFor("truchet", truchet.OptionsFromMetadata, truchet.ErrAlgorithmVersionMismatch, checkTruchetLimits, truchet.GenerateScene),
	"drainage": importerFor("drainage", drainage.OptionsFromMetadata, drainage.ErrAlgorithmVersionMismatch, checkDrainageLimits, drainage.GenerateScene),
	"dendrite": importerFor("dendrite", dendrite.OptionsFromMetadata, dendrite.ErrAlgorithmVersionMismatch, checkDendriteLimits, dendrite.GenerateScene),
	"vault":    importerFor("vault", vault.OptionsFromMetadata, vault.ErrAlgorithmVersionMismatch, checkVaultLimits, vault.GenerateScene),
	"sigil":    importerFor("sigil", sigil.OptionsFromMetadata, sigil.ErrAlgorithmVersionMismatch, checkSigilLimits, sigil.GenerateScene),
}

// importerFor returns the importer of one generator. The importer reads the
// options and the seed from the metadata with fromMetadata, applies the same
// resource limits as the generator's page with checkLimits, and regenerates
// the scene with generate. If the metadata comes from a different version of
// the generator, which fromMetadata reports with an error that wraps mismatch,
// the importer still regenerates the scene, and it adds a warning.
func importerFor[O any](
	name string,
	fromMetadata func(hexgrid.GenerationMetadata) (O, error),
	mismatch error,
	checkLimits func(O) error,
	generate func(context.Context, O) (hexgrid.Scene, error),
) sceneImporter {
	return func(ctx context.Context, m hexgrid.GenerationMetadata) (hexgrid.Scene, []string, error) {
		var warnings []string
		options, err := fromMetadata(m)
		if errors.Is(err, mismatch) {
			warnings = append(warnings, fmt.Sprintf("A different version of the %s generator made this SVG, so the imported drawing can differ from the image.", name))
		} else if err != nil {
			return hexgrid.Scene{}, nil, err
		}
		if err := checkLimits(options); err != nil {
			return hexgrid.Scene{}, nil, err
		}
		scene, err := generate(ctx, options)
		if err != nil {
			return hexgrid.Scene{}, nil, fmt.Errorf("regenerate the %s drawing: %w", name, err)
		}
		return scene, warnings, nil
	}
}

// freeformImportResponse is the response of the import API: the layout of the
// imported drawing, and warnings about ways in which it can differ from the
// SVG.
type freeformImportResponse struct {
	Layout   freeformRequest `json:"layout"`
	Warnings []string        `json:"warnings"`
}

// handleFreeformImport converts an SVG that a generator made into a Freeform
// layout. The request body is the generation metadata that the page reads
// from the SVG.
func handleFreeformImport(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxRequestBody)
	var metadata hexgrid.GenerationMetadata
	if err := decodeJSON(r.Body, &metadata); err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid request: "+err.Error())
		return
	}
	importer, ok := sceneImporters[metadata.Generator]
	if !ok {
		writeJSONError(w, http.StatusBadRequest, fmt.Sprintf("the Freeform page cannot import an SVG from the %q generator", metadata.Generator))
		return
	}

	serveInSlot(w, r, func(ctx context.Context) (freeformImportResponse, error) {
		scene, warnings, err := importer(ctx, metadata)
		if err != nil {
			return freeformImportResponse{}, err
		}
		layout, conversionWarnings := layoutFromScene(scene)
		// The page renders the layout next, so check now that the render
		// endpoint accepts it.
		if _, err := layout.scene(); err != nil {
			return freeformImportResponse{}, fmt.Errorf("the Freeform page cannot edit this drawing: %w", err)
		}
		return freeformImportResponse{Layout: layout, Warnings: append(warnings, conversionWarnings...)}, nil
	})
}

// layoutFromScene converts a scene into a Freeform layout, and it returns
// warnings about the parts of the scene that the layout cannot hold.
//
// The scene's base layer becomes the first layer of the layout, and each
// overlay becomes a later layer. Each layer of the layout holds the components
// that the same layer of the scene draws. A generator often also puts hidden
// copies of a component in other layers, so that those layers can connect
// traces to it. The layout leaves the hidden copies out, because the render
// endpoint adds them again. If no layer draws a component at a position but a
// trace starts or ends there, the layout keeps one of the position's hidden
// components in an extra hidden layer.
func layoutFromScene(scene hexgrid.Scene) (freeformRequest, []string) {
	o := scene.Options
	layout := defaultFreeformRequest()
	layout.Width = o.Width
	layout.Height = o.Height
	layout.Orientation = o.Orientation
	layout.GridColor = o.GridColor
	layout.Background = o.Background
	if layout.Background == "" {
		layout.Background = "none"
	}
	layout.Pitch = o.Grid.Pitch
	layout.HexRadius = o.Grid.Radius
	// A stroke width of zero hides the grid. The layout keeps its default
	// width in that case, so that showing the grid draws visible lines.
	layout.ShowBackgroundGrid = o.Grid.StrokeWidth > 0
	if layout.ShowBackgroundGrid {
		layout.GridStrokeWidth = o.Grid.StrokeWidth
	}
	layout.OmitPartialHexagons = o.Grid.OmitPartial
	layout.ComponentRadius = o.ComponentRadius
	layout.ComponentStrokeWidth = o.ComponentStrokeWidth
	layout.ComponentMiddleHexagonScale = o.ComponentMiddleHexagonScale
	layout.ComponentInnerHexagonScale = o.ComponentInnerHexagonScale
	layout.TraceStrokeWidth = o.TraceStrokeWidth
	layout.TraceSpacing = o.TraceSpacing
	layout.NodeRadius = o.NodeRadius

	type sceneLayer struct {
		components []hexgrid.GridComponent
		traces     []hexgrid.GridTrace
	}
	layout.Layers = []freeformLayer{{
		Name:           "Base",
		Color:          o.Color,
		Glow:           o.GlowEnabled,
		GlowBlurRadius: o.GlowBlurRadius,
		GlowOpacity:    o.GlowOpacity,
	}}
	layers := []sceneLayer{{scene.Components, scene.Traces}}
	for _, overlay := range scene.Overlays {
		layout.Layers = append(layout.Layers, freeformLayer{
			Name:           layerTitle(overlay.Name),
			Color:          overlay.Color,
			Glow:           overlay.GlowEnabled,
			GlowBlurRadius: overlay.GlowBlurRadius,
			GlowOpacity:    overlay.GlowOpacity,
		})
		layers = append(layers, sceneLayer{overlay.Components, overlay.Traces})
	}

	// Keep each drawn component in its layer, and remember the first hidden
	// component at each position.
	var hidden []hexgrid.GridComponent
	drawnAt := make(map[hexgrid.GridPosition]bool)
	hiddenAt := make(map[hexgrid.GridPosition]bool)
	for i, l := range layers {
		for _, c := range l.components {
			if c.Hidden {
				if !hiddenAt[c.Position] {
					hiddenAt[c.Position] = true
					hidden = append(hidden, c)
				}
				continue
			}
			drawnAt[c.Position] = true
			layout.Components = append(layout.Components, freeformComponentFrom(c, i))
		}
	}

	usedByTraces := make(map[hexgrid.GridPosition]bool)
	for i, l := range layers {
		for _, t := range l.traces {
			path := make([]freeformPosition, len(t.Path))
			for j, p := range t.Path {
				path[j] = freeformPosition{Q: p.Q, R: p.R}
			}
			layout.Traces = append(layout.Traces, freeformTrace{
				Start:        freeformPosition{Q: t.Start.Q, R: t.Start.R},
				Path:         path,
				Lines:        t.Lines,
				HideTerminal: t.HideTerminal,
				Layer:        i,
			})
			usedByTraces[t.Start] = true
			if len(t.Path) > 0 {
				usedByTraces[t.Path[len(t.Path)-1]] = true
			}
		}
	}

	// A hidden component at a position where no layer draws one is an anchor
	// for traces. The layout keeps it in a hidden layer if a trace uses it.
	anchorLayer := -1
	for _, c := range hidden {
		if drawnAt[c.Position] || !usedByTraces[c.Position] {
			continue
		}
		if anchorLayer < 0 {
			anchorLayer = len(layout.Layers)
			layout.Layers = append(layout.Layers, freeformLayer{
				Name:           importedAnchorLayerName,
				Color:          o.Color,
				Hidden:         true,
				GlowBlurRadius: o.GlowBlurRadius,
				GlowOpacity:    o.GlowOpacity,
			})
		}
		layout.Components = append(layout.Components, freeformComponentFrom(c, anchorLayer))
	}

	var warnings []string
	if len(scene.Labels) > 0 {
		warnings = append(warnings, fmt.Sprintf("The Freeform page cannot show labels yet, so it left out %d labels.", len(scene.Labels)))
	}
	return layout, warnings
}

// freeformComponentFrom converts a scene component into a component of a
// layout layer. A radius scale of zero means 1 in a scene, but a layout
// requires a positive size.
func freeformComponentFrom(c hexgrid.GridComponent, layer int) freeformComponent {
	scale := c.RadiusScale
	if scale == 0 {
		scale = 1
	}
	return freeformComponent{Q: c.Position.Q, R: c.Position.R, Style: freeformStyleName(c.Style), Scale: scale, Layer: layer}
}

// layerTitle turns an overlay name, such as "inter-cluster", into a layer
// name, such as "Inter-cluster".
func layerTitle(name string) string {
	if name == "" {
		return "Layer"
	}
	return strings.ToUpper(name[:1]) + name[1:]
}

// freeformStyleName returns the name that a Freeform layout uses for a
// component style. The renderer rejects other styles, so a valid scene has
// only these three.
func freeformStyleName(style hexgrid.ComponentStyle) string {
	switch style {
	case hexgrid.ComponentStyleDouble:
		return "double"
	case hexgrid.ComponentStyleTriple:
		return "triple"
	default:
		return "single"
	}
}
