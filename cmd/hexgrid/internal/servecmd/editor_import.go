package servecmd

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net/http"
	"strings"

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
	"github.com/sector-f/hexgrid/generators/genopts"
	"github.com/sector-f/hexgrid/generators/hive"
	"github.com/sector-f/hexgrid/generators/kowloon"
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
)

// importedAnchorLayerName is the name of the hidden layer that holds the
// imported components that no layer draws but that traces start or end at.
// A trace stops at the border of such a component instead of ending in a
// terminal pad, so the layer keeps the drawing the same as the generator's
// image.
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
	"motherboard": importerFor("motherboard", motherboard.OptionsFromMetadata, motherboard.ErrAlgorithmVersionMismatch, checkMotherboardLimits, motherboard.GenerateScene),
	"city":        importerFor("city", city.OptionsFromMetadata, city.ErrAlgorithmVersionMismatch, checkCityLimits, city.GenerateScene),
	"kowloon":     importerFor("kowloon", kowloon.OptionsFromMetadata, kowloon.ErrAlgorithmVersionMismatch, checkKowloonLimits, kowloon.GenerateScene),
	"console":     importerFor("console", console.OptionsFromMetadata, console.ErrAlgorithmVersionMismatch, checkConsoleLimits, console.GenerateScene),
	"rupture":     importerFor("rupture", rupture.OptionsFromMetadata, rupture.ErrAlgorithmVersionMismatch, checkRuptureLimits, rupture.GenerateScene),
	"containment": importerFor("containment", containment.OptionsFromMetadata, containment.ErrAlgorithmVersionMismatch, checkContainmentLimits, containment.GenerateScene),
	"collision":   importerFor("collision", collision.OptionsFromMetadata, collision.ErrAlgorithmVersionMismatch, checkCollisionLimits, collision.GenerateScene),
	"stack":       importerFor("stack", stack.OptionsFromMetadata, stack.ErrAlgorithmVersionMismatch, checkStackLimits, stack.GenerateScene),
	"breakout":    importerFor("breakout", breakout.OptionsFromMetadata, breakout.ErrAlgorithmVersionMismatch, checkBreakoutLimits, breakout.GenerateScene),
	"core":        importerFor("core", core.OptionsFromMetadata, core.ErrAlgorithmVersionMismatch, checkCoreLimits, core.GenerateScene),
	"serpent":     importerFor("serpent", serpent.OptionsFromMetadata, serpent.ErrAlgorithmVersionMismatch, checkSerpentLimits, serpent.GenerateScene),
	"district":    importerFor("district", district.OptionsFromMetadata, district.ErrAlgorithmVersionMismatch, checkDistrictLimits, district.GenerateScene),
	"truchet":     importerFor("truchet", truchet.OptionsFromMetadata, truchet.ErrAlgorithmVersionMismatch, checkTruchetLimits, truchet.GenerateScene),
	"drainage":    importerFor("drainage", drainage.OptionsFromMetadata, drainage.ErrAlgorithmVersionMismatch, checkDrainageLimits, drainage.GenerateScene),
	"dendrite":    importerFor("dendrite", dendrite.OptionsFromMetadata, dendrite.ErrAlgorithmVersionMismatch, checkDendriteLimits, dendrite.GenerateScene),
	"vault":       importerFor("vault", vault.OptionsFromMetadata, vault.ErrAlgorithmVersionMismatch, checkVaultLimits, vault.GenerateScene),
	"sigil":       importerFor("sigil", sigil.OptionsFromMetadata, sigil.ErrAlgorithmVersionMismatch, checkSigilLimits, sigil.GenerateScene),
	"hive":        importerFor("hive", hive.OptionsFromMetadata, hive.ErrAlgorithmVersionMismatch, checkHiveLimits, hive.GenerateScene),
	"contour":     importerFor("contour", contour.OptionsFromMetadata, contour.ErrAlgorithmVersionMismatch, checkContourLimits, contour.GenerateScene),
	"fault":       importerFor("fault", fault.OptionsFromMetadata, fault.ErrAlgorithmVersionMismatch, checkFaultLimits, fault.GenerateScene),
	"pulse":       importerFor("pulse", pulse.OptionsFromMetadata, pulse.ErrAlgorithmVersionMismatch, checkPulseLimits, pulse.GenerateScene),
	"virus":       importerFor("virus", virus.OptionsFromMetadata, virus.ErrAlgorithmVersionMismatch, checkVirusLimits, virus.GenerateScene),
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
		options, warnings, err := readOptions(name, m, fromMetadata, mismatch)
		if err != nil {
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

// editorImportResponse is the response of the import API: the layout of the
// imported drawing, and warnings about ways in which it can differ from the
// SVG.
type editorImportResponse struct {
	Layout   editorRequest `json:"layout"`
	Warnings []string      `json:"warnings"`
}

// handleEditorImport converts an SVG that a generator made into a Editor
// layout. The request body is the generation metadata that the page reads
// from the SVG.
func handleEditorImport(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxRequestBody)
	var metadata hexgrid.GenerationMetadata
	if err := decodeJSON(r.Body, &metadata); err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid request: "+err.Error())
		return
	}
	importer, ok := sceneImporters[metadata.Generator]
	if !ok {
		writeJSONError(w, http.StatusBadRequest, fmt.Sprintf("the editor cannot import an SVG from the %q generator", metadata.Generator))
		return
	}

	serveInSlot(w, r, func(ctx context.Context) (editorImportResponse, error) {
		scene, warnings, err := importer(ctx, metadata)
		if err != nil {
			return editorImportResponse{}, err
		}
		layout, conversionWarnings, err := layoutFromScene(scene)
		if err != nil {
			return editorImportResponse{}, fmt.Errorf("the editor cannot edit this drawing: %w", err)
		}
		layout.importFrame(scene)
		// The page renders the layout next, so check now that the render
		// endpoint accepts it.
		if _, err := layout.scene(); err != nil {
			return editorImportResponse{}, fmt.Errorf("the editor cannot edit this drawing: %w", err)
		}
		fits, err := fitsRenderRequest(layout)
		if err != nil {
			return editorImportResponse{}, err
		}
		if !fits && len(layout.Regions) > 0 {
			layout.Regions = []editorRegion{}
			layout.BackgroundTiles = genopts.BackgroundTilesNone
			warnings = append(warnings, "The regions of this design have too many tiles for the editor, so the editor opened the design without its background tiles.")
			if fits, err = fitsRenderRequest(layout); err != nil {
				return editorImportResponse{}, err
			}
		}
		if !fits {
			return editorImportResponse{}, errors.New("the editor cannot edit this drawing: it has too many components and traces. Try a smaller canvas or a larger pitch")
		}
		return editorImportResponse{Layout: layout, Warnings: append(warnings, conversionWarnings...)}, nil
	})
}

// fitsRenderRequest reports whether the render endpoint accepts a request of the size
// of the layout. The page sends the whole layout with each render request.
func fitsRenderRequest(layout editorRequest) (bool, error) {
	encoded, err := json.Marshal(layout)
	if err != nil {
		return false, fmt.Errorf("encode the layout: %w", err)
	}
	return len(encoded) <= maxEditorRequestBody, nil
}

// layoutFromScene converts a scene into an editor layout, and it returns
// warnings about the parts of the scene that the layout cannot hold.
//
// Each layer of the scene becomes a layer of the layout, in the same order.
// Each layer of the layout holds the components
// that the same layer of the scene draws. A generator often also puts hidden
// copies of a component in other layers, so that those layers can connect
// traces to it. The layout leaves the hidden copies out, because the render
// endpoint adds them again. If no layer draws a component at a position but a
// trace starts or ends there, the layout keeps one of the position's hidden
// components in an extra hidden layer.
//
// The labels of the layout are the labels that the renderer places for the
// scene, with the text and on the side where the renderer placed them. The
// layout leaves out the label requests that the renderer could not place.
func layoutFromScene(scene hexgrid.Scene) (editorRequest, []string, error) {
	o := scene.Options
	layout := defaultEditorRequest()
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
	// Without tiles, the layout keeps its default tile settings, so that
	// turning the tiles on draws visible ones.
	if o.Tiles.Style != "" {
		layout.BackgroundTiles = o.Tiles.Style
		layout.TileDamage = o.Tiles.Damage
		layout.TileSeed = o.Tiles.Seed
	}
	// The mosaic and region tiles have no opacity.
	if o.Tiles.Opacity > 0 {
		layout.TileOpacity = o.Tiles.Opacity
	}
	// The tiles that glow have no color or size of their own.
	if o.Tiles.Color != "" {
		// The color input of the page cannot show the name of a color.
		tileColor, err := o.Tiles.HexColor()
		if err != nil {
			return editorRequest{}, nil, err
		}
		layout.TileColor = tileColor
		layout.TileVariation = o.Tiles.Variation
		// The scale of the generators is relative to the pitch. The rounding
		// removes the error of converting it to a radius and back.
		layout.TileScale = math.Round(o.Tiles.Radius*math.Sqrt(3)/o.Grid.Pitch*1e9) / 1e9
	}
	layout.ComponentRadius = o.ComponentRadius
	layout.ComponentStrokeWidth = o.ComponentStrokeWidth
	layout.ComponentMiddleHexagonScale = o.ComponentMiddleHexagonScale
	layout.ComponentInnerHexagonScale = o.ComponentInnerHexagonScale
	layout.TraceStrokeWidth = o.TraceStrokeWidth
	layout.TraceSpacing = o.TraceSpacing
	layout.NodeRadius = o.NodeRadius
	layout.TerminalStyle = o.TerminalStyle
	layout.LabelFontFamily = o.LabelFontFamily
	layout.LabelFontSize = o.LabelFontSize
	layout.LabelColor = o.LabelColor

	layout.Layers = nil
	for _, l := range scene.Layers {
		// A layout layer needs a color, and a scene layer without one uses
		// the options' color.
		color := l.Color
		if color == "" {
			color = o.Color
		}
		layout.Layers = append(layout.Layers, editorLayer{
			Name:           layerTitle(l.Name),
			Color:          color,
			Glow:           l.GlowEnabled,
			GlowStyle:      l.GlowStyle,
			GlowBlurRadius: l.GlowBlurRadius,
			GlowOpacity:    l.GlowOpacity,
		})
	}

	// Keep each drawn component in its layer, and remember the first hidden
	// component at each position.
	var hidden []hexgrid.GridComponent
	drawnAt := make(map[hexgrid.GridPosition]bool)
	hiddenAt := make(map[hexgrid.GridPosition]bool)
	for i, l := range scene.Layers {
		for _, c := range l.Components {
			if c.Hidden {
				if !hiddenAt[c.Position] {
					hiddenAt[c.Position] = true
					hidden = append(hidden, c)
				}
				continue
			}
			drawnAt[c.Position] = true
			layout.Components = append(layout.Components, editorComponentFrom(c, i))
		}
	}

	usedByTraces := make(map[hexgrid.GridPosition]bool)
	for i, l := range scene.Layers {
		for _, t := range l.Traces {
			path := make([]editorPosition, len(t.Path))
			for j, p := range t.Path {
				path[j] = editorPosition{Q: p.Q, R: p.R}
			}
			layout.Traces = append(layout.Traces, editorTrace{
				Start:        editorPosition{Q: t.Start.Q, R: t.Start.R},
				Path:         path,
				Lines:        t.Lines,
				HideTerminal: t.HideTerminal,
				Layer:        i,
				Dimming:      editorDimming(t.Dimming),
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
			layout.Layers = append(layout.Layers, editorLayer{
				Name:           importedAnchorLayerName,
				Color:          o.Color,
				Hidden:         true,
				GlowBlurRadius: hexgrid.DefaultGlowBlurRadius,
				GlowOpacity:    hexgrid.DefaultGlowOpacity,
			})
		}
		layout.Components = append(layout.Components, editorComponentFrom(c, anchorLayer))
	}

	labels, err := placedLabels(scene)
	if err != nil {
		return editorRequest{}, nil, err
	}
	layout.Labels = labels
	layout.Regions = editorRegions(scene.Regions)
	// The generators give every label request the same spacing.
	for _, l := range scene.Layers {
		if len(l.Labels) > 0 {
			layout.LabelGap = l.Labels[0].Gap
			layout.LabelPadding = l.Labels[0].Padding
			layout.LabelObjectGap = l.Labels[0].ObjectGap
			break
		}
	}
	return layout, nil, nil
}

// placedLabels places the labels of a scene and returns them as layout
// labels. A label belongs to the layout layer with the same index as its
// scene layer. The renderer places at most one label for each label request,
// and the generators make at most one request for each component, so each
// component gets at most one label.
func placedLabels(scene hexgrid.Scene) ([]editorLabel, error) {
	hasLabels := false
	for _, l := range scene.Layers {
		hasLabels = hasLabels || len(l.Labels) > 0
	}
	labels := []editorLabel{}
	if !hasLabels {
		return labels, nil
	}
	visual, err := hexgrid.BuildGeometry(scene)
	if err != nil {
		return nil, err
	}
	for i, layer := range visual.Layers {
		for _, label := range layer.Labels {
			position := scene.Layers[i].Components[label.ComponentIndex].Position
			labels = append(labels, editorLabel{
				Q:      position.Q,
				R:      position.R,
				Layer:  i,
				Side:   editorSide(label.Side, scene.Options.Orientation),
				Inside: label.Inside,
				Text:   label.Text,
			})
		}
	}
	return labels, nil
}

// editorComponentFrom converts a scene component into a component of a
// layout layer. A radius scale of zero means 1 in a scene, but a layout
// requires a positive size.
func editorComponentFrom(c hexgrid.GridComponent, layer int) editorComponent {
	scale := c.RadiusScale
	if scale == 0 {
		scale = 1
	}
	return editorComponent{Q: c.Position.Q, R: c.Position.R, Style: editorStyleName(c.Style), Scale: scale, Layer: layer, Dimming: editorDimming(c.Dimming)}
}

// editorDimming rounds the dimming of a part of a scene. The page sends the whole
// layout with each request, and nobody can see the digits that this removes.
func editorDimming(dimming float64) float64 {
	return math.Round(dimming*1e4) / 1e4
}

// layerTitle turns a scene layer's name, such as "inter-cluster", into a
// layout layer's name, such as "Inter-cluster".
func layerTitle(name string) string {
	if name == "" {
		return "Layer"
	}
	return strings.ToUpper(name[:1]) + name[1:]
}

// editorStyleName returns the name that an editor layout uses for a
// component style. The renderer rejects other styles, so a valid scene has
// only these four.
func editorStyleName(style hexgrid.ComponentStyle) string {
	switch style {
	case hexgrid.ComponentStyleFilled:
		return "filled"
	case hexgrid.ComponentStyleDouble:
		return "double"
	case hexgrid.ComponentStyleTriple:
		return "triple"
	default:
		return "single"
	}
}
